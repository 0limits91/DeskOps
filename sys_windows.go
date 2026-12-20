package main

import (
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	kernel32                  = windows.NewLazySystemDLL("kernel32.dll")
	procGetSystemTimes        = kernel32.NewProc("GetSystemTimes")
	procGetSystemPowerStatus  = kernel32.NewProc("GetSystemPowerStatus")
	procGetTickCount          = kernel32.NewProc("GetTickCount")
	procGetLastInputInfo      = user32.NewProc("GetLastInputInfo")
	procGetForegroundWindow   = user32.NewProc("GetForegroundWindow")
	procGetSystemMetrics      = user32.NewProc("GetSystemMetrics")
	procSetWindowPos          = user32.NewProc("SetWindowPos")
	procGetClientRect         = user32.NewProc("GetClientRect")
	procFindWindow            = user32.NewProc("FindWindowW")
	procEnumDisplayMonitors   = user32.NewProc("EnumDisplayMonitors")
	procGetMonitorInfo        = user32.NewProc("GetMonitorInfoW")
	procQueryNotificationStat = windows.NewLazySystemDLL("shell32.dll").NewProc("SHQueryUserNotificationState")
	procInternetConnected     = windows.NewLazySystemDLL("wininet.dll").NewProc("InternetGetConnectedState")
)

// cpuMeter misura l'uso della CPU tra due letture successive.
type cpuMeter struct{ idle, total uint64 }

func (c *cpuMeter) usage() float64 {
	var idle, kern, user windows.Filetime
	procGetSystemTimes.Call(uintptr(unsafe.Pointer(&idle)), uintptr(unsafe.Pointer(&kern)), uintptr(unsafe.Pointer(&user)))
	ft := func(f windows.Filetime) uint64 { return uint64(f.HighDateTime)<<32 | uint64(f.LowDateTime) }
	i, t := ft(idle), ft(kern)+ft(user) // il tempo kernel include già quello idle
	di, dt := i-c.idle, t-c.total
	c.idle, c.total = i, t
	if dt == 0 || di > dt {
		return 0
	}
	return 1 - float64(di)/float64(dt)
}

// power: se va a batteria (non in carica) e se è sotto il 20%.
func power() (onBatt, low bool) {
	var st struct {
		ACLine, Flag, Percent, Saver byte
		LifeTime, FullLifeTime       uint32
	}
	if ok, _, _ := procGetSystemPowerStatus.Call(uintptr(unsafe.Pointer(&st))); ok == 0 {
		return false, false
	}
	return st.ACLine == 0, st.ACLine == 0 && st.Percent <= 20
}

func online() bool {
	var flags uint32
	ok, _, _ := procInternetConnected.Call(uintptr(unsafe.Pointer(&flags)), 0)
	return ok != 0
}

// idleSeconds: secondi dall'ultimo input di tastiera o mouse.
func idleSeconds() float64 {
	info := struct{ Size, Time uint32 }{Size: 8}
	procGetLastInputInfo.Call(uintptr(unsafe.Pointer(&info)))
	now, _, _ := procGetTickCount.Call()
	return float64(uint32(now)-info.Time) / 1000
}

func foregroundWindow() uintptr {
	h, _, _ := procGetForegroundWindow.Call()
	return h
}

// fullscreenBusy: un'app a schermo intero, un gioco o una presentazione (non disturbare).
func fullscreenBusy() bool {
	var st int32
	procQueryNotificationStat.Call(uintptr(unsafe.Pointer(&st)))
	return st == 2 || st == 3 || st == 4 // QUNS_BUSY, QUNS_RUNNING_D3D_FULL_SCREEN, QUNS_PRESENTATION_MODE
}

// virtualScreen: rettangolo che contiene tutti i monitor, in pixel fisici.
func virtualScreen() (x, y, w, h int) {
	m := func(i uintptr) int { v, _, _ := procGetSystemMetrics.Call(i); return int(int32(v)) }
	return m(76), m(77), m(78), m(79)
}

var (
	monOut []windows.Rect
	monCb  = syscall.NewCallback(func(hmon, hdc, rc, lp uintptr) uintptr {
		info := struct {
			Size        uint32
			Monitor, Wk windows.Rect
			Flags       uint32
		}{Size: 40}
		procGetMonitorInfo.Call(hmon, uintptr(unsafe.Pointer(&info)))
		monOut = append(monOut, info.Wk)
		return 1
	})
)

// workAreas: area di lavoro di ogni monitor (senza la barra delle applicazioni).
func workAreas() []windows.Rect {
	monOut = monOut[:0]
	procEnumDisplayMonitors.Call(0, 0, monCb, 0)
	return append([]windows.Rect(nil), monOut...)
}

func findWindow(title string) uintptr {
	t, _ := windows.UTF16PtrFromString(title)
	h, _, _ := procFindWindow.Call(0, uintptr(unsafe.Pointer(t)))
	return h
}

