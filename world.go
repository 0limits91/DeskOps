package main

import (
	"math"
	"math/rand"
)

// Rect è una finestra in pixel fisici; ID è l'HWND.
type Rect struct {
	ID         uintptr
	L, T, R, B float64
	Occluder   bool // nasconde ciò che sta sotto ma non ci si cammina sopra (il desktop)
}

func (r Rect) contains(x, y float64) bool { return x >= r.L && x <= r.R && y >= r.T && y <= r.B }

// World: finestre in ordine Z (la prima è quella in primo piano), schermo e pavimenti.
// Prop: oggetto piazzato dall'utente (scrivania, amaca) su una finestra o sul pavimento.
type Prop struct {
	Kind int
	On   uintptr // finestra (0 = pavimento)
	FX   float64 // posizione: frazione della larghezza della finestra, o x assoluta sul pavimento
}

const (
	propDesk = iota
	propHammock
)

type World struct {
	Props  []Prop
	Push   bool // può spingere le finestre piccole (opzione)
	Calm   bool // non gioca a nascondino dietro le finestre (opzione "Segue quello che fai" spenta)
	Wins   []Rect
	Floors []Rect // aree di lavoro dei monitor: il bordo inferiore è la barra delle applicazioni
	W      float64
	Floor  float64 // pavimento se Floors è vuoto
	S      float64 // fattore di scala: DPI × zoom
}

func (w *World) find(id uintptr) (Rect, int, bool) {
	for i, r := range w.Wins {
		if r.ID == id {
			return r, i, true
		}
	}
	return Rect{}, -1, false
}

// covered dice se il punto è nascosto da una finestra sopra a quella di indice idx.
func (w *World) covered(idx int, x, y float64) bool {
	for j := 0; j < idx; j++ {
		if w.Wins[j].contains(x, y) {
			return true
		}
	}
	return false
}

// floorAt: pavimento del monitor che contiene x.
func (w *World) floorAt(x float64) (y, l, r float64, ok bool) {
	if len(w.Floors) == 0 {
		return w.Floor, 0, w.W, x >= 0 && x <= w.W
	}
	for _, f := range w.Floors {
		if x >= f.L && x <= f.R {
			return f.B, f.L, f.R, true
		}
	}
	return 0, 0, 0, false
}

// floor: come floorAt, ma fuori dai monitor usa quello più vicino.
func (w *World) floor(x float64) (y, l, r float64) {
	if y, l, r, ok := w.floorAt(x); ok || len(w.Floors) == 0 {
		return y, l, r
	}
	best := w.Floors[0]
	for _, f := range w.Floors {
		if math.Min(math.Abs(x-f.L), math.Abs(x-f.R)) < math.Min(math.Abs(x-best.L), math.Abs(x-best.R)) {
			best = f
		}
	}
	return best.B, best.L, best.R
}

// propPos: dove si trova un oggetto piazzato; ok=false se la sua finestra non c'è più.
func (w *World) propPos(pr Prop) (x, y float64, ok bool) {
	if pr.On == 0 {
		y, _, _ = w.floor(pr.FX)
		return pr.FX, y, true
	}
	r, _, ok := w.find(pr.On)
	return r.L + pr.FX*(r.R-r.L), r.T, ok
}

type state int

const (
	falling state = iota
	parachute
	walking
	idle
	climbing  // scende lungo il lato di una finestra
	roping    // rampino lanciato in alto e risalita della corda
	laddering // scala telescopica appoggiata al bordo superiore
	rocketing // jetpack
	hacking   // si connette a una finestra appena aperta
	dragged
)

// azioni quando è fermo
const (
	actLaptop  = iota // segue la pipeline CI sul portatile
	actCoffee         // caffè della reperibilità
	actServer         // collega cavi a un rack di server
	actSleep          // PC inattivo: dorme seduto
	actFire           // CPU al massimo: il rack va a fuoco e lo spegne
	actCable          // rete assente: ricollega il cavo
	actBattery        // batteria scarica: cerca il caricabatterie
	actLook           // guarda una notifica appena arrivata
	actCall           // in call con le cuffie (Teams, Zoom)
	actWatch          // guarda un video coi popcorn
	actSulk           // offeso: braccia incrociate, girato dall'altra parte
	actEdge           // seduto sul bordo della finestra, gambe a penzoloni
	actLean           // appoggiato con la schiena al lato di una finestra
	actPush           // spinge una finestra piccola
	actDesk           // lavora alla scrivania piazzata dall'utente
	actHammock        // riposa sull'amaca piazzata dall'utente
	actDance          // venerdì pomeriggio: balla
	actLunch          // pausa pranzo: seduto col panino
	actSnack          // merenda in piedi: una mela
	actWater          // annaffia la pianta dell'angolo ufficio
	actBoard          // scrive alla lavagna
	actRead           // legge un libro della libreria
	actMop            // pulisce il caffè rovesciato
	actPeek           // nascosto dietro una finestra, ogni tanto sbuca fuori
)

