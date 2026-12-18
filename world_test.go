package main

import (
	"math"
	"testing"
)

func run(p *Pet, w *World, n int) {
	for i := 0; i < n; i++ {
		p.Update(w)
	}
}

func TestAtterraSullaFinestraERestaSopraQuandoSiSposta(t *testing.T) {
	w := &World{W: 1000, Floor: 900, S: 1, Wins: []Rect{{ID: 1, L: 100, T: 300, R: 600, B: 700}}}
	p := NewPet(300, 1)
	run(p, w, 120)
	if p.On != 1 || p.Y != 300 {
		t.Fatalf("doveva atterrare sulla finestra: On=%d Y=%v st=%v", p.On, p.Y, p.St)
	}
	w.Wins[0] = Rect{ID: 1, L: 150, T: 250, R: 650, B: 650} // finestra trascinata
	x := p.X
	p.St, p.Timer = idle, 100
	p.Update(w)
	if p.Y != 250 || p.X != x+50 {
		t.Fatalf("doveva seguire la finestra: X=%v (atteso %v) Y=%v", p.X, x+50, p.Y)
	}
}

func TestFinestraCopertaNonFaAtterrare(t *testing.T) {
	w := &World{W: 1000, Floor: 900, S: 1, Wins: []Rect{
		{ID: 2, L: 0, T: 100, R: 1000, B: 800}, // sopra, copre il bordo della 1
		{ID: 1, L: 100, T: 300, R: 600, B: 700},
	}}
	p := NewPet(300, 1)
	p.Y = 150 // sotto il bordo della finestra 2, dentro la sua area
	run(p, w, 200)
	if p.On == 1 {
		t.Fatal("non doveva atterrare su una finestra coperta")
	}
}

func TestChiusuraFinestraFaCadereSulPavimento(t *testing.T) {
	w := &World{W: 1000, Floor: 900, S: 1, Wins: []Rect{{ID: 1, L: 100, T: 300, R: 600, B: 700}}}
	p := NewPet(300, 1)
	run(p, w, 120)
	w.Wins = nil
	run(p, w, 120)
	if p.Y != 900 || p.On != 0 {
		t.Fatalf("doveva cadere sul pavimento: Y=%v On=%d", p.Y, p.On)
	}
}

// aTerra: personaggio fermo sul pavimento.
func aTerra(x float64) *Pet {
	p := NewPet(x, 1)
	p.Y = 900
	p.walk()
	return p
}

func finoA(p *Pet, w *World, st state) {
	for i := 0; i < 3000 && p.St == st; i++ {
		p.Update(w)
	}
}

func TestRampinoSoloInVerticaleESaleInCima(t *testing.T) {
	w := &World{W: 1000, Floor: 900, S: 1, Wins: []Rect{{ID: 1, L: 300, T: 200, R: 600, B: 500}}}
	if p := aTerra(100); p.climbUp(w) {
		t.Fatal("non deve arrampicarsi su una finestra che non ha sopra la testa")
	}
	p := aTerra(450)
	if !p.climbUp(w) || p.St != roping {
		t.Fatalf("finestra alta 700px: doveva usare il rampino, stato %v", p.St)
	}
	finoA(p, w, roping)
	if p.On != 1 || p.Y != 200 || p.X != 450 {
		t.Fatalf("doveva salire in verticale fino in cima: On=%d X=%v Y=%v st=%v", p.On, p.X, p.Y, p.St)
	}
}

func TestScalaPerFinestreBasse(t *testing.T) {
	w := &World{W: 1000, Floor: 900, S: 1, Wins: []Rect{{ID: 1, L: 300, T: 750, R: 600, B: 880}}}
	p := aTerra(450)
	if !p.climbUp(w) || p.St != laddering {
		t.Fatalf("finestra a 150px: doveva usare la scala, stato %v", p.St)
	}
	finoA(p, w, laddering)
	if p.On != 1 || p.Y != 750 {
		t.Fatalf("doveva arrivare in cima: On=%d Y=%v", p.On, p.Y)
	}
}

