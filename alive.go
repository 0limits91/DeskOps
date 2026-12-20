package main

import (
	"image/color"
	"math"
	"strings"
	"time"
)

// alive: dettagli che lo fanno sembrare vivo.
type alive struct {
	cat                   cat
	poll                  *poller
	mood                  float64
	lastTitle             string
	chaseUntil            int
	curRevs               []int
	curSign               float64
	binItems              int64
	laptopFrom            int // frame d'inizio della sessione al portatile in corso (-1 nessuna)
	stepIdx               int
	days                  days
	fireworkAt, danceNext int
	night                 bool // fuori dalle 7-20: lampada frontale e ombra tenue
}

// pensieri sul sito o programma in primo piano (parola nel titolo → frase)
var contextLines = []struct{ key, line string }{
	{"stack overflow", "Copia-incolla responsabile, eh."},
	{"amazon", "Altro acquisto? Il budget del cloud piange già."},
	{"ebay", "Asta all'ultimo secondo?"},
	{"github", "Vediamo le PR... chi ha fatto force push?"},
	{"gitlab", "Pipeline verde, per favore."},
	{"jira", "Quanti story point vale questa?"},
	{"gmail", "Inbox zero, un giorno."},
	{"outlook", "Ancora una riunione che poteva essere una mail."},
	{"excel", "Formule annidate... coraggio."},
	{"powerpoint", "Slide numero 47, quasi finito."},
	{"spotify", "Metti qualcosa di carino!"},
	{"wikipedia", "Ancora un link e poi lavori."},
	{"docker", "Container ovunque!"},
	{"aws", "Occhio alla bolletta del cloud."},
	{"azure", "Occhio alla bolletta del cloud."},
	{"localhost", "Funziona sulla tua macchina? Allora siamo a posto."},
	{"chatgpt", "Ehi, il DevOps intelligente qui sono io."},
	{"grafana", "Che bei grafici. Tutti rossi."},
	{"kubernetes", "Ancora YAML?"},
}

func contextLine(title string) string {
	t := strings.ToLower(title)
	for _, c := range contextLines {
		if strings.Contains(t, c.key) {
			return c.line
		}
	}
	return ""
}

func (g *Game) startAlive() {
	poll := startPoller()
	g.alive = alive{laptopFrom: -1, poll: poll, binItems: poll.bin.Load()}
	now := time.Now()
	g.st.rollDay(now)
	g.mood = g.st.Mood
	g.world.Props = append(g.world.Props[:0], g.st.Props...)
	g.syncFlags()
	g.days = calendarFor(now, g.set.Birthday)
	g.night = now.Hour() >= 20 || now.Hour() < 7
	g.danceNext = g.tick + 60*60
	msg := g.st.greeting(now, g.set.Name)
	if msg == "" {
		msg = g.st.memoryLine(now, g.you())
	}
	if msg != "" {
		g.say(g.pet, msg, 260)
	}
}

// feel cambia l'umore (che resta salvato tra una sessione e l'altra).
func (g *Game) feel(d float64) {
	g.mood = clamp(g.mood+d, -1, 1)
	g.pet.Mood = g.mood
	g.st.Mood = g.mood
}

