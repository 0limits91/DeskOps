package main

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// extra: riunioni, incidenti da spegnere, feste, sogni, diario e guardaroba.
type extra struct {
	meeting   bool       // microfono o webcam in uso: sta zitto
	inc       *incident  // incidente in corso (mini-gioco)
	cal       []calEvent // riunioni del calendario nelle prossime 24 ore
	dreamNext int
	hotUntil  int // CPU sotto sforzo: suda
	cpuWarm   int
}

type flame struct {
	x, y float64
	out  int // tick in cui è stata spenta (0 = accesa)
}

type incident struct {
	from, until int
	fires       []flame
}

// dayLog: il diario di una giornata.
type dayLog struct {
	Day                                         string
	Seconds, Coffees, Visits, Breaks, Incidents int
	Pomos, Commits, Green, Red, Meetings        int // per il riepilogo del venerdì
	Events                                      []string
}

// event: annota un fatto della giornata (per il diario e per i sogni).
func (st *stats) event(e string) {
	if !slices.Contains(st.Today.Events, e) && len(st.Today.Events) < 12 {
		st.Today.Events = append(st.Today.Events, e)
	}
}

// rollLog: a giorno nuovo il diario di ieri passa nella settimana (ultimi 7 giorni).
func (st *stats) rollLog(today string) {
	if st.Today.Day != "" && st.Today.Day != today {
		st.Week = append(st.Week, st.Today)
		if len(st.Week) > 7 {
			st.Week = st.Week[len(st.Week)-7:]
		}
	}
	if st.Today.Day != today {
		st.Today = dayLog{Day: today}
	}
}

func hm(sec int) string { return fmt.Sprintf("%d h %02d min", sec/3600, sec%3600/60) }

// diary: il post-it di fine giornata.
func (d dayLog) diary() string {
	t := fmt.Sprintf("Diario di oggi\nLavoro: %s\nCaffè: %d   Visite: %d   Pause: %d", hm(d.Seconds), d.Coffees, d.Visits, d.Breaks)
	if d.Incidents > 0 {
		t += fmt.Sprintf("\nIncidenti risolti: %d", d.Incidents)
	}
	if len(d.Events) > 0 {
		t += "\nMomento top: " + eventName(d.Events[len(d.Events)-1])
	}
	return t
}

// weekSummary: il riepilogo della settimana lavorativa (da lunedì a oggi); "" se non hai lavorato.
func (st *stats) weekSummary(now time.Time) string {
	mon := now.AddDate(0, 0, -(int(now.Weekday())+6)%7).Format("2006-01-02")
	var tot dayLog
	days, best, bestDay := 0, 0, ""
	for _, d := range append(slices.Clone(st.Week), st.Today) {
		if d.Day < mon || d.Day > now.Format("2006-01-02") || d.Seconds < 10*60 {
			continue
		}
		days++
		tot.Seconds += d.Seconds
		tot.Coffees += d.Coffees
		tot.Pomos += d.Pomos
		tot.Commits += d.Commits
		tot.Green += d.Green
		tot.Red += d.Red
		tot.Meetings += d.Meetings
		if d.Seconds > best {
			best, bestDay = d.Seconds, d.Day
		}
	}
	if days == 0 {
		return ""
	}
	t := fmt.Sprintf("La tua settimana\nLavoro: %s in %d giorni\nPomodori: %d   Commit: %d   Riunioni: %d",
		hm(tot.Seconds), days, tot.Pomos, tot.Commits, tot.Meetings)
	if tot.Green+tot.Red > 0 {
		t += fmt.Sprintf("\nBuild: %d verdi, %d rosse", tot.Green, tot.Red)
	}
	if tm, err := time.Parse("2006-01-02", bestDay); err == nil && days > 1 {
		t += fmt.Sprintf("\nGiorno più lungo: %s (%s)", weekdayShort[tm.Weekday()], hm(best))
	}
	return t + fmt.Sprintf("\nCaffè: %d. Buon fine settimana!", tot.Coffees)
}

// weekText: la settimana per il pannello delle statistiche.
func (st *stats) weekText() string {
	if len(st.Week) == 0 {
		return ""
	}
	t := "\n\nUltimi giorni"
	for _, d := range st.Week {
		day := d.Day
		if tm, err := time.Parse("2006-01-02", d.Day); err == nil {
			day = weekdayShort[tm.Weekday()] + " " + tm.Format("02/01")
		}
		t += fmt.Sprintf("\n%s  %s  caffè %d  visite %d", day, hm(d.Seconds), d.Coffees, d.Visits)
	}
	return t
}

