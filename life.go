package main

import (
	"image/color"
	"math"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// life: abitudini e umore del DevOps (energia, app aperte, meteo, gesti del mouse, rancore, statistiche).
type life struct {
	st          *stats
	wx          weather
	wear        wear
	notif       notifier
	lastCoffee  int // tick dell'ultimo caffè (-1 = nessuno)
	yawnUntil   int
	appCat      string
	appAct      int // azione avviata per l'app attiva, -1 nessuna
	over        bool
	hoverTicks  int
	revs        []int // tick delle inversioni del mouse mentre lo trascini
	lastSign    float64
	shaken      bool
	prevSt      state
	grudgeUntil int
	statsUntil  int
	inCoffee    bool
	lastDist    float64
}

func (g *Game) startLife() {
	g.life = life{st: loadStats(), lastCoffee: -1, appAct: -1}
	if g.set.Lat != nil && g.set.Lon != nil {
		g.wx.start(*g.set.Lat, *g.set.Lon)
	}
	g.updateWear()
	g.notif.arrived() // prima lettura: memorizza la dimensione attuale
}

func (g *Game) updateWear() {
	t, c, ok := g.wx.get()
	g.wear = wearFor(time.Now(), t, c, ok, g.set.Birthday)
}

func (g *Game) grudge() bool { return g.tick < g.grudgeUntil }

// appCategory: che tipo di programma è in primo piano.
func appCategory(exe, title string) string {
	t := strings.ToLower(title)
	has := func(list ...string) bool {
		for _, s := range list {
			if exe == s || strings.Contains(t, s) {
				return true
			}
		}
		return false
	}
	switch {
	case has("code.exe", "devenv.exe", "idea64.exe", "goland64.exe", "pycharm64.exe", "webstorm64.exe", "rider64.exe",
		"cursor.exe", "sublime_text.exe", "notepad++.exe", "visual studio code"):
		return "code"
	case has("ms-teams.exe", "teams.exe", "zoom.exe", "webex.exe", "ciscocollabhost.exe", "google meet", "zoom meeting"):
		return "call"
	case has("vlc.exe", "youtube", "netflix", "twitch", "prime video", "disney+"):
		return "video"
	case has("windowsterminal.exe", "cmd.exe", "powershell.exe", "pwsh.exe", "wt.exe", "putty.exe", "mobaxterm.exe"):
		return "terminal"
	case has("winword.exe", "excel.exe", "powerpnt.exe", "onenote.exe"):
		return "office"
	case has("slack.exe", "discord.exe", "whatsapp.exe", "telegram.exe", "whatsapp"):
		return "chat"
	case has("chrome.exe", "msedge.exe", "firefox.exe", "brave.exe", "opera.exe"):
		return "browser"
	}
	return ""
}

var appActs = map[string]struct {
	act, secs int // azione e per quanto (al massimo)
	line      string
}{
	"code":     {actLaptop, 20 * 60, "Ah, si programma! Ti seguo."},
	"call":     {actCall, 20 * 60, "Shh, sono in call."},
	"video":    {actWatch, 20 * 60, "Pausa video? Prendo i popcorn!"},
	"terminal": {actLaptop, 10 * 60, "Terminale aperto: occhio al rm -rf."},
	"office":   {actLaptop, 10 * 60, "Documenti? Ti preparo i grafici per la riunione."},
	"chat":     {actLook, 8, "Chi ti scrive? Dai, leggi pure."},
	"browser":  {actRead, 5 * 60, "Navighi? Intanto mi leggo un libro."},
}

// lifeTick: da chiamare a ogni frame dopo i sensori di base.
func (g *Game) lifeTick() {
	p, s := g.pet, g.world.S
	l := &g.life

	// finestra chiusa sotto i piedi: se la lega al dito
	if p.Closed {
		p.Closed = false
		l.st.Closed++
		l.grudgeUntil = g.tick + 60*60*3
		g.feel(-0.3)
		g.like(-0.05)
		g.say(p, "Ehi! Ci stavo sopra!", 180)
	}

	// scosso col mouse: quando lo lasci gli gira la testa
	if p.St == dragged {
		if math.Abs(g.mvx) > 6*s && math.Copysign(1, g.mvx) != l.lastSign {
			l.lastSign = math.Copysign(1, g.mvx)
			l.revs = append(l.revs, g.tick)
		}
		for len(l.revs) > 0 && l.revs[0] < g.tick-60 {
			l.revs = l.revs[1:]
		}
		l.shaken = l.shaken || len(l.revs) >= 5
	} else if l.prevSt == dragged {
		if l.shaken {
			p.Dizzy = 420
			g.feel(-0.2)
			g.like(-0.05)
			g.say(p, "Mi gira tutto...", 200)
		}
		l.shaken, l.revs = false, nil
	}
	l.prevSt = p.St

	// fissato a lungo col cursore sopra: si offende
	if l.over && !leftButtonDown() {
		l.hoverTicks++
	} else {
		l.hoverTicks = 0
	}
	if l.hoverTicks == 180 && p.StartAct(actSulk, 420) {
		g.say(p, "Che c'è da guardare?!", 160)
	}

	// notifiche di Windows: corre a vedere (il popup compare in basso a destra del monitor principale)
	if g.tick%30 == 0 && g.notif.arrived() && g.set.Roam && g.ready("notif", 60*8) {
		_, _, r := g.world.floor(-g.ox + 1)
		if p.RunTo(r - 190*s/zoom) {
			l.st.Notifs++
			g.say(p, "Una notifica! Vediamo...", 150)
		}
	}

	// caffè: ricarica l'energia
	coffee := p.St == idle && p.Act == actCoffee
	if coffee {
		l.lastCoffee = g.tick
		if !l.inCoffee {
			l.st.Coffees++
			l.st.Today.Coffees++
			g.feel(0.15)
		}
	}
	l.inCoffee = coffee

	if g.tick%60 != 0 {
		return
	}
	// statistiche: tempo di lavoro e strada fatta (circa 40 px logici per metro)
	if !p.Away {
		l.st.Seconds++
		l.st.Today.Seconds++
	}
	if d := p.Dist - l.lastDist; d > 0 {
		l.st.Meters += d / s / 40
	}
	l.lastDist = p.Dist
	for _, a := range l.st.unlock() {
		g.say(p, Tf("Obiettivo sbloccato: %s!", T(a.name)), 240)
		g.feel(0.2)
		g.confetti(p.X, p.Y-60*s)
		g.photo(a.name)
		l.st.event("obiettivo:" + a.name)
		for _, it := range wardrobe {
			if it.needs == a.name {
				g.note(p, Tf("Nuovo vestito nel guardaroba: %s!\n(clic destro su di me → Guardaroba)", T(it.name)), 400)
			}
		}
	}
	if g.tick%(60*30) == 0 {
		l.st.save()
	}
	if g.tick%(60*60*10) == 0 {
		g.updateWear()
	}

	// energia: segue l'orario, il caffè la alza per un'ora
	h := time.Now().Hour()
	e := map[bool]float64{true: 0.25, false: 0.8}[h < 7 || h >= 22]
	switch {
	case h >= 10 && h < 13:
		e = 1
	case h >= 13 && h < 15:
		e = 0.55 // dopo pranzo
	case h >= 18 && h < 22:
		e = 0.4
	}
	if l.lastCoffee >= 0 && g.tick-l.lastCoffee < 60*60*60 {
		e += 0.4
	}
	switch night := l.st.Traits.Night; { // carattere: il nottambulo carbura la sera, il mattiniero la mattina
	case night && h >= 18 && h < 24:
		e += 0.35
	case night && h >= 7 && h < 11:
		e -= 0.25
	case !night && h >= 7 && h < 10:
		e += 0.2
	case !night && h >= 19:
		e -= 0.15
	}
	p.Energy = clamp(e, 0, 1)
	if p.Energy < 0.45 && p.Free() && g.ready("yawn", 60*120) {
		l.yawnUntil = g.tick + 80
		if p.rng.Intn(2) == 0 {
			g.say(p, "*sbadiglio* Mi serve un caffè.", 150)
		}
	}

	// app in primo piano: programma con te, va in call, guarda il video
	if g.tick%120 == 0 {
		cat := ""
		if fg := foregroundWindow(); fg != 0 {
			cat = appCategory(processName(fg), windowTitle(fg))
		}
		if cat != l.appCat {
			if l.appAct >= 0 {
				p.EndAct(l.appAct)
				l.appAct = -1
			}
			l.appCat = cat
			g.cool["app"] = 0
		}
		again := 60 * 60 // programmare, call e video li segue sempre; il resto ogni tanto
		if a := appActs[cat]; a.secs < 20*60 {
			again = 60 * 60 * 20
		}
		if a, ok := appActs[cat]; ok && !(p.St == idle && p.Act == a.act) && p.Free() && g.ready("app", again) {
			p.StartAct(a.act, 60*a.secs)
			l.appAct = a.act
			g.say(p, a.line, 160)
		}
	}
}

// weatherParticles: neve e pioggia intorno a lui.
func (g *Game) weatherParticles() {
	p, s := g.pet, g.world.S
	if p.Away {
		return
	}
	if g.wear.snowing && g.tick%5 == 0 {
		g.parts = append(g.parts, particle{x: p.X + (p.rng.Float64()-0.5)*220*s, y: p.Y - (90+p.rng.Float64()*40)*s,
			vx: (p.rng.Float64() - 0.5) * 0.4 * s, vy: 0.7 * s, ay: 0.004 * s, life: 150, r0: 1.4 * s, r1: 1.4 * s,
			c: color.RGBA{0xFF, 0xFF, 0xFF, 0xff}})
	}
	if g.wear.umbrella && g.tick%2 == 0 {
		g.parts = append(g.parts, particle{x: p.X + (p.rng.Float64()-0.5)*200*s, y: p.Y - 110*s,
			vy: 4 * s, ay: 0.1 * s, life: 26, r0: 0.9 * s, r1: 0.9 * s, c: color.RGBA{0x7F, 0xA8, 0xD9, 0xff}})
	}
}

// statsGeom: posizione e dimensione del pannello delle statistiche.
func (g *Game) statsGeom() (x, y, w, h float64, txt string) {
	dpi := g.world.S / zoom
	txt = g.st.text()
	tw, th := text.Measure(T(txt), g.face(12), 12*1.3*dpi)
	w, h = tw+28*dpi, th+44*dpi
	fx, fy := g.pet.Feet()
	x = clamp(fx-w/2, 4, g.world.W-w-4)
	y = clamp(fy-90*g.world.S-h, 4, g.h-h-4)
	return
}

func (g *Game) statsOpen() bool { return g.tick < g.statsUntil }

func (g *Game) statsHit(cx, cy float64) bool {
	if !g.statsOpen() {
		return false
	}
	x, y, w, h, _ := g.statsGeom()
	return cx >= x && cx <= x+w && cy >= y && cy <= y+h
}

func (g *Game) drawStats(dst *ebiten.Image) {
	if !g.statsOpen() {
		return
	}
	dpi := g.world.S / zoom
	x, y, w, h, txt := g.statsGeom()
	box := roundRect(x, y, w, h, 10*dpi)
	strokePath(dst, box, 2*dpi, outline)
	fillPath(dst, box, color.RGBA{0x2A, 0x2D, 0x33, 0xF5})
	g.uiText(dst, txt, x+14*dpi, y+12*dpi, 12, white)
	g.uiText(dst, "clic per chiudere", x+w-110*dpi, y+h-24*dpi, 10, color.RGBA{0x9A, 0xA0, 0xA6, 0xff})
}