// aliveTick: da chiamare a ogni frame.
func (g *Game) aliveTick() {
	p, s := g.pet, g.world.S
	a := &g.alive

	if g.set.Cat {
		a.cat.update(&g.world, p)
	} else {
		a.cat.visible = false
	}

	// fine di una lunga sessione al portatile: si stiracchia
	atLaptop := p.St == idle && p.Act == actLaptop
	switch {
	case atLaptop && a.laptopFrom < 0:
		a.laptopFrom = p.Frame
	case !atLaptop && a.laptopFrom >= 0:
		if p.Frame-a.laptopFrom > 600 && p.StartFidget(fidStretch, 90) {
			g.say(p, "Aaah, la schiena...", 120)
		}
		a.laptopFrom = -1
	}
	if a.cat.onLaptopSay {
		a.cat.onLaptopSay = false
		g.say(p, "Ehi, micio! Sto facendo un deploy!", 160)
	}
	g.catPlay()

	// spinge la finestra
	if p.St == idle && p.Act == actPush && g.world.Push && p.Frame%2 == 0 {
		moveWindowBy(p.PushID, int(p.Dir*math.Max(1, 0.6*s)))
		p.X += p.Dir * math.Max(1, 0.6*s)
	}

	g.cursorPlay()
	g.steps()

	if g.tick%60 != 0 {
		return
	}
	g.mood *= 0.998 // l'umore torna piano verso la normalità
	p.Mood = g.mood

	// gesti di contorno
	if p.St == walking && p.rng.Intn(25) == 0 {
		h, m := time.Now().Hour(), time.Now().Minute()
		switch {
		case (h == 17 && m >= 30) || (h == 18 && m < 30):
			if p.StartFidget(fidWatch, 100) && p.rng.Intn(2) == 0 {
				g.say(p, "È quasi ora di andare...", 120)
			}
		case p.rng.Intn(2) == 0:
			p.StartFidget(fidScratch, 80)
		default:
			p.StartFidget(fidGlasses, 50)
		}
	}

	// finestra in primo piano: pensiero sul contesto e "toc toc" sul vetro
	if g.tick%120 == 0 {
		if fg := foregroundWindow(); fg != 0 {
			if t := windowTitle(fg); t != "" && t != a.lastTitle {
				a.lastTitle = t
				if line := contextLine(t); line != "" && p.Free() && g.ready("context", 60*45) {
					g.say(p, line, 180)
				} else if g.set.Roam && p.Free() && g.ready("knock", 60*90) && p.StartFidget(fidKnock, 70) {
					g.say(p, "Toc toc!", 90)
				}
			}
		}
	}

	// cestino svuotato: porta fuori la spazzatura. Copia di file in corso: spinge il carrello
	if g.tick%120 == 0 {
		n := g.poll.bin.Load()
		if n == 0 && a.binItems > 0 && p.Haul(loadBag, 420) {
			g.say(p, "Porto fuori la spazzatura!", 160)
		}
		if n >= 0 {
			a.binItems = n
		}
		if copyInProgress() && !(p.Carry && p.Load == loadCart) && g.ready("cart", 60*30) && p.Haul(loadCart, 600) {
			g.say(p, "Quanti file! Prendo il carrello.", 160)
		}
	}

	// calendario
	now := time.Now()
	a.night = now.Hour() >= 20 || now.Hour() < 7
	a.days = calendarFor(now, g.set.Birthday)
	if a.days.birthday && g.st.BirthdayYear != now.Year() && p.Free() {
		g.st.BirthdayYear = now.Year()
		g.say(p, "Buon compleanno! Ho portato la torta!", 300)
		g.confetti(p.X, p.Y-60*s)
		p.StartAct(actCoffee, 400)
	}
	if a.days.halloween && g.ready("halloween", 60*60*20) {
		g.say(p, "Dolcetto o scherzetto? Meglio il dolcetto.", 200)
	}
	if a.days.fridayPM && g.tick >= a.danceNext && p.Free() {
		a.danceNext = g.tick + 60*60*15
		if p.StartAct(actDance, 600) {
			g.say(p, "È venerdì pomeriggio!", 150)
		}
	}
	if a.days.newYear && g.tick >= a.fireworkAt {
		a.fireworkAt = g.tick + 60*4
		g.firework()
	}
}