// gesti di contorno, mentre cammina o sta in piedi
const (
	fidNone = iota
	fidScratch
	fidGlasses
	fidWatch
	fidStretch
	fidKnock
	fidShake  // si scrolla di dosso pioggia o neve
	fidShiver // trema dal freddo
	fidShh    // dito sulle labbra
	fidEars   // si tappa le orecchie
	fidPetCat // si accovaccia ad accarezzare il gatto
	fidBelly  // mano sulla pancia che brontola
	fidTap    // tamburella con le dita (si annoia)
	fidPose   // in posa per la foto ricordo
	fidFan    // si fa aria con la mano (fa caldo)
)

// carichi portati camminando
const (
	loadContainer = iota
	loadBag
	loadCart
)

const (
	manH       = 59.0 // dai piedi alle mani alzate, in pixel logici
	throwTime  = 26   // frame di volo del rampino
	ladderTime = 30   // frame per estendere la scala
	igniteTime = 24   // frame di accensione del jetpack
	hackTime   = 330
	ladderMax  = 230.0 // sopra questa altezza usa il rampino
	ropeMax    = 900.0
)

type Pet struct {
	X, Y   float64 // posizione dei piedi
	VX, VY float64
	St     state
	Act    int
	ActAt  int     // frame d'inizio dell'azione corrente
	On     uintptr // finestra su cui sta (0 = pavimento o in aria)
	onL    float64 // ultima posizione nota di On, per farsi trasportare quando la finestra si sposta
	onT    float64
	Dir    float64 // direzione di cammino ±1
	Face   float64 // verso in cui è girato, segue Dir in modo fluido
	Speed  float64 // velocità di cammino attuale: accelera e frena
	Dist   float64 // distanza percorsa, per sincronizzare i passi
	Land   int     // frame di accovacciamento dopo un atterraggio
	Landed bool    // appena atterrato (per la polvere), lo azzera chi lo legge
	Carry  bool    // sta portando un container
	Mug    bool    // cammina con il caffè in mano (arrivo al mattino)
	Duck   bool    // ha la paperella di gomma accanto al portatile
	Wave   int     // frame di saluto rimasti
	Side   float64 // lato su cui si cala: -1 sinistro, +1 destro
	Timer  int
	Frame  int
	Thrown int  // frame prima che apra il paracadute dopo essere stato lanciato
	Exit   bool // sta andando via (fine giornata)
	Away   bool // è andato via
	exitD  float64
	enter  bool // sta entrando da fuori schermo
	// spostamenti: partenza (legata alla finestra src) e arrivo sul bordo superiore di tgt
	SX, SY              float64
	AX, AY              float64
	src                 uintptr
	srcDX               float64
	srcDY               float64
	tgt                 uintptr
	tgtFX               float64
	T, Dur              int     // avanzamento del volo col jetpack
	Hack                uintptr // finestra che sta hackerando
	hid                 int     // frame consecutivi passati nascosto dietro una finestra
	Energy              float64 // 0 stanco morto, 1 in forma: cambia passo e postura
	Goal                float64 // punto del pavimento verso cui corre
	goal                bool
	Dizzy               int     // frame di capogiro rimasti (dopo essere stato scosso)
	Closed              bool    // la finestra su cui stava è sparita; lo azzera chi lo legge
	Mood                float64 // -1 di pessimo umore, 1 felice
	Sleepy              float64 // sonno (dai bisogni): rallenta il passo
	Load                int     // cosa porta quando Carry è vero
	Fidget              int     // gesto di contorno in corso
	FidT                int
	PushID              uintptr // finestra che sta spingendo
	goalAct, goalFrames int
	goalFloor, goalRun  bool
	goalDir             float64 // verso in cui girarsi all'arrivo (0 = come arriva)
	Ctx                 mind    // cosa sa di sé e di te quando decide (lo aggiorna il gioco)
	recent              []int   // ultime scelte, per non ripetersi
	said                []string
	PeekX, PeekD        float64 // bordo della finestra dietro cui si nasconde e lato da cui sbuca
	Surf                int     // frame di "surf" sulla finestra trascinata
	rng                 *rand.Rand
}

