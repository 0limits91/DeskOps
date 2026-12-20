package main

import (
	"strings"
	"testing"
	"time"
)

func TestPiantaCresceOAppassisce(t *testing.T) {
	s := &stats{}
	mon := time.Date(2026, 12, 21, 9, 0, 0, 0, time.Local) // lunedì
	s.newDay(mon, 1)
	if s.Plant.Growth != 1 || s.Plant.Water != 0.8 {
		t.Fatalf("pianta nuova: %+v", s.Plant)
	}
	s.Plant.Water = 1
	s.newDay(mon.AddDate(0, 0, 1), 1)
	if s.Plant.Growth != 1.25 {
		t.Fatalf("annaffiata deve crescere: %+v", s.Plant)
	}
	s.newDay(mon.AddDate(0, 0, 5), 4) // quattro giorni senz'acqua
	if s.Plant.Water != 0 || s.Plant.Growth >= 1.25 {
		t.Fatalf("senz'acqua deve appassire: %+v", s.Plant)
	}
}

func TestLavagnaSiCancellaIlLunedi(t *testing.T) {
	tue := time.Date(2026, 12, 22, 9, 0, 0, 0, time.Local)
	s := &stats{BoardMarks: 5, Plant: plant{1, 1}}
	s.newDay(tue, 1)
	if s.BoardMarks != 5 {
		t.Fatal("di martedì la lavagna resta")
	}
	s.newDay(tue.AddDate(0, 0, 6), 1) // lunedì
	if s.BoardMarks != 0 {
		t.Fatal("il lunedì l'ordinato cancella la lavagna")
	}
	m := &stats{BoardMarks: 5, Plant: plant{1, 1}, Traits: traits{Messy: true}}
	m.newDay(tue.AddDate(0, 0, 6), 1)
	if m.BoardMarks != 5 {
		t.Fatal("il disordinato la cancella solo quando è piena")
	}
}

func TestImparaLeAbitudini(t *testing.T) {
	s := &stats{}
	if _, ok := s.usualBreak(); ok {
		t.Fatal("senza dati nessuna abitudine")
	}
	for i := 0; i < 6; i++ {
		s.learnBreak(16)
	}
	s.learnBreak(11)
	if h, ok := s.usualBreak(); !ok || h != 16 {
		t.Fatalf("pausa abituale: %d %v", h, ok)
	}
	tue := time.Date(2026, 12, 22, 22, 0, 0, 0, time.Local)
	for w := 0; w < 3; w++ { // tre martedì fino a tardi (uno oltre la mezzanotte)
		d := tue.AddDate(0, 0, 7*w)
		if w == 2 {
			d = d.Add(3 * time.Hour) // mercoledì 01:00: conta ancora per martedì
		}
		s.noteLate(d)
		s.noteLate(d.Add(30 * time.Minute)) // la stessa serata non si conta due volte
	}
	if day, ok := s.lateHabit(tue.AddDate(0, 0, 21)); !ok || day != "il martedì" {
		t.Fatalf("serate lunghe del martedì: %q %v (%v)", day, ok, s.LateByDay)
	}
}

func TestBigliettiPerIGiorniInsieme(t *testing.T) {
	s := &stats{Days: 6}
	if k, _ := s.gift(); k != "" {
		t.Fatal("prima di una settimana niente biglietto")
	}
	s.Days = 31
	k, txt := s.gift()
	if k != "regalo:7" || txt == "" {
		t.Fatalf("primo biglietto: %s", k)
	}
	s.Done = append(s.Done, k)
	if k, _ := s.gift(); k != "regalo:30" {
		t.Fatalf("secondo biglietto: %s", k)
	}
}

func TestDialogoCambiaConLaSimpatia(t *testing.T) {
	g := &Game{pet: NewPet(0, 1), st: &stats{Rel: map[string]float64{"Marco": -0.5, "Fabrizio": 0.6}}}
	g.colLines = []string{"Ciao", "Ciao a te"}
	marco := g.script(visitors[3])
	if marco[0].text != "Ah... sei tu, Marco." || marco[len(marco)-1].text != "Sì sì... ora però devo lavorare." {
		t.Fatalf("con Marco taglia corto: %+v", marco)
	}
	fab := g.script(visitors[0])
	if !strings.HasPrefix(fab[0].text, "Ehi Fabrizio") || fab[1].who != 0 || fab[2].who != 1 {
		t.Fatalf("con Fabrizio scherza, battute alternate: %+v", fab)
	}
	g.colCake = true
	if c := g.script(visitors[2]); !strings.Contains(c[0].text, "compio gli anni") {
		t.Fatalf("compleanno: %+v", c)
	}
}

func TestPallinaRimbalzaESiFerma(t *testing.T) {
	g := &Game{pet: NewPet(900, 1), world: World{W: 1000, Floor: 900, S: 1, Wins: []Rect{{ID: 7, L: 100, T: 500, R: 400, B: 800}}}}
	g.pet.Away = true // nessuno la rincorre
	g.ball = &ball{x: 200, y: 100, vx: 1}
	for i := 0; i < 600; i++ {
		g.updateBall()
	}
	if b := g.ball; !b.rest || b.on != 7 || b.y != 500 {
		t.Fatalf("doveva fermarsi sulla finestra: %+v", b)
	}
	g.world.Wins = nil // la finestra si chiude: cade sul pavimento
	for i := 0; i < 600; i++ {
		g.updateBall()
	}
	if b := g.ball; !b.rest || b.on != 0 || b.y != 900 {
		t.Fatalf("doveva cadere sul pavimento: %+v", b)
	}
}

func TestPostItDagliAppunti(t *testing.T) {
	g := &Game{pet: NewPet(0, 1), st: &stats{}}
	g.stickyCmd("42\n  ")
	if g.sticky != nil {
		t.Fatal("appunti vuoti: niente post-it")
	}
	g.stickyCmd("42\nRicordati   di\nfare il backup " + strings.Repeat("x", 100))
	if g.sticky == nil || g.sticky.id != 42 || !strings.HasPrefix(g.sticky.text, "Ricordati di fare il backup") || len([]rune(g.sticky.text)) != 81 {
		t.Fatalf("post-it: %+v", g.sticky)
	}
}

func TestGuidaStaNelloSchermo(t *testing.T) {
	g := &Game{pet: NewPet(900, 1), world: World{W: 1920, Floor: 1040, S: zoom}, h: 1080}
	_, y, w, h, cols := g.guideLayout()
	if y < 0 || y+h > 1080 || w > 1920 || len(cols) != guideCols {
		t.Fatalf("la guida esce dallo schermo: y=%v h=%v w=%v colonne=%d", y, h, w, len(cols))
	}
}
