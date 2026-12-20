package main

import (
	"fmt"
	"image/color"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// tools: strumenti utili (MouseJiggler, pomodoro, timer, controlli di disco, RAM e servizi).
type tools struct {
	jig      bool      // tiene sveglio il PC
	jigUntil time.Time // zero: senza scadenza
	jigDue   int       // tick entro cui spingere il cursore (0: nessuna spinta in arrivo)
	jigAt    int       // tick dell'ultima spinta, per non fargli credere che sei tornato
	pomoOn   bool
	pomoRest bool
	pomoEnd  time.Time
	pomoN    int
	timerEnd time.Time
	sweat    bool // RAM quasi piena
	rackRed  bool // un servizio non risponde
	svcDown  map[string]bool
}

var breakTips = []string{
	"Pausa! Bevi un bicchiere d'acqua.",
	"Pausa! Alzati e sgranchisci le gambe.",
	"Pausa! Guarda lontano per 20 secondi.",
	"Pausa! Raddrizza la schiena e rilassa le spalle.",
}

// jigUntilFor: scadenza del jiggler per una voce del menu ("always", minuti, "18h").
func jigUntilFor(key string, now time.Time) time.Time {
	if key == "18h" {
		t := time.Date(now.Year(), now.Month(), now.Day(), 18, 0, 0, 0, now.Location())
		if !t.After(now) {
			t = t.AddDate(0, 0, 1)
		}
		return t
	}
	if m, err := strconv.Atoi(key); err == nil {
		return now.Add(time.Duration(m) * time.Minute)
	}
	return time.Time{}
}

func (g *Game) jigStart(key string) {
	if key == "off" {
		g.jigStop("")
		return
	}
	g.jig, g.jigUntil = true, jigUntilFor(key, time.Now())
	keepAwake()
	msg := "Tengo sveglio il PC."
	if !g.jigUntil.IsZero() {
		msg = "Tengo sveglio il PC fino alle " + g.jigUntil.Format("15:04") + "."
	}
	g.say(g.pet, msg, 150)
}

func (g *Game) jigStop(msg string) {
	if !g.jig {
		return
	}
	g.jig, g.jigDue = false, 0
	select {
	case traySync <- "jig=off":
	default:
	}
	if msg != "" {
		g.say(g.pet, msg, 180)
	}
}

func (g *Game) pomoStart() {
	g.pomoOn, g.pomoRest, g.pomoN = true, false, 1
	g.pomoEnd = time.Now().Add(time.Duration(g.set.PomoWork) * time.Minute)
	syncTray("pomo", true)
	g.say(g.pet, fmt.Sprintf("Pomodoro 1: %d minuti di concentrazione. Sto zitto e ti avviso io.", g.set.PomoWork), 200)
}

// focusing: lavoro del pomodoro in corso, niente chiacchiere né visite.
func (g *Game) focusing() bool { return g.pomoOn && !g.pomoRest }

func (g *Game) pomoStop() {
	g.pomoOn = false
	syncTray("pomo", false)
	g.say(g.pet, "Pomodoro fermato.", 120)
}

func (g *Game) ding() {
	if g.set.Sound && g.snd != nil {
		g.snd.play(g.snd.granted, 0.6)
	}
}

// toolsTick va chiamato a ogni frame, anche quando è nascosto o in pausa: il jiggler e i timer non si fermano.
func (g *Game) toolsTick() {
	p, s := g.pet, g.world.S
	t := &g.tools
	visible := !g.hidden && !g.paused && !g.dnd && !p.Away && !p.Exit

	// spinta del cursore: corre verso il mouse e gli dà un colpetto
	if t.jigDue > 0 {
		if visible && g.tick < t.jigDue && math.Abs(p.X-g.cx) > 25*s {
			p.Chase(g.cx)
		} else {
			t.jigDue, t.jigAt = 0, g.tick
			nudgeMouse()
			p.goal = false
			if visible {
				p.StartFidget(fidKnock, 50)
				if g.ready("jigsay", 60*60*10) {
					g.say(p, "Spintarella: risulti ancora presente!", 150)
				}
			}
		}
	}

	if g.tick%60 != 0 {
		return
	}
	now := time.Now()

	if t.jig {
		switch {
		case screenLocked():
			g.jigStop("PC bloccato: smetto di tenerlo sveglio.")
		case !t.jigUntil.IsZero() && now.After(t.jigUntil):
			g.jigStop("Tempo scaduto: il PC può riposare.")
		default:
			keepAwake()
			if g.set.JigglePresence && t.jigDue == 0 && idleSeconds() > float64(g.set.JiggleIdle*60) {
				t.jigDue = g.tick + 60*5
				p.EndAct(actSleep)
			}
		}
	}

	// pomodoro
	if t.pomoOn && now.After(t.pomoEnd) {
		if !t.pomoRest {
			t.pomoRest = true
			g.st.Today.Pomos++
			brk := g.set.PomoBreak
			if t.pomoN%4 == 0 { // ogni quattro pomodori una pausa lunga
				brk *= 3
			}
			t.pomoEnd = now.Add(time.Duration(brk) * time.Minute)
			g.note(p, breakTips[(t.pomoN-1)%len(breakTips)], 300)
			p.EndAct(actSleep)
			p.StartFidget(fidStretch, 90)
		} else {
			t.pomoRest = false
			t.pomoN++
			t.pomoEnd = now.Add(time.Duration(g.set.PomoWork) * time.Minute)
			g.note(p, fmt.Sprintf("Si riparte! Pomodoro %d: sto zitto per %d minuti.", t.pomoN, g.set.PomoWork), 200)
		}
		g.ding()
	}
	if t.pomoOn && t.pomoRest && g.tick%(60*20) == 0 { // in pausa fa stretching
		p.StartFidget(fidStretch, 90)
	}

	// timer rapido: allo scadere ti viene a chiamare
	if !t.timerEnd.IsZero() && now.After(t.timerEnd) {
		t.timerEnd = time.Time{}
		g.hidden, g.paused = false, false
		syncTray("show", true)
		syncTray("pause", false)
		if p.Away || p.Exit {
			p.Arrive(&g.world, false)
		} else {
			p.EndAct(actSleep)
			p.RunTo(g.cx)
		}
		g.say(p, "Tempo scaduto!", 400)
		g.ding()
	}

	g.memoTick(now)

	if !visible {
		return
	}

	// disco quasi pieno: porta via gli scatoloni. RAM satura: suda
	if g.tick%(60*60) == 0 {
		if free := g.poll.disk.Load(); free >= 0 && free < 100 && p.Free() && g.ready("disk", 60*60*30) && p.Haul(loadCart, 600) {
			g.say(p, fmt.Sprintf("Disco quasi pieno (%d%% libero): porto via un po' di scatoloni.", free/10), 220)
		}
		ram := g.poll.ram.Load()
		t.sweat = ram >= 90
		if t.sweat && g.ready("ram", 60*60*20) {
			g.say(p, fmt.Sprintf("RAM al %d%%... sto sudando.", ram), 180)
		}
	}

	// servizi: se uno non risponde il rack diventa rosso e corre a sistemarlo
	if g.tick%(60*5) == 0 {
		down := g.poll.svc.Down()
		for u := range down {
			if !t.svcDown[u] {
				p.EndAct(actSleep)
				p.StartAct(actServer, 900)
				g.feel(-0.1)
				g.say(p, serviceName(u)+" non risponde!", 220)
			}
		}
		for u := range t.svcDown {
			if !down[u] {
				g.say(p, serviceName(u)+" è tornato su.", 180)
			}
		}
		t.svcDown, t.rackRed = down, len(down) > 0
	}
}

// drawTools: etichetta con il tempo che manca (pomodoro o timer) accanto al personaggio.
func (g *Game) drawTools(dst *ebiten.Image) {
	t, p := &g.tools, g.pet
	if p.Away || p.St == dragged {
		return
	}
	var lines []string
	now := time.Now()
	left := func(end time.Time) string {
		d := max(0, end.Sub(now).Round(time.Second))
		return fmt.Sprintf("%02d:%02d", int(d.Minutes()), int(d.Seconds())%60)
	}
	if t.pomoOn {
		name := "Pomodoro"
		if t.pomoRest {
			name = "Pausa"
		}
		lines = append(lines, name+" "+left(t.pomoEnd))
	}
	if !t.timerEnd.IsZero() {
		lines = append(lines, "Timer "+left(t.timerEnd))
	}
	if g.jig {
		lines = append(lines, "Sveglio")
	}
	if ms := g.set.Memos; len(ms) > 0 && ms[0].At.Sub(now) < 12*time.Hour {
		lines = append(lines, "Promemoria "+ms[0].At.Format("15:04"))
	}
	if len(lines) == 0 {
		return
	}
	dpi, s := g.world.S/zoom, g.world.S
	fx, fy := p.Feet()
	y := fy - 66*s
	for _, l := range lines {
		w, _ := text.Measure(l, g.face(10), 0)
		bw, bh := w+18*dpi, 16*dpi
		x := fx + 14*s
		if p.Face > 0 { // dal lato opposto a dove guarda, dove ci sono rack e portatile
			x = fx - 14*s - bw
		}
		x = clamp(x, 4, g.world.W-bw-4)
		box := roundRect(x, y, bw, bh, 8*dpi)
		fillPath(dst, box, color.RGBA{0x22, 0x25, 0x2B, 0xE6})
		dot := ledRed
		if l == "Sveglio" {
			dot = ledGreen
		} else if strings.HasPrefix(l, "Promemoria") {
			dot = color.RGBA{0xFF, 0xE9, 0x7D, 0xff}
		} else if l[0] == 'P' && t.pomoRest {
			dot = ledGreen
		} else if l[0] == 'T' {
			dot = ledAmber
		}
		fillPath(dst, roundRect(x+5*dpi, y+5*dpi, 6*dpi, 6*dpi, 3*dpi), dot)
		g.uiText(dst, l, x+14*dpi, y+2*dpi, 10, white)
		y += bh + 3*dpi
	}
}

// lookSet: aspetto scelto nelle impostazioni (indici nelle tavolozze qui sotto).
type lookSet struct {
	Hoodie   int  `json:"hoodie"`
	Tee      int  `json:"tee"`
	Hair     int  `json:"hair"`
	Beard    bool `json:"beard"`
	Glasses  bool `json:"glasses"`
	LongHair bool `json:"longHair"`
}

type swatch struct {
	name string
	c    color.RGBA
}

var (
	hoodieColors = []swatch{{"Antracite", charcoal}, {"Blu", color.RGBA{0x2F, 0x4E, 0x8C, 0xff}}, {"Verde", color.RGBA{0x3E, 0x6B, 0x48, 0xff}},
		{"Bordeaux", color.RGBA{0x7A, 0x2B, 0x38, 0xff}}, {"Grigio chiaro", color.RGBA{0xA8, 0xAE, 0xB6, 0xff}}, {"Nera", color.RGBA{0x24, 0x24, 0x28, 0xff}}}
	teeColors = []swatch{{"Arancione", orange}, {"Bianca", color.RGBA{0xF2, 0xF2, 0xF2, 0xff}}, {"Rossa", color.RGBA{0xC9, 0x3A, 0x3A, 0xff}},
		{"Azzurra", color.RGBA{0x5B, 0xA8, 0xE0, 0xff}}, {"Gialla", color.RGBA{0xF4, 0xC4, 0x30, 0xff}}, {"Nera", color.RGBA{0x2B, 0x2B, 0x2B, 0xff}}}
	hairColors = []swatch{{"Castani", hair}, {"Neri", color.RGBA{0x1E, 0x1E, 0x1E, 0xff}}, {"Biondi", color.RGBA{0xC9, 0xA2, 0x5A, 0xff}},
		{"Rossi", color.RGBA{0xA8, 0x4A, 0x22, 0xff}}, {"Grigi", color.RGBA{0x8A, 0x8A, 0x8A, 0xff}}}
)

func names(sw []swatch) []string {
	out := make([]string, len(sw))
	for i, s := range sw {
		out[i] = s.name
	}
	return out
}

// build: l'aspetto del DevOps con i colori scelti (indici fuori tavolozza tornano al primo colore).
func (l lookSet) build() look {
	pick := func(sw []swatch, i int) color.RGBA {
		if i < 0 || i >= len(sw) {
			i = 0
		}
		return sw[i].c
	}
	lk := mainLook
	if l.Hoodie != 0 {
		c := pick(hoodieColors, l.Hoodie)
		lk.hoodie, lk.hoodieD = c, color.RGBA{uint8(float64(c.R) * 0.8), uint8(float64(c.G) * 0.8), uint8(float64(c.B) * 0.8), 0xff}
	}
	lk.tee, lk.hair = pick(teeColors, l.Tee), pick(hairColors, l.Hair)
	lk.beard, lk.glasses, lk.longHair = l.Beard, l.Glasses, l.LongHair
	return lk
}