var weekdayShort = []string{"dom", "lun", "mar", "mer", "gio", "ven", "sab"}

func eventName(e string) string {
	k, v, _ := strings.Cut(e, ":")
	switch k {
	case "visita":
		return "la visita di " + v
	case "obiettivo":
		return "l'obiettivo " + v
	}
	return map[string]string{"pallina": "la partita a pallina", "caffè": "il caffè rovesciato", "incidente": "l'incidente spento",
		"gatto": "la pappa del gatto", "inciampo": "l'inciampo nel cavo", "riunione": "la riunione"}[k]
}

// dreamLine: cosa sogna, a partire da quello che è successo oggi.
func dreamLine(e string) string {
	k, v, _ := strings.Cut(e, ":")
	switch k {
	case "visita":
		return "Zzz... " + v + "... un'altra stima... no..."
	case "obiettivo":
		return "Zzz... e il premio " + v + " va a... me!"
	case "pallina":
		return "Zzz... la pallina... GOL!"
	case "caffè":
		return "Zzz... un mare di caffè... e io senza tazza..."
	case "incidente":
		return "Zzz... brucia tutto... ah no, è un sogno."
	case "gatto":
		return "Zzz... croccantini per tutti i gatti del mondo..."
	case "inciampo":
		return "Zzz... quel cavo... ti trovo io..."
	case "riunione":
		return "Zzz... sei muto... togli il muto..."
	}
	return "Zzz... YAML... YAML infinito..."
}

// holiday: addobbo dell'angolo ufficio e auguri del giorno.
const (
	decoNone = iota
	decoTree
	decoPumpkin
	decoFan
)

func holiday(now time.Time) (deco int, greet string) {
	m, d := now.Month(), now.Day()
	switch {
	case (m == time.December && d >= 8) || (m == time.January && d <= 6):
		deco = decoTree
	case (m == time.October && d >= 24) || (m == time.November && d == 1):
		deco = decoPumpkin
	case m == time.July || m == time.August:
		deco = decoFan
	}
	switch {
	case m == time.December && d == 25:
		greet = "Buon Natale! Oggi niente deploy, solo panettone."
	case m == time.January && d == 1:
		greet = "Buon anno! Che sia un anno senza incidenti."
	case m == time.October && d == 31:
		greet = "Dolcetto o scherzetto? Lo scherzetto è un bug in produzione."
	case m == time.August && d == 15:
		greet = "Buon Ferragosto! Chi è di reperibilità oggi? Ah, io."
	case m == time.February && d == 14:
		greet = "Buon San Valentino! Ti voglio bene quasi quanto ai log puliti."
	case m == time.December && d == 31:
		greet = "Ultimo giorno dell'anno: stanotte fuochi d'artificio!"
	}
	return
}

// guardaroba: vestiti sbloccati con gli obiettivi.
var wardrobe = []struct{ name, needs string }{
	{"Felpa rossa del team", "Pipeline verde"},
	{"Cuffie in testa", "Sempre connesso"},
	{"Occhiali da sole", "Maratoneta"},
	{"Cappellino", "Caffeinomane"},
	{"Casco da pompiere", "Reperibile"},
}

func (st *stats) wearing(name string) bool { return slices.Contains(st.Outfit, name) }

// dress applica i vestiti scelti (e l'impermeabile se piove).
func (g *Game) dress(lk look, ps *pose) look {
	st := g.st
	if st.wearing("Felpa rossa del team") {
		lk.hoodie, lk.hoodieD = color.RGBA{0xC0, 0x2F, 0x2F, 0xff}, color.RGBA{0x96, 0x22, 0x22, 0xff}
	}
	if g.wear.umbrella { // impermeabile giallo
		lk.hoodie, lk.hoodieD = color.RGBA{0xF2, 0xC2, 0x1B, 0xff}, color.RGBA{0xC9, 0x9C, 0x0E, 0xff}
	}
	if ps == nil {
		return lk
	}
	ps.headset = ps.headset || st.wearing("Cuffie in testa")
	ps.w.shades = ps.w.shades || st.wearing("Occhiali da sole")
	if ps.w.hat == hatNone || ps.w.hat == hatCap || ps.w.hat == hatBeanie {
		switch {
		case st.wearing("Casco da pompiere"):
			ps.w.hat = hatHelmet
		case st.wearing("Cappellino"):
			ps.w.hat = hatCap
		}
	}
	return lk
}

