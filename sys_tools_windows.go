package main

import (
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	procSetThreadExecState = kernel32.NewProc("SetThreadExecutionState")
	procGlobalMemStatus    = kernel32.NewProc("GlobalMemoryStatusEx")
	procGlobalLock         = kernel32.NewProc("GlobalLock")
	procGlobalUnlock       = kernel32.NewProc("GlobalUnlock")
	procSendInput          = user32.NewProc("SendInput")
	procOpenInputDesktop   = user32.NewProc("OpenInputDesktop")
	procCloseDesktop       = user32.NewProc("CloseDesktop")
	procRegisterHotKey     = user32.NewProc("RegisterHotKey")
	procGetMessage         = user32.NewProc("GetMessageW")
	procOpenClipboard      = user32.NewProc("OpenClipboard")
	procCloseClipboard     = user32.NewProc("CloseClipboard")
	procGetClipboardData   = user32.NewProc("GetClipboardData")
	procSetClipboardData   = user32.NewProc("SetClipboardData")
	procEmptyClipboard     = user32.NewProc("EmptyClipboard")
	procGlobalAlloc        = kernel32.NewProc("GlobalAlloc")
	procGlobalFree         = kernel32.NewProc("GlobalFree")
)

// keepAwake azzera i timer di inattività di Windows: niente sospensione né schermo spento.
// Senza ES_CONTINUOUS vale una volta sola, quindi va richiamata spesso (non dipende dal thread).
func keepAwake() { procSetThreadExecState.Call(0x1 | 0x2) } // ES_SYSTEM_REQUIRED | ES_DISPLAY_REQUIRED

// screenLocked: con il PC bloccato il desktop di input non è quello dell'utente e non si può aprire.
func screenLocked() bool {
	h, _, _ := procOpenInputDesktop.Call(0, 0, 0x100) // DESKTOP_SWITCHDESKTOP
	if h == 0 {
		return true
	}
	procCloseDesktop.Call(h)
	return false
}

// nudgeMouse sposta il cursore di un pixel e lo rimette a posto: per Windows (e Teams, Slack...) è input vero.
func nudgeMouse() {
	type input struct {
		typ uint32
		mi  struct {
			dx, dy            int32
			data, flags, time uint32
			extra             uintptr
		}
	}
	var in [2]input
	for i, d := range []int32{1, -1} {
		in[i].mi.dx, in[i].mi.flags = d, 0x1 // INPUT_MOUSE (0), MOUSEEVENTF_MOVE relativo
	}
	procSendInput.Call(2, uintptr(unsafe.Pointer(&in[0])), unsafe.Sizeof(in[0]))
}

// startHotkey registra Ctrl+Alt+D (mostra/nascondi) e Ctrl+Alt+J (strumenti sugli appunti).
// RegisterHotKey consegna i messaggi al thread che l'ha chiamata: serve un thread fisso con il suo ciclo.
// Gli appunti si lavorano qui e non nel ciclo di gioco: EmptyClipboard avvisa con un messaggio sincrono
// il programma che li possedeva, e se quello è bloccato non deve bloccarsi anche il personaggio.
func startHotkey(cmds chan<- string, hwnd uintptr) {
	go func() {
		runtime.LockOSThread()
		const modAlt, modCtrl, modNoRepeat = 0x1, 0x2, 0x4000
		okD, _, _ := procRegisterHotKey.Call(0, 1, modAlt|modCtrl|modNoRepeat, 'D')
		okJ, _, _ := procRegisterHotKey.Call(0, 2, modAlt|modCtrl|modNoRepeat, 'J')
		for k, ok := range map[string]uintptr{"Ctrl+Alt+D (mostra/nascondi)": okD, "Ctrl+Alt+J (strumenti sugli appunti)": okJ} {
			if ok == 0 {
				cmds <- "warn:" + Tf("%s è già usata da un altro programma: qui non funziona.", k)
			}
		}
		if okD == 0 && okJ == 0 {
			return
		}
		var msg struct {
			hwnd           uintptr
			message        uint32
			wparam, lparam uintptr
			time           uint32
			pt             [2]int32
			priv           uint32
		}
		for {
			if r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0); int32(r) <= 0 {
				return
			}
			if msg.message != 0x312 { // WM_HOTKEY
				continue
			}
			c := "toggle"
			if msg.wparam == 2 {
				out, m, ok := clipTransform(clipboardText(), time.Local)
				if ok && !setClipboardText(hwnd, out) {
					m = "Non riesco a scrivere negli appunti: riprova."
				} else if ok {
					m += "\n" + clipPreview(out) + "\n" + T("(copiato negli appunti)")
				}
				c = "clip:" + m
			}
			select {
			case cmds <- c:
			default:
			}
		}
	}()
}

