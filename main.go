// DeskOps: un DevOps che vive sopra le finestre. Si arrampica con scala e rampino, vola col jetpack,
// "hackera" le finestre appena aperte e reagisce a quello che succede sul PC.
// Trascinalo o lancialo col mouse, cliccalo per una battuta, clic destro o doppio clic per il menu.
// Icona nella barra di sistema per pausa, opzioni e uscita (anche dal menu del personaggio).
package main

import (
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
	"time"

	"fyne.io/systray"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type particle struct {
	x, y, vx, vy float64
	age, life    int
	r0, r1       float64 // raggio iniziale e finale
	c            color.RGBA
	ay           float64 // gravità (coriandoli)
	box          bool    // disegnato come rettangolino
}

type Game struct {
	world   World
	pet     *Pet
	cur     *Pet // personaggio che si sta disegnando
	look    look
	spark   *ebiten.Image
	shadow  *ebiten.Image
	texts   map[string]*ebiten.Image
	parts   []particle
	bubbles []bubble
	menu    *menu
	h       float64 // altezza dell'area di disegno in pixel fisici
	tick    int
	set     settings
	snd     *sounds
	cmds    chan string

	hwnd            uintptr
	ox, oy          float64 // origine dello schermo virtuale (tutti i monitor)
	vx, vy, vw, vh  int
	hidden, paused  bool
	dnd             bool // un'app è a schermo intero
	prevLB, press   bool
	prevRB          bool
	pressX, pressY  float64
	lastClick       int
	grab            float64 // distanza piedi-cursore durante il trascinamento
	pass            bool    // stato attuale del mouse passthrough
	cx, cy          float64 // cursore
	mvx, mvy, dvx   float64 // velocità del cursore (per lanci e pendolo)
	seen            map[uintptr]bool
	pending         uintptr // finestra nuova da hackerare appena è libero
	fg, appFg       uintptr // finestra in primo piano e ultima finestra applicativa attiva
	cpu             cpuMeter
	cpuHot          int
	offline, lowBat bool
	onBatt          bool // a batteria: disegna più piano
	gone            bool // nascosto: finestra invisibile per Windows, così Ebiten non la presenta
	frame           int  // fotogrammi disegnati o saltati, per drawEvery
	keys            keySampler
	keyTicks        []int
	lastHour        int
	colleague       *Pet
	visitor         visitor
	colTrip         int
	colPhase        int
	colNext         int
	lastRes         int
	cool            map[string]int // tick prima del quale un evento non si ripete
	hackGranted     bool
	guideOn         bool
	form            *form    // impostazioni aperte
	myLook          look     // aspetto scelto nelle impostazioni
	restart         bool     // riavviare all'uscita (aggiornamento installato)
	quit            bool     // "Esci" dal menu del personaggio
	upd             []string // aggiornamento disponibile: tag, url dell'eseguibile, url del .sha256
	undo            *toast   // avviso "Annulla" dopo una cancellazione
	lastPoke        int      // tick del tuo ultimo clic: durante il pomodoro risponde solo a te
	welcome         bool     // primo avvio: dopo la guida chiede nome e città
	warns           []string // avvisi da dire appena è libero (scorciatoie occupate, salvataggio fallito)
	repass          int      // tick in cui riapplicare il passthrough (dopo un cambio di stile della finestra)
	buddy           *Pet     // secondo collega che a volte arriva insieme al primo
	buddyV          visitor
	colScript       []line // battute della visita in corso
	colIdx          int
	colLines        []string // il dialogo scelto per la visita
	holiday         string   // collega in ferie oggi (ha mandato la cartolina)
	holidayDay      string
	colCake         bool // compleanno del collega: porta la torta
	colLunch        bool // pranzo di gruppo del venerdì
	life
	npc
	vivo
	alive
	extra
	mindState
	snap *snapper // modalità snapshot per il README (DESKOPS_SNAP)
	tools
}

const zoom = 1.25 // dimensione del personaggio rispetto alla scala DPI

func (g *Game) ready(key string, frames int) bool {
	if g.tick < g.cool[key] {
		return false
	}
	g.cool[key] = g.tick + frames
	return true
}

func (g *Game) Update() error {
	if g.quit {
		return ebiten.Termination
	}
	for len(g.cmds) > 0 {
		if g.command(<-g.cmds) {
			return ebiten.Termination
		}
	}
	if g.world.W == 0 {
		return nil // Layout non ancora chiamato
	}
	if g.tick == 0 {
		g.start()
	}
	g.tick++
	g.snapTick()
	g.toolsTick()
	if g.form != nil {
		g.formKeys()
	}
	g.warnTick()
	if g.tick%120 == 0 {
		g.placeOnAllMonitors()
	}
	if g.tick%30 == 0 { // a schermo intero sparisce, tranne per un video: lì si siede a guardarlo coi popcorn
		busy, cat := fullscreenBusy(), ""
		if fg := foregroundWindow(); busy && fg != 0 {
			cat = appCategory(processName(fg), windowTitle(fg))
		}
		g.movieMode(busy && cat == "video")
		g.dnd = busy && !g.movie
	}
	// anche vuota, la finestra visibile viene presentata a ogni fotogramma; invisibile, Ebiten salta la presentazione
	if gone := g.hidden || g.dnd; gone != g.gone && g.hwnd != 0 {
		g.gone = gone
		showWindow(g.hwnd, !gone)
	}
	if g.hidden || g.paused || g.dnd {
		g.setPass(true)
		if g.snd != nil {
			g.snd.jetOn(false)
		}
		return nil
	}
	if g.tick%3 == 0 {
		g.refreshWindows()
	}
	g.handleMouse()
	g.sensors()
	g.lifeTick()
	g.aliveTick()
	g.npcTick()
	g.vivoTick()
	g.extraTick()
	g.mindTick()
	p := g.pet
	if g.set.Hack && g.pending != 0 && p.StartHack(g.pending, &g.world) {
		g.pending = 0
		g.hackGranted = false
		g.say(p, "Mi connetto...", 120)
	}
	p.Update(&g.world)
	g.updateColleague()
	g.events()
	g.updateParticles()
	return nil
}

// start: primo frame, quando la finestra esiste già.
func (g *Game) start() {
	g.hwnd = findWindow(appName)
	setActivatable(g.hwnd, false) // i clic sul personaggio non devono rubare il focus all'app in uso
	g.repass = 30
	g.placeOnAllMonitors()
	g.refreshWindows()
	icon := ebiten.NewImage(32, 32)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	k := 32 / float64(g.spark.Bounds().Dx())
	op.GeoM.Scale(k, k)
	icon.DrawImage(g.spark, op)
	rgba := image.NewRGBA(image.Rect(0, 0, 32, 32))
	icon.ReadPixels(rgba.Pix)
	startTray(ico(rgba), g.set, g.cmds)
	g.startLife()
	startSnap(g)
	if t := g.st.LastTouch; !t.IsZero() {
		g.absentDays = int(time.Since(t).Hours() / 24)
	}
	g.startAlive()
	g.poll.svc.set(g.set.Services)
	updateRepo.Store(g.set.UpdateRepo)
	startUpdater(g.cmds)
	forge.Store(g.set.forgeCfg())
	gitDir.Store(g.set.GitDir)
	calSource.Store(g.set.Calendar)
	startCalendar(g.cmds)
	startCI(g.cmds)
	startCommits(g.cmds)
	startHotkey(g.cmds, g.hwnd)
	startAudioWatch()
	if !g.set.Guide && g.snap == nil { // al primo avvio mostra cosa sa fare, poi chiede due cose su di te
		g.guideOn, g.welcome, g.set.Guide = true, true, true
		g.set.save()
	}
	if g.set.Sound {
		g.snd = newSounds()
	}
	h := time.Now().Hour()
	g.lastHour = h
	if h >= 6 && h < 12 { // al mattino arriva col caffè
		g.pet.Arrive(&g.world, true)
		g.say(g.pet, "Buongiorno! Prima il caffè.", 200)
	}
	g.colNext = g.tick + 60*60*(8+g.pet.rng.Intn(10))
}

// command esegue un comando del menu nella barra di sistema; true per uscire.
func (g *Game) command(c string) bool {
	if !strings.Contains(c, ":") { // un clic tuo nel menu della barra: può rispondere anche se è concentrato
		g.lastPoke = g.tick
	}
	if name, on, ok := strings.Cut(c, "-o"); ok && (on == "n" || on == "ff") {
		if b := g.set.flags()[name]; b != nil { // interruttore di Privacy e disturbo dalla barra
			*b = on == "n"
			syncTray(name, *b) // può arrivare anche dalla chat
			g.set.save()
			g.syncFlags()
			return false
		}
	}
	switch c {
	case "quit":
		return true
	case "show-on", "show-off":
		g.hidden = c == "show-off"
	case "toggle": // Ctrl+Alt+D
		g.hidden = !g.hidden
		syncTray("show", !g.hidden)
	case "pause-on", "pause-off":
		g.paused = c == "pause-on"
	case "presence-on", "presence-off":
		g.set.JigglePresence = c == "presence-on"
		g.set.save()
	case "pomo-on", "pomo-off":
		if c == "pomo-on" {
			g.pomoStart()
		} else {
			g.pomoStop()
		}
	case "settings":
		g.openSettings()
	case "install":
		g.installUpdate()
	case "memo":
		g.openMemo()
	case "hack-on", "hack-off":
		g.set.Hack = c == "hack-on"
		g.set.save()
	case "sound-on", "sound-off":
		g.set.Sound = c == "sound-on"
		if g.set.Sound && g.snd == nil {
			g.snd = newSounds()
		}
		g.set.save()
	case "guide":
		g.hidden, g.guideOn = false, true
	case "cat-on", "cat-off":
		g.set.Cat = c == "cat-on"
		g.set.save()
	case "push-on", "push-off":
		g.set.Push = c == "push-on"
		g.set.save()
		g.syncFlags()
	case "stats":
		g.hidden, g.statsUntil = false, g.tick+60*30
	case "call":
		g.touch()
		g.hidden, g.paused = false, false
		syncTray("show", true)
		syncTray("pause", false)
		if g.pet.Away || g.pet.Exit {
			g.pet.Arrive(&g.world, false)
		} else {
			g.pet.Wave = 70
		}
		g.like(0.03)
		g.say(g.pet, Tf("Eccomi%s!", g.you()), 120)
	default:
		switch {
		case strings.HasPrefix(c, "clip:"): // esito degli strumenti sugli appunti (Ctrl+Alt+J)
			g.hidden = false
			g.say(g.pet, c[5:], 300)
		case strings.HasPrefix(c, "jig:"):
			g.jigStart(c[4:])
		case strings.HasPrefix(c, "update:"): // c'è una versione nuova: la propone, la installi tu dal menu
			if f := strings.Split(c[7:], "\n"); len(f) == 3 {
				g.upd = f
				traySet("update", f[0])
				g.say(g.pet, Tf("È uscito %s %s! Clic destro su di me (o sull'icona nella barra) → Installa aggiornamento.", appName, f[0]), 300)
			}
		case strings.HasPrefix(c, "cal:"):
			g.calCmd(c[4:])
		case strings.HasPrefix(c, "review:"):
			if title, repo, ok := strings.Cut(c[7:], "\n"); ok {
				g.note(g.pet, Tf("Ti chiedono una review su %s: «%s».", repo, title), 60*20)
			}
		case strings.HasPrefix(c, "ci:"):
			g.ciResult(strings.Split(c[3:], "\n"))
		case strings.HasPrefix(c, "commit:"):
			g.st.event("commit")
			g.st.Today.Commits++
			g.say(g.pet, commitLine(g.pet, c[7:], time.Now()), 220)
		case strings.HasPrefix(c, "chat:"):
			g.lastPoke = g.tick
			g.say(g.pet, c[5:], 60*20)
		case strings.HasPrefix(c, "ai:"):
			g.lastPoke = g.tick
			g.aiCmd(c[3:])
		case strings.HasPrefix(c, "chatfail:"):
			g.lastPoke = g.tick
			g.say(g.pet, Tf("Non riesco a pensare: %s.", T(c[9:])), 240)
		case strings.HasPrefix(c, "geo:"):
			g.cityFound(strings.Split(c[4:], "\n"))
		case strings.HasPrefix(c, "warn:"): // avvisi da altri thread: li dice quando ha finito di arrivare
			g.warns = append(g.warns, c[5:])
		case strings.HasPrefix(c, "sticky:"):
			g.stickyCmd(c[7:])
		case strings.HasPrefix(c, "updatefail:"):
			g.say(g.pet, Tf("Aggiornamento non riuscito: %s", T(c[11:])), 300)
		case strings.HasPrefix(c, "updated:"): // aggiornamento installato: riavvia con la versione nuova
			g.say(g.pet, Tf("Aggiornato alla %s! Riavvio...", c[8:]), 200)
			g.restart = true
			return true
		}
	}
	return false
}

// placeOnAllMonitors allarga la finestra trasparente su tutti i monitor (se sono cambiati).
func (g *Game) placeOnAllMonitors() {
	if g.hwnd == 0 {
		return
	}
	x, y, w, h := virtualScreen()
	if x == g.vx && y == g.vy && w == g.vw && h == g.vh {
		return
	}
	g.vx, g.vy, g.vw, g.vh = x, y, w, h
	g.ox, g.oy = float64(x), float64(y)
	// h-1: una finestra grande esattamente quanto lo schermo può essere trattata come fullscreen e perdere la trasparenza
	placeWindow(g.hwnd, x, y, w, h-1)
}

// refreshWindows legge finestre e monitor e li porta nelle coordinate dell'area di disegno.
func (g *Game) refreshWindows() {
	wins := visibleWindows()
	if g.snap != nil && g.snap.wins != nil {
		wins = nil // in modalità snapshot si usano solo le finestre finte
	}
	for i := range wins {
		wins[i].L -= g.ox
		wins[i].R -= g.ox
		wins[i].T -= g.oy
		wins[i].B -= g.oy
	}
	g.world.Floors = g.world.Floors[:0]
	for _, r := range monitors() {
		g.world.Floors = append(g.world.Floors, Rect{L: float64(r.Left) - g.ox, T: float64(r.Top) - g.oy, R: float64(r.Right) - g.ox, B: float64(r.Bottom) - g.oy})
	}
	g.world.Floor = math.Min(workAreaBottom()-g.oy, g.h)
	g.world.Wins = keepMonitor(wins, g.world.Floors, g.set.Monitor)
	if m := g.set.Monitor; m > 0 && m <= len(g.world.Floors) {
		f := g.world.Floors[m-1]
		g.world.Floors = append(g.world.Floors[:0], f)
		g.world.Floor = f.B
		p := g.pet
		if _, _, ok := g.world.find(p.On); !p.Away && p.St != dragged && (p.On != 0 && !ok || p.On == 0 && (p.X < f.L || p.X > f.R)) {
			p.Arrive(&g.world, false) // era su un altro monitor: entra da quello scelto
		}
	}
	if g.snap != nil && g.snap.wins != nil {
		g.world.Wins = append(g.world.Wins[:0], g.snap.wins...)
		return
	}
	g.spotNewWindows()
}

// spotNewWindows: una finestra mai vista prima (non una ripristinata) è un bersaglio da hackerare.
func (g *Game) spotNewWindows() {
	first := g.seen == nil
	if first {
		g.seen = map[uintptr]bool{}
	}
	for _, r := range g.world.Wins {
		if !r.Occluder && !g.seen[r.ID] {
			g.seen[r.ID] = true
			if !first {
				g.pending = r.ID
			}
		}
	}
	if _, _, ok := g.world.find(g.pending); !ok {
		g.pending = 0
	}
}

// sensors: reazioni a quello che succede sul PC.
func (g *Game) sensors() {
	p := g.pet
	w := &g.world
	// finestra attiva: si gira a guardarla, ogni tanto ci vola sopra
	if g.tick%10 == 0 {
		if fg := foregroundWindow(); fg != g.fg {
			g.fg = fg
			if r, _, ok := w.find(fg); ok && !r.Occluder {
				g.appFg = fg
				if p.Free() {
					if g.set.Roam && !g.grudge() && p.rng.Intn(3) == 0 && g.ready("fg", 60*20) && p.RocketTo(w, fg) {
						g.say(p, "Vediamo cosa c'è qui...", 120)
					} else {
						p.Dir = math.Copysign(1, (r.L+r.R)/2-p.X)
					}
				}
			}
		}
	}
	// digitazione: se scrivi tanto, si mette a scrivere anche lui
	for n := g.keys.presses(); n > 0; n-- {
		g.keyTicks = append(g.keyTicks, g.tick)
	}
	for len(g.keyTicks) > 0 && g.keyTicks[0] < g.tick-120 {
		g.keyTicks = g.keyTicks[1:]
	}
	if len(g.keyTicks) >= 6 && !(p.St == idle && p.Act == actLaptop) && p.Free() && g.ready("type", 60*40) {
		p.StartAct(actLaptop, 600)
		g.say(p, "Scriviamo codice insieme!", 150)
	}
	sleeping := p.St == idle && p.Act == actSleep
	if g.tick%10 == 0 && sleeping && idleSeconds() < 1 && g.tick-g.jigAt > 120 { // non per la spinta del jiggler
		p.EndAct(actSleep)
		g.say(p, "Eh? Non stavo dormendo!", 150)
	}
	if g.tick%60 != 0 {
		return
	}
	// inattività: si addormenta
	if idleSeconds() > 120 && p.Free() && !sleeping && g.snap == nil {
		p.StartAct(actSleep, 1<<30)
	}
	// CPU al massimo per 3 secondi: incendio nel rack
	if g.cpu.usage() > 0.85 {
		g.cpuHot++
	} else {
		g.cpuHot = 0
	}
	if g.cpuHot >= 3 && p.Free() && g.snap == nil && g.ready("fire", 60*120) {
		p.StartAct(actFire, 480)
		g.st.Fires++
		g.say(p, "CPU al 100%... va tutto bene.", 180)
	}
	// batteria scarica
	onBatt, low := power()
	g.onBatt = onBatt
	if low && p.Free() && !(p.St == idle && p.Act == actBattery) && g.ready("battery", 60*90) {
		p.StartAct(actBattery, 600)
		g.say(p, "Batteria scarica! Dov'è il caricatore?", 180)
	}
	if !low && g.lowBat {
		p.EndAct(actBattery)
		g.say(p, "Ah, ora carica.", 120)
	}
	g.lowBat = low
	// rete: ogni 5 secondi
	if g.tick%300 == 0 {
		off := !g.poll.online.Load()
		if !off && g.offline {
			p.EndAct(actCable)
			g.say(p, "Di nuovo online!", 150)
		}
		g.offline = off
	}
	if g.offline && p.Free() && !(p.St == idle && p.Act == actCable) {
		p.StartAct(actCable, 1<<30)
		g.say(p, "Chi ha staccato il cavo?!", 180)
	}
	// orari (dalle impostazioni): a fine giornata va a casa, la mattina torna col caffè
	h, in, out := time.Now().Hour(), g.set.Arrive, g.set.Leave
	if g.lastHour < out && h >= out && !p.Away && !p.Exit {
		g.say(p, "Per oggi basta, a domani!", 200)
		p.Leave(w)
	}
	if p.Away && h >= in && h < out {
		p.Arrive(w, h < 12)
		g.say(p, "Buongiorno!", 150)
	}
	g.lastHour = h
	// pensieri ogni tanto
	if g.tick%(60*40) == 0 && p.Free() && p.rng.Intn(g.talkOdds()) == 0 {
		g.say(p, g.thought(), 200)
	}
}

// thought: un pensiero adatto a quello che sta facendo.
func (g *Game) thought() string {
	p := g.pet
	pick := func(s ...string) string { return s[p.rng.Intn(len(s))] }
	if g.grudge() {
		return pick("Ancora ci penso a quella finestra...", "Non mi fido più delle tue finestre.")
	}
	if g.mood < -0.4 {
		return pick("Giornata no.", "Se si rompe un'altra build mi licenzio.", "Nessuno apprezza il DevOps.")
	}
	if g.mood > 0.5 && p.rng.Intn(2) == 0 {
		return pick("Che bella giornata per un deploy!", "Tutto verde, tutto bello.", "Oggi automatizzo tutto!")
	}
	if p.St == idle {
		switch p.Act {
		case actLaptop:
			return pick("Chi ha toccato la pipeline?", "Ancora un commit e ho finito.", "Perché questo container pesa 2 GB?")
		case actCoffee:
			return pick("Il caffè è il mio vero orchestratore.", "Reperibile, ma prima il caffè.")
		case actServer:
			return pick("Questo server ha più uptime di me.", "Quale cavo era quello giusto?")
		}
	}
	return pick(jokes...)
}

// events: reazioni a quello che fa il personaggio (fumetti, coriandoli, suoni).
func (g *Game) events() {
	p := g.pet
	el := p.Frame - p.ActAt
	if p.St == idle && p.Act == actLaptop {
		if p.Duck && el == 40 {
			g.say(p, "Allora, paperella: il bug è qui...", 180)
		}
		res := pipelineResult(el)
		if res != g.lastRes {
			switch res {
			case 1:
				g.st.deploy(true, time.Now())
				g.feel(0.1)
				g.say(p, "Deploy riuscito!", 120)
				if (el/360)%3 == 2 { // rilascio importante: coriandoli
					g.confetti(p.X, p.Y-60*g.world.S)
				}
			case -1:
				g.st.deploy(false, time.Now())
				g.feel(-0.15)
				g.say(p, "Chi ha rotto la build?!", 120)
			}
		}
		g.lastRes = res
	} else {
		g.lastRes = 0
	}
	if p.St == hacking && !g.hackGranted && float64(p.Timer)/hackTime < 0.18 {
		g.hackGranted = true
		g.st.Hacks++
		g.say(p, "Sono dentro.", 120)
		if g.set.Sound {
			g.snd.play(g.snd.granted, 0.5)
		}
	}
	if g.snd != nil {
		g.snd.jetOn(g.set.Sound && p.St == rocketing)
		typing := (p.St == idle && p.Act == actLaptop && pipelineResult(el) == 0) || p.St == hacking
		if g.set.Sound && typing && p.Frame%6 == 0 && p.rng.Intn(3) > 0 {
			g.snd.play(g.snd.click, 0.2)
		}
	}
}

func (g *Game) confetti(x, y float64) {
	s := g.world.S
	cols := []color.RGBA{orange, ledGreen, ledAmber, {0x3B, 0x82, 0xF6, 0xff}, {0xE8, 0x5D, 0xC4, 0xff}}
	for i := 0; i < 60; i++ {
		a := -math.Pi/2 + (g.pet.rng.Float64()-0.5)*2
		v := (2 + g.pet.rng.Float64()*4) * s
		g.parts = append(g.parts, particle{x: x, y: y, vx: math.Cos(a) * v, vy: math.Sin(a) * v, ay: 0.12 * s,
			life: 90 + g.pet.rng.Intn(60), r0: 1.6 * s, r1: 1.6 * s, c: cols[i%len(cols)], box: true})
	}
}

// visitor: un collega che passa a trovarlo, con il suo carattere.
type visitor struct {
	name   string
	talks  [][]string // dialoghi: le battute pari sono del collega, le dispari del DevOps
	look   look
	trip   bool    // inciampa nel cavo arrivando
	warmth float64 // quanto la visita fa crescere la simpatia del DevOps per lui
	gossip string  // cosa racconta a un altro collega quando arrivano in due
	grumpy bool    // risponde ai pettegolezzi brontolando
	bday   string  // compleanno "MM-GG" (vuoto se non lo sappiamo)
	trips  []string
}

// Fabrizio e Andrea sono i colleghi veri (caratteri simpatici); Giulia, Marco e Luca sono di fantasia.
var visitors = []visitor{
	{name: "Fabrizio (Architetto)", look: archLook, warmth: 0.1, gossip: "Ho visto la nuova pipeline: pulitissima, complimenti a tutti.",
		trips: []string{"Lisbona", "le Dolomiti"}, talks: [][]string{
			{"Disegniamo l'architettura alla lavagna?", "Solo se poi la implementi tu.", "Affare fatto: io disegno, tu deployi.", "Ah ecco, lo sapevo."},
			{"Questo microservizio si può semplificare.", "Lo sapevo che l'avresti detto.", "Tre servizi per salvare un'email sono tantini.", "Va bene, va bene: lo faccio diventare uno."},
			{"Ho portato i cornetti per il team.", "Fabrizio for president.", "Quello alla crema è prenotato da Andrea.", "Allora prendo quello al pistacchio. Due."}}},
	{name: "Andrea", look: colleagueLook, warmth: 0.12, gossip: "Hai sentito? Giulia vuole rilasciare di venerdì.",
		trips: []string{"Barcellona", "la Sardegna"}, talks: [][]string{
			{"Hai un minuto?", "Per te sempre. Cioè no.", "Due secondi: mi serve un parere sulla pipeline.", "Va bene, ma il caffè lo offri tu."},
			{"Andiamo a pranzo insieme dopo?", "Solo se offri tu.", "Offro io se mi sistemi il deploy.", "Affare. Pizza o kebab?", "Kebab, ovvio."},
			{"Ti ho portato un caffè.", "Sei il mio collega preferito, ufficialmente.", "Lo dici a tutti.", "Solo a chi porta il caffè."}}},
	{name: "Giulia (PM)", look: pmLook, warmth: 0.02, gossip: "Marco ha aperto altri dodici ticket, uno per ogni pixel.", bday: "09-09",
		trips: []string{"Parigi"}, talks: [][]string{
			{"Mi fai una stima veloce?", "Due settimane. Forse tre. Diciamo sei.", "Il cliente la vuole per venerdì.", "Quale venerdì? Del prossimo anno?"},
			{"Possiamo rilasciare venerdì?", "Di venerdì? Mai di venerdì.", "Ma è solo un piccolo cambiamento!", "È sempre solo un piccolo cambiamento."},
			{"Il cliente vuole solo un piccolo cambiamento.", "Quelli piccoli sono i peggiori.", "Deve cambiare il colore del pulsante.", "E il database. E l'architettura. Lo so già."}}},
	{name: "Marco (QA)", look: qaLook, warmth: -0.04, gossip: "Luca ha staccato di nuovo un cavo in sala server.", bday: "11-02",
		trips: []string{"Amsterdam"}, talks: [][]string{
			{"Ho trovato un bug... anzi dodici.", "Non è un bug, è una feature!", "Il pulsante Salva cancella tutto.", "Ok, quello forse è un bug.", "Ticket aperto. Priorità altissima."},
			{"In staging non funziona niente.", "In produzione invece va? Ah, no.", "Hai fatto i test prima del merge?", "Li ha fatti la pipeline. Credo."},
			{"Hai scritto i test, vero?", "Certo. Nella mia testa.", "La copertura è al 3%.", "Il 3% più importante, però."}}},
	{name: "Luca (Sistemi)", look: sysLook, trip: true, warmth: -0.08, grumpy: true, gossip: "Marco ha finito di nuovo tutto il caffè.", bday: "01-27",
		trips: []string{"la Norvegia"}, talks: [][]string{
			{"Chi ha lasciato questo cavo qui?!", "Era il cavo del server di produzione...", "Ah. Allora rimettilo. Subito.", "Fatto. Nessuno ha visto niente, vero?"},
			{"Il condizionatore della sala server è rotto.", "Allora oggi deploy in costume da bagno.", "Non è divertente: ci sono 38 gradi.", "Porto un ventilatore. E un gelato."},
			{"Chi ha riempito il disco di log?", "Non guardare me. Guarda il logger.", "Il logger l'hai configurato tu.", "...ruoto i log. Adesso."}}},
}

// holidaySpots: dove va in ferie chi non ha una meta sua.
var holidaySpots = []string{"Roma", "Napoli", "Londra", "Berlino"}

func (v visitor) short() string { return strings.Fields(v.name)[0] }

// updateColleague: ogni tanto passa un collega a trovarlo.
func (g *Game) updateColleague() {
	p, w, s := g.pet, &g.world, g.world.S
	c := g.colleague
	if c == nil {
		if g.meeting || g.focusing() || !g.set.Visits { // in riunione, durante un pomodoro o se spente, niente visite
			return
		}
		if p.Free() && p.On == 0 {
			g.occasions()
		}
		if g.colleague == nil && g.tick >= g.colNext && p.Free() && p.On == 0 {
			i := g.pickVisitor(-1)
			j := -1
			if p.rng.Intn(3) == 0 { // a volte arrivano in due, chiacchierando
				j = g.pickVisitor(i)
			}
			v := visitors[i]
			g.startVisit(i, j, v.talks[p.rng.Intn(len(v.talks))], false)
		}
		return
	}
	v := g.visitor
	c.Frame++
	c.Face += (c.Dir - c.Face) * 0.18
	target := 1.1 * s
	if g.colTrip > 0 { // inciampato: a terra per un attimo, poi si rialza
		g.colTrip--
		target = 0
		c.Speed *= 0.8
	}
	switch g.colPhase {
	case 0: // si avvicina
		if v.trip && g.colTrip == 0 && c.Land == 0 && math.Abs(c.X-p.X) < 110*s {
			g.colTrip, c.Land = 70, 1 // Land=1: già inciampato
			g.say(c, "Whoa!", 60)
		}
		if math.Abs(c.X-p.X) < 45*s {
			g.colPhase, c.St, g.colIdx = 1, idle, 0
			g.st.Today.Visits++
			g.st.event("visita:" + v.short())
			g.colScript = g.script(v)
			c.Timer = len(g.colScript) * lineFrames
			p.Dir = math.Copysign(1, c.X-p.X)
			if g.colLunch {
				p.StartAct(actLunch, c.Timer+120)
			} else {
				p.StartAct(actCoffee, c.Timer+60)
			}
			if g.colCake {
				g.confetti(c.X, c.Y-60*s)
			}
		}
	case 1: // chiacchiera: una battuta ogni lineFrames
		target = 0
		if el := len(g.colScript)*lineFrames - c.Timer; el%lineFrames == 0 && g.colIdx < len(g.colScript) {
			ln := g.colScript[g.colIdx]
			g.colIdx++
			who := map[int]*Pet{0: c, 1: p, 2: g.buddy}[ln.who]
			if who != nil {
				g.say(who, ln.text, lineFrames+20)
			}
		}
		c.Timer--
		switch {
		case c.Timer <= 0:
			g.colPhase, c.Dir, c.St = 2, -c.Dir, walking
			if g.st.Rel == nil {
				g.st.Rel = map[string]float64{}
			}
			g.st.Rel[v.short()] = clamp(g.st.Rel[v.short()]+v.warmth+(p.rng.Float64()-0.5)*0.06, -1, 1)
		}
	case 2: // se ne va
		if c.X < -40*s || c.X > w.W+40*s {
			g.colleague, g.buddy, g.colCake, g.colLunch = nil, nil, false, false
			g.colNext = g.tick + 60*60*(8+p.rng.Intn(12))
			return
		}
	}
	c.Speed += (target - c.Speed) * 0.07
	c.X += c.Dir * c.Speed
	c.Dist += c.Speed
	c.Y, _, _ = w.floor(c.X)
	if b := g.buddy; b != nil { // il secondo collega gli sta dietro
		b.Frame++
		b.Dir, b.St = c.Dir, c.St
		b.Face += (b.Dir - b.Face) * 0.18
		tx := c.X - c.Dir*30*s
		if g.colPhase == 1 {
			tx = c.X + math.Copysign(30*s, c.X-p.X) // durante la chiacchierata accanto, dalla parte opposta al DevOps
			b.Dir = -math.Copysign(1, c.X-p.X)
		}
		b.Speed = math.Abs(tx-b.X) * 0.08
		b.X += math.Copysign(math.Min(b.Speed, 3*s), tx-b.X)
		b.Dist += b.Speed
		b.Y, _, _ = w.floor(b.X)
	}
}

func (g *Game) updateParticles() {
	p, s := g.pet, g.world.S
	g.weatherParticles()
	if p.St == rocketing { // fumo dagli ugelli
		nx, ny := p.X-7*p.Face*s, p.Y-22*s
		n := 1
		if p.Timer > 0 {
			n = 2
		}
		for i := 0; i < n; i++ {
			g.parts = append(g.parts, particle{x: nx, y: ny, vx: (p.rng.Float64() - 0.5) * s, vy: (1 + p.rng.Float64()) * s,
				life: 35 + p.rng.Intn(20), r0: 2 * s, r1: 8 * s, c: color.RGBA{0xC8, 0xC8, 0xC8, 0xff}})
		}
	}
	if p.St == idle && p.Act == actFire && p.Frame%5 == 0 { // fumo dal rack in fiamme
		g.parts = append(g.parts, particle{x: p.X + p.Face*21*s, y: p.Y - 46*s, vx: (p.rng.Float64() - 0.5) * 0.6 * s, vy: -0.8 * s,
			life: 60, r0: 3 * s, r1: 10 * s, c: color.RGBA{0x77, 0x77, 0x77, 0xff}})
	}
	if p.Landed { // polvere all'atterraggio
		p.Landed = false
		if g.set.Sound {
			g.snd.play(g.snd.thud, 0.4)
		}
		for i := 0; i < 10; i++ {
			d := float64(i%2*2 - 1)
			g.parts = append(g.parts, particle{x: p.X, y: p.Y - s, vx: d * (0.5 + p.rng.Float64()*1.5) * s, vy: -p.rng.Float64() * 0.6 * s,
				life: 22 + p.rng.Intn(10), r0: 1.5 * s, r1: 4.5 * s, c: color.RGBA{0xC9, 0xB8, 0x9E, 0xff}})
		}
	}
	live := g.parts[:0]
	for _, q := range g.parts {
		q.age++
		q.vy += q.ay
		q.x += q.vx
		q.y += q.vy
		q.vx *= 0.96
		if q.ay == 0 {
			q.vy *= 0.96
		}
		if q.age < q.life {
			live = append(live, q)
		}
	}
	g.parts = live
}

func (g *Game) drawParticles(dst *ebiten.Image) {
	for _, q := range g.parts {
		k := float64(q.age) / float64(q.life)
		if q.box { // coriandolo che gira su se stesso
			c := color.NRGBA{q.c.R, q.c.G, q.c.B, uint8(255 * math.Min(1, (1-k)*3))}
			w := q.r0 * (0.4 + 0.6*math.Abs(math.Sin(float64(q.age)*0.2+q.x)))
			vector.FillRect(dst, float32(q.x-w), float32(q.y-q.r0), float32(2*w), float32(q.r0*1.6), c, true)
			continue
		}
		c := color.NRGBA{q.c.R, q.c.G, q.c.B, uint8(150 * (1 - k))}
		vector.FillCircle(dst, float32(q.x), float32(q.y), float32(q.r0+(q.r1-q.r0)*k), c, true)
	}
}

func (g *Game) setPass(pass bool) {
	if pass != g.pass || g.tick == g.repass {
		ebiten.SetWindowMousePassthrough(pass)
		g.pass = pass
	}
}

// handleMouse: clic, trascinamento, lancio e menu. La finestra lascia passare i clic
// tranne quando il cursore è sopra il personaggio o sul menu.
func (g *Game) handleMouse() {
	p, s := g.pet, g.world.S
	cx, cy := cursorPos()
	cx, cy = cx-g.ox, cy-g.oy
	g.mvx = g.mvx*0.5 + (cx-g.cx)*0.5
	g.mvy = g.mvy*0.5 + (cy-g.cy)*0.5
	g.dvx = g.dvx*0.85 + (cx-g.cx)*0.15
	g.cx, g.cy = cx, cy
	lb := leftButtonDown()
	fx, fy := p.Feet()
	over := !p.Away && math.Abs(cx-fx) < 12*s && cy > fy-64*s && cy < fy+2*s
	onMenu := g.menuHit(cx, cy) >= 0 || g.statsHit(cx, cy) || g.guideHit(cx, cy) || g.formHit(cx, cy) || g.toastHit(cx, cy)
	if lb && !g.prevLB {
		g.lastPoke = g.tick
	}
	rb := rightButtonDown()
	rClick := rb && !g.prevRB
	g.prevRB = rb
	g.life.over = over
	switch {
	case g.formHit(cx, cy):
		if lb && !g.prevLB {
			g.formClick(cx, cy)
		}
	case g.guideHit(cx, cy) && lb && !g.prevLB:
		g.guideOn = false
		if g.welcome {
			g.welcome = false
			g.openWelcome()
		}
	case g.statsHit(cx, cy) && lb && !g.prevLB:
		g.statsUntil = 0
	case g.toastHit(cx, cy) && lb && !g.prevLB:
		u := g.undo
		g.undo = nil
		u.undo()
		g.say(p, "Fatto, come prima.", 90)
	case g.menu != nil && lb && !g.prevLB:
		m, i := g.menu, g.menuHit(cx, cy)
		g.menu = nil
		if i >= 0 && m.items[i].off {
			g.menu = m // voce in grigio: il menu resta aperto
		} else if i >= 0 {
			m.items[i].do() // può aprire un sotto-menu
		}
	case g.menu != nil && rClick && g.menuHit(cx, cy) < 0:
		g.menu = nil
	case over && rClick && p.St != dragged: // clic destro: il menu, come in ogni programma di Windows
		g.touch()
		g.openMenu(cx, cy)
	case !over && lb && !g.prevLB && g.incHit(cx, cy) >= 0:
		g.putOut(g.incHit(cx, cy))
	case !over && lb && !g.prevLB && g.ballHit(cx, cy):
		g.kickBall(cx)
	case !over && lb && !g.prevLB && g.stickyHit(cx, cy):
		g.sticky = nil
		g.say(p, "Post-it staccato.", 90)
	case p.St == dragged && lb:
		fy0, _, _ := g.world.floor(cx)
		p.X, p.Y = clamp(cx, 0, g.world.W), clamp(cy+g.grab, 0, fy0)
	case p.St == dragged: // rilasciato: se il mouse correva lo lancia, altrimenti paracadute
		if math.Hypot(g.mvx, g.mvy) > 6*s {
			p.Throw(clamp(g.mvx, -25*s, 25*s), clamp(g.mvy, -25*s, 10*s))
			g.st.Throws++
			g.st.DayThrows++
			g.feel(-0.1)
			g.like(-0.08)
		} else {
			p.Drop()
		}
	case g.press && lb:
		if math.Hypot(cx-g.pressX, cy-g.pressY) > 5*s {
			g.press = false
			p.St, p.On, p.src, p.Land, p.Exit = dragged, 0, 0, 0, false
			g.grab = fy - g.pressY
			g.touch()
		}
	case g.press: // clic senza trascinare
		g.press = false
		g.touch()
		if g.tick-g.lastClick < 22 {
			g.openMenu(cx, cy)
		} else if g.grudge() {
			g.say(p, "Hmpf. Mi hai chiuso la finestra sotto i piedi.", 200)
		} else {
			if p.Free() {
				p.Wave = 70
			}
			g.feel(0.05)
			g.like(0.02)
			if y := g.you(); y != "" && p.rng.Intn(3) == 0 {
				g.say(p, Tf("Ciao%s!", y), 120)
			} else {
				g.say(p, jokes[p.rng.Intn(len(jokes))], 200)
			}
		}
		g.lastClick = g.tick
	case over && lb && !g.prevLB: // solo un clic nuovo, non un trascinamento che ci passa sopra
		g.press, g.pressX, g.pressY = true, cx, cy
	}
	g.prevLB = lb
	if p.St == idle && math.Hypot(cx-fx, cy-fy) < 250*s { // si gira a guardare il mouse (se è offeso, dall'altra parte)
		p.Dir = math.Copysign(1, cx-fx)
		if p.Act == actSulk {
			p.Dir = -p.Dir
		}
	}
	g.setPass(!over && !onMenu && p.St != dragged && !g.press && !g.ballHit(cx, cy) && !g.stickyHit(cx, cy) && g.incHit(cx, cy) < 0 && !g.toastHit(cx, cy))
}

// openMenu: menu delle azioni, aperto col doppio clic o col clic destro sul personaggio.
// Le voci sono raccolte in gruppi: ogni gruppo apre un sotto-menu con "‹ Indietro" in cima.
func (g *Game) openMenu(x, y float64) {
	g.menu = &menu{x: x + 10, y: y, items: []menuItem{
		it("Azioni  ›", func() { g.subMenu(x, y, g.actionItems()) }),
		it("Oggetti  ›", func() { g.subMenu(x, y, g.objectItems()) }),
		it("Tempo e promemoria  ›", func() { g.subMenu(x, y, g.timeItems()) }),
		it("Guardaroba  ›", func() { g.wardrobeMenu(x, y) }),
	}}
	if g.set.AIChat {
		g.menu.items = append(g.menu.items, it("Parla con lui...", g.openChat))
	}
	if u := g.upd; u != nil {
		g.menu.items = append(g.menu.items, it(T("Installa aggiornamento")+" "+u[0], g.installUpdate))
	}
	g.menu.items = append(g.menu.items,
		it("Statistiche e obiettivi", func() { g.statsUntil = g.tick + 60*30 }),
		it("Impostazioni", g.openSettings),
		it("Guida alle funzionalità", func() { g.guideOn = true }),
		it("Esci", func() { g.quit = true }))
}

// subMenu apre un gruppo del menu; la prima voce torna al menu principale.
func (g *Game) subMenu(x, y float64, items []menuItem) {
	g.menu = &menu{x: x + 10, y: y, items: append([]menuItem{it("‹ Indietro", func() { g.openMenu(x, y) })}, items...)}
}

func (g *Game) busy(ok bool) {
	if !ok {
		g.say(g.pet, "Un attimo, sono impegnato!", 120)
	}
}

func (g *Game) actionItems() []menuItem {
	p, w := g.pet, &g.world
	act := func(a, frames int) func() { return func() { g.busy(p.StartAct(a, frames)) } }
	items := []menuItem{
		it("Vola sulla finestra attiva", func() {
			if !p.Free() || !p.RocketTo(w, g.appFg) {
				g.say(p, "Da qui non la raggiungo.", 120)
			}
		}),
		it("Hackera la finestra attiva", func() { g.busy(p.StartHack(g.appFg, w)) }),
		it("Fai un deploy", act(actLaptop, 720)),
		it("Controlla i server", act(actServer, 500)),
		it("Porta un container", func() {
			g.busy(p.Free())
			if p.Free() {
				p.walk()
				p.Carry = true
			}
		}),
		it("Pausa caffè", act(actCoffee, 400)),
		it("Fai un pisolino", act(actSleep, 900)),
		it("Raccontami una battuta", func() { g.say(p, jokes[p.rng.Intn(len(jokes))], 200) }),
	}
	if g.inc == nil {
		items = append(items, it("Simula un incidente", func() { g.busy(g.startIncident()) }))
	}
	return items
}

func (g *Game) objectItems() []menuItem {
	items := []menuItem{
		it("Piazza qui una scrivania", func() { g.place(propDesk) }),
		it("Piazza qui un'amaca", func() { g.place(propHammock) }),
	}
	if len(g.world.Props) > 0 {
		items = append(items, it("Togli scrivania e amaca", func() {
			old := slices.Clone(g.world.Props)
			g.world.Props = g.world.Props[:0]
			g.saveProps()
			g.offerUndo("Scrivania e amaca tolte.", func() { g.world.Props = old; g.saveProps() })
		}))
	}
	if g.ball == nil {
		items = append(items, it("Lancia la pallina", g.throwBall))
	} else {
		items = append(items, it("Togli la pallina", func() { g.ball = nil }))
	}
	if g.sticky == nil {
		items = append(items, it("Post-it sulla finestra (dagli appunti)", g.attachSticky))
	}
	return items
}

func (g *Game) timeItems() []menuItem {
	p := g.pet
	items := []menuItem{it(map[bool]string{false: "Avvia il pomodoro", true: "Ferma il pomodoro"}[g.pomoOn], func() {
		if g.pomoOn {
			g.pomoStop()
		} else {
			g.pomoStart()
		}
	})}
	if g.timerEnd.IsZero() {
		for _, m := range []int{5, 10, 15} {
			items = append(items, it(Tf("Timer %d minuti", m), func() {
				g.timerEnd = time.Now().Add(time.Duration(m) * time.Minute)
				g.say(p, Tf("Ok, tra %d minuti ti chiamo.", m), 120)
			}))
		}
	} else {
		items = append(items, it("Annulla il timer", func() { g.timerEnd = time.Time{} }))
	}
	items = append(items, it("Nuovo promemoria...", g.openMemo), it("Riepilogo della settimana", func() {
		if t := g.st.weekSummary(time.Now()); t != "" {
			g.note(p, strings.Replace(t, "Buon fine settimana!", "", 1), 60*30)
		} else {
			g.say(p, "Questa settimana non abbiamo ancora lavorato!", 150)
		}
	}))
	for _, m := range g.set.Memos { // uno per riga: il clic cancella solo quello
		items = append(items, it("× "+memoLabel(m, time.Now()), func() { g.deleteMemo(m) }))
	}
	if n := len(g.set.Memos); n > 1 {
		items = append(items, it(Tf("Cancella tutti i promemoria (%d)", n), func() {
			old := g.set.Memos
			g.set.Memos = nil
			g.set.save()
			g.offerUndo("Promemoria cancellati.", func() { g.set.Memos = old; g.set.save() })
		}))
	}
	return items
}

func (g *Game) installUpdate() {
	u := g.upd
	if u == nil {
		return
	}
	g.upd = nil
	traySet("update", "")
	g.say(g.pet, "Scarico e controllo l'aggiornamento...", 200)
	applyUpdate(g.cmds, u[0], u[1], u[2])
}

func (g *Game) Layout(ow, oh int) (int, int) {
	s := ebiten.Monitor().DeviceScaleFactor()
	w, h := int(float64(ow)*s), int(float64(oh)*s)
	if g.hwnd != 0 { // la finestra copre tutti i monitor: disegno 1:1 sui pixel fisici
		if cw, ch := clientSize(g.hwnd); cw > 0 && ch > 0 {
			w, h = cw, ch
		}
	}
	k := s * zoom
	if g.snap != nil {
		k *= 1.6 // snapshot per il README: personaggio più grande
	}
	if g.world.S != k || g.world.W != float64(w) || g.h != float64(h) {
		g.world.S, g.world.W, g.h = k, float64(w), float64(h)
		g.spark = newSpark(k)
	}
	return w, h
}

func main() {
	m := ebiten.Monitor()
	w, h := m.Size()
	ebiten.SetWindowDecorated(false)
	ebiten.SetWindowFloating(true)
	ebiten.SetWindowMousePassthrough(true)
	ebiten.SetCursorShape(ebiten.CursorShapePointer) // si vede solo quando il cursore è sul personaggio
	ebiten.SetWindowSize(w, h-1)                     // poi start() la allarga su tutti i monitor
	ebiten.SetWindowPosition(0, 0)
	ebiten.SetWindowTitle(appName)
	migrateOldName()

	shadow := ebiten.NewImage(64, 64)
	vector.FillCircle(shadow, 32, 32, 31, color.NRGBA{0, 0, 0, 70}, true)
	g := &Game{pass: true, shadow: shadow, texts: map[string]*ebiten.Image{}, cmds: make(chan string, 16),
		cool: map[string]int{}, set: loadSettings(), look: mainLook,
		pet: NewPet(float64(w)*m.DeviceScaleFactor()/2, time.Now().UnixNano())}
	g.cur = g.pet
	english.Store(g.set.isEnglish())
	g.myLook = g.set.Look.build()
	ebiten.SetScreenClearedEveryFrame(false) // Draw salta dei fotogrammi: resta a schermo l'ultimo disegnato
	err := ebiten.RunGameWithOptions(g, &ebiten.RunGameOptions{ScreenTransparent: true, SkipTaskbar: true})
	systray.Quit()
	if g.st != nil {
		g.st.save()
	}
	if g.restart {
		restartSelf()
	}
	if err != nil {
		panic(err)
	}
}