func NewPet(x float64, seed int64) *Pet {
	return &Pet{X: x, Y: 0, St: falling, Dir: 1, Face: 1, Energy: 1, rng: rand.New(rand.NewSource(seed))}
}

func (p *Pet) Feet() (float64, float64) { return p.X, p.Y }

// Free: sta solo camminando o facendo qualcosa di interrompibile.
func (p *Pet) Free() bool {
	return !p.Away && !p.Exit && (p.St == walking || p.St == idle) && p.Land == 0 && !p.enter
}

func (p *Pet) setOn(r Rect) { p.On, p.onL, p.onT = r.ID, r.L, r.T }

func (p *Pet) fall(vx float64) { p.St, p.On, p.VX, p.VY, p.Carry = falling, 0, vx, 0, false }

// Drop lascia il personaggio dove si trova e apre il paracadute.
func (p *Pet) Drop() {
	p.St, p.On, p.VX, p.VY, p.Timer, p.Carry, p.Thrown = parachute, 0, 0, 0, 20, false, 0
}

// Throw: lanciato col mouse, vola e dopo un po' apre il paracadute.
func (p *Pet) Throw(vx, vy float64) {
	p.fall(vx)
	p.VY, p.Thrown = vy, 45
}

// land: atterraggio; da una caduta veloce si accovaccia per assorbire l'urto.
func (p *Pet) land(vy, s float64) {
	p.walk()
	p.Speed = 0
	if vy > 5*s {
		p.Land, p.Landed = 14, true
	}
}

// StartAct gli fa iniziare un'azione da fermo, se è libero.
func (p *Pet) StartAct(act, frames int) bool {
	if !p.Free() {
		return false
	}
	p.St, p.Act, p.Timer, p.ActAt, p.Carry, p.Mug, p.goal = idle, act, frames, p.Frame, false, false, false
	p.Duck = act == actLaptop && p.rng.Intn(4) == 0
	return true
}

// RunTo lo fa correre fino al punto x del pavimento e poi guardare in su (notifiche).
func (p *Pet) RunTo(x float64) bool {
	if !p.Free() {
		return false
	}
	p.setGoal(x, actLook, 200, true, true)
	if p.On != 0 { // da una finestra scende col paracadute e poi corre
		p.Dir = math.Copysign(1, x-p.X)
		p.Drop()
		return true
	}
	p.walk()
	return true
}

// WalkTo: cammina fino a x sulla superficie dove si trova e poi fa act per frames frame.
func (p *Pet) WalkTo(x float64, act, frames int, dir float64) bool {
	if !p.Free() {
		return false
	}
	p.walk()
	p.setGoal(x, act, frames, false, false)
	p.goalDir = dir
	return true
}

// Chase: corre verso x (il cursore) restando sulla sua superficie; si richiama a ogni frame.
func (p *Pet) Chase(x float64) {
	if p.St == idle && p.Free() {
		p.walk()
	}
	if p.St == walking {
		p.setGoal(x, -1, 0, false, true)
		p.goalFloor = false
	}
}

func (p *Pet) setGoal(x float64, act, frames int, floor, run bool) {
	p.Goal, p.goal, p.goalAct, p.goalFrames, p.goalFloor, p.goalRun, p.goalDir = x, true, act, frames, floor, run, 0
}

// Hop: saltello sul posto (per prendere il cursore o per lo spavento).
func (p *Pet) Hop(s float64) bool {
	if !p.Free() {
		return false
	}
	p.goal = false
	p.fall(p.Dir * 0.8 * s)
	p.VY = -6.5 * s
	return true
}

// StartFidget: gesto breve (grattarsi la testa, guardare l'orologio...), solo se è in piedi e libero.
func (p *Pet) StartFidget(kind, frames int) bool {
	if !p.Free() || p.FidT > 0 || p.Wave > 0 || p.Carry || (p.St == idle && sittingAct(p.Act)) {
		return false
	}
	p.Fidget, p.FidT = kind, frames
	return true
}

// Haul: porta in giro un carico (sacco della spazzatura, carrello) per frames frame.
func (p *Pet) Haul(load, frames int) bool {
	if !p.Free() {
		return false
	}
	p.walk()
	p.Carry, p.Load, p.Timer = true, load, frames
	return true
}

// sittingAct: azioni che fa da seduto.
func sittingAct(a int) bool {
	switch a {
	case actLaptop, actSleep, actBattery, actCall, actWatch, actEdge, actDesk, actHammock, actLunch:
		return true
	}
	return false
}

// EndAct interrompe l'azione indicata, se è quella in corso.
func (p *Pet) EndAct(act int) {
	if p.St == idle && p.Act == act {
		p.walk()
	}
}

