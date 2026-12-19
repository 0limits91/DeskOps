package main

import (
	"bytes"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/goregular"
)

var uiFont = func() *text.GoTextFaceSource {
	s, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		panic(err)
	}
	return s
}()

var jokes = []string{
	"Funziona sulla mia macchina.",
	"Mai fare deploy di venerdì.",
	"È sempre colpa del DNS.",
	"Hai provato a spegnere e riaccendere?",
	"Il codice si documenta da solo. Forse.",
	"kubectl apply e una preghiera.",
	"Rollback? Mai sentito.",
	"I test passano... in locale.",
	"YAML: dove uno spazio cambia tutto.",
	"Lo sistemo direttamente in produzione.",
	"Non è un bug, è una feature non documentata.",
	"Il cloud è solo il computer di qualcun altro.",
}

type bubble struct {
	who   *Pet
	text  string
	until int
	note  bool // post-it giallo (promemoria)
}

// say mostra un fumetto sopra al personaggio per frames frame.
func (g *Game) say(p *Pet, s string, frames int) {
	if g.meeting { // in riunione: niente fumetti né voce
		return
	}
	keep := g.bubbles[:0]
	for _, b := range g.bubbles {
		if b.who != p && b.until > g.tick {
			keep = append(keep, b)
		}
	}
	g.bubbles = append(keep, bubble{p, s, g.tick + frames, false})
	if g.set.Sound && g.snd != nil && frames < 1<<20 {
		pitch := 250 + 70*g.mood // voce più acuta se è contento
		if p != g.pet {
			pitch = map[bool]float64{true: 360, false: 190}[g.visitor.look.longHair]
		}
		g.snd.voice(s, pitch)
	}
}

func (g *Game) face(size float64) *text.GoTextFace {
	return &text.GoTextFace{Source: uiFont, Size: size * g.world.S / zoom}
}

// uiText scrive s con il font dell'interfaccia; (x, y) è l'angolo in alto a sinistra.
func (g *Game) uiText(dst *ebiten.Image, s string, x, y, size float64, c color.Color) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(c)
	op.LineSpacing = size * 1.3 * g.world.S / zoom
	text.Draw(dst, s, g.face(size), op)
}

// roundRect: percorso di un rettangolo con gli angoli arrotondati.
func roundRect(x, y, w, h, r float64) *vector.Path {
	var p vector.Path
	X, Y, W, H, R := float32(x), float32(y), float32(w), float32(h), float32(r)
	p.MoveTo(X+R, Y)
	p.ArcTo(X+W, Y, X+W, Y+H, R)
	p.ArcTo(X+W, Y+H, X, Y+H, R)
	p.ArcTo(X, Y+H, X, Y, R)
	p.ArcTo(X, Y, X+W, Y, R)
	p.Close()
	return &p
}

func fillPath(dst *ebiten.Image, p *vector.Path, c color.Color) {
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(c)
	vector.FillPath(dst, p, nil, op)
}

func strokePath(dst *ebiten.Image, p *vector.Path, w float64, c color.Color) {
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(c)
	vector.StrokePath(dst, p, &vector.StrokeOptions{Width: float32(w), LineJoin: vector.LineJoinRound}, op)
}

// note: come say, ma il fumetto è un post-it giallo.
func (g *Game) note(p *Pet, s string, frames int) {
	m := g.meeting
	g.meeting = false // i promemoria si vedono anche in riunione
	g.say(p, s, frames)
	g.meeting = m
	g.bubbles[len(g.bubbles)-1].note = true
}

func (g *Game) drawBubbles(dst *ebiten.Image) {
	dpi := g.world.S / zoom
	var drawn []image.Rectangle
	for _, b := range g.bubbles {
		if b.until <= g.tick || b.who.Away || (b.who == g.pet && g.pet.St == dragged) {
			continue
		}
		lh := 13 * 1.3 * dpi
		w, h := text.Measure(b.text, g.face(13), lh)
		pad := 7 * dpi
		bw, bh := w+2*pad, h+2*pad
		fx, fy := b.who.Feet()
		x := clamp(fx-bw/2, 4, g.world.W-bw-4)
		y := math.Max(4, fy-78*g.world.S-bh)
		for moved := true; moved; { // due fumetti vicini: questo sale sopra l'altro
			moved = false
			box := image.Rect(int(x), int(y), int(x+bw), int(y+bh))
			for _, o := range drawn {
				if box.Overlaps(o) && y > 4 {
					y, moved = math.Max(4, float64(o.Min.Y)-bh-6*dpi), true
					break
				}
			}
		}
		drawn = append(drawn, image.Rect(int(x), int(y), int(x+bw), int(y+bh)))
		tx := clamp(fx, x+12*dpi, x+bw-12*dpi)
		var tail vector.Path
		tail.MoveTo(float32(tx-6*dpi), float32(y+bh-1))
		tail.LineTo(float32(fx), float32(y+bh+9*dpi))
		tail.LineTo(float32(tx+6*dpi), float32(y+bh-1))
		tail.Close()
		box := roundRect(x, y, bw, bh, 8*dpi)
		strokePath(dst, box, 2.5*dpi, outline) // contorno sotto, poi riempimento sopra: niente linea tra fumetto e coda
		strokePath(dst, &tail, 2.5*dpi, outline)
		bg := color.Color(white)
		if b.note {
			bg = color.RGBA{0xFF, 0xE9, 0x7D, 0xff}
		}
		fillPath(dst, box, bg)
		fillPath(dst, &tail, bg)
		g.uiText(dst, b.text, x+pad, y+pad, 13, outline)
	}
}

type menuItem struct {
	label string
	do    func()
}

type menu struct {
	x, y  float64
	items []menuItem
}

// menuGeom: posizione, larghezza e altezza di una voce del menu, dentro lo schermo.
func (g *Game) menuGeom() (x, y, w, ih float64) {
	dpi := g.world.S / zoom
	m := g.menu
	for _, it := range m.items {
		lw, _ := text.Measure(it.label, g.face(13), 0)
		w = math.Max(w, lw)
	}
	w += 28 * dpi
	ih = 26 * dpi
	x = clamp(m.x, 4, g.world.W-w-4)
	y = clamp(m.y, 4, g.h-ih*float64(len(m.items))-8*dpi)
	return
}

// menuHit: indice della voce sotto al cursore, -1 se fuori.
func (g *Game) menuHit(cx, cy float64) int {
	if g.menu == nil {
		return -1
	}
	x, y, w, ih := g.menuGeom()
	i := int(math.Floor((cy - y - 4*g.world.S/zoom) / ih))
	if cx < x || cx > x+w || i < 0 || i >= len(g.menu.items) {
		return -1
	}
	return i
}

func (g *Game) drawMenu(dst *ebiten.Image) {
	if g.menu == nil {
		return
	}
	dpi := g.world.S / zoom
	x, y, w, ih := g.menuGeom()
	h := ih*float64(len(g.menu.items)) + 8*dpi
	box := roundRect(x, y, w, h, 8*dpi)
	strokePath(dst, box, 2*dpi, outline)
	fillPath(dst, box, color.RGBA{0x2A, 0x2D, 0x33, 0xF5})
	hover := g.menuHit(g.cx, g.cy)
	for i, it := range g.menu.items {
		iy := y + 4*dpi + float64(i)*ih
		if i == hover {
			fillPath(dst, roundRect(x+4*dpi, iy, w-8*dpi, ih, 5*dpi), orange)
		}
		g.uiText(dst, it.label, x+14*dpi, iy+5*dpi, 13, white)
	}
}
