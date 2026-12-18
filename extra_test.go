package main

import (
	"strings"
	"testing"
	"time"
)

func TestDiarioPassaNellaSettimana(t *testing.T) {
	s := &stats{}
	s.rollLog("2026-12-14")
	for i := 0; i < 9; i++ {
		s.Today.Seconds, s.Today.Coffees = 3600*7+1200, i
		s.event("visita:Marco")
		s.event("visita:Marco") // stesso fatto: una volta sola
		s.rollLog(time.Date(2026, 12, 15+i, 9, 0, 0, 0, time.Local).Format("2006-01-02"))
	}
	if len(s.Week) != 7 || s.Week[6].Coffees != 8 || len(s.Week[6].Events) != 1 {
		t.Fatalf("settimana: %d giorni, ultimo %+v", len(s.Week), s.Week[len(s.Week)-1])
	}
	if s.Today.Seconds != 0 || s.Today.Day != "2026-12-23" {
		t.Fatalf("oggi riparte da zero: %+v", s.Today)
	}
	d := s.Week[6].diary()
	if !strings.Contains(d, "7 h 20 min") || !strings.Contains(d, "la visita di Marco") {
		t.Fatalf("diario: %q", d)
	}
	if w := s.weekText(); !strings.Contains(w, "mar 22/12") {
		t.Fatalf("settimana nelle statistiche: %q", w)
	}
}

func TestSogniDallaGiornata(t *testing.T) {
	if l := dreamLine("visita:Giulia"); !strings.Contains(l, "Giulia") {
		t.Fatal(l)
	}
	if l := dreamLine(""); !strings.HasPrefix(l, "Zzz") {
		t.Fatal(l)
	}
}

func TestFeste(t *testing.T) {
	for _, c := range []struct {
		date  string
		deco  int
		greet bool
	}{
		{"2026-12-19", decoTree, false}, {"2026-12-25", decoTree, true}, {"2027-01-06", decoTree, false},
		{"2026-10-31", decoPumpkin, true}, {"2026-08-15", decoFan, true}, {"2026-03-10", decoNone, false},
	} {
		d, _ := time.Parse("2006-01-02", c.date)
		deco, greet := holiday(d)
		if deco != c.deco || (greet != "") != c.greet {
			t.Errorf("%s: addobbo %d auguri %q", c.date, deco, greet)
		}
	}
}

func TestGuardaroba(t *testing.T) {
	g := &Game{st: &stats{Outfit: []string{"Felpa rossa del team", "Casco da pompiere", "Occhiali da sole"}}}
	ps := pose{}
	lk := g.dress(mainLook, &ps)
	if lk.hoodie == mainLook.hoodie || ps.w.hat != hatHelmet || !ps.w.shades || ps.headset {
		t.Fatalf("vestiti non applicati: %+v %+v", lk.hoodie, ps.w)
	}
	ps = pose{w: wear{hat: hatSanta}}
	g.dress(mainLook, &ps)
	if ps.w.hat != hatSanta {
		t.Fatal("il cappello delle feste vince sul guardaroba")
	}
}

func TestIncidenteSiSpegneCliccando(t *testing.T) {
	g := &Game{pet: NewPet(500, 1), st: &stats{}, cool: map[string]int{},
		world: World{W: 1000, Floor: 900, S: 1, Wins: []Rect{{ID: 3, L: 100, T: 300, R: 600, B: 700}}}}
	g.pet.St = idle
	if !g.startIncident() || len(g.inc.fires) != 5 || g.inc.fires[0].y != 300 {
		t.Fatalf("incidente: %+v", g.inc)
	}
	g.tick = 300 // cinque secondi dopo
	for _, f := range g.inc.fires {
		if i := g.incHit(f.x, f.y-8); i >= 0 {
			g.putOut(i)
		}
	}
	g.updateIncident()
	if g.inc != nil || g.st.Incidents != 1 || g.st.IncBest <= 0 || g.st.Today.Events[0] != "incidente" {
		t.Fatalf("doveva risolversi: %+v %+v", g.inc, g.st.Today)
	}
	g.startIncident()
	g.tick = g.inc.until
	g.updateIncident()
	if g.inc != nil || g.st.Incidents != 1 {
		t.Fatal("scaduto il tempo l'incidente finisce senza punti")
	}
}

func TestAppInPrimoPiano(t *testing.T) {
	for exe, want := range map[string]string{"windowsterminal.exe": "terminal", "excel.exe": "office", "slack.exe": "chat", "chrome.exe": "browser"} {
		if got := appCategory(exe, ""); got != want {
			t.Errorf("%s: %q", exe, got)
		}
	}
	if got := appCategory("chrome.exe", "Musica - YouTube"); got != "video" {
		t.Errorf("YouTube nel browser è un video: %q", got)
	}
}
