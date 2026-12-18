package main

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"strings"
	"time"
)

// needs: bisogni che salgono col tempo (0 soddisfatto, 1 urgente); li sceglie lui come soddisfarli.
type needs struct {
	Hunger, Thirst, Bored, Sleepy float64
}

// velocità di crescita per secondo di presenza
const (
	hungerRate = 1.0 / (4 * 3600)
	thirstRate = 1.0 / (90 * 60)
	boredRate  = 1.0 / (45 * 60)
	sleepyRate = 1.0 / (3 * 3600)
)

// grow fa salire i bisogni di secs secondi; energia bassa (sera, notte) fa venire sonno più in fretta.
func (n *needs) grow(secs, energy float64) {
	n.Hunger = math.Min(1, n.Hunger+secs*hungerRate)
	n.Thirst = math.Min(1, n.Thirst+secs*thirstRate)
	n.Bored = math.Min(1, n.Bored+secs*boredRate)
	n.Sleepy = math.Min(1, n.Sleepy+secs*sleepyRate*(1.6-energy))
}

// top: il bisogno più forte e il suo valore.
func (n needs) top() (string, float64) {
	name, v := "hunger", n.Hunger
	for _, c := range []struct {
		k string
		v float64
	}{{"thirst", n.Thirst}, {"bored", n.Bored}, {"sleepy", n.Sleepy}} {
		if c.v > v {
			name, v = c.k, c.v
		}
	}
	return name, v
}

// schedule: appuntamenti fissi della giornata (giorni: bit 0 = domenica ... bit 6 = sabato).
type slot struct {
	key   string
	days  int
	h, m  int
	act   int
	secs  int
	line  string
	needs func(n *needs)
}

const weekdays = 0b0111110

var schedule = []slot{
	{"standup", weekdays, 9, 30, actCall, 25, "Stand-up: ieri ho sistemato la pipeline, oggi automatizzo, nessun blocco.", func(n *needs) { n.Bored *= 0.5 }},
	{"caffe11", weekdays, 11, 0, actCoffee, 15, "Pausa caffè delle undici, sacra.", func(n *needs) { n.Thirst = 0; n.Sleepy *= 0.6 }},
	{"pranzo", 0b1111111, 12, 30, actLunch, 40, "Pausa pranzo! Panino col salame.", func(n *needs) { n.Hunger = 0 }},
	{"riunione", 0b0010100, 15, 0, actCall, 30, "Riunione settimanale... poteva essere una mail.", func(n *needs) { n.Bored = math.Min(1, n.Bored+0.2) }},
	{"merenda", weekdays, 16, 0, actSnack, 12, "Merenda! Una mela al giorno toglie il bug di torno.", func(n *needs) { n.Hunger *= 0.4 }},
}

// due: lo slot è iniziato da meno di mezz'ora (se è occupato prima ci riprova fino ad allora).
func (s slot) due(now time.Time) bool {
	if s.days&(1<<int(now.Weekday())) == 0 {
		return false
	}
	start := time.Date(now.Year(), now.Month(), now.Day(), s.h, s.m, 0, 0, now.Location())
	return !now.Before(start) && now.Sub(start) < 30*time.Minute
}

// angolo ufficio: oggetti che porta un po' alla volta, con i giorni passati insieme.
type cornerItem struct {
	kind, day int
	dx        float64 // distanza dal bordo sinistro del monitor principale, in pixel logici
	name      string
}

const (
	cornerPlant = iota
	cornerBoard
	cornerCoffee
	cornerShelf
)

var cornerItems = []cornerItem{
	{cornerPlant, 1, 40, "una pianta"},
	{cornerBoard, 3, 80, "una lavagna"},
	{cornerCoffee, 5, 130, "la macchinetta del caffè"},
	{cornerShelf, 10, 170, "una libreria"},
}