// diskFreePermille: spazio libero sul disco di sistema, in millesimi (-1 se non si sa).
func diskFreePermille() int64 {
	root, _ := windows.UTF16PtrFromString(os.Getenv("SystemDrive") + `\`)
	var free, total, totalFree uint64
	if windows.GetDiskFreeSpaceEx(root, &free, &total, &totalFree) != nil || total == 0 {
		return -1
	}
	return int64(free * 1000 / total)
}

// ramLoad: percentuale di memoria fisica in uso.
func ramLoad() int64 {
	st := struct {
		Length, Load uint32
		rest         [7]uint64
	}{Length: 64}
	if r, _, _ := procGlobalMemStatus.Call(uintptr(unsafe.Pointer(&st))); r == 0 {
		return 0
	}
	return int64(st.Load)
}

// clipboardText: testo negli appunti, per incollare nei campi delle impostazioni.
func clipboardText() string {
	if r, _, _ := procOpenClipboard.Call(0); r == 0 {
		return ""
	}
	defer procCloseClipboard.Call()
	h, _, _ := procGetClipboardData.Call(13) // CF_UNICODETEXT
	if h == 0 {
		return ""
	}
	p, _, _ := procGlobalLock.Call(h)
	if p == 0 {
		return ""
	}
	defer procGlobalUnlock.Call(h)
	return windows.UTF16PtrToString((*uint16)(unsafe.Add(unsafe.Pointer(nil), p)))
}

// setClipboardText mette s negli appunti come testo Unicode.
func setClipboardText(hwnd uintptr, s string) bool {
	u, err := windows.UTF16FromString(s)
	if err != nil {
		return false
	}
	var ok bool
	for range 5 { // un altro programma può tenerli aperti per un attimo
		if r, _, _ := procOpenClipboard.Call(hwnd); r != 0 {
			ok = true
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	if !ok {
		return false
	}
	defer procCloseClipboard.Call()
	procEmptyClipboard.Call()
	h, _, _ := procGlobalAlloc.Call(0x2, uintptr(len(u)*2)) // GMEM_MOVEABLE
	if h == 0 {
		return false
	}
	p, _, _ := procGlobalLock.Call(h)
	if p == 0 {
		procGlobalFree.Call(h)
		return false
	}
	copy(unsafe.Slice((*uint16)(unsafe.Add(unsafe.Pointer(nil), p)), len(u)), u)
	procGlobalUnlock.Call(h)
	if r, _, _ := procSetClipboardData.Call(13, h); r == 0 { // CF_UNICODETEXT; se riesce la memoria passa a Windows
		procGlobalFree.Call(h)
		return false
	}
	return true
}

// setActivatable: con le impostazioni aperte la finestra deve poter prendere il focus per la tastiera;
// il resto del tempo no, così i clic sul personaggio non lo rubano all'app in uso.
// In una goroutine: lo stile si cambia con un messaggio sincrono, dal ciclo di gioco si bloccherebbe.
func setActivatable(h uintptr, on bool) {
	if h == 0 {
		return
	}
	go func() {
		idx := gwlExStyle
		ex, _, _ := procGetWindowLongPtr.Call(h, uintptr(idx))
		if on {
			ex &^= wsExNoActivate
		} else {
			ex |= wsExNoActivate
		}
		user32.NewProc("SetWindowLongPtrW").Call(h, uintptr(idx), ex)
	}()
}

// bringToFront porta in primo piano la finestra per scrivere nei campi. Windows di solito lo rifiuta a chi non è
// già in primo piano: collegando per un attimo l'input del thread attivo al nostro, la richiesta viene accettata.
// In una goroutine per lo stesso motivo di setActivatable.
func bringToFront(h uintptr) {
	if h == 0 {
		return
	}
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		fgThread, _ := windows.GetWindowThreadProcessId(windows.GetForegroundWindow(), nil)
		me := windows.GetCurrentThreadId()
		attach := user32.NewProc("AttachThreadInput")
		if fgThread != 0 && fgThread != me {
			attach.Call(uintptr(me), uintptr(fgThread), 1)
			defer attach.Call(uintptr(me), uintptr(fgThread), 0)
		}
		user32.NewProc("SetForegroundWindow").Call(h)
	}()
}

// services controlla ogni minuto gli indirizzi scelti nelle impostazioni (solo quelli: nient'altro esce dal PC).
type services struct {
	mu   sync.Mutex
	urls []string
	down map[string]bool
}

func (s *services) set(urls []string) {
	s.mu.Lock()
	s.urls = append([]string(nil), urls...)
	s.down = map[string]bool{}
	s.mu.Unlock()
}

// Down: copia degli indirizzi che non rispondono.
func (s *services) Down() map[string]bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := make(map[string]bool, len(s.down))
	for k := range s.down {
		m[k] = true
	}
	return m
}

func (s *services) run() {
	cl := &http.Client{Timeout: 8 * time.Second}
	for {
		s.mu.Lock()
		urls := s.urls
		s.mu.Unlock()
		for _, u := range urls {
			ok := false
			if resp, err := cl.Get(serviceURL(u)); err == nil {
				ok = resp.StatusCode < 500
				resp.Body.Close()
			}
			s.mu.Lock()
			if s.down != nil {
				if ok {
					delete(s.down, u)
				} else {
					s.down[u] = true
				}
			}
			s.mu.Unlock()
		}
		time.Sleep(time.Minute)
	}
}

// serviceURL aggiunge https:// se manca lo schema.
func serviceURL(u string) string {
	if !strings.Contains(u, "://") {
		return "https://" + u
	}
	return u
}

// serviceName: nome breve da mostrare nel fumetto (l'host).
func serviceName(u string) string {
	if p, err := url.Parse(serviceURL(u)); err == nil && p.Host != "" {
		return p.Host
	}
	return u
}

// gitHead: hash e messaggio dell'ultimo commit della cartella, chiedendolo a git senza aprire finestre.
func gitHead(dir string) (hash, subject string, ok bool) {
	cmd := exec.Command("git", "-C", dir, "log", "-1", "--format=%H%x00%s")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	out, err := cmd.Output()
	if err != nil {
		return "", "", false
	}
	hash, subject, ok = strings.Cut(strings.TrimSpace(string(out)), "\x00")
	return
}
