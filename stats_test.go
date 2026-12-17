package main

import (
	"testing"
	"time"
)

func TestObiettiviSbloccatiUnaVolta(t *testing.T) {
	s := &stats{Hacks: 1}
	if got := s.unlock(); len(got) != 1 || got[0].name != "Primo accesso" {
		t.Fatalf("atteso Primo accesso, avuto %v", got)
	}
	if got := s.unlock(); len(got) != 0 {
		t.Fatalf("non doveva sbloccarlo di nuovo: %v", got)
	}
	s.deploy(true, time.Date(2026, 12, 18, 10, 0, 0, 0, time.Local)) // venerdì
	if got := s.unlock(); len(got) != 1 || got[0].name != "Venerdì pericoloso" {
		t.Fatalf("atteso Venerdì pericoloso, avuto %v", got)
	}
}

func TestAbbigliamentoPerStagioneEMeteo(t *testing.T) {
	if w := wearFor(time.Date(2026, 12, 16, 0, 0, 0, 0, time.Local), 0, 0, false, ""); w.hat != hatSanta || !w.scarf {
		t.Fatalf("a dicembre: cappello natalizio e sciarpa, avuto %+v", w)
	}
	if w := wearFor(time.Date(2026, 7, 1, 0, 0, 0, 0, time.Local), 0, 0, false, ""); w.hat != hatCap || !w.shades {
		t.Fatalf("d'estate: cappellino e occhiali da sole, avuto %+v", w)
	}
	if w := wearFor(time.Date(2026, 7, 1, 0, 0, 0, 0, time.Local), 18, 61, true, ""); !w.umbrella || w.shades {
		t.Fatalf("pioggia: ombrello, avuto %+v", w)
	}
	if w := wearFor(time.Date(2026, 4, 1, 0, 0, 0, 0, time.Local), -2, 73, true, ""); !w.snowing || w.hat != hatBeanie {
		t.Fatalf("neve: berretto e fiocchi, avuto %+v", w)
	}
}

func TestCalendario(t *testing.T) {
	if w := wearFor(time.Date(2026, 12, 16, 0, 0, 0, 0, time.Local), 0, 0, false, "12-16"); w.hat != hatParty {
		t.Fatalf("compleanno: cappellino da festa, avuto %+v", w)
	}
	if w := wearFor(time.Date(2026, 10, 31, 0, 0, 0, 0, time.Local), 0, 0, false, ""); w.hat != hatWitch {
		t.Fatalf("Halloween: cappello da strega, avuto %+v", w)
	}
	if c := calendarFor(time.Date(2026, 12, 18, 16, 0, 0, 0, time.Local), ""); !c.fridayPM || c.newYear {
		t.Fatalf("venerdì pomeriggio: %+v", c)
	}
	if c := calendarFor(time.Date(2027, 1, 1, 0, 30, 0, 0, time.Local), ""); !c.newYear {
		t.Fatalf("capodanno: %+v", c)
	}
}

func TestMemoriaTraSessioni(t *testing.T) {
	now := time.Date(2026, 12, 17, 9, 0, 0, 0, time.Local)
	s := &stats{Day: "2026-12-16", DayThrows: 12, LastSeen: now.Add(-14 * time.Hour)}
	s.rollDay(now)
	if s.PrevThrows != 12 || s.DayThrows != 0 {
		t.Fatalf("i lanci di ieri dovevano passare a PrevThrows: %+v", s)
	}
	if g := s.greeting(now, ""); g == "" {
		t.Fatal("doveva ricordare i lanci di ieri")
	}
	s = &stats{Day: "2026-12-10", DayThrows: 12, LastSeen: now.Add(-7 * 24 * time.Hour)}
	s.rollDay(now)
	if s.PrevThrows != 0 {
		t.Fatal("i lanci di una settimana fa non sono di ieri")
	}
	if g := s.greeting(now, ""); g != "Bentornato! Mancavi da 7 giorni." {
		t.Fatalf("saluto sbagliato: %q", g)
	}
}