// placeWindow porta la finestra sopra a tutto, alle coordinate fisiche indicate, senza rubare il focus.
// showWindow mostra o nasconde la finestra senza spostarla e senza toglierle il focus.
func showWindow(h uintptr, show bool) {
	const noSize, noMove, noActivate, async, showW, hideW = 0x1, 0x2, 0x10, 0x4000, 0x40, 0x80
	f := uintptr(noSize | noMove | noActivate | async | hideW)
	if show {
		f = noSize | noMove | noActivate | async | showW
	}
	procSetWindowPos.Call(h, ^uintptr(0), 0, 0, 0, 0, f)
}

func placeWindow(h uintptr, x, y, w, hh int) {
	const swpNoActivate, swpAsync = 0x10, 0x4000 // asincrono: la finestra vive su un altro thread, una chiamata sincrona si blocca
	topmost := ^uintptr(0)                       // HWND_TOPMOST = -1
	procSetWindowPos.Call(h, topmost, uintptr(x), uintptr(y), uintptr(w), uintptr(hh), swpNoActivate|swpAsync)
}

func clientSize(h uintptr) (int, int) {
	var r windows.Rect
	procGetClientRect.Call(h, uintptr(unsafe.Pointer(&r)))
	return int(r.Right - r.Left), int(r.Bottom - r.Top)
}

// keySampler conta i tasti premuti (lettere, cifre, spazio, invio, backspace) senza registrare quali.
type keySampler struct{ prev [256]bool }

func (k *keySampler) presses() int {
	n := 0
	check := func(vk int) {
		d := keyDown(uintptr(vk))
		if d && !k.prev[vk] {
			n++
		}
		k.prev[vk] = d
	}
	for vk := 'A'; vk <= 'Z'; vk++ {
		check(int(vk))
	}
	for vk := '0'; vk <= '9'; vk++ {
		check(int(vk))
	}
	check(0x20)
	check(0x0D)
	check(0x08)
	return n
}

const (
	appName     = "DeskOps"
	runKey      = `Software\Microsoft\Windows\CurrentVersion\Run`
	runValue    = "DeskOps"
	oldRunValue = "ClaudeScalatori" // nome dell'app prima del cambio
)

func autostartEnabled() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue(runValue)
	return err == nil
}

func setAutostart(on bool) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if !on {
		return k.DeleteValue(runValue)
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return k.SetStringValue(runValue, `"`+exe+`"`)
}

// migrateOldName: l'app si chiamava Claude Scalatori. Rinomina impostazioni e statistiche accanto
// all'eseguibile (se quelle nuove non ci sono ancora) e sposta l'avvio automatico sul nuovo eseguibile.
func migrateOldName() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	dir := filepath.Dir(exe)
	for old, cur := range map[string]string{"claude-scalatori.json": "deskops.json", "claude-scalatori-stats.json": "deskops-stats.json"} {
		if _, err := os.Stat(filepath.Join(dir, cur)); os.IsNotExist(err) {
			_ = os.Rename(filepath.Join(dir, old), filepath.Join(dir, cur))
		}
	}
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	if _, _, err := k.GetStringValue(oldRunValue); err == nil {
		if k.SetStringValue(runValue, `"`+exe+`"`) == nil {
			_ = k.DeleteValue(oldRunValue)
		}
	}
}

var procGetWindowTextW = user32.NewProc("GetWindowTextW")

