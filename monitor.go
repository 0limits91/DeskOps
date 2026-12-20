package main

import (
	"fmt"
	"sort"

	"golang.org/x/sys/windows"
)

// monitors: le aree di lavoro da sinistra a destra (a pari sinistra, dall'alto), così "il 2°" resta lo stesso.
func monitors() []windows.Rect {
	a := workAreas()
	sort.Slice(a, func(i, j int) bool {
		if a[i].Left != a[j].Left {
			return a[i].Left < a[j].Left
		}
		return a[i].Top < a[j].Top
	})
	return a
}

// keepMonitor: con un monitor scelto (1, 2...) restano solo le finestre che hanno il centro lì sopra.
func keepMonitor(wins []Rect, floors []Rect, m int) []Rect {
	if m <= 0 || m > len(floors) {
		return wins
	}
	f := floors[m-1]
	out := wins[:0]
	for _, w := range wins {
		if cx, cy := (w.L+w.R)/2, (w.T+w.B)/2; cx >= f.L && cx <= f.R && cy >= f.T && cy <= f.B {
			out = append(out, w)
		}
	}
	return out
}

// monitorNames: le scelte per le impostazioni ("Tutti", "1° da sinistra"...), almeno fino a quello già scelto.
func monitorNames(n, chosen int) []string {
	out := []string{"Tutti"}
	for i := 1; i <= max(n, chosen); i++ {
		out = append(out, fmt.Sprintf("%d° da sinistra", i))
	}
	return out
}