// StartHack lo fa connettere a una finestra appena aperta, se non è impegnato in altro.
func (p *Pet) StartHack(id uintptr, w *World) bool {
	t, _, ok := w.find(id)
	if !ok || !p.Free() {
		return false
	}
	p.St, p.Hack, p.Timer, p.ActAt, p.Carry, p.Mug = hacking, id, hackTime, p.Frame, false, false
	p.Dir = math.Copysign(1, (t.L+t.R)/2-p.X)
	return true
}

// Leave: fine giornata, cammina fino al bordo dello schermo ed esce.
func (p *Pet) Leave(w *World) {
	p.Exit = true
	p.exitD = 1
	if p.X < w.W/2 {
		p.exitD = -1
	}
	if p.St == idle || p.St == hacking {
		p.walk()
	}
	if p.St == walking {
		p.Dir = p.exitD
	}
}

// Arrive: entra camminando dal bordo sinistro, col caffè se è mattina.
func (p *Pet) Arrive(w *World, mug bool) {
	y, l, _ := w.floor(0)
	for _, f := range w.Floors {
		if f.L <= l {
			y, l = f.B, f.L
		}
	}
	p.Away, p.Exit, p.enter = false, false, true
	p.X, p.Y, p.On, p.Dir, p.Face = l-25*w.S, y, 0, 1, 1
	p.walk()
	p.Speed, p.Mug, p.Timer = 1.2*w.S, mug, 300
}

// surface: estremi e altezza della superficie su cui sta.
func (p *Pet) surface(w *World) (l, r, y float64) {
	if p.On != 0 {
		if s, _, ok := w.find(p.On); ok {
			return s.L, s.R, s.T
		}
	}
	y, l, r = w.floor(p.X)
	return l, r, y
}

