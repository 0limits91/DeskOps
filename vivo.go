package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// traits: carattere fisso, scelto a caso al primo avvio e salvato.
type traits struct {
	Set                  bool
	Night, Messy, Chatty bool // nottambulo o mattiniero, disordinato o ordinato, chiacchierone o silenzioso
	Quiet                bool // né chiacchierone né silenzioso se entrambi falsi
}

func (t traits) text() string {
	w := []string{map[bool]string{true: "nottambulo", false: "mattiniero"}[t.Night], map[bool]string{true: "disordinato", false: "ordinato"}[t.Messy]}
	switch {
	case t.Chatty:
		w = append(w, "chiacchierone")
	case t.Quiet:
		w = append(w, "silenzioso")
	}
	return strings.Join(w, ", ")
}

// plant: la pianta dell'angolo: va annaffiata, cresce se ha acqua, appassisce se no.
type plant struct {
	Water, Growth float64 // 0-1 e 0.5-3
}

// floatText: scritta che sale e svanisce (brontolio della pancia, note fischiettate).
type floatText struct {
	x, y float64
	text string
	life int
	c    color.NRGBA
}

type puddle struct {
	x, y float64
	on   uintptr
	t    int // frame rimasti prima che si asciughi da sola
}

// ball: la pallina che lanci dal menu e che lui ti ricalcia.
type ball struct {
	x, y, vx, vy float64
	on           uintptr
	rest         bool
	spin         float64
}

// sticky: un post-it attaccato a una finestra, col testo copiato negli appunti.
type sticky struct {
	id   uintptr
	text string
	read bool
}

// vivo: stato che non serve salvare.
type vivo struct {
	floats      []floatText
	puddle      *puddle
	ball        *ball
	sticky      *sticky
	photoAt     int // frame in cui scattare la foto ricordo
	photoName   string
	photoNow    bool
	absentDays  int  // giorni senza che lo toccassi, all'avvio
	away        bool // sei via dal PC (per imparare le tue pause)
	chaseCat    bool // dopo l'inciampo rincorre il gatto spaventato
	prevPhase   float64
	whistleNext int
}

// --- statistiche e abitudini (logica pura, testata) ---

// newDay: cosa cambia col passare dei giorni (n = giorni trascorsi): la pianta beve, la lavagna si cancella.
func (s *stats) newDay(now time.Time, n int) {
	if s.Plant.Growth == 0 { // pianta nuova (o statistiche di prima): annaffiata e piccola
		s.Plant = plant{Water: 0.8, Growth: 1}
		n = 0
	}
	for i := 0; i < min(n, 10); i++ {
		s.Plant.Water = math.Max(0, s.Plant.Water-0.35)
		switch {
		case s.Plant.Water > 0.3:
			s.Plant.Growth = math.Min(3, s.Plant.Growth+0.25)
		case s.Plant.Water == 0:
			s.Plant.Growth = math.Max(0.5, s.Plant.Growth-0.25)
		}
	}
	if now.Weekday() == time.Monday || n >= 7 { // nuova settimana: lavagna pulita (il disordinato aspetta che sia piena)
		if !s.Traits.Messy || s.BoardMarks >= len(boardDoodles) {
			s.BoardMarks = 0
		}
	}
}

// learnBreak: sei appena andato via dal PC alle ore h.
func (s *stats) learnBreak(h int) { s.Breaks[h]++ }

// usualBreak: l'ora in cui fai pausa più spesso (tra le 9 e le 18), se è un'abitudine vera.
func (s *stats) usualBreak() (int, bool) {
	best := -1
	for h := 9; h <= 18; h++ {
		if s.Breaks[h] >= 5 && (best < 0 || s.Breaks[h] > s.Breaks[best]) {
			best = h
		}
	}
	return best, best >= 0
}

var weekdayNames = []string{"la domenica", "il lunedì", "il martedì", "il mercoledì", "il giovedì", "il venerdì", "il sabato"}