func TestJetpackAtterraSullAltraFinestra(t *testing.T) {
	w := &World{W: 1000, Floor: 900, S: 1, Wins: []Rect{{ID: 1, L: 600, T: 300, R: 900, B: 600}}}
	p := aTerra(100)
	if !p.rocket(w) || p.St != rocketing {
		t.Fatal("doveva accendere il jetpack")
	}
	finoA(p, w, rocketing)
	if p.On != 1 || p.Y != 300 || p.X < 600 || p.X > 900 {
		t.Fatalf("doveva atterrare sulla finestra: On=%d X=%v Y=%v", p.On, p.X, p.Y)
	}
}

func TestHackingDuraEFinisceSeLaFinestraSiChiude(t *testing.T) {
	w := &World{W: 1000, Floor: 900, S: 1, Wins: []Rect{{ID: 1, L: 600, T: 300, R: 900, B: 600}}}
	p := aTerra(100)
	if !p.StartHack(1, w) || p.Dir != 1 {
		t.Fatal("doveva connettersi guardando la finestra")
	}
	run(p, w, 100)
	if p.St != hacking {
		t.Fatalf("doveva essere ancora connesso, stato %v", p.St)
	}
	w.Wins = nil
	run(p, w, 2)
	if p.St == hacking {
		t.Fatal("finestra chiusa: doveva smettere")
	}
}

func TestParacaduteScendeLentoEAtterra(t *testing.T) {
	w := &World{W: 1000, Floor: 900, S: 1, Wins: []Rect{{ID: 1, L: 100, T: 500, R: 900, B: 800}}}
	p := NewPet(500, 1)
	p.St, p.Y = dragged, 100
	p.Update(w)
	if p.Y != 100 {
		t.Fatal("mentre è trascinato non deve muoversi da solo")
	}
	p.Drop()
	run(p, w, 30) // apertura della vela
	y := p.Y
	run(p, w, 10)
	if p.Y-y > 10*1.3+0.01 {
		t.Fatalf("col paracadute doveva scendere lento: Y=%v", p.Y)
	}
	run(p, w, 400)
	if p.On != 1 || p.Y != 500 {
		t.Fatalf("doveva atterrare sulla finestra: On=%d Y=%v", p.On, p.Y)
	}
}

func TestDesktopInPrimoPianoNascondeLeFinestre(t *testing.T) {
	desk := Rect{ID: 9, L: 0, T: 0, R: 1000, B: 1000, Occluder: true}
	win := Rect{ID: 1, L: 100, T: 300, R: 900, B: 700}
	w := &World{W: 1000, Floor: 900, S: 1, Wins: []Rect{win}}
	p := NewPet(500, 1)
	run(p, w, 120)
	if p.On != 1 {
		t.Fatal("doveva stare sulla finestra")
	}
	w.Wins = []Rect{desk, win} // "Mostra desktop"
	if p.rocket(w) || p.climbUp(w) {
		t.Fatal("non deve andare su finestre nascoste dal desktop")
	}
	run(p, w, 200)
	if p.On != 0 || p.Y != 900 {
		t.Fatalf("doveva scendere sulla barra delle applicazioni: On=%d Y=%v", p.On, p.Y)
	}
}

func TestLancioPoiParacadute(t *testing.T) {
	w := &World{W: 1000, Floor: 900, S: 1}
	p := NewPet(500, 1)
	p.Y = 200
	p.Throw(15, -10)
	run(p, w, 10)
	if p.St != falling || p.X <= 600 {
		t.Fatalf("doveva volare verso destra: st=%v X=%v", p.St, p.X)
	}
	sawChute := false
	for i := 0; i < 600 && p.St != walking && p.St != idle; i++ {
		p.Update(w)
		sawChute = sawChute || p.St == parachute
		if p.X < 0 || p.X > w.W {
			t.Fatalf("uscito dallo schermo: X=%v", p.X)
		}
	}
	if !sawChute || p.Y != 900 {
		t.Fatalf("doveva aprire il paracadute e atterrare: chute=%v Y=%v", sawChute, p.Y)
	}
}