// wardrobeMenu: un sotto-menu con i vestiti sbloccati, da mettere e togliere.
func (g *Game) wardrobeMenu(x, y float64) {
	st, p := g.st, g.pet
	var items []menuItem
	for _, w := range wardrobe {
		name := w.name
		if !st.has(w.needs) { // ancora bloccato: si vede in grigio con l'obiettivo che lo sblocca
			items = append(items, menuItem{label: name + " (sblocca: " + achievementDesc(w.needs) + ")", off: true, check: 1})
			continue
		}
		c := 1
		if st.wearing(name) {
			c = 2
		}
		items = append(items, menuItem{label: name, check: c, do: func() {
			if i := slices.Index(st.Outfit, name); i >= 0 {
				st.Outfit = slices.Delete(st.Outfit, i, i+1)
			} else {
				st.Outfit = append(st.Outfit, name)
				g.say(p, pick(p, "Come sto?", "Elegantissimo.", "Nuovo look, nuovo deploy!"), 120)
			}
			st.save()
			g.wardrobeMenu(x, y) // resta aperto per provare altri capi
		}})
	}
	g.subMenu(x, y, items)
}

// achievementDesc: cosa serve per un obiettivo ("10 deploy riusciti").
func achievementDesc(name string) string {
	for _, a := range achievements {
		if a.name == name {
			return a.desc
		}
	}
	return name
}

// startIncident: fiamme su finestre e pavimento, hai 20 secondi per cliccarle tutte.
func (g *Game) startIncident() bool {
	p, w, s := g.pet, &g.world, g.world.S
	if g.inc != nil || g.meeting || p.Away || !p.Free() {
		return false
	}
	inc := &incident{from: g.tick, until: g.tick + 60*20}
	for i, r := range w.Wins {
		if len(inc.fires) >= 3 {
			break
		}
		x := r.L + (r.R-r.L)*(0.2+0.6*p.rng.Float64())
		if !r.Occluder && r.R-r.L > 100*s && r.T > 40*s && !w.covered(i, x, r.T-2) {
			inc.fires = append(inc.fires, flame{x: x, y: r.T})
		}
	}
	for len(inc.fires) < 5 {
		x := p.X + (p.rng.Float64()*2-1)*500*s
		y, l, r := w.floor(x)
		inc.fires = append(inc.fires, flame{x: clamp(x, l+20*s, r-20*s), y: y})
	}
	g.inc = inc
	p.StartAct(actFire, 60*20)
	g.say(p, "ALLARME! Incidente in produzione! Clicca le fiamme, presto!", 200)
	return true
}

func (g *Game) incHit(cx, cy float64) int {
	if g.inc == nil {
		return -1
	}
	s := g.world.S
	for i, f := range g.inc.fires {
		if f.out == 0 && math.Abs(cx-f.x) < 11*s && cy > f.y-26*s && cy < f.y+3*s {
			return i
		}
	}
	return -1
}

func (g *Game) putOut(i int) {
	f, s := &g.inc.fires[i], g.world.S
	f.out = g.tick + 1
	for k := 0; k < 8; k++ { // vapore
		g.parts = append(g.parts, particle{x: f.x + float64(k-4)*1.5*s, y: f.y - 10*s, vx: float64(k-4) * 0.15 * s, vy: -0.8 * s,
			life: 50, r0: 2 * s, r1: 5 * s, c: color.RGBA{0xE0, 0xE4, 0xEA, 0x90}})
	}
}

func (g *Game) updateIncident() {
	inc, p, st := g.inc, g.pet, g.st
	if inc == nil {
		return
	}
	left := 0
	for _, f := range inc.fires {
		if f.out == 0 {
			left++
		}
	}
	switch {
	case left == 0:
		secs := float64(g.tick-inc.from) / 60
		st.Incidents++
		st.Today.Incidents++
		st.event("incidente")
		if st.IncBest == 0 || secs < st.IncBest {
			st.IncBest = secs
		}
		p.EndAct(actFire)
		g.confetti(p.X, p.Y-60*g.world.S)
		g.feel(0.2)
		g.like(0.03)
		g.say(p, fmt.Sprintf("Incidente risolto in %.1f secondi! Post-mortem: era il DNS.", secs), 220)
		g.inc = nil
	case g.tick >= inc.until:
		p.EndAct(actFire)
		g.feel(-0.1)
		g.say(p, "Troppo tardi... apro il post-mortem. Era il DNS, comunque.", 200)
		g.inc = nil
	}
}

