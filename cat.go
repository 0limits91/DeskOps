package main

import (
	"fmt"
	"image/color"
	"math"
	"time"
)

// cat: il gatto dell'ufficio. Sta vicino al DevOps: gironzola, si siede, dorme accanto a lui,
// gli sale sul portatile; quando lui cambia superficie lo raggiunge seguendo la strada:
// trotterella fino al bordo o sotto la finestra, si accuccia e salta (anche a tappe).
type cat struct {
	X, Y, Dir   float64
	st          int
	timer       int
	frame       int
	jx, jy      float64 // partenza del salto
	tx, ty      float64 // arrivo del salto
	jh          float64 // altezza dell'arco sopra la retta
	dest        uintptr // superficie d'arrivo del salto
	lx          float64 // punto da cui salta (mentre ci trotterella)
	jt, jdur    int
	on          uintptr // superficie su cui sta (come Pet.On)
	visible     bool
	onLaptopSay bool
	begSay      bool
	word        string // verso scritto accanto al gatto ("Miao?", "Prrr...")
	wordT       int
	replyAt     int     // frame in cui lui risponde al gatto che chiede il panino
	napID       uintptr // finestra "calda" (quella in uso) dove va a fare il pisolino
	napX        float64 // punto della finestra dove dormire, relativo al bordo sinistro
	napUntil    int
	hungry      bool // ora della pappa: lo segue miagolando finché non mangia
	knocked     bool // ha appena buttato giù la penna (per la reazione di lui)
	bowlX       float64
}

const (
	catWalk = iota
	catSit
	catSleep
	catJump
	catLaptop
	catTrot   // corre verso il punto da cui saltare (o verso di lui se è lontano)
	catCrouch // si accuccia prima del salto
	catLand   // ammortizza l'atterraggio
	catRub    // si struscia sulle sue gambe
	catPurr   // si fa accarezzare e fa le fusa
	catBeg    // seduto davanti a lui, chiede un pezzetto del panino
	catFlee   // spaventato: scappa di corsa
	catEat    // mangia dalla ciotola
	catPaw    // allunga la zampa e butta giù qualcosa dal bordo
)

// surf: una superficie su cui si cammina (il pavimento ha id 0 e copre tutto lo schermo).
type surf struct {
	id      uintptr
	L, R, Y float64
}

func (c *cat) surface(w *World, id uintptr, x float64) (surf, bool) {
	if id == 0 {
		y, _, _ := w.floor(x)
		return surf{0, 0, w.W, y}, true
	}
	r, _, ok := w.find(id)
	return surf{id, r.L, r.R, r.T}, ok
}

// catMaxUp: salto più alto che fa da fermo (in unità di scala).
const catMaxUp = 170

// plan: prossimo salto verso la superficie dove sta lui. Restituisce il punto di stacco su A,
// l'arrivo (superficie e x) e false se non c'è un salto da fare.
func (c *cat) plan(w *World, a, t surf, tgtX float64) (lx float64, d surf, landX float64) {
	s := w.S
	d = t
	if a.Y-t.Y > catMaxUp*s { // troppo alto: una finestra intermedia raggiungibile, la più alta che non supera la meta
		best, found := surf{}, false
		for i, r := range w.Wins {
			if r.Occluder || r.ID == a.id || r.T >= a.Y-10*s || a.Y-r.T > catMaxUp*s || r.T < t.Y || w.covered(i, (r.L+r.R)/2, r.T-2) {
				continue
			}
			cand := surf{r.ID, r.L, r.R, r.T}
			if !found || cand.Y < best.Y || (cand.Y == best.Y && math.Abs((cand.L+cand.R)/2-tgtX) < math.Abs((best.L+best.R)/2-tgtX)) {
				best, found = cand, true
			}
		}
		if found {
			d = best
		}
	}
	lo, hi := math.Max(a.L, d.L), math.Min(a.R, d.R)
	switch {
	case d.Y > a.Y+2*s: // giù: scende dal bordo di A più vicino alla meta
		if tgtX < (a.L+a.R)/2 {
			lx, landX = a.L+5*s, a.L-26*s
		} else {
			lx, landX = a.R-5*s, a.R+26*s
		}
		if d.id != 0 && (landX < d.L+8*s || landX > d.R-8*s) { // finestra sotto: atterra dentro
			landX = clamp(landX, d.L+8*s, d.R-8*s)
		}
	case hi-lo > 24*s: // su, con le superfici una sopra l'altra: salta quasi in verticale
		landX = clamp(c.X, lo+10*s, hi-10*s)
		dir := math.Copysign(1, tgtX-landX)
		lx = clamp(landX-dir*20*s, a.L+4*s, a.R-4*s)
	case d.R <= a.L+24*s: // la meta è a sinistra
		lx, landX = a.L+5*s, d.R-12*s
	default:
		lx, landX = a.R-5*s, d.L+12*s
	}
	lx = clamp(lx, a.L+2*s, a.R-2*s)
	return lx, d, landX
}