func (p *Pet) Update(w *World) {
	if p.Away {
		return
	}
	p.Frame++
	if p.St == idle && (p.Act == actServer || p.Act == actFire || p.Act == actCable) {
		p.Dir = math.Copysign(1, p.Face) // resta girato verso il rack: il rack è disegnato davanti a lui
	}
	face := p.Dir
	if p.St == climbing {
		face = -p.Side
	}
	p.Face += (face - p.Face) * 0.18
	if p.St == dragged {
		p.goal = false
		return // la posizione la decide il mouse
	}
	if p.Dizzy > 0 {
		p.Dizzy--
	}
	s := w.S
	if p.On != 0 {
		r, _, ok := w.find(p.On)
		if !ok {
			p.Closed = p.St == walking || p.St == idle || p.St == hacking
			p.fall(0) // la finestra è stata chiusa o minimizzata
		} else {
			dx, dy := r.L-p.onL, r.T-p.onT
			p.X += dx
			p.Y += dy
			p.onL, p.onT = r.L, r.T
			if (p.St == walking || p.St == idle || p.St == hacking) && r.T < 40*s {
				p.fall(0) // finestra massimizzata o spinta in cima: lassù finirebbe fuori dallo schermo
				return
			}
			if d := math.Hypot(dx, dy); (p.St == walking || p.St == idle) && d > 5*s && d <= 45*s {
				p.Surf = 40 // la finestra si muove sotto i piedi: tiene l'equilibrio
			}
			if (p.St == walking || p.St == idle || p.St == hacking) && math.Hypot(dx, dy) > 45*s {
				p.fall(dx * 0.4) // finestra strattonata: viene sbalzato via
				p.VY = math.Min(dy*0.4, 0)
				return
			}
		}
	}
	if src, _, ok := w.find(p.src); ok && p.src != 0 { // scala e corda restano legate alla finestra di partenza
		p.SX, p.SY = src.L+p.srcDX, src.T+p.srcDY
	}

	switch p.St {
	case falling, parachute:
		if p.St == parachute {
			if p.Timer > 0 { // la vela si sta ancora aprendo
				p.Timer--
			}
			p.VY = (1.3 + float64(p.Timer)*0.25) * s
			p.VX = math.Sin(float64(p.Frame)*0.04)*0.8*s + p.Dir*0.4*s
		} else {
			p.VY = math.Min(p.VY+0.5*s, 18*s)
			if p.Thrown > 0 { // lanciato: rimbalza sui bordi e poi apre il paracadute
				p.VX *= 0.99
				if p.X+p.VX < 0 || p.X+p.VX > w.W {
					p.VX = -p.VX * 0.6
				}
				if p.Y+p.VY < 40*s {
					p.VY = math.Abs(p.VY) * 0.5
				}
				if p.Thrown--; p.Thrown == 0 {
					p.Dir = math.Copysign(1, p.VX)
					p.Drop()
					return
				}
			}
		}
		p.X = clamp(p.X+p.VX, 0, w.W)
		ny := p.Y + p.VY
		for i, c := range w.Wins {
			if !c.Occluder && !p.goal && c.T >= 40*s && p.X >= c.L && p.X <= c.R && p.Y <= c.T && ny >= c.T && !w.covered(i, p.X, c.T-1) {
				p.Y = c.T
				p.setOn(c)
				p.land(p.VY, s)
				return
			}
		}
		p.Y = ny
		if fy, _, _ := w.floor(p.X); p.Y >= fy {
			p.Y = fy
			p.On = 0
			p.land(p.VY, s)
		}

	case walking, idle, hacking:
		l, rr, y := p.surface(w)
		p.Y = y // se una finestra sopra copre il bordo ci passa dietro (lo nasconde il disegno)
		if p.Surf > 0 {
			p.Surf--
		}
		peeking := p.Act == actPeek && (p.St == idle || p.goalAct == actPeek)
		if _, idx, ok := w.find(p.On); ok && !peeking && w.covered(idx, p.X, y-25*s) {
			if p.hid++; p.hid > 90 { // nascosto troppo a lungo (es. "Mostra desktop"): scende dove si vede
				p.hid = 0
				p.fall(0)
				return
			}
		} else {
			p.hid = 0
		}
		target := 0.0
		if p.FidT > 0 {
			if p.FidT--; p.FidT == 0 {
				p.Fidget = fidNone
			}
		}
		if p.St == walking && p.Wave == 0 && p.FidT == 0 {
			target = (0.75 + 0.4*p.Energy) * (0.92 + 0.12*p.Mood) * 1.2 * s
			target *= 1 - 0.3*clamp((p.Sleepy-0.6)/0.4, 0, 1) // assonnato: passo lento
			if p.Carry {
				target = 0.8 * s
			}
			if p.Dizzy > 0 { // barcolla
				target *= 0.4 + 0.3*math.Sin(float64(p.Frame)*0.15)
			}
			if p.goal && (p.On == 0 || !p.goalFloor) { // va verso un punto preciso
				p.Dir = math.Copysign(1, p.Goal-p.X)
				if p.goalRun {
					target = 2.6 * s
				}
				if math.Abs(p.Goal-p.X) < 4*s {
					p.goal = false
					if p.goalAct >= 0 {
						p.St, p.Act, p.Timer, p.ActAt, p.Speed = idle, p.goalAct, p.goalFrames, p.Frame, 0
						if p.goalDir != 0 {
							p.Dir = p.goalDir
						}
						return
					}
				}
			}
		}
		if p.Wave > 0 {
			p.Wave--
		}
		if p.Land > 0 {
			p.Land--
			target = 0
		}
		p.Speed += (target - p.Speed) * 0.07 // accelera e frena in modo graduale
		p.X += p.Dir * p.Speed
		p.Dist += p.Speed
		if p.enter { // entra da fuori schermo: niente bordi finché non è dentro
			if p.X > l+15*s {
				p.enter = false
			}
		} else if p.X < l || p.X > rr {
			if p.edge(w, l, rr, y) {
				return
			}
		}
		if p.St == hacking {
			if _, _, ok := w.find(p.Hack); !ok || p.Timer <= 0 {
				p.walk()
			}
			p.Timer--
			return
		}
		if p.St == idle && p.Act == actPush {
			if _, _, ok := w.find(p.PushID); !ok {
				p.walk()
			}
		}
		if p.Timer--; p.Timer <= 0 && !p.Exit && !p.goal {
			p.decide(w)
		}

	case climbing:
		r, _, ok := w.find(p.On)
		if !ok {
			p.fall(0)
			return
		}
		p.X = r.L - 9*s
		if p.Side > 0 {
			p.X = r.R + 9*s
		}
		// una mano dopo l'altra: scende a scatti
		fy, _, _ := w.floor(p.X)
		if p.Y += 1.4 * s * (0.2 + 1.6*math.Abs(math.Sin(float64(p.Frame)*0.12))); p.Y >= r.B || p.Y >= fy {
			p.fall(0)
		}

	case roping, laddering:
		t, _, ok := w.find(p.tgt)
		if !ok {
			p.fall(0)
			return
		}
		p.AX, p.AY = t.L+p.tgtFX*(t.R-t.L), t.T
		if p.Timer > 0 { // lancia il rampino / estende la scala, ancora fermo sul bordo
			if p.Timer--; p.Timer == 0 {
				p.On = 0
			}
			return
		}
		f := float64(p.Frame)
		if p.St == roping {
			p.X = p.AX                                                  // appeso alla corda, che pende dal rampino
			p.Y -= 2.4 * s * (0.15 + 1.6*math.Max(0, math.Sin(f*0.15))) // bracciate
			if p.Y-manH*s <= p.AY+2*s {                                 // mani sul bordo: si issa
				p.Y = p.AY
				p.setOn(t)
				p.walk()
				p.Land = 8
			}
		} else {
			p.X = p.SX
			p.Y -= 1.5 * s * (0.2 + 1.6*math.Abs(math.Sin(f*0.16))) // un piolo alla volta
			if p.Y <= p.AY {
				p.Y = p.AY
				p.setOn(t)
				p.walk()
			}
		}

	case rocketing:
		t, _, ok := w.find(p.tgt)
		if !ok {
			p.fall(0)
			return
		}
		p.AX, p.AY = t.L+p.tgtFX*(t.R-t.L), t.T
		if p.Timer > 0 { // accensione
			if p.Timer--; p.Timer == 0 {
				p.On, p.SX, p.SY, p.src, p.T = 0, p.X, p.Y, 0, 0
				p.Dur = int(clamp(math.Hypot(p.AX-p.X, p.AY-p.Y)/(5*s), 50, 170))
			}
			return
		}
		p.T++
		k := float64(p.T) / float64(p.Dur)
		k = k * k * (3 - 2*k) // parte piano, accelera, frena
		cx := (p.SX + p.AX) / 2
		cy := math.Min(p.SY, p.AY) - 90*s - 0.15*math.Abs(p.AX-p.SX)
		nx := (1-k)*(1-k)*p.SX + 2*(1-k)*k*cx + k*k*p.AX
		ny := (1-k)*(1-k)*p.SY + 2*(1-k)*k*cy + k*k*p.AY
		p.VX, p.VY = nx-p.X, ny-p.Y
		p.X, p.Y = nx, ny
		if p.T >= p.Dur {
			p.X, p.Y = p.AX, p.AY
			p.setOn(t)
			p.land(6*s, s)
		}
	}
}