// windowTitle legge il titolo di una finestra di un altro programma. Sulle finestre dell'app restituisce "":
// per quelle GetWindowText manda un messaggio al thread della finestra, che può essere fermo ad aspettare
// il ciclo di gioco da cui stiamo chiamando, e l'app si bloccherebbe.
func windowTitle(h uintptr) string {
	if !readWin.Load() {
		return ""
	}
	var pid uint32
	windows.GetWindowThreadProcessId(windows.HWND(h), &pid)
	if pid == uint32(os.Getpid()) {
		return ""
	}
	var buf [256]uint16
	n, _, _ := procGetWindowTextW.Call(h, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return windows.UTF16ToString(buf[:n])
}

// processName: nome dell'eseguibile che possiede la finestra, in minuscolo (es. "code.exe").
func processName(h uintptr) string {
	if !readWin.Load() {
		return ""
	}
	var pid uint32
	windows.GetWindowThreadProcessId(windows.HWND(h), &pid)
	ph, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(ph)
	var buf [512]uint16
	n := uint32(len(buf))
	if windows.QueryFullProcessImageName(ph, 0, &buf[0], &n) != nil {
		return ""
	}
	name := windows.UTF16ToString(buf[:n])
	return strings.ToLower(name[strings.LastIndexAny(name, `\/`)+1:])
}

// notifier segnala le notifiche nuove di Windows guardando solo quanto cresce il registro
// del database delle notifiche (mai il contenuto): ogni notifica mostrata ci aggiunge dati.
// shortcut: in Windows 11 il popup non è una finestra elencabile; se Microsoft sposta il database va aggiornato il percorso.
type notifier struct{ size int64 }

func (n *notifier) arrived() bool {
	st, err := os.Stat(filepath.Join(os.Getenv("LOCALAPPDATA"), `Microsoft\Windows\Notifications\wpndatabase.db-wal`))
	if err != nil {
		return false
	}
	grew := n.size > 0 && st.Size() > n.size
	n.size = st.Size() // se il registro viene svuotato riparte da lì
	return grew
}

var (
	procSHQueryRecycleBin = windows.NewLazySystemDLL("shell32.dll").NewProc("SHQueryRecycleBinW")
	procFindWindowCls     = user32.NewProc("FindWindowW")
)

// recycleBinItems: quanti elementi ci sono nel cestino (-1 se non si sa).
func recycleBinItems() int64 {
	var info struct {
		cb          uint32
		size, items int64
	}
	info.cb = uint32(unsafe.Sizeof(info))
	if r, _, _ := procSHQueryRecycleBin.Call(0, uintptr(unsafe.Pointer(&info))); r != 0 {
		return -1
	}
	return info.items
}

// copyInProgress: c'è la finestra di avanzamento di una copia di Esplora file.
func copyInProgress() bool {
	cls, _ := windows.UTF16PtrFromString("OperationStatusWindow")
	h, _, _ := procFindWindowCls.Call(uintptr(unsafe.Pointer(cls)), 0)
	return h != 0 && windows.IsWindowVisible(windows.HWND(h))
}

// moveWindowBy sposta di dx pixel una finestra di un altro programma (asincrono: non aspetta che risponda).
func moveWindowBy(h uintptr, dx int) {
	var r windows.Rect
	procGetWindowRect.Call(h, uintptr(unsafe.Pointer(&r)))
	const swpNoSize, swpNoZOrder, swpNoActivate, swpAsync = 0x1, 0x4, 0x10, 0x4000
	procSetWindowPos.Call(h, 0, uintptr(int(r.Left)+dx), uintptr(r.Top), 0, 0, swpNoSize|swpNoZOrder|swpNoActivate|swpAsync)
}

// poller: controlli che possono metterci qualche secondo (cestino molto pieno, rete), fatti in background
// così il ciclo di gioco non si ferma mai ad aspettarli.
type poller struct {
	bin    atomic.Int64
	online atomic.Bool
	disk   atomic.Int64 // spazio libero sul disco di sistema in millesimi
	ram    atomic.Int64 // percentuale di RAM in uso
	meet   atomic.Bool  // microfono o webcam in uso (riunione)
	svc    services
}

func startPoller() *poller {
	p := &poller{}
	p.bin.Store(recycleBinItems())
	p.online.Store(true)
	p.disk.Store(-1)
	go p.svc.run()
	go func() {
		for i := 0; ; i++ {
			if i%8 == 0 { // ogni 16 s: interroga il Cestino di tutti i dischi, anche quelli da svegliare
				p.bin.Store(recycleBinItems())
			}
			if i%3 == 0 {
				p.online.Store(online())
				p.meet.Store(micWatch.Load() && micOrCamInUse())
			}
			if i%15 == 0 {
				p.disk.Store(diskFreePermille())
				p.ram.Store(ramLoad())
			}
			time.Sleep(2 * time.Second)
		}
	}()
	return p
}

// micOrCamInUse: un'app sta usando microfono o webcam. Windows lo annota nel registro della privacy:
// finché il dispositivo è in uso LastUsedTimeStop vale 0.
func micOrCamInUse() bool {
	const base = `Software\Microsoft\Windows\CurrentVersion\CapabilityAccessManager\ConsentStore\`
	return capInUse(base+"microphone", true) || capInUse(base+"webcam", true)
}

func capInUse(path string, top bool) bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, path, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return false
	}
	names, _ := k.ReadSubKeyNames(-1)
	k.Close()
	for _, n := range names {
		if top && n == "NonPackaged" {
			if capInUse(path+`\NonPackaged`, false) {
				return true
			}
			continue
		}
		sk, err := registry.OpenKey(registry.CURRENT_USER, path+`\`+n, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		start, _, e1 := sk.GetIntegerValue("LastUsedTimeStart")
		stop, _, e2 := sk.GetIntegerValue("LastUsedTimeStop")
		sk.Close()
		if e1 == nil && e2 == nil && start > 0 && stop == 0 {
			return true
		}
	}
	return false
}

// systemItalian: Windows è in italiano (lingua dell'interfaccia dell'utente).
func systemItalian() bool {
	id, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage").Call()
	return id&0x3ff == 0x10 // LANG_ITALIAN
}
