//go:build fgtest

package main

import (
	"testing"
	"time"
)

// porta in primo piano la finestra dell'app (trucco del tasto Alt per superare il blocco del primo piano)
func TestFg(t *testing.T) {
	h := findWindow("Claude Scalatori")
	if h == 0 {
		t.Fatal("finestra non trovata")
	}
	kb := user32.NewProc("keybd_event")
	kb.Call(0x12, 0, 0, 0)
	user32.NewProc("SetForegroundWindow").Call(h)
	kb.Call(0x12, 0, 2, 0)
	time.Sleep(300 * time.Millisecond)
	t.Logf("fg=%x ours=%x", foregroundWindow(), h)
}