func TestEsceDalloSchermoETorna(t *testing.T) {
	w := &World{W: 1000, Floor: 900, S: 1}
	p := aTerra(800)
	p.Leave(w)
	for i := 0; i < 3000 && !p.Away; i++ {
		p.Update(w)
	}
	if !p.Away {
		t.Fatalf("doveva uscire: X=%v st=%v", p.X, p.St)
	}
	p.Arrive(w, true)
	for i := 0; i < 3000 && !p.Free(); i++ {
		p.Update(w)
	}
	if p.X < 0 || p.X > w.W || p.Y != 900 {
		t.Fatalf("doveva rientrare sul pavimento: X=%v Y=%v", p.X, p.Y)
	}
}

func TestPassaSulSecondoMonitor(t *testing.T) {
	w := &World{W: 2000, Floor: 900, S: 1, Floors: []Rect{{L: 0, T: 0, R: 1000, B: 900}, {L: 1000, T: 0, R: 2000, B: 900}}}
	p := aTerra(990)
	p.Dir, p.Face = 1, 1
	for i := 0; i < 600 && p.X < 1010; i++ {
		p.St = walking
		p.Update(w)
	}
	if p.X < 1010 || p.Y != 900 {
		t.Fatalf("doveva continuare sul secondo monitor: X=%v Y=%v", p.X, p.Y)
	}
}

func TestAttivitaSoloSeLibero(t *testing.T) {
	w := &World{W: 1000, Floor: 900, S: 1}
	p := aTerra(500)
	run(p, w, 30)
	p.Land = 0
	if !p.StartAct(actSleep, 1<<30) || p.Act != actSleep {
		t.Fatal("doveva addormentarsi")
	}
	p.Drop()
	if p.StartAct(actFire, 100) {
		t.Fatal("non doveva iniziare un'attività col paracadute")
	}
}

func TestNonScendeOltreIlBordoDelloSchermo(t *testing.T) {
	w := &World{W: 1000, Floor: 900, S: 1, Wins: []Rect{{ID: 1, L: 0, T: 0, R: 1000, B: 900}}}
	p := NewPet(900, 3)
	for i := 0; i < 3000; i++ {
		p.Update(w)
		if p.X < 0 || p.X > w.W {
			t.Fatalf("uscito dallo schermo: X=%v st=%v", p.X, p.St)
		}
	}
}

func TestCorreVersoLaNotificaAncheDaUnaFinestra(t *testing.T) {
	w := &World{W: 1000, Floor: 900, S: 1, Wins: []Rect{{ID: 1, L: 600, T: 400, R: 1000, B: 800}}}
	p := NewPet(700, 1)
	run(p, w, 200) // atterra sulla finestra
	p.St, p.Land = walking, 0
	if !p.RunTo(900) {
		t.Fatal("doveva partire")
	}
	for i := 0; i < 2000 && !(p.St == idle && p.Act == actLook); i++ {
		p.Update(w)
	}
	if p.Act != actLook || p.Y != 900 || p.X < 890 || p.X > 910 {
		t.Fatalf("doveva arrivare sul pavimento sotto la notifica: st=%v act=%d X=%v Y=%v", p.St, p.Act, p.X, p.Y)
	}
}

func TestFinestraChiusaSottoIPiediVieneSegnalata(t *testing.T) {
	w := &World{W: 1000, Floor: 900, S: 1, Wins: []Rect{{ID: 1, L: 100, T: 300, R: 600, B: 700}}}
	p := NewPet(300, 1)
	run(p, w, 120)
	w.Wins = nil
	p.Update(w)
	if !p.Closed {
		t.Fatal("doveva accorgersi che la finestra è sparita")
	}
}