// lateHabit: oggi è un giorno in cui di solito lavori fino a tardi?
func (s *stats) lateHabit(now time.Time) (string, bool) {
	wd := now.Weekday()
	if s.LateByDay[wd] >= 3 {
		return weekdayNames[wd], true
	}
	return "", false
}

// gift: il biglietto per i traguardi dei giorni insieme ("" se oggi non c'è).
func (s *stats) gift() (string, string) {
	for _, m := range []struct {
		days int
		text string
	}{{7, "Una settimana insieme! Ti ho preparato il caffè... virtuale."},
		{30, "Un mese insieme! Grazie per tutti i deploy (anche quelli di venerdì)."},
		{100, "100 giorni insieme! Sei il miglior collega che un DevOps possa avere."},
		{365, "Un anno insieme! Tanti auguri a noi."}} {
		key := fmt.Sprintf("regalo:%d", m.days)
		if s.Days >= m.days && !s.has(key) {
			return key, m.text
		}
	}
	return "", ""
}

// --- comportamento, ogni frame ---

func (g *Game) talkOdds() int {
	switch {
	case g.st.Traits.Chatty:
		return 2
	case g.st.Traits.Quiet:
		return 6
	}
	return 3
}

// touch: lo hai cercato (clic, trascinamento, menu, richiamo).
func (g *Game) touch() {
	if g.absentDays >= 3 {
		g.say(g.pet, fmt.Sprintf("Ah, ora ti ricordi di me? %d giorni senza un saluto... va bene, ti perdono.", g.absentDays), 220)
		g.absentDays = 0
		g.feel(-0.1)
	}
	g.st.LastTouch = time.Now()
}