func (g *Game) drawIncident(screen *ebiten.Image) {
	inc, s := g.inc, g.world.S
	if inc == nil {
		return
	}
	for i, f := range inc.fires {
		if f.out != 0 {
			continue
		}
		d := drawer{dst: screen, fx: f.x, fy: f.y, s: s, m: 1}
		t := float64(g.tick+i*17) * 0.3
		h := 18 + 4*math.Sin(t)
		two(d, func(d drawer) {
			d.fill(color.RGBA{0xFF, 0x5A, 0x1A, 0xff}, pt2{-7, 0}, pt2{7, 0}, pt2{5 + math.Sin(t*1.3), -h * 0.6}, pt2{math.Sin(t) * 2, -h}, pt2{-5, -h * 0.55})
		})
		d.fill(color.RGBA{0xFF, 0xD8, 0x4A, 0xff}, pt2{-3.5, 0}, pt2{3.5, 0}, pt2{math.Sin(t * 1.7), -h * 0.55})
	}
	left := (inc.until - g.tick) / 60
	fx, fy := g.pet.Feet()
	g.uiText(screen, fmt.Sprintf("Incidente: %d s", left), fx-40*s/zoom, fy-150*s, 14, color.RGBA{0xE0, 0x30, 0x30, 0xff})
}

// drawHoliday: l'addobbo del periodo, accanto all'angolo ufficio.
func (g *Game) drawHoliday(screen *ebiten.Image) {
	deco, _ := holiday(time.Now())
	if deco == decoFan || (deco == decoNone && g.wear.shades && g.wear.hat == hatCap) {
		deco = decoFan // anche quando fa caldo davvero
	} else if deco == decoNone {
		return
	}
	s := g.world.S
	y, l, _ := g.world.floor(-g.ox + 1)
	d := drawer{dst: screen, fx: l + 215*s, fy: y, s: s, m: 1}
	f := float64(g.tick)
	switch deco {
	case decoTree:
		green := color.RGBA{0x2E, 0x8B, 0x4A, 0xff}
		two(d, func(d drawer) {
			d.rect(-2, -6, 2, 0, color.RGBA{0x7A, 0x4A, 0x24, 0xff})
			d.fill(green, pt2{-14, -6}, pt2{14, -6}, pt2{0, -24})
			d.fill(green, pt2{-11, -18}, pt2{11, -18}, pt2{0, -34})
			d.fill(green, pt2{-8, -29}, pt2{8, -29}, pt2{0, -44})
		})
		for i, b := range []pt2{{-7, -10}, {6, -12}, {-4, -22}, {5, -24}, {-2, -33}, {3, -36}} {
			c := []color.RGBA{{0xE0, 0x30, 0x30, 0xff}, ledAmber, {0x3B, 0x82, 0xF6, 0xff}}[(i+int(f/30))%3]
			d.circle(b.x, b.y, 1.5, c)
		}
		d.fill(ledAmber, pt2{-2.5, -44}, pt2{2.5, -44}, pt2{0, -48.5})
	case decoPumpkin:
		or := color.RGBA{0xF0, 0x7A, 0x1A, 0xff}
		two(d, func(d drawer) {
			d.circle(-4, -7, 7, or)
			d.circle(4, -7, 7, or)
			d.circle(0, -7.5, 7.5, or)
			d.rect(-1, -16.5, 1.5, -13.5, color.RGBA{0x3E, 0x6B, 0x2A, 0xff})
		})
		glow := color.RGBA{0xFF, 0xE0, 0x6A, 0xff}
		if !g.night {
			glow = color.RGBA{0x3A, 0x1E, 0x0A, 0xff}
		}
		d.fill(glow, pt2{-5, -10}, pt2{-2, -10}, pt2{-3.5, -12.5})
		d.fill(glow, pt2{2, -10}, pt2{5, -10}, pt2{3.5, -12.5})
		d.fill(glow, pt2{-5, -5}, pt2{5, -5}, pt2{3, -3}, pt2{-3, -3})
	case decoFan:
		two(d, func(d drawer) {
			d.poly(1.4, metalDk, pt2{0, -22}, pt2{0, 0})
			d.rect(-6, -1.5, 6, 0, metalDk)
			d.circle(0, -24, 8, color.RGBA{0xDD, 0xE3, 0xEA, 0xff})
		})
		for k := 0; k < 3; k++ {
			a := f*0.5 + float64(k)*2*math.Pi/3
			d.poly(2.4, color.RGBA{0x7A, 0xA7, 0xD6, 0xff}, pt2{0, -24}, pt2{6.5 * math.Cos(a), -24 + 6.5*math.Sin(a)})
		}
		d.circle(0, -24, 1.4, metalDk)
	}
}