func TestCategoriaApp(t *testing.T) {
	cases := map[[2]string]string{
		{"code.exe", "main.go - Visual Studio Code"}: "code",
		{"ms-teams.exe", "Chat | Microsoft Teams"}:   "call",
		{"chrome.exe", "Lofi beats - YouTube"}:       "video",
		{"chrome.exe", "Gmail"}:                      "browser",
		{"explorer.exe", "Documenti"}:                "",
	}
	for in, want := range cases {
		if got := appCategory(in[0], in[1]); got != want {
			t.Errorf("%v: atteso %q, avuto %q", in, want, got)
		}
	}
}

func TestVaAllaScrivaniaESiSiede(t *testing.T) {
	w := &World{W: 1000, Floor: 900, S: 1, Props: []Prop{{Kind: propDesk, FX: 300}}}
	p := aTerra(700)
	run(p, w, 30)
	p.Land = 0
	if !p.goToProp(w) {
		t.Fatal("doveva andare alla scrivania")
	}
	for i := 0; i < 2000 && !(p.St == idle && p.Act == actDesk); i++ {
		p.Update(w)
	}
	if p.Act != actDesk || p.Dir != 1 || p.X < 278 || p.X > 286 {
		t.Fatalf("doveva sedersi alla scrivania girato verso destra: act=%d X=%v Dir=%v", p.Act, p.X, p.Dir)
	}
}

func TestSaltelloRicadeSullaStessaFinestra(t *testing.T) {
	w := &World{W: 1000, Floor: 900, S: 1, Wins: []Rect{{ID: 1, L: 100, T: 300, R: 600, B: 700}}}
	p := NewPet(300, 1)
	run(p, w, 150)
	p.St, p.Land, p.Speed = idle, 0, 0
	if !p.Hop(1) {
		t.Fatal("doveva saltare")
	}
	for i := 0; i < 200 && p.St == falling; i++ {
		p.Update(w)
	}
	if p.On != 1 || p.Y != 300 {
		t.Fatalf("doveva ricadere sulla finestra: On=%d Y=%v st=%v", p.On, p.Y, p.St)
	}
}

func TestSiAppoggiaAlMuro(t *testing.T) {
	// finestra alta che arriva fino al pavimento: il suo lato sinistro è un muro
	w := &World{W: 1000, Floor: 900, S: 1, Wins: []Rect{{ID: 1, L: 600, T: 400, R: 900, B: 900}}}
	p := aTerra(450)
	run(p, w, 30)
	p.Land = 0
	if !p.leanOrPush(w) {
		t.Fatal("doveva trovare il muro")
	}
	for i := 0; i < 2000 && !(p.St == idle && p.Act == actLean); i++ {
		p.Update(w)
	}
	if p.Act != actLean || p.Dir != -1 || p.X > 600 || p.X < 590 {
		t.Fatalf("doveva appoggiarsi di spalle al lato: act=%d X=%v Dir=%v", p.Act, p.X, p.Dir)
	}
}

func TestGattoRaggiungeIlDevOps(t *testing.T) {
	w := &World{W: 1000, Floor: 900, S: 1, Wins: []Rect{{ID: 1, L: 100, T: 300, R: 600, B: 700}}}
	p := NewPet(300, 1)
	var c cat
	for i := 0; i < 400; i++ {
		p.Update(w)
		c.update(w, p)
	}
	if !c.visible || c.on != 1 || c.Y != 300 || c.X < 100 || c.X > 600 {
		t.Fatalf("il gatto doveva essere sulla finestra con lui: %+v (pet On=%d)", c, p.On)
	}
}

func TestFinestraMassimizzataLoFaScendere(t *testing.T) {
	w := &World{W: 1000, Floor: 900, S: 1, Wins: []Rect{{ID: 1, L: 100, T: 300, R: 600, B: 700}}}
	p := NewPet(300, 1)
	run(p, w, 120)
	if p.On != 1 {
		t.Fatalf("doveva atterrare sulla finestra: On=%d st=%v", p.On, p.St)
	}
	w.Wins[0] = Rect{ID: 1, L: 0, T: 0, R: 1000, B: 900} // massimizzata: il bordo è in cima allo schermo
	run(p, w, 400)
	if p.On == 1 || p.Y < 40 {
		t.Fatalf("non doveva restare sul bordo fuori dallo schermo: On=%d Y=%v st=%v", p.On, p.Y, p.St)
	}
}