// edge: è arrivato al bordo della superficie; restituisce true se ha cambiato stato.
func (p *Pet) edge(w *World, l, r, y float64) bool {
	s := w.S
	edge := l
	if p.X > r {
		edge = r
	}
	if p.goal && !p.goalFloor { // il punto da raggiungere è fuori dalla superficie: lascia perdere
		p.goal = false
	}
	if p.On == 0 { // pavimento: prosegue sul monitor accanto se c'è
		if y2, _, _, ok := w.floorAt(edge + p.Dir*2*s); ok && (edge+p.Dir*2*s < l || edge+p.Dir*2*s > r) {
			switch {
			case math.Abs(y2-y) < 2*s:
				return false
			case y2 > y:
				p.fall(p.Dir * 1.5 * s)
				return true
			}
		} else if p.Exit {
			p.Away = true
			return true
		}
		p.X, p.Dir, p.Speed = edge, -p.Dir, 0
		return true
	}
	if _, _, _, ok := w.floorAt(edge + p.Dir*12*s); !ok { // oltre il bordo dello schermo: torna indietro
		p.X, p.Dir, p.Speed = edge, -p.Dir, 0
		return true
	}
	switch n := p.rng.Intn(4); {
	case n == 0 || p.Carry || p.Exit || p.goal:
		p.fall(p.Dir * 1.5 * s)
	case n == 3: // si siede sul bordo con le gambe a penzoloni
		p.X, p.Speed = edge-p.Dir*4*s, 0
		p.St, p.Act, p.Timer, p.ActAt = idle, actEdge, 300+p.rng.Intn(400), p.Frame
	case n == 1: // si cala lungo il lato della finestra
		p.St, p.Side = climbing, p.Dir
	default: // salta giù col paracadute
		p.Drop()
		p.Timer = 30
	}
	return true
}

func (p *Pet) walk() {
	p.St, p.VX, p.VY, p.Carry, p.src = walking, 0, 0, false, 0
	p.Timer = 90 + p.rng.Intn(200)
	if p.Exit {
		p.Dir = p.exitD
	}
}

// decide sceglie la prossima azione quando il timer scade.
func (p *Pet) decide(w *World) {
	p.ActAt = p.Frame
	if p.Mug { // appena arrivato: si gusta il caffè
		p.Mug = false
		p.StartAct(actCoffee, 300)
		return
	}
	tried := [nOpt]bool{optPeek: w.Calm}
	for range nOpt {
		o := p.choose(tried)
		if o < 0 {
			break
		}
		tried[o] = true
		if p.try(w, o) {
			p.recent = append(p.recent, o)
			if len(p.recent) > 4 {
				p.recent = p.recent[1:]
			}
			return
		}
	}
	p.walk()
}