func (g *Game) vivoTick() {
	p, s, st := g.pet, g.world.S, g.st
	if !st.Traits.Set {
		st.Traits = traits{Set: true, Night: p.rng.Intn(2) == 0, Messy: p.rng.Intn(2) == 0}
		switch p.rng.Intn(3) {
		case 0:
			st.Traits.Chatty = true
		case 1:
			st.Traits.Quiet = true
		}
	}
	if st.Plant.Growth == 0 { // statistiche di prima di questa versione: pianta appena annaffiata
		st.Plant = plant{Water: 0.8, Growth: 1}
	}
	g.updateBall()
	g.updateFloats()
	if g.puddle != nil {
		if g.puddle.t--; g.puddle.t <= 0 {
			g.puddle = nil
		}
	}
	if g.photoAt > 0 && g.tick >= g.photoAt {
		g.photoAt, g.photoNow = 0, true
	}
	p.Sleepy = st.Needs.Sleepy
	if g.lowBat { // batteria scarica: si trascina
		p.Sleepy = 1
	}

	// umore nella camminata: note fischiettate se è contento, pestoni se è arrabbiato
	if p.St == walking && !p.Carry && p.Speed > 0.3*s && !p.Away {
		u := math.Mod(p.Dist/s/26, 1)
		step := (u < 0.5) != (g.prevPhase < 0.5)
		g.prevPhase = u
		switch {
		case g.angry() && step:
			for i := 0; i < 5; i++ {
				g.parts = append(g.parts, particle{x: p.X + (p.rng.Float64()-0.5)*8*s, y: p.Y - s, vx: (p.rng.Float64() - 0.5) * 1.2 * s, vy: -p.rng.Float64() * 0.8 * s,
					life: 25, r0: 1.5 * s, r1: 3 * s, c: color.RGBA{0xB8, 0xAE, 0xA0, 0xff}})
			}
		case g.mood > 0.5 && g.tick >= g.whistleNext:
			g.whistleNext = g.tick + 50 + p.rng.Intn(60)
			g.float(p.X+p.Dir*8*s, p.Y-64*s, "♪", color.NRGBA{0x3B, 0x82, 0xF6, 0xff})
		}
	}

	if g.tick%60 != 0 {
		return
	}
	now := time.Now()
	away := idleSeconds()

	// abitudini: quando vai in pausa
	switch {
	case away > 600 && !g.away:
		g.away = true
		st.learnBreak(now.Add(-10 * time.Minute).Hour())
		st.Today.Breaks++
	case away < 60:
		g.away = false
	}
	if st.LastTouch.IsZero() {
		st.LastTouch = now
	}
	if p.Away || !p.Free() {
		return
	}

	// bisogni che si vedono
	n := st.Needs
	switch {
	case n.Hunger > 0.7 && g.ready("belly", 60*80) && p.StartFidget(fidBelly, 130):
		g.float(p.X, p.Y-34*s, "grrr...", color.NRGBA{0x8A, 0x4B, 0x1E, 0xff})
		if p.rng.Intn(2) == 0 {
			g.say(p, "Mi brontola lo stomaco...", 120)
		}
	case n.Bored > 0.7 && p.St == idle && g.ready("tap", 60*60) && p.StartFidget(fidTap, 150):
		g.float(p.X+p.Dir*12*s, p.Y-30*s, "tap tap", color.NRGBA{0x6B, 0x72, 0x80, 0xff})
	}

	// ti cerca se non lo saluti da un po'
	if since := now.Sub(st.LastTouch); since > 2*time.Hour && away < 60 && g.ready("seek", 60*60*60*2) {
		if p.On == 0 {
			p.RunTo(clamp(g.cx, 20*s, g.world.W-20*s))
		}
		p.Wave = 70
		g.say(p, pick(p, "Ehi, ci sei? È da un po' che non mi saluti.", "Psst! Mi sento un po' trascurato.", "Toc toc! Esisto ancora, eh."), 200)
	}

	// abitudini imparate
	if h, ok := st.usualBreak(); ok && now.Hour() == h && now.Minute() < 10 && away < 60 && !st.doneToday("abitudine-pausa") {
		st.DoneToday = append(st.DoneToday, "abitudine-pausa")
		g.say(p, fmt.Sprintf("Di solito verso le %d fai pausa. Un caffè insieme?", h), 200)
	}
	if day, ok := st.lateHabit(now); ok && now.Hour() == 18 && away < 60 && !st.doneToday("abitudine-tardi") {
		st.DoneToday = append(st.DoneToday, "abitudine-tardi")
		g.say(p, "Di solito "+day+" lavori fino a tardi: oggi prova a staccare prima.", 200)
	}

	// regali per i giorni insieme
	if key, text := st.gift(); key != "" && g.tick > 60*60 {
		st.Done = append(st.Done, key)
		g.note(p, "Un biglietto per te:\n"+text, 1200)
		g.confetti(p.X, p.Y-60*s)
	}

	// pianta e lavagna
	if p.St == idle && p.Act == actWater {
		st.Plant.Water = 1
	}
	if p.St == idle && p.Act == actBoard && (p.Frame-p.ActAt)%600 == 300 {
		st.BoardMarks = min(st.BoardMarks+1, len(boardDoodles))
	}
	if g.cornerHas(cornerPlant) && st.Plant.Water < 0.35 && p.On == 0 && g.ready("water", 60*60*20) {
		p.WalkTo(g.cornerPos(cornerPlant)+14*s, actWater, 60*8, -1)
		g.say(p, "La pianta ha sete, poverina.", 150)
	}

	// dopo lo straccio la macchia sparisce
	if g.puddle != nil && p.St == idle && p.Act == actMop && p.Frame-p.ActAt > 60*4 {
		g.puddle = nil
		g.say(p, "Pulito. Come nuovo.", 120)
	}

	// il post-it: va a leggerlo
	if sk := g.sticky; sk != nil {
		if _, _, ok := g.world.find(sk.id); !ok {
			g.sticky = nil
		} else if !sk.read {
			sk.read = true
			g.say(p, "Il post-it dice: «"+sk.text+"»", 260)
		}
	}
}

