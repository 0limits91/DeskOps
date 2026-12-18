package main

import (
	"testing"
	"time"
)

func TestPunteggiSeguonoLoStato(t *testing.T) {
	calm := scores(mind{Energy: 0.8}, nil)
	thirsty := scores(mind{Energy: 0.8, Thirst: 1}, nil)
	if thirsty[optCoffee] < 2*calm[optCoffee] {
		t.Fatalf("con la sete il caffè deve pesare di più: %.2f vs %.2f", thirsty[optCoffee], calm[optCoffee])
	}
	if c := scores(mind{Energy: 0.8, App: "code"}, nil); c[optLaptop] <= calm[optLaptop] {
		t.Fatal("se programmi va al portatile più spesso")
	}
	if r := scores(mind{Energy: 0.8}, []int{optClimb, optClimb}); r[optClimb] >= calm[optClimb]*0.2 {
		t.Fatal("quello che ha fatto da poco deve valere meno")
	}
	if tired := scores(mind{Energy: 0.1}, nil); tired[optRocket] >= calm[optRocket] {
		t.Fatal("stanco non vola col jetpack come quando è in forma")
	}
}

func TestSceltaVariaSenzaRipetersi(t *testing.T) {
	p := NewPet(0, 7)
	p.Ctx = mind{Energy: 0.9, App: "code"}
	count, streak, last, best := map[int]int{}, 0, -1, 0
	for range 400 {
		o := p.choose([nOpt]bool{})
		count[o]++
		if o == last {
			streak++
		} else {
			streak = 1
		}
		best = max(best, streak)
		last = o
		p.recent = append(p.recent, o)
		if len(p.recent) > 4 {
			p.recent = p.recent[1:]
		}
	}
	if best > 3 || len(count) < 6 {
		t.Fatalf("scelte troppo ripetitive: serie massima %d, opzioni usate %d", best, len(count))
	}
	for o, c := range count {
		if o != optLaptop && c > count[optLaptop] {
			t.Fatalf("programmando il portatile dovrebbe essere la scelta più frequente: %v", count)
		}
	}
}

func TestImparaLeSequenze(t *testing.T) {
	s := &stats{}
	for range 5 {
		s.learnSeq("outlook.exe", "ms-teams.exe")
	}
	s.learnSeq("outlook.exe", "chrome.exe")
	if b, ok := s.predict("outlook.exe"); !ok || b != "ms-teams.exe" {
		t.Fatalf("dopo Outlook di solito Teams: %q %v", b, ok)
	}
	for range 4 {
		s.learnSeq("outlook.exe", "chrome.exe")
	}
	if _, ok := s.predict("outlook.exe"); ok {
		t.Fatal("5 su 10 non basta per scommetterci")
	}
	s.learnSeq("a.exe", "a.exe")
	if s.Seq["a.exe"] != nil {
		t.Fatal("lo stesso programma non è una sequenza")
	}
}

func TestRiunioneDiSolito(t *testing.T) {
	s := &stats{}
	tue := time.Date(2026, 12, 22, 9, 52, 0, 0, time.Local)
	s.MeetAt[time.Tuesday][10] = 3
	if h, ok := s.meetingSoon(tue); !ok || h != 10 {
		t.Fatalf("il martedì alle 10 c'è la riunione: %d %v", h, ok)
	}
	if _, ok := s.meetingSoon(tue.Add(-30 * time.Minute)); ok {
		t.Fatal("alle 9:22 è troppo presto per avvisare")
	}
	if _, ok := s.meetingSoon(tue.AddDate(0, 0, 1)); ok {
		t.Fatal("il mercoledì no")
	}
}

func TestTitoloDellEditor(t *testing.T) {
	for _, c := range []struct{ exe, title, file, project string }{
		{"code.exe", "● main.go - deskops - Visual Studio Code", "main.go", "deskops"},
		{"goland64.exe", "deskops – world.go [deskops]", "world.go", "deskops"},
		{"code.exe", "Visual Studio Code", "", ""},
		{"notepad.exe", "a.txt - Blocco note", "", ""},
	} {
		f, p := editorTitle(c.exe, c.title)
		if f != c.file || p != c.project {
			t.Errorf("%s %q: %q %q", c.exe, c.title, f, p)
		}
	}
	if k, l := fileLine("Dockerfile"); k != "file:dockerfile" || l == "" {
		t.Fatal("Dockerfile")
	}
	if _, l := fileLine("note.txt"); l != "" {
		t.Fatal("niente da dire sui .txt")
	}
}

func TestFrasiSenzaRipetizioni(t *testing.T) {
	p := NewPet(0, 3)
	seen := map[string]bool{}
	for range 3 {
		seen[pick(p, "a", "b", "c")] = true
	}
	if len(seen) != 3 {
		t.Fatalf("tre scelte di fila devono essere tutte diverse: %v", seen)
	}
	if x := pick(p, "a", "b", "c"); x == "" {
		t.Fatal("finite le frasi nuove ricomincia")
	}
}

func TestSiNascondeDietroLaFinestra(t *testing.T) {
	front := Rect{ID: 2, L: 400, T: 200, R: 700, B: 600}
	back := Rect{ID: 1, L: 100, T: 400, R: 900, B: 800}
	w := &World{W: 1200, Floor: 1000, S: 1, Wins: []Rect{front, back}}
	p := NewPet(200, 1)
	p.St, p.Y = walking, 400
	p.setOn(back)
	if !p.peek(w) || p.PeekX != 400 || p.PeekD != -1 {
		t.Fatalf("doveva nascondersi dietro il lato sinistro: %v %v", p.PeekX, p.PeekD)
	}
	if p.Goal != 416 {
		t.Fatalf("si nasconde appena dentro il bordo: %v", p.Goal)
	}
	q := NewPet(200, 1)
	q.St, q.Y = walking, 400
	q.setOn(back)
	if q.peek(&World{W: 1200, Floor: 1000, S: 1, Wins: []Rect{{ID: 2, L: 400, T: 380, R: 700, B: 600}, back}}) {
		t.Fatal("una finestra bassa non lo copre tutto")
	}
}