// mind: lo stato che pesa sulle sue scelte.
type mind struct {
	Energy, Mood, Bored, Thirst, Sleepy float64
	App                                 string // categoria dell'app in primo piano
}

// opzioni tra cui sceglie quando ha finito quello che stava facendo
const (
	optLaptop = iota
	optCoffee
	optServer
	optProp
	optLean
	optWander
	optClimb
	optRocket
	optPeek
	nOpt
)

// scores: quanto ha voglia di fare ogni cosa adesso. Stanchezza, noia, sete, umore e quello che stai
// facendo spostano i pesi; le cose fatte da poco valgono meno, così non si ripete.
func scores(m mind, recent []int) [nOpt]float64 {
	e, mood := m.Energy, m.Mood
	sc := [nOpt]float64{
		optLaptop: 5 * (0.6 + 0.6*e) * (1.3 - 0.8*m.Bored),
		optCoffee: 2 * (1 + 2*m.Thirst) * (1.6 - 0.6*e),
		optServer: 2 * (0.7 + 0.6*e),
		optProp:   2 * (1 + m.Sleepy),
		optLean:   1.2 * (1.6 - 0.6*e),
		optWander: 1.2 * (1 + m.Bored) * (0.6 + 0.8*e),
		optClimb:  4 * (0.4 + e) * (1 + 0.5*m.Bored) * (1 + 0.2*mood),
		optRocket: 3 * (0.4 + e) * (1 + 0.3*mood),
		optPeek:   1.4 * (1 + 0.5*m.Bored) * (1 + 0.4*mood),
	}
	switch m.App { // segue quello che stai facendo
	case "code", "terminal", "office":
		sc[optLaptop] *= 1.8
	case "video", "browser":
		sc[optProp] *= 1.5
		sc[optLean] *= 1.5
	}
	for _, r := range recent {
		sc[r] *= 0.4
	}
	return sc
}

// choose estrae un'opzione con probabilità proporzionale al punteggio (-1 se sono finite).
func (p *Pet) choose(tried [nOpt]bool) int {
	sc := scores(p.Ctx, p.recent)
	tot := 0.0
	for o := range sc {
		if tried[o] {
			sc[o] = 0
		}
		tot += sc[o]
	}
	if tot <= 0 {
		return -1
	}
	x := p.rng.Float64() * tot
	for o, v := range sc {
		if x -= v; x < 0 && v > 0 {
			return o
		}
	}
	return -1
}

func (p *Pet) try(w *World, o int) bool {
	switch o {
	case optLaptop:
		return p.StartAct(actLaptop, 360*(1+p.rng.Intn(2)))
	case optCoffee:
		return p.StartAct(actCoffee, 240+p.rng.Intn(240))
	case optServer:
		return p.StartAct(actServer, 300+p.rng.Intn(240))
	case optProp:
		return p.goToProp(w)
	case optLean:
		return p.leanOrPush(w)
	case optWander:
		p.walk()
		p.Carry, p.Load = p.rng.Intn(3) == 0, loadContainer
		if p.rng.Intn(2) == 0 {
			p.Dir, p.Speed = -p.Dir, 0
		}
		return true
	case optClimb:
		return p.climbUp(w)
	case optRocket:
		return p.rocket(w)
	case optPeek:
		return p.peek(w)
	}
	return false
}

// peek: va a nascondersi dietro una finestra in primo piano che copre la sua; da lì sbuca fuori ogni tanto.
func (p *Pet) peek(w *World) bool {
	s := w.S
	_, idx, ok := w.find(p.On)
	if !ok {
		return false
	}
	l, r, y := p.surface(w)
	for j := 0; j < idx; j++ {
		b := w.Wins[j]
		if b.Occluder || b.T > y-70*s || b.B < y+4*s {
			continue // deve coprirlo tutto, dai piedi alla testa
		}
		for _, side := range []struct{ x, d float64 }{{b.L, -1}, {b.R, 1}} { // d: verso in cui sbuca
			out := side.x + side.d*12*s
			if out < l || out > r || side.x-side.d*16*s < l || side.x-side.d*16*s > r || w.covered(idx, out, y-30*s) {
				continue
			}
			if p.WalkTo(side.x-side.d*16*s, actPeek, 60*14, side.d) {
				p.PeekX, p.PeekD = side.x, side.d
				return true
			}
		}
	}
	return false
}