func TestAlRackNonSiGira(t *testing.T) {
	w := &World{W: 1000, Floor: 500, S: 1}
	p := NewPet(300, 1)
	p.Y, p.St, p.Act, p.Dir, p.Face, p.Timer = 500, idle, actServer, 1, 1, 300
	p.Dir = -1 // il mouse lo chiama dall'altra parte
	p.Update(w)
	if p.Dir != 1 || p.Face != 1 {
		t.Fatalf("si è girato col rack: dir %v face %v", p.Dir, p.Face)
	}
}

func TestGattoSegueLaStradaATappe(t *testing.T) {
	// lui è su una finestra alta 450 px sopra il pavimento: il gatto deve salire a tappe, senza teletrasporti
	w := &World{W: 1200, Floor: 900, S: 1, Wins: []Rect{
		{ID: 1, L: 100, T: 450, R: 400, B: 560},
		{ID: 2, L: 350, T: 600, R: 700, B: 700},
		{ID: 3, L: 650, T: 750, R: 1000, B: 850},
	}}
	p := NewPet(200, 1)
	p.X, p.Y, p.On, p.St, p.Act, p.Timer = 200, 450, 1, idle, actLook, 1<<30
	c := cat{visible: true, X: 1100, Y: 900, st: catWalk}
	seen := map[uintptr]bool{}
	maxStep := 0.0
	for i := 0; i < 3000 && !(c.on == 1 && c.st != catJump); i++ {
		px, py := c.X, c.Y
		c.update(w, p)
		maxStep = math.Max(maxStep, math.Hypot(c.X-px, c.Y-py))
		seen[c.on] = true
	}
	if c.on != 1 || c.Y != 450 {
		t.Fatalf("non è arrivato da lui: on=%d Y=%v st=%d", c.on, c.Y, c.st)
	}
	if !seen[3] || !seen[2] {
		t.Fatalf("doveva passare dalle finestre intermedie: %v", seen)
	}
	if maxStep > 25 {
		t.Fatalf("spostamento troppo brusco in un frame: %.1f px", maxStep)
	}
}

func TestGattoScendeDalBordo(t *testing.T) {
	w := &World{W: 1000, Floor: 900, S: 1, Wins: []Rect{{ID: 1, L: 300, T: 400, R: 600, B: 800}}}
	p := NewPet(100, 1)
	p.X, p.Y, p.St, p.Act, p.Timer = 100, 900, idle, actLook, 1<<30
	c := cat{visible: true, X: 450, Y: 400, on: 1, st: catWalk}
	jumpedFrom := 0.0
	for i := 0; i < 2000 && c.on != 0; i++ {
		if c.st == catCrouch {
			jumpedFrom = c.X
		}
		c.update(w, p)
	}
	if c.on != 0 || jumpedFrom > 320 {
		t.Fatalf("doveva scendere dal bordo sinistro della finestra: on=%d stacco=%v", c.on, jumpedFrom)
	}
}

func TestGattoGliVaDietro(t *testing.T) {
	w := &World{W: 3000, Floor: 900, S: 1}
	p := NewPet(500, 1)
	p.X, p.Y, p.St, p.Dir, p.Face, p.Speed = 500, 900, walking, 1, 1, 1.2
	c := cat{visible: true, X: 380, Y: 900, st: catWalk}
	for i := 0; i < 400; i++ {
		p.X += p.Speed
		c.update(w, p)
	}
	if d := p.X - c.X; d < 15 || d > 45 {
		t.Fatalf("doveva camminargli dietro a circa 28 px: distanza %.1f st=%d", d, c.st)
	}
}