// cursorPlay: insegue il cursore che si muove a scatti vicino a lui, e si spaventa se arriva di corsa.
func (g *Game) cursorPlay() {
	p, s := g.pet, g.world.S
	a := &g.alive
	dx, dy := g.cx-p.X, g.cy-p.Y
	speed := math.Hypot(g.mvx, g.mvy)
	near := dy > -160*s && dy < 20*s
	if math.Abs(g.mvx) > 8*s && math.Copysign(1, g.mvx) != a.curSign {
		a.curSign = math.Copysign(1, g.mvx)
		a.curRevs = append(a.curRevs, g.tick)
	}
	for len(a.curRevs) > 0 && a.curRevs[0] < g.tick-40 {
		a.curRevs = a.curRevs[1:]
	}
	if speed > 45*s && math.Hypot(dx, dy+30*s) < 80*s && g.ready("startle", 60*20) && p.Hop(s) {
		g.say(p, "Whoa! Piano col mouse!", 120)
		g.feel(-0.05)
		return
	}
	if len(a.curRevs) >= 4 && near && g.set.Roam && math.Abs(dx) < 350*s && p.Free() && g.ready("chase", 60*30) {
		a.chaseUntil = g.tick + 240
		g.say(p, "Ti prendo!", 90)
	}
	if g.tick < a.chaseUntil {
		if !near || p.St != walking && !p.Free() {
			a.chaseUntil = 0
			return
		}
		p.Chase(g.cx)
		if math.Abs(dx) < 10*s && dy < -20*s && dy > -95*s && p.Hop(s) {
			a.chaseUntil = 0
			g.say(p, "Preso!", 90)
			g.feel(0.1)
		}
	}
}

// steps: suono dei passi, diverso su finestre e barra delle applicazioni.
func (g *Game) steps() {
	p := g.pet
	i := int(p.Dist / g.world.S / 13) // un passo ogni mezzo ciclo della camminata
	if i != g.stepIdx {
		g.stepIdx = i
		if g.set.Sound && g.snd != nil && p.St == walking && p.Speed > 0.4*g.world.S {
			g.snd.step(p.On != 0)
		}
	}
}

// firework: fuoco d'artificio sopra di lui.
func (g *Game) firework() {
	p, s := g.pet, g.world.S
	x, y := p.X+(p.rng.Float64()-0.5)*300*s, p.Y-(150+p.rng.Float64()*120)*s
	cols := []color.RGBA{orange, ledGreen, ledAmber, {0x3B, 0x82, 0xF6, 0xff}, {0xE8, 0x5D, 0xC4, 0xff}}
	c := cols[p.rng.Intn(len(cols))]
	for i := 0; i < 40; i++ {
		a := float64(i) / 40 * 2 * math.Pi
		v := (2.5 + p.rng.Float64()) * s
		g.parts = append(g.parts, particle{x: x, y: y, vx: math.Cos(a) * v, vy: math.Sin(a) * v, ay: 0.03 * s,
			life: 70, r0: 1.8 * s, r1: 0.6 * s, c: c})
	}
}

// place mette la scrivania o l'amaca dove si trova lui (sulla finestra o sul pavimento).
func (g *Game) place(kind int) {
	p := g.pet
	pr := Prop{Kind: kind, FX: p.X + p.Face*30*g.world.S}
	if r, _, ok := g.world.find(p.On); ok && p.On != 0 {
		pr.On, pr.FX = p.On, clamp((pr.FX-r.L)/(r.R-r.L), 0.1, 0.9)
	}
	keep := g.world.Props[:0]
	for _, q := range g.world.Props {
		if q.Kind != kind {
			keep = append(keep, q)
		}
	}
	g.world.Props = append(keep, pr)
	g.saveProps()
	g.say(p, map[int]string{propDesk: "Una scrivania tutta mia!", propHammock: "Un'amaca! Le ferie sono vicine."}[kind], 150)
}

// saveProps: si ricordano solo gli oggetti sul pavimento (le finestre cambiano a ogni avvio).
func (g *Game) saveProps() {
	g.st.Props = g.st.Props[:0]
	for _, q := range g.world.Props {
		if q.On == 0 {
			g.st.Props = append(g.st.Props, q)
		}
	}
	g.st.save()
}