// angry: arrabbiato (pestoni) e non solo giù di morale.
func (g *Game) angry() bool { return g.mood < -0.6 || g.grudge() }

// afterTrip: reazioni a catena quando si rialza.
func (g *Game) afterTrip() bool {
	p, s := g.pet, g.world.S
	if pd := g.puddle; pd != nil && pd.on == p.On {
		dir := math.Copysign(1, pd.x-p.X)
		p.WalkTo(pd.x-dir*14*s, actMop, 60*5, dir)
		g.say(p, "Il caffè! Vado a prendere lo straccio...", 160)
		return true
	}
	if g.chaseCat {
		g.chaseCat = false
		if c := &g.cat; c.visible && c.on == p.On {
			p.WalkTo(c.X-math.Copysign(20*s, c.X-p.X), actLook, 90, math.Copysign(1, c.X-p.X))
			g.say(p, "Micio, scusa! Torna qui!", 150)
			return true
		}
	}
	return false
}

// trip: inciampa; il gatto vicino si spaventa e il caffè può finire per terra.
func (g *Game) tripChain() {
	p, s, c := g.pet, g.world.S, &g.cat
	g.st.event("inciampo")
	if c.visible && c.on == p.On && math.Abs(c.X-p.X) < 70*s && c.st != catJump {
		c.st, c.timer, c.Dir = catFlee, 110, math.Copysign(1, c.X-p.X)
		c.word, c.wordT = "MIAO!", 90
		g.chaseCat = true
	}
	odds := 0.15
	if g.st.Traits.Messy {
		odds = 0.45
	}
	if p.Mug || p.rng.Float64() < odds {
		p.Mug = false
		g.puddle = &puddle{x: p.X + p.Dir*24*s, y: p.Y, on: p.On, t: 60 * 60 * 15}
		g.st.event("caffè")
	}
}

func (g *Game) float(x, y float64, text string, c color.NRGBA) {
	g.floats = append(g.floats, floatText{x, y, text, 90, c})
}

func (g *Game) updateFloats() {
	keep := g.floats[:0]
	for _, f := range g.floats {
		if f.life--; f.life > 0 {
			f.y -= 0.45 * g.world.S
			keep = append(keep, f)
		}
	}
	g.floats = keep
}

// --- la pallina ---

func (g *Game) throwBall() {
	s := g.world.S
	g.ball = &ball{x: g.cx, y: g.cy, vx: (g.pet.rng.Float64()*2 - 1) * 6 * s, vy: -4 * s}
	g.say(g.pet, "Una pallina! Tirala, tirala!", 120)
}

// landing: superficie su cui la pallina atterra scendendo da y0 a y1 in x.
func (g *Game) landing(x, y0, y1 float64) (float64, uintptr, bool) {
	w := &g.world
	for i, r := range w.Wins {
		if r.Occluder || x < r.L || x > r.R || y0 > r.T || y1 < r.T || w.covered(i, x, r.T-2) {
			continue
		}
		return r.T, r.ID, true
	}
	if fy, _, _ := w.floor(x); y1 >= fy {
		return fy, 0, true
	}
	return 0, 0, false
}