// jump parte verso (tx, d.Y) con un arco da gatto: un balzo che supera il punto più alto e poi scende.
func (c *cat) jump(w *World, d surf, tx float64) {
	s := w.S
	ty := d.Y
	if d.id == 0 {
		ty, _, _ = w.floor(tx)
	}
	c.st, c.jx, c.jy, c.tx, c.ty, c.dest, c.jt = catJump, c.X, c.Y, tx, ty, d.id, 0
	up := c.jy - ty
	if up > 0 {
		c.jh = 18*s + up*0.62 // sale: l'apice resta un po' sopra il bordo d'arrivo
	} else {
		c.jh = 14*s - up*0.22 // scende: piccolo balzo e poi giù
	}
	dist := math.Hypot(tx-c.X, ty-c.Y)
	c.jdur = int(clamp(math.Sqrt(dist/s)*3.2, 16, 48))
	c.Dir = math.Copysign(1, tx-c.X)
	if tx == c.X {
		c.Dir = 1
	}
}

// goal: dove vuole andare: da lui, oppure sulla finestra calda per il pisolino.
func (c *cat) goal(w *World, p *Pet) (id uintptr, x float64, nap bool) {
	if c.napID != 0 {
		if r, _, ok := w.find(c.napID); ok && c.frame < c.napUntil {
			return c.napID, r.L + c.napX, true
		}
		c.napID = 0
	}
	return p.On, p.X, false
}

