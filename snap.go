package main

import (
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"os"
	"path/filepath"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Modalità snapshot (DESKOPS_SNAP=<cartella>): mette in scena alcune situazioni su finestre finte e salva
// le immagini per il README. Si cattura solo quello che disegna l'app, sopra un desktop disegnato da noi:
// le finestre vere dell'utente non finiscono mai nelle immagini.
type snapper struct {
	dir    string
	t      int    // frame dall'inizio della sessione
	scene  int    // scena in corso
	from   int    // frame d'inizio della scena
	shot   string // nome della foto da scattare in questo frame ("" nessuna)
	gif    *gif.GIF
	frames bool // sta registrando la GIF
	wins   []Rect
	img    *ebiten.Image
	taken  map[string]bool
	pal    color.Palette // palette della GIF, presa dai colori del primo fotogramma
	l, y   float64       // bordo sinistro e pavimento del monitor principale
}

type snapScene struct {
	name string
	dur  int
	set  func(g *Game)
	at   int // frame della foto (dall'inizio della scena), -1 = la decide when
	when func(g *Game) bool
	gif  [2]int // registra la GIF tra questi frame della scena (0,0 = no)
}

func startSnap(g *Game) {
	if dir := os.Getenv("DESKOPS_SNAP"); dir != "" && os.MkdirAll(dir, 0o755) == nil {
		g.snap = &snapper{dir: dir, taken: map[string]bool{}}
	}
}

func (sn *snapper) place(g *Game) {
	s := g.world.S
	sn.y, sn.l, _ = g.world.floor(-g.ox + 1)
	sn.wins = []Rect{
		{ID: 9001, L: sn.l + 560*s, T: sn.y - 300*s, R: sn.l + 790*s, B: sn.y - 150*s}, // in primo piano
		{ID: 9002, L: sn.l + 330*s, T: sn.y - 190*s, R: sn.l + 640*s, B: sn.y - 30*s},
	}
}

func (sn *snapper) crop(g *Game) image.Rectangle {
	s := g.world.S
	return image.Rect(int(sn.l), int(sn.y-325*s), int(sn.l+820*s), int(sn.y+28*s)).Intersect(image.Rect(0, 0, int(g.world.W), int(g.h)))
}

// teleport: lo mette subito in un punto, fermo e libero.
func teleport(g *Game, x float64, on uintptr) {
	p := g.pet
	p.Away, p.Exit, p.enter, p.goal, p.Carry, p.Mug = false, false, false, false, false, false
	p.St, p.X, p.FidT, p.Fidget, p.Land = walking, x, 0, fidNone, 0
	if r, _, ok := g.world.find(on); ok {
		p.setOn(r)
		p.Y = r.T
	} else {
		p.On, p.Y = 0, g.snap.y
	}
	g.bubbles, g.inc, g.ball, g.colleague, g.buddy = nil, nil, nil, nil, nil
	g.st.Outfit = nil
}

var snapScenes = []snapScene{
	{name: "angolo", dur: 200, at: 150, set: func(g *Game) {
		teleport(g, g.snap.l+270*g.world.S, 0)
		g.pet.Dir, g.pet.Face = -1, -1
		g.pet.StartAct(actLaptop, 600)
		g.say(g.pet, "Pipeline verde, caffè pronto. Buongiorno!", 300)
	}},
	{name: "jetpack", dur: 260, at: 90, gif: [2]int{4, 200}, set: func(g *Game) {
		teleport(g, g.snap.l+300*g.world.S, 0)
		if !g.pet.RocketTo(&g.world, 9001) {
			fmt.Println("jetpack non partito")
		}
	}},
	{name: "incidente", dur: 200, at: 90, set: func(g *Game) {
		teleport(g, g.snap.l+430*g.world.S, 0)
		g.startIncident()
	}},
	{name: "colleghi", dur: 700, at: -1, set: func(g *Game) {
		teleport(g, g.snap.l+300*g.world.S, 0)
		g.startVisit(0, 1, visitors[0].talks[0], false)
		g.colleague.X = g.pet.X + 150*g.world.S
		g.buddy.X = g.colleague.X + 40*g.world.S
		g.colleague.Dir, g.colleague.Face, g.buddy.Dir, g.buddy.Face = -1, -1, -1, -1 // verso di lui
		g.pet.StartAct(actCoffee, 700)
	}, when: func(g *Game) bool { return g.colPhase == 1 && g.colIdx == 2 }},
	{name: "pallina", dur: 240, at: 45, set: func(g *Game) {
		teleport(g, g.snap.l+780*g.world.S, 0)
		s := g.world.S
		g.ball = &ball{x: g.snap.l + 660*s, y: g.snap.y - 120*s, vx: 1.5 * s, vy: -1 * s}
		g.say(g.pet, "Una pallina! Tirala, tirala!", 200)
	}},
	{name: "guardaroba", dur: 160, at: 110, set: func(g *Game) {
		teleport(g, g.snap.l+450*g.world.S, 9002)
		g.st.Outfit = []string{"Felpa rossa del team", "Casco da pompiere", "Occhiali da sole"}
		g.pet.StartAct(actCoffee, 600)
		g.say(g.pet, "Come sto? Casco da pompiere sbloccato!", 300)
	}},
	{name: "sogno", dur: 160, at: 110, set: func(g *Game) {
		teleport(g, g.snap.l+300*g.world.S, 0)
		g.pet.StartAct(actSleep, 1<<30)
		g.say(g.pet, dreamLine("visita:Marco"), 300)
	}},
}

// snapTick: avanza le scene; da chiamare all'inizio di Update.
func (g *Game) snapTick() {
	sn := g.snap
	if sn == nil {
		return
	}
	sn.t++
	if sn.t == 1 {
		sn.place(g)
		g.set.Cat, g.set.Arrive, g.set.Leave = true, 0, 25
		st := g.st
		st.Days, st.BoardMarks, st.Plant = 12, 7, plant{Water: 1, Growth: 2.6}
		st.Done = append(st.Done, "angolo:una pianta", "angolo:una lavagna", "angolo:la macchinetta del caffè", "angolo:una libreria")
	}
	g.st.Needs, g.lastCoffee, g.night = needs{}, g.tick, false // riposato e col caffè: niente sbadigli
	if sn.t < 120 {                                            // lascia sistemare l'app
		return
	}
	if sn.scene >= len(snapScenes) {
		if sn.gif != nil {
			f, err := os.Create(filepath.Join(sn.dir, "jetpack.gif"))
			if err == nil {
				_ = gif.EncodeAll(f, sn.gif)
				f.Close()
			}
		}
		os.Exit(0)
	}
	sc := snapScenes[sn.scene]
	k := sn.t - sn.from
	if sn.from == 0 || k >= sc.dur {
		if sn.from != 0 {
			sn.scene++
			if sn.scene >= len(snapScenes) {
				return
			}
			sc = snapScenes[sn.scene]
		}
		sn.from, k = sn.t, 0
		sc.set(g)
		fmt.Println("scena", sc.name)
	}
	if k == sc.at || (sc.at < 0 && sc.when(g) && !sn.taken[sc.name]) {
		sn.shot = sc.name
		sn.taken[sc.name] = true
	}
	sn.frames = sc.gif[1] > 0 && k >= sc.gif[0] && k < sc.gif[1] && k%3 == 0
}

// snapDraw: compone desktop finto + disegno dell'app e salva; da chiamare alla fine di Draw.
func (g *Game) snapDraw(screen *ebiten.Image) {
	sn := g.snap
	if sn == nil || (sn.shot == "" && !sn.frames) {
		return
	}
	r := sn.crop(g)
	if r.Empty() {
		return
	}
	if sn.img == nil || sn.img.Bounds().Size() != r.Size() {
		sn.img = ebiten.NewImage(r.Dx(), r.Dy())
	}
	img := sn.img
	sn.desktop(img, g, r)
	op := &ebiten.DrawImageOptions{}
	img.DrawImage(screen.SubImage(r).(*ebiten.Image), op)
	rgba := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	img.ReadPixels(rgba.Pix)
	if sn.frames {
		if sn.pal == nil {
			sn.pal = topColors(rgba)
		}
		pal := image.NewPaletted(image.Rect(0, 0, r.Dx()/2, r.Dy()/2), sn.pal) // metà risoluzione: pesa meno
		cache := map[color.RGBA]uint8{}
		for y := 0; y < r.Dy()/2; y++ {
			for x := 0; x < r.Dx()/2; x++ {
				i := (2*y)*rgba.Stride + (2*x)*4
				c := color.RGBA{rgba.Pix[i], rgba.Pix[i+1], rgba.Pix[i+2], 0xff}
				k, ok := cache[c]
				if !ok {
					k = uint8(sn.pal.Index(c))
					cache[c] = k
				}
				pal.Pix[y*pal.Stride+x] = k
			}
		}
		if sn.gif == nil {
			sn.gif = &gif.GIF{}
		}
		sn.gif.Image = append(sn.gif.Image, pal)
		sn.gif.Delay = append(sn.gif.Delay, 5)
	}
	if sn.shot != "" {
		if f, err := os.Create(filepath.Join(sn.dir, sn.shot+".png")); err == nil {
			_ = png.Encode(f, rgba)
			f.Close()
		}
		sn.shot = ""
	}
}

// desktop: sfondo, finestre finte e barra delle applicazioni.
func (sn *snapper) desktop(img *ebiten.Image, g *Game, r image.Rectangle) {
	s := float32(g.world.S)
	h := float32(r.Dy())
	for y := float32(0); y < h; y += 4 { // sfondo sfumato
		k := y / h
		vector.FillRect(img, 0, y, float32(r.Dx()), 4, color.RGBA{uint8(30 + 20*k), uint8(41 + 30*k), uint8(66 + 40*k), 0xff}, false)
	}
	ox, oy := float32(r.Min.X), float32(r.Min.Y)
	for i := len(sn.wins) - 1; i >= 0; i-- { // dal fondo al primo piano
		w := sn.wins[i]
		x, y, ww, hh := float32(w.L)-ox, float32(w.T)-oy, float32(w.R-w.L), float32(w.B-w.T)
		vector.FillRect(img, x+4*s, y+5*s, ww, hh, color.RGBA{0, 0, 0, 0x50}, false) // ombra
		dark := i == 0
		body := color.RGBA{0xF8, 0xFA, 0xFC, 0xff}
		bar := color.RGBA{0xE2, 0xE8, 0xF0, 0xff}
		if dark {
			body, bar = color.RGBA{0x0F, 0x17, 0x2A, 0xff}, color.RGBA{0x1E, 0x29, 0x3B, 0xff}
		}
		vector.FillRect(img, x, y, ww, hh, body, false)
		vector.FillRect(img, x, y, ww, 22*s, bar, false)
		for k, c := range []color.RGBA{{0xEF, 0x44, 0x44, 0xff}, {0xF5, 0x9E, 0x0B, 0xff}, {0x22, 0xC5, 0x5E, 0xff}} {
			vector.FillCircle(img, x+ww-16*s-float32(k)*14*s, y+11*s, 4*s, c, true)
		}
		for line := 0; line < int((hh-40*s)/(14*s)); line++ { // righe di "codice"
			lw := ww * (0.25 + 0.5*float32((line*37+i*11)%10)/10)
			c := []color.RGBA{{0x94, 0xA3, 0xB8, 0xff}, {0x60, 0xA5, 0xFA, 0xff}, {0xC0, 0x84, 0xFC, 0xff}, {0x4A, 0xDE, 0x80, 0xff}}[(line+i)%4]
			if !dark {
				c = []color.RGBA{{0xCB, 0xD5, 0xE1, 0xff}, {0x93, 0xC5, 0xFD, 0xff}, {0xF9, 0xA8, 0xD4, 0xff}}[line%3]
			}
			indent := float32((line*3)%4) * 12 * s
			vector.FillRect(img, x+14*s+indent, y+34*s+float32(line)*14*s, lw-indent, 6*s, c, false)
		}
	}
	ty := float32(sn.y) - oy // barra delle applicazioni
	vector.FillRect(img, 0, ty, float32(r.Dx()), h-ty, color.RGBA{0x11, 0x18, 0x27, 0xf0}, false)
	for k := 0; k < 6; k++ {
		vector.FillRect(img, float32(r.Dx())/2-90*s+float32(k)*32*s, ty+8*s, 22*s, 22*s, color.RGBA{0x37, 0x41, 0x51, 0xff}, false)
	}
}

// topColors: i 256 colori più frequenti dell'immagine, più i colori del personaggio che compaiono dopo.
func topColors(img *image.RGBA) color.Palette {
	count := map[color.RGBA]int{}
	for i := 0; i+3 < len(img.Pix); i += 4 {
		count[color.RGBA{img.Pix[i], img.Pix[i+1], img.Pix[i+2], 0xff}]++
	}
	cs := make([]color.RGBA, 0, len(count))
	for c := range count {
		cs = append(cs, c)
	}
	slices.SortFunc(cs, func(a, b color.RGBA) int { return count[b] - count[a] })
	pal := color.Palette{}
	for _, c := range append([]color.RGBA{{0xFF, 0x6A, 0x1A, 0xff}, {0xFF, 0xD8, 0x4A, 0xff}, {0xD0, 0x2B, 0x2B, 0xff}, {0xE0, 0xC0, 0xA0, 0xff}, {0x2A, 0x2A, 0x2A, 0xff}, {0xFF, 0xFF, 0xFF, 0xff}}, cs...) {
		if len(pal) == 256 {
			break
		}
		pal = append(pal, c)
	}
	return pal
}