// startMove fissa la partenza alla finestra su cui si trova, così scala e corda la seguono.
func (p *Pet) startMove(w *World, st state, t Rect, fx float64, timer int) {
	p.src, p.SX, p.SY = p.On, p.X, p.Y
	if src, _, ok := w.find(p.On); ok {
		p.srcDX, p.srcDY = p.X-src.L, p.Y-src.T
	}
	p.St, p.tgt, p.tgtFX, p.Timer, p.Speed, p.Carry, p.Mug = st, t.ID, fx, timer, 0, false, false
	p.AX, p.AY = t.L+fx*(t.R-t.L), t.T
}

// climbUp: se sopra di lui c'è una finestra raggiungibile in verticale, ci sale con la scala o col rampino.
func (p *Pet) climbUp(w *World) bool {
	s := w.S
	best := -1
	for i, t := range w.Wins {
		if t.Occluder || t.ID == p.On || p.X < t.L+12*s || p.X > t.R-12*s || t.T > p.Y-35*s || t.T < 40*s ||
			p.Y-t.T > ropeMax*s || w.covered(i, p.X, t.T-1) {
			continue
		}
		if best < 0 || t.T > w.Wins[best].T { // la più vicina sopra
			best = i
		}
	}
	if best < 0 {
		return false
	}
	t := w.Wins[best]
	fx := (p.X - t.L) / (t.R - t.L)
	if p.Y-t.T <= ladderMax*s {
		p.startMove(w, laddering, t, fx, ladderTime)
	} else {
		p.startMove(w, roping, t, fx, throwTime)
	}
	return true
}

// rocket: vola col jetpack su un punto visibile del bordo superiore di un'altra finestra.
func (p *Pet) rocket(w *World) bool {
	for try := 0; try < 12 && len(w.Wins) > 0; try++ {
		if p.RocketTo(w, w.Wins[p.rng.Intn(len(w.Wins))].ID) {
			return true
		}
	}
	return false
}

// RocketTo: vola col jetpack sulla finestra indicata, se il suo bordo superiore si vede.
func (p *Pet) RocketTo(w *World, id uintptr) bool {
	s := w.S
	t, i, ok := w.find(id)
	if !ok {
		return false
	}
	fx := 0.1 + 0.8*p.rng.Float64()
	x := t.L + fx*(t.R-t.L)
	if t.Occluder || t.ID == p.On || t.T < 60*s || math.Abs(x-p.X) < 80*s || w.covered(i, x, t.T-1) {
		return false
	}
	p.startMove(w, rocketing, t, fx, igniteTime)
	p.Dir = math.Copysign(1, x-p.X)
	return true
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

// goToProp: se sulla sua superficie c'è la scrivania o l'amaca, ci va.
func (p *Pet) goToProp(w *World) bool {
	l, r, _ := p.surface(w)
	for _, pr := range w.Props {
		x, _, ok := w.propPos(pr)
		if !ok || pr.On != p.On || x < l || x > r {
			continue
		}
		if pr.Kind == propDesk {
			return p.WalkTo(x-18*w.S, actDesk, 600+p.rng.Intn(600), 1)
		}
		return p.WalkTo(x, actHammock, 600+p.rng.Intn(900), 0)
	}
	return false
}

// wall: lato di una finestra alto almeno quanto lui, sulla sua superficie e vicino.
func (p *Pet) wall(w *World) (x, dir float64, id uintptr, small, ok bool) {
	s := w.S
	l, r, y := p.surface(w)
	best := 260 * s
	for i, c := range w.Wins {
		if c.Occluder || c.ID == p.On || c.T > y-55*s || c.B < y-6*s {
			continue
		}
		for _, side := range []struct{ x, d float64 }{{c.L, 1}, {c.R, -1}} { // d: verso del muro visto da lui
			if side.x < l || side.x > r || w.covered(i, side.x-side.d*2*s, y-30*s) {
				continue
			}
			if dist := math.Abs(side.x - p.X); dist < best {
				best, x, dir, id, ok = dist, side.x, side.d, c.ID, true
				small = c.R-c.L < 330*s && c.B-c.T < 260*s
			}
		}
	}
	return
}

// leanOrPush: va ad appoggiarsi al lato di una finestra, o la spinge se è piccola e l'opzione è attiva.
func (p *Pet) leanOrPush(w *World) bool {
	x, dir, id, small, ok := p.wall(w)
	if !ok {
		return false
	}
	if small && w.Push {
		if p.WalkTo(x-dir*7*w.S, actPush, 150, dir) {
			p.PushID = id
			return true
		}
	}
	return p.WalkTo(x-dir*5*w.S, actLean, 400+p.rng.Intn(400), -dir) // di spalle al muro
}