func (c *cat) update(w *World, p *Pet) {
	s := w.S
	c.frame++
	if p.Away {
		c.visible = false
		return
	}
	if !c.visible { // compare entrando accanto a lui
		if p.St != walking && p.St != idle {
			return
		}
		c.visible, c.X, c.Y, c.on, c.st = true, p.X-30*s, p.Y, p.On, catWalk
	}
	switch c.st {
	case catJump:
		c.jt++
		k := float64(c.jt) / float64(c.jdur)
		c.X = c.jx + (c.tx-c.jx)*k
		c.Y = c.jy + (c.ty-c.jy)*k - 4*c.jh*k*(1-k)
		if c.jt >= c.jdur {
			c.X, c.Y, c.on, c.st, c.timer = c.tx, c.ty, c.dest, catLand, 7
		}
		return
	case catCrouch:
		if c.timer--; c.timer <= 0 {
			a, _ := c.surface(w, c.on, c.X)
			gid, gx, _ := c.goal(w, p)
			t, _ := c.surface(w, gid, gx)
			_, d, landX := c.plan(w, a, t, gx)
			c.jump(w, d, landX)
		}
		return
	case catLand:
		if c.timer--; c.timer <= 0 {
			c.st, c.timer = catWalk, 0
		}
		return
	case catPurr: // resta lì finché lui lo accarezza
		c.Y, c.Dir = p.Y, math.Copysign(1, p.X-c.X)
		if c.timer--; c.timer <= 0 || p.Fidget != fidPetCat || p.FidT <= 0 {
			c.st, c.timer = catSit, 200
		}
		return
	case catFlee: // scappa dal lato opposto a lui, senza uscire dalla superficie
		a, _ := c.surface(w, c.on, c.X)
		c.X = clamp(c.X+c.Dir*3.2*s, a.L+6*s, a.R-6*s)
		if c.timer--; c.timer <= 0 {
			c.st, c.timer = catSit, 240
		}
		return
	case catEat:
		c.X = c.bowlX - c.Dir*7*s
		if c.frame%90 == 0 {
			c.word, c.wordT = "Gnam gnam", 70
		}
		if c.timer--; c.timer <= 0 {
			c.st, c.timer, c.hungry = catSit, 300, false
			c.word, c.wordT = "Purr...", 120
		}
		return
	case catPaw:
		if c.timer--; c.timer == 20 {
			c.knocked = true
		} else if c.timer <= 0 {
			c.st, c.timer = catSit, 200
		}
		return
	case catBeg:
		c.Dir = math.Copysign(1, p.X-c.X)
		if c.timer--; c.timer <= 0 || !(p.St == idle && p.Act == actLunch) {
			c.st, c.timer = catSit, 120
		}
		return
	case catRub: // passa avanti e indietro tra le sue gambe con la coda alta
		if c.timer--; c.timer <= 0 || p.St != idle || c.on != p.On {
			c.st, c.timer = catSit, 180
			return
		}
		c.X += c.Dir * 0.9 * s
		if math.Abs(c.X-p.X) > 11*s {
			c.Dir = math.Copysign(1, p.X-c.X)
		}
		return
	case catLaptop: // seduto sul portatile: resta finché lui lavora
		c.X, c.Y = p.X+p.Face*2*s, p.Y-13*s
		if !(p.St == idle && p.Act == actLaptop) || c.timer <= 0 {
			c.st, c.Y, c.timer = catWalk, p.Y, 120
		}
		c.timer--
		return
	}

	a, ok := c.surface(w, c.on, c.X)
	if !ok || (c.on != 0 && (c.X < a.L-2*s || c.X > a.R+2*s)) { // la finestra è sparita o spostata: giù sul pavimento
		c.jump(w, surf{0, 0, w.W, 0}, c.X)
		return
	}
	c.Y = a.Y
	gid, gx, nap := c.goal(w, p)
	busy := !nap && p.St != walking && p.St != idle // si sta arrampicando, vola, cade...: lo aspetta
	if nap && c.on == gid {                         // sulla finestra calda: ci va sopra e dorme
		if math.Abs(c.X-gx) > 4*s {
			c.st, c.Dir = catWalk, math.Copysign(1, gx-c.X)
			c.X += c.Dir * math.Min(0.9*s, math.Abs(gx-c.X))
		} else if c.st != catSleep {
			c.st, c.timer = catSleep, c.napUntil-c.frame
		}
		return
	}
	if !busy && c.on != gid {
		t, ok := c.surface(w, gid, gx)
		if ok {
			lx, _, _ := c.plan(w, a, t, gx)
			c.lx = lx
			if math.Abs(c.X-lx) < 2.5*s {
				c.st, c.timer, c.X = catCrouch, 9, lx
				c.Dir = math.Copysign(1, gx-c.X)
				return
			}
			c.st, c.Dir = catTrot, math.Copysign(1, lx-c.X)
			c.X += c.Dir * math.Min(2.4*s, math.Abs(lx-c.X))
			return
		}
	}
	if c.st == catTrot { // stessa superficie: arrivato vicino a lui torna a passeggiare
		if math.Abs(c.X-p.X) < 45*s || busy {
			c.st, c.timer = catSit, 60
		} else {
			c.Dir = math.Copysign(1, p.X-c.X)
			c.X += c.Dir * 2.4 * s
			return
		}
	}
	if !busy && math.Abs(c.X-p.X) > 220*s { // rimasto indietro: lo rincorre
		c.st = catTrot
		return
	}
	if p.St == walking && p.Speed > 0.3*s { // gli va dietro, al suo passo
		tx := p.X - p.Dir*28*s
		if gap := tx - c.X; math.Abs(gap) > 6*s {
			c.st, c.Dir = catWalk, math.Copysign(1, gap)
			c.X += c.Dir * math.Min(math.Abs(gap), math.Max(0.7*s, p.Speed*(0.8+math.Abs(gap)/(60*s))))
			c.timer = 30
		} else if c.st == catWalk {
			c.Dir = p.Dir
			c.X += p.Dir * p.Speed
		}
		return
	}
	if p.St == idle && p.Act == actLunch && math.Abs(c.X-p.X) < 120*s && c.st != catBeg && c.timer < 200 {
		c.st, c.timer, c.X = catBeg, 60*20, p.X+p.Dir*18*s
		c.begSay = true
		return
	}
	l, r := a.L, a.R
	if c.timer--; c.timer <= 0 {
		switch n := int(c.frame*7919) % 10; {
		case p.St == idle && p.Act == actLaptop && n < 2 && math.Abs(c.X-p.X) < 80*s && c.on == p.On:
			c.st, c.timer, c.onLaptopSay = catLaptop, 360, true
		case p.St == idle && !sittingAct(p.Act) && n < 3 && math.Abs(c.X-p.X) < 90*s:
			c.st, c.timer, c.X = catRub, 240, clamp(c.X, p.X-10*s, p.X+10*s)
		case p.St == idle && (p.Act == actSleep || p.Act == actHammock || p.Act == actEdge) || n < 3:
			c.st, c.timer = catSleep, 600
		case n < 6 || busy:
			c.st, c.timer = catSit, 240
		default:
			c.st, c.timer = catWalk, 200
			c.Dir = math.Copysign(1, p.X+float64(n-7)*30*s-c.X)
		}
	}
	if c.st == catWalk && c.on != 0 && c.frame%(60*45) == 0 && (c.X < l+14*s || c.X > r-14*s) {
		c.st, c.timer = catPaw, 45 // sul bordo della finestra: zampata a qualcosa che c'era sopra
		c.Dir = math.Copysign(1, (l+r)/2-c.X) * -1
		return
	}
	if c.st == catWalk {
		c.X += c.Dir * 0.7 * s
		if c.X < l+8*s || c.X > r-8*s || math.Abs(c.X-p.X) > 150*s {
			c.Dir = math.Copysign(1, p.X-c.X)
			if c.X < l+8*s {
				c.Dir = 1
			} else if c.X > r-8*s {
				c.Dir = -1
			}
		}
	}
}

