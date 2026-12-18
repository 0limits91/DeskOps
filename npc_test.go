package main

import (
	"strings"
	"testing"
	"time"
)

func TestBisogniCresconoESceglieIlPiuForte(t *testing.T) {
	var n needs
	n.grow(3600, 0.8)
	if n.Thirst < 0.6 || n.Hunger > 0.3 {
		t.Fatalf("dopo un'ora la sete deve superare la fame: %+v", n)
	}
	if k, _ := n.top(); k != "bored" { // la noia sale più in fretta di tutto
		t.Fatalf("bisogno più forte: %s", k)
	}
	n.grow(100*3600, 0.8)
	if n.Hunger != 1 || n.Sleepy != 1 {
		t.Fatalf("i bisogni non devono superare 1: %+v", n)
	}
	var stanco, fresco needs
	stanco.grow(3600, 0.2)
	fresco.grow(3600, 1)
	if stanco.Sleepy <= fresco.Sleepy {
		t.Fatal("con poca energia il sonno deve salire più in fretta")
	}
}

func TestProgrammaDellaGiornata(t *testing.T) {
	pranzo := schedule[2]
	day := time.Date(2026, 12, 17, 0, 0, 0, 0, time.Local) // giovedì
	for _, c := range []struct {
		h, m int
		want bool
	}{{12, 29, false}, {12, 30, true}, {12, 59, true}, {13, 0, false}} {
		if got := pranzo.due(day.Add(time.Duration(c.h)*time.Hour + time.Duration(c.m)*time.Minute)); got != c.want {
			t.Errorf("pranzo alle %d:%02d: %v", c.h, c.m, got)
		}
	}
	standup := schedule[0]
	if standup.due(time.Date(2026, 12, 19, 9, 35, 0, 0, time.Local)) { // sabato
		t.Error("niente stand-up di sabato")
	}
	riunione := schedule[3]
	if !riunione.due(time.Date(2026, 12, 17, 15, 5, 0, 0, time.Local)) || riunione.due(time.Date(2026, 12, 16, 15, 5, 0, 0, time.Local)) {
		t.Error("la riunione è il martedì e il giovedì")
	}
}

func TestGiorniInsiemeERicordi(t *testing.T) {
	s := &stats{}
	d1 := time.Date(2026, 12, 17, 9, 0, 0, 0, time.Local)
	if !s.rollDay(d1) || s.Days != 1 {
		t.Fatalf("primo giorno: %d", s.Days)
	}
	s.DoneToday, s.Apps = []string{"pranzo"}, map[string]int{"Excel": 3}
	if s.rollDay(d1.Add(time.Hour)) {
		t.Fatal("stesso giorno: niente cambio")
	}
	s.LateDay, s.LateHour = s.Day, 23
	if !s.rollDay(d1.AddDate(0, 0, 1)) || s.Days != 2 || s.DoneToday != nil || s.Apps != nil {
		t.Fatalf("giorno nuovo: %+v", s)
	}
	if got := s.morningLine(d1.AddDate(0, 0, 1), ""); !strings.Contains(got, "fino alle 23") {
		t.Fatalf("ricordo della sera prima: %q", got)
	}
	if got := s.memoryLine(d1.AddDate(0, 0, 5), " Francesco"); got != "Ciao Francesco! Pronto per un'altra giornata?" {
		t.Fatalf("saluto per nome: %q", got)
	}
}

func TestRapporto(t *testing.T) {
	for a, want := range map[float64]string{0.8: "amici per la pelle", 0.3: "buono", 0: "neutro", -0.3: "freddino", -0.9: "diffidente"} {
		if got := bond(a); got != want {
			t.Errorf("%v: %q", a, got)
		}
	}
	s := &stats{Affection: 0.3, Days: 4}
	if txt := s.text(); !strings.Contains(txt, "Rapporto con te: buono") || !strings.Contains(txt, "Giorni insieme: 4") {
		t.Fatalf("pannello: %s", txt)
	}
}

func TestOreDopoMezzanotteContanoPerIeri(t *testing.T) {
	s := &stats{}
	s.noteLate(time.Date(2026, 12, 17, 23, 10, 0, 0, time.Local))
	s.noteLate(time.Date(2026, 12, 18, 0, 30, 0, 0, time.Local)) // dopo mezzanotte: è ancora la serata del 17
	if s.LateDay != "2026-12-17" || s.LateHour != 24 {
		t.Fatalf("serata registrata male: %s %d", s.LateDay, s.LateHour)
	}
	if got := s.morningLine(time.Date(2026, 12, 18, 9, 0, 0, 0, time.Local), ""); got != "Ieri hai lavorato fino a mezzanotte, oggi riposati un po'." {
		t.Fatalf("frase del mattino: %q", got)
	}
	s.noteLate(time.Date(2026, 12, 18, 14, 0, 0, 0, time.Local)) // di giorno non registra niente
	if s.LateHour != 24 {
		t.Fatal("di pomeriggio non deve cambiare la serata")
	}
}