func (g *Game) updateBall() {
	b, p, s, w := g.ball, g.pet, g.world.S, &g.world
	if b == nil {
		return
	}
	const r = 4.5
	if b.rest { // ferma su una superficie: se questa sparisce o si sposta, cade
		if b.on != 0 {
			if rr, _, ok := w.find(b.on); !ok || b.x < rr.L || b.x > rr.R {
				b.rest = false
			} else {
				b.y = rr.T
			}
		} else {
			b.y, _, _ = w.floor(b.x)
		}
	} else {
		b.vy += 0.35 * s
		y0 := b.y
		b.x += b.vx
		b.y += b.vy
		b.spin += b.vx * 0.08 / s
		if b.x < r*s || b.x > w.W-r*s { // rimbalza sui bordi dello schermo
			b.x, b.vx = clamp(b.x, r*s, w.W-r*s), -b.vx*0.7
		}
		if b.vy > 0 {
			if y, id, ok := g.landing(b.x, y0, b.y); ok {
				b.y, b.on = y, id
				b.vy, b.vx = -b.vy*0.55, b.vx*0.8
				if math.Abs(b.vy) < 1.2*s {
					b.vy, b.rest = 0, true
				}
			}
		}
	}
	if b.rest && math.Abs(b.vx) > 0.05*s { // rotola un po' e si ferma
		b.x = clamp(b.x+b.vx, r*s, w.W-r*s)
		b.vx *= 0.94
		b.spin += b.vx * 0.08 / s
		if b.on != 0 {
			if rr, _, ok := w.find(b.on); ok && (b.x < rr.L || b.x > rr.R) {
				b.rest = false // rotolata giù dal bordo
			}
		}
	}
	// lui la rincorre e te la ricalcia verso il cursore
	if !b.rest || !p.Free() || p.Away {
		return
	}
	dx := b.x - p.X
	if math.Abs(dx) < 16*s && p.On == b.on {
		dir := math.Copysign(1, g.cx-b.x)
		b.vx, b.vy, b.rest = dir*(4+2*p.rng.Float64())*s, -6*s, false
		p.Dir = math.Copysign(1, dx)
		if g.ready("kick", 60*3) {
			g.say(p, pick(p, "Tiro!", "Gooool!", "Prendila!", "Passaggio!"), 70)
		}
		return
	}
	if g.ready("ballrun", 60*2) {
		switch {
		case p.On == b.on:
			p.WalkTo(b.x-math.Copysign(10*s, dx), -1, 0, math.Copysign(1, dx))
			p.goalRun = true
		case b.on == 0:
			p.RunTo(b.x - math.Copysign(10*s, dx))
		}
	}
}

func (g *Game) ballHit(cx, cy float64) bool {
	b := g.ball
	return b != nil && math.Hypot(cx-b.x, cy-(b.y-4.5*g.world.S)) < 10*g.world.S
}

// kickBall: un clic sulla pallina la calcia via dal cursore (più forte se il mouse corre).
func (g *Game) kickBall(cx float64) {
	b, s := g.ball, g.world.S
	dir := math.Copysign(1, b.x-cx)
	g.st.event("pallina")
	b.vx, b.vy, b.rest = dir*6*s+clamp(g.mvx, -10*s, 10*s)*0.5, -7*s, false
	g.touch()
}

// --- il post-it ---

func (g *Game) stickyPos() (x, y float64, ok bool) {
	sk := g.sticky
	if sk == nil {
		return 0, 0, false
	}
	r, idx, found := g.world.find(sk.id)
	if !found {
		return 0, 0, false
	}
	s := g.world.S
	x, y = r.R-70*s, r.T+12*s
	return x, y, !g.world.covered(idx, x+20*s, y+15*s)
}

func (g *Game) stickyHit(cx, cy float64) bool {
	x, y, ok := g.stickyPos()
	s := g.world.S
	return ok && cx >= x && cx <= x+40*s && cy >= y && cy <= y+34*s
}

// attachSticky: legge gli appunti fuori dal ciclo di gioco (il programma che li possiede potrebbe essere bloccato).
func (g *Game) attachSticky() {
	fg := foregroundWindow()
	if _, _, ok := g.world.find(fg); !ok {
		g.say(g.pet, "Su quale finestra lo attacco? Clicca prima su una finestra.", 160)
		return
	}
	cmds := g.cmds
	go func() {
		cmds <- fmt.Sprintf("sticky:%d\n%s", fg, clipboardText())
	}()
}

