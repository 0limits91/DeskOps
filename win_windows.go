package main

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32               = windows.NewLazySystemDLL("user32.dll")
	procIsIconic         = user32.NewProc("IsIconic")
	procGetWindowTextLen = user32.NewProc("GetWindowTextLengthW")
	procGetAsyncKeyState = user32.NewProc("GetAsyncKeyState")
	procSystemParamInfo  = user32.NewProc("SystemParametersInfoW")
)

const (
	dwmwaExtendedFrameBounds = 9
	dwmwaCloaked             = 14
	spiGetWorkArea           = 0x0030
)

var (
	enumOut  []Rect
	enumPID  uint32
	enumCb   = syscall.NewCallback(enumProc)
	classBuf [64]uint16
)

const (
	gwlExStyle      = -20
	gwOwner         = 4
	wsExTransparent = 0x20
	wsExToolWindow  = 0x80
	wsExAppWindow   = 0x40000
	wsExNoActivate  = 0x08000000
)

var (
	procGetWindowLongPtr = user32.NewProc("GetWindowLongPtrW")
	procGetWindow        = user32.NewProc("GetWindow")
	procGetWindowRect    = user32.NewProc("GetWindowRect")
)

func enumProc(h windows.HWND, _ uintptr) uintptr {
	var pid uint32
	windows.GetWindowThreadProcessId(h, &pid)
	if pid == enumPID || !windows.IsWindowVisible(h) {
		return 1
	}
	if ic, _, _ := procIsIconic.Call(uintptr(h)); ic != 0 {
		return 1
	}
	var cloaked uint32 // finestre UWP nascoste o su altri desktop virtuali risultano "visibili" ma cloaked
	if windows.DwmGetWindowAttribute(h, dwmwaCloaked, unsafe.Pointer(&cloaked), 4) == nil && cloaked != 0 {
		return 1
	}
	var r windows.Rect
	n, _ := windows.GetClassName(h, &classBuf[0], int32(len(classBuf)))
	if c := windows.UTF16ToString(classBuf[:n]); c == "Progman" || c == "WorkerW" {
		// il desktop: di solito è in fondo, ma con "Mostra desktop" sale sopra le finestre e le nasconde
		procGetWindowRect.Call(uintptr(h), uintptr(unsafe.Pointer(&r)))
		enumOut = append(enumOut, Rect{ID: uintptr(h), L: float64(r.Left), T: float64(r.Top), R: float64(r.Right), B: float64(r.Bottom), Occluder: true})
		return 1
	}
	if n, _, _ := procGetWindowTextLen.Call(uintptr(h)); n == 0 {
		return 1
	}
	// solo finestre applicative, con lo stesso criterio della barra delle applicazioni
	idx := gwlExStyle // indice negativo: la conversione a uintptr va fatta da una variabile
	ex, _, _ := procGetWindowLongPtr.Call(uintptr(h), uintptr(idx))
	owner, _, _ := procGetWindow.Call(uintptr(h), gwOwner)
	if ex&wsExTransparent != 0 || ((owner != 0 || ex&(wsExToolWindow|wsExNoActivate) != 0) && ex&wsExAppWindow == 0) {
		return 1
	}
	// bordi visibili, senza l'ombra invisibile di Windows 10/11
	if windows.DwmGetWindowAttribute(h, dwmwaExtendedFrameBounds, unsafe.Pointer(&r), uint32(unsafe.Sizeof(r))) != nil {
		return 1
	}
	if r.Right-r.Left < 120 || r.Bottom-r.Top < 60 {
		return 1
	}
	enumOut = append(enumOut, Rect{ID: uintptr(h), L: float64(r.Left), T: float64(r.Top), R: float64(r.Right), B: float64(r.Bottom)})
	return 1
}

// visibleWindows restituisce le finestre di primo livello in ordine Z, in pixel fisici.
// Va chiamata sempre dalla stessa goroutine (usa buffer globali).
func visibleWindows() []Rect {
	enumPID = windows.GetCurrentProcessId()
	enumOut = enumOut[:0]
	windows.EnumWindows(enumCb, nil)
	return append([]Rect(nil), enumOut...)
}

// workAreaBottom è il bordo superiore della taskbar (se in basso).
func workAreaBottom() float64 {
	var r windows.Rect
	procSystemParamInfo.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&r)), 0)
	return float64(r.Bottom)
}

func keyDown(vk uintptr) bool {
	s, _, _ := procGetAsyncKeyState.Call(vk)
	return s&0x8000 != 0
}

// quitPressed: Ctrl+Shift+Q, letto globalmente perché la finestra non riceve input.
func quitPressed() bool { return keyDown(0x11) && keyDown(0x10) && keyDown('Q') }

var procGetCursorPos = user32.NewProc("GetCursorPos")

// cursorPos: posizione del mouse in pixel fisici, letta globalmente anche quando i clic attraversano la finestra.
func cursorPos() (float64, float64) {
	var pt struct{ X, Y int32 }
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	return float64(pt.X), float64(pt.Y)
}

func leftButtonDown() bool { return keyDown(0x01) }