// nomi dei programmi di cui conta le aperture
var appNames = map[string]string{
	"excel.exe": "Excel", "outlook.exe": "Outlook", "olk.exe": "Outlook", "winword.exe": "Word", "powerpnt.exe": "PowerPoint",
	"chrome.exe": "Chrome", "msedge.exe": "Edge", "firefox.exe": "Firefox", "code.exe": "VS Code", "ms-teams.exe": "Teams",
	"teams.exe": "Teams", "slack.exe": "Slack", "spotify.exe": "Spotify", "notepad.exe": "Blocco note",
}

var ordinals = []string{"", "prima", "seconda", "terza", "quarta", "quinta", "sesta", "settima", "ottava", "nona", "decima"}

// bond: com'è il rapporto con te, in parole.
func bond(a float64) string {
	switch {
	case a >= 0.6:
		return "amici per la pelle"
	case a >= 0.25:
		return "buono"
	case a > -0.25:
		return "neutro"
	case a > -0.6:
		return "freddino"
	}
	return "diffidente"
}

// like cambia l'affetto (salvato): coccole e attenzioni lo alzano, lanci e dispetti lo abbassano.
func (g *Game) like(d float64) { g.st.Affection = clamp(g.st.Affection+d, -1, 1) }

// you: il tuo nome se ti vuole bene e lo conosce, per i saluti.
func (g *Game) you() string {
	if n := strings.TrimSpace(g.set.UserName); n != "" && g.st.Affection >= 0.25 {
		return " " + n
	}
	return ""
}

// npc: stato che non serve salvare.
type npc struct {
	tripT             int
	prevVol           int64
	prevMute, volInit bool
	wasAway           bool
	shakeDue          bool
	lastApp           string
	movie             bool
}