func (g *Game) stickyCmd(arg string) {
	id, text, _ := strings.Cut(arg, "\n")
	var h uintptr
	fmt.Sscan(id, &h)
	text = strings.Join(strings.Fields(text), " ")
	if text == "" {
		g.say(g.pet, "Copia prima un testo negli appunti, poi lo scrivo sul post-it.", 160)
		return
	}
	if utf8.RuneCountInString(text) > 80 {
		text = string([]rune(text)[:80]) + "…"
	}
	g.sticky = &sticky{id: h, text: text}
}

// --- foto ricordo ---

func (g *Game) photo(name string) {
	if g.pet.StartFidget(fidPose, 130) {
		g.photoAt, g.photoName = g.tick+55, name
		g.say(g.pet, "Foto ricordo! Cheese!", 120)
	}
}

// capturePhoto salva in ricordi/ l'area intorno a lui. È lo strato di DeskOps: dentro c'è solo lui
// (e il gatto), non le tue finestre.
func (g *Game) capturePhoto(screen *ebiten.Image) {
	if !g.photoNow {
		return
	}
	g.photoNow = false
	p, s := g.pet, g.world.S
	rect := image.Rect(int(p.X-90*s), int(p.Y-140*s), int(p.X+90*s), int(p.Y+12*s)).Intersect(screen.Bounds())
	if rect.Empty() {
		return
	}
	img := image.NewRGBA(image.Rect(0, 0, rect.Dx(), rect.Dy()))
	screen.SubImage(rect).(*ebiten.Image).ReadPixels(img.Pix)
	name := g.photoName
	go func() {
		exe, err := os.Executable()
		if err != nil {
			return
		}
		dir := filepath.Join(filepath.Dir(exe), "ricordi")
		if os.MkdirAll(dir, 0o755) != nil {
			return
		}
		f, err := os.Create(filepath.Join(dir, time.Now().Format("2006-01-02 15.04")+" "+name+".png"))
		if err != nil {
			return
		}
		defer f.Close()
		_ = png.Encode(f, img)
	}()
	for i := 0; i < 12; i++ { // flash
		a := float64(i) / 12 * 2 * math.Pi
		g.parts = append(g.parts, particle{x: p.X, y: p.Y - 40*s, vx: math.Cos(a) * 3 * s, vy: math.Sin(a) * 3 * s, life: 20, r0: 3 * s, r1: 1 * s, c: color.RGBA{0xFF, 0xFF, 0xFF, 0xff}})
	}
}

// --- disegno ---