// paintCat: gatto rosso tigrato visto di lato.
func (g *Game) paintCat(d drawer) {
	c := &g.cat
	fur := color.RGBA{0xE0, 0x8A, 0x3C, 0xff}
	furD := color.RGBA{0xB8, 0x66, 0x24, 0xff}
	f := float64(c.frame)
	if c.wordT > 0 {
		c.wordT--
		x, y := d.pt(-6, -30)
		g.uiText(d.dst, c.word, float64(x), float64(y), 10, color.NRGBA{0x8A, 0x4B, 0x1E, uint8(math.Min(255, float64(c.wordT)*6))})
	}
	switch c.st {
	case catSleep: // acciambellato
		two(d, func(d drawer) {
			d.circle(0, -4.5, 6, fur)
			d.circle(4.5, -3.2, 3.4, fur)
			d.poly(2, fur, pt2{-5, -1.5}, pt2{0, -0.5}, pt2{5, -1})
		})
		d.poly(0.8, furD, pt2{-3, -8.5}, pt2{-1, -9.5})
		d.poly(0.6, outline, pt2{5, -3.6}, pt2{6.5, -3.4})
		if int(f/40)%2 == 0 {
			x, y := d.pt(8, -12-math.Mod(f*0.1, 6))
			g.uiText(d.dst, "z", float64(x), float64(y), 8, color.NRGBA{0x5A, 0x6B, 0x8C, 0xc0})
		}
		return
	}
	sit := c.st == catSit || c.st == catPurr || c.st == catBeg || c.st == catPaw || c.st == catEat
	walk := c.st == catWalk || c.st == catTrot || c.st == catRub || c.st == catFlee
	squat := c.st == catCrouch || c.st == catLand
	if squat { // accucciato: corpo più basso, zampe piegate
		d.fy += 2.2 * d.s
	}
	speed := 0.35
	if c.st == catTrot || c.st == catFlee {
		speed = 0.6
	}
	legs := []float64{-5, -3, 3.5, 5.5}
	for i, x := range legs {
		dy := 0.0
		if walk {
			dy = math.Max(0, math.Sin(f*speed+float64(i)*math.Pi/2)) * 1.6
		}
		if sit && i < 2 {
			continue // seduto: zampe posteriori nascoste sotto il corpo
		}
		end := pt2{x, -dy}
		switch {
		case squat:
			end = pt2{x, -2.2}
		case c.st == catJump && i < 2: // in volo: zampe dietro distese all'indietro, davanti in avanti
			end = pt2{x - 4, -2.5}
		case c.st == catJump:
			end = pt2{x + 4, -3}
		}
		two(d, func(d drawer) { d.poly(1.5, fur, pt2{x, -5}, end) })
	}
	tail := math.Sin(f * 0.08)
	if c.st == catRub || c.st == catPurr { // coda dritta e felice
		tail = -3 + 0.6*math.Sin(f*0.2)
	}
	if sit {
		two(d, func(d drawer) {
			d.circle(-1.5, -5, 4.6, fur) // corpo seduto
			d.poly(1.6, fur, pt2{-5, -2}, pt2{-8, -1}, pt2{-9, -4 + tail})
		})
	} else {
		two(d, func(d drawer) {
			d.fill(fur, pt2{-7, -9}, pt2{5, -9.5}, pt2{6.5, -5}, pt2{-7.5, -4.5})
			d.poly(1.6, fur, pt2{-7, -8}, pt2{-10, -10 - 2*tail}, pt2{-11, -14 - tail})
		})
	}
	hx, hy := 6.5, -11.0
	switch {
	case c.st == catBeg: // testa alta verso di lui
		hx, hy = 2.5, -14.5
	case c.st == catEat: // testa giù nella ciotola
		hx, hy = 5.5, -7
	case c.st == catPaw:
		two(d, func(d drawer) { d.poly(1.5, fur, pt2{2, -8}, pt2{6, -11 + 2*math.Sin(f*0.5)}, pt2{9, -12}) }) // zampa allungata
		hx, hy = 1.5, -12.5
	case sit:
		hx, hy = 1.5, -12.5
	}
	two(d, func(d drawer) {
		d.circle(hx, hy, 3.6, fur)
		d.fill(fur, pt2{hx - 2.8, hy - 2}, pt2{hx - 2, hy - 5.8}, pt2{hx - 0.4, hy - 2.8})
		d.fill(fur, pt2{hx + 0.6, hy - 2.8}, pt2{hx + 2.4, hy - 5.8}, pt2{hx + 3, hy - 1.8})
	})
	d.poly(0.7, furD, pt2{-3, -9}, pt2{-2.4, -6.5})
	d.poly(0.7, furD, pt2{0, -9.3}, pt2{0.6, -6.8})
	d.circle(hx+1.6, hy-0.4, 0.55, outline)
	d.circle(hx+3.4, hy+0.6, 0.45, color.RGBA{0xE8, 0x8A, 0x9A, 0xff})
}