// npcTick: bisogni, programma della giornata, ricordi, inciampi, meteo, volume. Ogni frame.
func (g *Game) npcTick() {
	p, s := g.pet, g.world.S
	n := &g.npc
	if n.tripT > 0 { // inciampato: fermo a terra, poi si rialza imbarazzato
		n.tripT--
		p.Speed = 0
		if n.tripT == 0 && !g.afterTrip() {
			g.say(p, pick(p, "Ops... nessuno ha visto niente.", "Chi ha messo lì quel cavo?!", "Volevo solo controllare il pavimento."), 150)
		}
	}
	if g.tick%60 != 0 {
		return
	}
	now := time.Now()
	st := g.st
	if st.rollDay(now) { // giorno nuovo con l'app aperta: ha "dormito"
		st.Needs.Sleepy = 0
	}
	if st.Days == 0 { // statistiche di prima di questa versione: oggi conta come primo giorno
		st.Days = 1
	}

	// arrivo: se fuori piove o nevica si scrolla di dosso acqua e neve
	if n.wasAway && !p.Away {
		n.shakeDue = g.wear.umbrella || g.wear.snowing
	}
	n.wasAway = p.Away
	if n.shakeDue && p.Free() && !p.enter && p.StartFidget(fidShake, 90) {
		n.shakeDue = false
		g.shakeDrops()
		g.say(p, map[bool]string{true: "Brr, che nevicata là fuori!", false: "Che acquazzone! Sono fradicio."}[g.wear.snowing], 160)
	}
	if g.wear.cold && p.St == walking && p.rng.Intn(240) == 0 && p.StartFidget(fidShiver, 120) && p.rng.Intn(2) == 0 {
		g.say(p, "Brrr... alzate il riscaldamento!", 130)
	}
	if p.Away {
		return
	}

	// bisogni
	st.Needs.grow(1, p.Energy)
	if p.St == idle {
		switch p.Act {
		case actCoffee:
			st.Needs.Thirst = math.Max(0, st.Needs.Thirst-0.02)
			st.Needs.Sleepy = math.Max(0, st.Needs.Sleepy-0.005)
		case actSleep, actHammock:
			st.Needs.Sleepy = math.Max(0, st.Needs.Sleepy-0.01)
		case actDance, actWatch, actBoard, actRead, actWater:
			st.Needs.Bored = math.Max(0, st.Needs.Bored-0.01)
		case actLunch, actSnack:
			st.Needs.Hunger = math.Max(0, st.Needs.Hunger-0.03)
		}
	}
	if g.colleague != nil {
		st.Needs.Bored = math.Max(0, st.Needs.Bored-0.02)
	}

	// programma della giornata: ha la precedenza sui bisogni
	for _, sl := range schedule {
		if sl.due(now) && !st.doneToday(sl.key) && p.Free() && p.On == 0 && g.colleague == nil && !n.movie {
			if sl.act == actCoffee && g.cornerHas(cornerCoffee) {
				p.WalkTo(g.cornerPos(cornerCoffee)-14*s, actCoffee, sl.secs*60, 1)
			} else {
				p.StartAct(sl.act, sl.secs*60)
			}
			st.DoneToday = append(st.DoneToday, sl.key)
			sl.needs(&st.Needs)
			g.say(p, sl.line, 220)
			break
		}
	}
	if now.Weekday() == time.Monday && now.Hour() == 9 && !st.doneToday("lunedi") && p.Free() {
		st.DoneToday = append(st.DoneToday, "lunedi")
		g.say(p, "Lunedì... serve un caffè doppio.", 180)
	}

	// bisogni: quando uno diventa forte decide da solo cosa fare
	if k, v := st.Needs.top(); v > 0.75 && p.Free() && !n.movie && g.ready("need", 60*90) {
		g.satisfy(k)
	}

	// angolo ufficio: oggetti nuovi con i giorni passati insieme, e ogni tanto ci va
	for _, it := range cornerItems {
		if st.Days >= it.day && !st.has("angolo:"+it.name) && p.Free() && g.tick > 60*30 { // dopo il saluto
			st.Done = append(st.Done, "angolo:"+it.name)
			g.say(p, "Ho portato "+it.name+" per il nostro angolo!", 200)
			g.confetti(g.cornerPos(it.kind), p.Y-40*s)
			break
		}
	}

	// ricordi: quante volte apri lo stesso programma, fino a che ora lavori
	if fg := foregroundWindow(); fg != 0 {
		exe := strings.ToLower(processName(fg))
		if name, ok := appNames[exe]; ok && exe != n.lastApp {
			if st.Apps == nil {
				st.Apps = map[string]int{}
			}
			st.Apps[name]++
			c := st.Apps[name]
			part := map[bool]string{true: "stamattina", false: "oggi"}[now.Hour() < 13]
			if (c == 3 || c == 10) && p.Free() && g.ready("apps", 60*60*20) {
				g.say(p, fmt.Sprintf("È la %s volta che torni su %s %s.", ordinals[c], name, part), 180)
			}
		}
		if exe != "" {
			n.lastApp = exe
		}
	}
	if idleSeconds() < 60 {
		st.noteLate(now)
	}
	// la mattina, alla prima attività dopo le 6 (non a mezzanotte): ricordo della sera prima o del weekend
	if h := now.Hour(); h >= 6 && h < 12 && g.tick > 60*20 && idleSeconds() < 60 && p.Free() && !st.doneToday("mattino") {
		st.DoneToday = append(st.DoneToday, "mattino")
		if line := st.morningLine(now, g.you()); line != "" {
			g.say(p, line, 220)
		}
	}

	// inciampa ogni tanto mentre cammina sul pavimento
	if p.St == walking && p.On == 0 && !p.Carry && p.Speed > 0.6*s && p.rng.Intn(500) == 0 && g.ready("trip", 60*60*15) {
		n.tripT = 75
		g.feel(-0.05)
		g.tripChain()
	}

	// volume: se lo alzi troppo si tappa le orecchie, se togli l'audio fa "shh"
	vol, mute := audioState()
	if vol >= 0 {
		if n.volInit {
			switch {
			case mute && !n.prevMute && p.StartFidget(fidShh, 100):
				g.say(p, "Shh... finalmente un po' di silenzio.", 130)
			case !mute && vol >= 80 && n.prevVol < 80 && p.StartFidget(fidEars, 150):
				g.say(p, "Troppo forte! Le mie orecchie!", 140)
			}
		}
		n.prevVol, n.prevMute, n.volInit = vol, mute, true
	}

	// diffidente: se il cursore gli arriva addosso si scansa
	if st.Affection < -0.4 && p.Free() && math.Hypot(g.cx-p.X, g.cy-(p.Y-30*s)) < 70*s && g.ready("wary", 60*40) {
		p.RunTo(p.X - math.Copysign(160*s, g.cx-p.X))
		g.say(p, pick(p, "Stai lontano col mouse...", "Non mi fido di quel cursore.", "L'ultima volta mi hai lanciato!"), 140)
	}
	if st.Affection >= 0.6 && p.Free() && g.tick%(60*60*25) == 0 {
		if name := strings.TrimSpace(g.you()); name != "" {
			g.say(p, "Mi piace lavorare con te, "+name+".", 160)
		} else {
			g.say(p, "Mi piace lavorare con te.", 160)
		}
	}
}