func (g *Game) drawVivo(screen *ebiten.Image) {
	s := g.world.S
	if pd := g.puddle; pd != nil {
		d := drawer{dst: screen, fx: pd.x, fy: pd.y, s: s, m: 1}
		brown := color.RGBA{0x6F, 0x45, 0x26, 0xd0}
		for _, c := range [][3]float64{{0, 0, 7}, {-6, 0.3, 4.5}, {6.5, 0.2, 4}} {
			vector.FillRect(screen, float32(pd.x+(c[0]-c[2])*s), float32(pd.y-1.2*s), float32(2*c[2]*s), float32(1.6*s), brown, true)
		}
		d.circle(9, -0.6, 1.2, color.RGBA{0xF2, 0xF2, 0xF2, 0xff}) // la tazza rovesciata
	}
	if c := &g.cat; c.visible && c.st == catEat {
		d := drawer{dst: screen, fx: c.bowlX, fy: c.Y, s: s, m: 1}
		two(d, func(d drawer) {
			d.fill(color.RGBA{0x3B, 0x82, 0xF6, 0xff}, pt2{-5, -3.5}, pt2{5, -3.5}, pt2{3.5, 0}, pt2{-3.5, 0})
		})
		d.rect(-4, -4.5, 4, -3.5, color.RGBA{0xA8, 0x6B, 0x3C, 0xff})
	}
	if b := g.ball; b != nil {
		x, y, r := float32(b.x), float32(b.y-4.5*s), float32(4.5*s)
		vector.FillCircle(screen, x, float32(b.y), r*0.8, color.NRGBA{0, 0, 0, 40}, true)
		vector.FillCircle(screen, x, y, r, color.NRGBA{0xE5, 0x3E, 0x3E, 0xff}, true)
		vector.StrokeLine(screen, x-r*float32(math.Cos(b.spin)), y-r*float32(math.Sin(b.spin)), x+r*float32(math.Cos(b.spin)), y+r*float32(math.Sin(b.spin)), float32(1.4*s), white, true)
		vector.StrokeCircle(screen, x, y, r, float32(0.8*s), outline, true)
	}
	if x, y, ok := g.stickyPos(); ok {
		vector.FillRect(screen, float32(x+2*s), float32(y+2*s), float32(40*s), float32(34*s), color.NRGBA{0, 0, 0, 40}, false)
		vector.FillRect(screen, float32(x), float32(y), float32(40*s), float32(34*s), color.NRGBA{0xFF, 0xE9, 0x7D, 0xff}, false)
		vector.FillRect(screen, float32(x+14*s), float32(y-3*s), float32(12*s), float32(6*s), color.NRGBA{0xFF, 0xFF, 0xFF, 0x90}, false) // nastro adesivo
		words := []rune(g.sticky.text)
		g.uiText(screen, string(words[:min(len(words), 9)])+"\n"+string(words[min(len(words), 9):min(len(words), 18)]), x+3*s, y+5*s, 7, color.NRGBA{0x5A, 0x48, 0x10, 0xff})
	}
	for _, f := range g.floats {
		g.uiText(screen, f.text, f.x, f.y, 9, color.NRGBA{f.c.R, f.c.G, f.c.B, uint8(math.Min(255, float64(f.life)*5))})
	}
}

// scarabocchi della lavagna, uno in più per ogni sessione alla lavagna
var boardDoodles = [][]pt2{
	{{-10, -48}, {-4, -48}}, {{-10, -45}, {-2, -45}}, {{-10, -42}, {-6, -42}},
	{{2, -49}, {9, -49}, {9, -44}, {2, -44}, {2, -49}}, {{5.5, -44}, {5.5, -40}},
	{{2, -40}, {9, -40}, {9, -36}, {2, -36}, {2, -40}}, {{-9, -38}, {-3, -34}},
	{{-3, -34}, {-5, -34}, {-3, -34}, {-3, -36}}, {{-10, -33}, {-1, -33}},
	{{10, -33}, {11, -32}, {10, -31}}, {{-8, -50}, {-6, -51}, {-4, -50}}, {{4, -33}, {8, -33}},
}

// drawPlant: più foglie e più alta se cresce, marrone e piegata se ha sete.
func (g *Game) drawPlant(d drawer) {
	pl := g.st.Plant
	leaf := color.RGBA{0x3E, 0x8E, 0x5A, 0xff}
	droop := 0.0
	if pl.Water < 0.15 {
		leaf, droop = color.RGBA{0x9C, 0x7A, 0x3C, 0xff}, 0.5
	}
	n := 3 + int(pl.Growth*2)
	h := 8 + pl.Growth*4
	two(d, func(d drawer) {
		d.fill(color.RGBA{0xB8, 0x5C, 0x38, 0xff}, pt2{-5, -9}, pt2{5, -9}, pt2{4, 0}, pt2{-4, 0})
		for i := 0; i < n; i++ {
			a := -1 + 2*float64(i)/float64(n-1)
			a += math.Copysign(droop, a)
			d.poly(2, leaf, pt2{0, -9}, pt2{h * math.Sin(a), -9 - h*math.Cos(a)})
		}
	})
}

func (g *Game) drawBoard(d drawer) {
	for i, ln := range boardDoodles[:min(g.st.BoardMarks, len(boardDoodles))] {
		c := []color.RGBA{ledRed, {0x3B, 0x82, 0xF6, 0xff}, {0x2E, 0x2E, 0x33, 0xff}}[i%3]
		d.poly(0.7, c, ln...)
	}
}