// catPlay: lui e il gatto si cercano: carezze con le fusa, e a pranzo il gatto chiede un pezzetto.
func (g *Game) catPlay() {
	p, c, s := g.pet, &g.cat, g.world.S
	if !c.visible {
		return
	}
	if c.begSay {
		c.begSay = false
		c.word, c.wordT, c.replyAt = "Miao?", 120, c.frame+60*4
	}
	if c.replyAt > 0 && c.frame >= c.replyAt {
		c.replyAt = 0
		if c.st == catBeg {
			g.say(p, pick(p, "Va bene, un pezzetto di salame. Solo uno!", "Quegli occhioni... tieni.", "Non dire niente al veterinario."), 160)
			c.word, c.wordT = "Gnam!", 90
		}
	}
	if c.knocked { // ha buttato giù qualcosa dal bordo della finestra
		c.knocked = false
		g.parts = append(g.parts, particle{x: c.X + c.Dir*10*s, y: c.Y - 3*s, vx: c.Dir * 1.2 * s, vy: -1.5 * s, ay: 0.3 * s,
			life: 90, r0: 1.6 * s, r1: 1.6 * s, c: color.RGBA{0x3B, 0x82, 0xF6, 0xff}, box: true})
		c.word, c.wordT = "*tic*", 60
		if p.Free() && math.Abs(c.X-p.X) < 400*s {
			g.say(p, pick(p, "Ehi! Era la mia penna preferita!", "Micio, la forza di gravità la conosciamo già.", "Perché lo fai?!"), 140)
		}
	}
	// pappa a orari fissi: lo segue miagolando finché lui non riempie la ciotola
	now := time.Now()
	for _, h := range []int{8, 13, 18} {
		key := fmt.Sprintf("gatto-%d", h)
		if now.Hour() == h && !g.st.doneToday(key) && c.napID == 0 {
			g.st.DoneToday = append(g.st.DoneToday, key)
			c.hungry = true
		}
	}
	if c.hungry && c.st != catEat && c.frame%240 == 0 {
		c.word, c.wordT = "Miao! Miao!", 100
	}
	if c.hungry && c.st != catEat && c.on == p.On && math.Abs(c.X-p.X) < 50*s && p.Free() && p.StartFidget(fidPetCat, 140) {
		c.st, c.timer, c.bowlX = catEat, 60*20, p.X+p.Dir*22*s
		g.st.event("gatto")
		c.Dir = math.Copysign(1, c.bowlX-c.X)
		c.X = c.bowlX - c.Dir*7*s
		g.say(p, pick(p, "Ecco la pappa, signore dell'ufficio.", "Croccantini serviti!", "Ok ok, ho capito: è ora."), 140)
	}
	// pisolino sulla finestra "calda", quella su cui stai lavorando
	if c.napID == 0 && !c.hungry && c.frame%(60*90) == 0 && (c.st == catSit || c.st == catSleep) {
		fg := foregroundWindow()
		if r, idx, ok := g.world.find(fg); ok && fg != p.On && !r.Occluder && r.R-r.L > 120*s && !g.world.covered(idx, (r.L+r.R)/2, r.T-2) {
			c.napID, c.napX, c.napUntil = fg, (r.R-r.L)*(0.3+0.4*float64(c.frame%7)/7), c.frame+60*60*4
			c.word, c.wordT = "Prrr (al calduccio)", 150
		}
	}
	near := c.on == p.On && math.Abs(c.X-p.X) < 60*s && (c.st == catSit || c.st == catRub || c.st == catWalk)
	if near && p.St == idle && !sittingAct(p.Act) || near && p.St == walking && p.Speed < 0.3*s {
		if g.ready("petcat", 60*60*3) && p.rng.Intn(4) == 0 && p.StartFidget(fidPetCat, 200) {
			p.Speed = 0
			c.st, c.timer, c.X = catPurr, 200, p.X+p.Dir*16*s
			g.say(p, pick(p, "Chi è il micio più bello dell'ufficio?", "Ciao palla di pelo.", "Tu sì che non hai ticket aperti."), 150)
			c.word, c.wordT = "Prrr...", 180
		}
	}
	if c.st == catPurr && g.tick%25 == 0 { // cuoricini
		g.parts = append(g.parts, particle{x: c.X + (p.rng.Float64()-0.5)*8*s, y: c.Y - 16*s, vx: (p.rng.Float64() - 0.5) * 0.3 * s, vy: -0.5 * s,
			life: 60, r0: 2 * s, r1: 1.2 * s, c: color.RGBA{0xE8, 0x5D, 0x8A, 0xff}})
	}
}