// pick sceglie una frase a caso tra quelle che non ha detto di recente.
func pick(p *Pet, s ...string) string {
	fresh := make([]string, 0, len(s))
	for _, x := range s {
		if !slices.Contains(p.said, x) {
			fresh = append(fresh, x)
		}
	}
	if len(fresh) == 0 {
		fresh = s
	}
	x := fresh[p.rng.Intn(len(fresh))]
	p.said = append(p.said, x)
	if len(p.said) > 40 {
		p.said = p.said[1:]
	}
	return x
}

// satisfy: fa qualcosa per il bisogno più forte.
func (g *Game) satisfy(k string) {
	p, s := g.pet, g.world.S
	n := &g.st.Needs
	switch k {
	case "hunger":
		if p.StartAct(actSnack, 60*12) {
			n.Hunger *= 0.5
			g.say(p, "Che fame... spuntino!", 140)
		}
	case "thirst":
		if g.cornerHas(cornerCoffee) && p.On == 0 {
			p.WalkTo(g.cornerPos(cornerCoffee)-14*s, actCoffee, 60*12, 1)
		} else {
			p.StartAct(actCoffee, 60*12)
		}
		n.Thirst = 0
		g.say(p, "Ho la gola secca: caffè!", 140)
	case "bored":
		switch {
		case g.cornerHas(cornerBoard) && p.On == 0 && p.rng.Intn(2) == 0:
			p.WalkTo(g.cornerPos(cornerBoard)-16*s, actBoard, 60*15, 1)
			g.say(p, "Disegno l'architettura nuova sulla lavagna.", 160)
		case g.cornerHas(cornerShelf) && p.On == 0 && p.rng.Intn(2) == 0:
			p.WalkTo(g.cornerPos(cornerShelf)-14*s, actRead, 60*15, 1)
			g.say(p, "Un capitolo di \"Site Reliability Engineering\".", 160)
		case g.cornerHas(cornerPlant) && p.On == 0 && p.rng.Intn(2) == 0:
			p.WalkTo(g.cornerPos(cornerPlant)+14*s, actWater, 60*8, -1)
			g.say(p, "Annaffio la pianta. Anche lei ha bisogno di uptime.", 160)
		default:
			p.StartAct(actDance, 60*8)
			g.say(p, "Che noia... un balletto!", 140)
		}
		n.Bored = 0
	case "sleepy":
		if p.StartAct(actSleep, 60*20) {
			n.Sleepy = 0.3
			g.say(p, "Un pisolino veloce... cinque minuti.", 140)
		}
	}
}