// extraTick: da chiamare a ogni frame dopo vivoTick.
func (g *Game) extraTick() {
	p, st := g.pet, g.st
	g.updateIncident()

	// riunione: microfono o webcam accesi
	if g.tick%60 == 0 {
		m := g.calNow(time.Now()) || g.poll.meet.Load()
		switch {
		case m && !g.meeting:
			g.say(p, "Shh... sei in riunione. Faccio piano.", 150)
			g.meeting = true
			st.event("riunione")
			st.Today.Meetings++
			if now := time.Now(); !st.doneToday("riunione-" + strconv.Itoa(now.Hour())) {
				st.DoneToday = append(st.DoneToday, "riunione-"+strconv.Itoa(now.Hour()))
				st.MeetAt[now.Weekday()][now.Hour()]++
			}
			if p.Free() {
				p.StartAct(actCall, 1<<30)
			}
		case !m && g.meeting:
			g.meeting = false
			p.EndAct(actCall)
			g.say(p, pick(p, "Riunione finita! Com'è andata?", "Finalmente! Poteva essere una mail?", "Libero! Si torna a lavorare."), 160)
		}
	}

	// CPU sotto sforzo per 10 secondi: si sventola e suda (sopra l'85% c'è già l'incendio)
	if g.tick%60 == 0 {
		if u := g.cpu.usage(); u > 0.6 && u <= 0.85 {
			g.cpuWarm++
		} else {
			g.cpuWarm = 0
		}
		if g.cpuWarm >= 10 && g.ready("cpuwarm", 60*60*15) {
			g.hotUntil = g.tick + 60*60
			if p.Free() && p.StartFidget(fidFan, 150) {
				g.say(p, "Che caldo... le ventole del rack girano a mille.", 160)
			}
		}
	}

	if g.tick%60 != 0 {
		return
	}
	now := time.Now()
	// sogni: mentre dorme gli tornano in mente le cose di oggi
	if p.St == idle && p.Act == actSleep && g.tick >= g.dreamNext {
		g.dreamNext = g.tick + 60*45
		ev := ""
		if n := len(st.Today.Events); n > 0 {
			ev = st.Today.Events[p.rng.Intn(n)]
		}
		g.say(p, dreamLine(ev), 220)
	}
	if g.meeting || p.Away || !p.Free() {
		return
	}
	// auguri delle feste
	if _, greet := holiday(now); greet != "" && !st.doneToday("auguri") {
		st.DoneToday = append(st.DoneToday, "auguri")
		g.say(p, greet, 260)
		return
	}
	// venerdì pomeriggio: il riepilogo della settimana, al posto del diario
	if now.Weekday() == time.Friday && now.Hour() >= 17 && st.Today.Seconds > 30*60 && !st.doneToday("settimana") {
		if t := st.weekSummary(now); t != "" {
			st.DoneToday = append(st.DoneToday, "settimana", "diario")
			g.note(p, t, 60*40)
		}
	}
	// diario di fine giornata
	if now.Hour() >= 18 && st.Today.Seconds > 30*60 && !st.doneToday("diario") {
		st.DoneToday = append(st.DoneToday, "diario")
		g.note(p, st.Today.diary(), 60*25)
		return
	}
	// incidente a sorpresa, solo se ci sei
	if g.set.Incidents && now.Hour() >= 9 && now.Hour() < 19 && !g.focusing() && idleSeconds() < 30 && p.rng.Intn(1800) == 0 && g.ready("incident", 60*60*50) {
		g.startIncident()
	}
}