// noteLate registra fino a che ora lavori la sera; dopo mezzanotte conta ancora come la serata di ieri.
func (st *stats) noteLate(now time.Time) {
	day, h := now, now.Hour()
	switch {
	case h >= 21:
	case h < 4:
		day, h = now.AddDate(0, 0, -1), h+24
	default:
		return
	}
	if d := day.Format("2006-01-02"); d != st.LateDay {
		st.LateByDay[day.Weekday()]++
		st.LateDay = d
	}
	st.LateHour = h
}

// morningLine: la frase del mattino ("" se non c'è niente da dire).
func (st *stats) morningLine(now time.Time, you string) string {
	if st.LateDay == now.AddDate(0, 0, -1).Format("2006-01-02") && st.LateHour >= 21 {
		until := fmt.Sprintf("alle %d", st.LateHour)
		switch st.LateHour {
		case 24:
			until = "a mezzanotte"
		case 25:
			until = "all'una"
		case 26, 27:
			until = fmt.Sprintf("alle %d di notte", st.LateHour-24)
		}
		return "Ieri hai lavorato fino " + until + ", oggi riposati un po'."
	}
	if now.Weekday() == time.Monday {
		return "Buongiorno" + you + "! Com'è andato il weekend?"
	}
	return ""
}

// memoryLine: saluto all'avvio per chi gli vuole bene ("" se non c'è niente da dire).
func (st *stats) memoryLine(now time.Time, you string) string {
	if you != "" {
		return "Ciao" + you + "! Pronto per un'altra giornata?"
	}
	return ""
}

func (st *stats) doneToday(k string) bool {
	for _, d := range st.DoneToday {
		if d == k {
			return true
		}
	}
	return false
}

// cornerBase: bordo sinistro del pavimento del monitor principale.
func (g *Game) cornerPos(kind int) float64 {
	_, l, _ := g.world.floor(-g.ox + 1)
	for _, it := range cornerItems {
		if it.kind == kind {
			return l + it.dx*g.world.S
		}
	}
	return l
}

func (g *Game) cornerHas(kind int) bool {
	for _, it := range cornerItems {
		if it.kind == kind {
			return g.st.has("angolo:" + it.name)
		}
	}
	return false
}

// shakeDrops: gocce o fiocchi che volano via quando si scrolla.
func (g *Game) shakeDrops() {
	p, s := g.pet, g.world.S
	c := color.RGBA{0x7F, 0xA8, 0xD9, 0xff}
	if g.wear.snowing {
		c = color.RGBA{0xFF, 0xFF, 0xFF, 0xff}
	}
	for i := 0; i < 26; i++ {
		a := -math.Pi/2 + (p.rng.Float64()-0.5)*2.6
		v := (1.5 + p.rng.Float64()*2.5) * s
		g.parts = append(g.parts, particle{x: p.X, y: p.Y - (20+p.rng.Float64()*35)*s, vx: math.Cos(a) * v, vy: math.Sin(a) * v,
			ay: 0.12 * s, life: 40 + p.rng.Intn(20), r0: 1.4 * s, r1: 1 * s, c: c})
	}
}

// movieMode: con un video a schermo intero va nell'angolo in basso a sinistra e lo guarda coi popcorn.
func (g *Game) movieMode(on bool) {
	p, s := g.pet, g.world.S
	if !on {
		if g.movie {
			p.EndAct(actWatch)
		}
		g.movie = false
		return
	}
	first := !g.movie
	g.movie = true
	if (p.St == idle && p.Act == actWatch) || !p.Free() || p.goal {
		return
	}
	_, l, _ := g.world.floor(p.X)
	x := l + 45*s
	p.setGoal(x, actWatch, 1<<30, true, true)
	if p.On != 0 {
		p.Dir = math.Copysign(1, x-p.X)
		p.Drop()
	} else {
		p.walk()
	}
	if first {
		g.say(p, "Film a tutto schermo? Prendo i popcorn e mi metto nell'angolo.", 170)
	}
}
