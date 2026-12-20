package main

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var (
	orange    = color.RGBA{0xD9, 0x77, 0x57, 0xff} // maglietta e logo in stile Claude
	charcoal  = color.RGBA{0x3C, 0x42, 0x4D, 0xff} // felpa aperta
	charcoalD = color.RGBA{0x2C, 0x31, 0x3A, 0xff}
	skin      = color.RGBA{0xF1, 0xC2, 0x9A, 0xff}
	skinDk    = color.RGBA{0xD4, 0x9A, 0x74, 0xff}
	hair      = color.RGBA{0x3B, 0x2A, 0x20, 0xff}
	beard     = color.NRGBA{0x3B, 0x2A, 0x20, 0x96}
	jeans     = color.RGBA{0x36, 0x52, 0x80, 0xff}
	jeansDk   = color.RGBA{0x2A, 0x42, 0x68, 0xff}
	belt      = color.RGBA{0x4A, 0x32, 0x22, 0xff}
	white     = color.RGBA{0xF5, 0xF5, 0xF5, 0xff}
	sole      = color.RGBA{0x9A, 0x9A, 0x9A, 0xff}
	metal     = color.RGBA{0xB4, 0xB9, 0xBF, 0xff}
	metalDk   = color.RGBA{0x6E, 0x73, 0x79, 0xff}
	dark      = color.RGBA{0x26, 0x28, 0x2C, 0xff}
	rope      = color.RGBA{0xB0, 0x86, 0x52, 0xff}
	cord      = color.RGBA{0x55, 0x55, 0x55, 0xff}
	outline   = color.RGBA{0x1E, 0x18, 0x16, 0xff}
	hackGreen = color.RGBA{0x3D, 0xF5, 0x6B, 0xff}
	ledGreen  = color.RGBA{0x4C, 0xD9, 0x64, 0xff}
	ledAmber  = color.RGBA{0xF2, 0xB1, 0x34, 0xff}
	ledRed    = color.RGBA{0xE5, 0x48, 0x4D, 0xff}
	rackDark  = color.RGBA{0x24, 0x28, 0x2E, 0xff}
)

const sparkR = 16.0

// newSpark disegna la scintilla a raggi in stile icona Claude (logo su maglietta e portatile).
func newSpark(s float64) *ebiten.Image {
	r := sparkR * s
	size := int(math.Ceil(2*r)) + 2
	img := ebiten.NewImage(size, size)
	c := float32(size) / 2
	var p vector.Path
	const rays = 12
	for i := 0; i < rays; i++ {
		a := float64(i)*2*math.Pi/rays + 0.08*math.Sin(float64(i)*2.3)
		l := r * (0.78 + 0.22*float64((i*7)%3)/2)
		w := r * 0.13
		cos, sin := math.Cos(a), math.Sin(a)
		p.MoveTo(c+float32(-sin*w), c+float32(cos*w))
		p.LineTo(c+float32(cos*l), c+float32(sin*l))
		p.LineTo(c+float32(sin*w), c+float32(-cos*w))
		p.Close()
	}
	p.Arc(c, c, float32(r*0.28), 0, 2*math.Pi, vector.Clockwise)
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(orange)
	vector.FillPath(img, &p, nil, op)
	return img
}

type pt2 struct{ x, y float64 }

func lerp(a, b pt2, k float64) pt2 { return pt2{a.x + (b.x-a.x)*k, a.y + (b.y-a.y)*k} }

// drawer converte coordinate logiche relative ai piedi (y verso l'alto negativa, x in avanti positiva),
// specchiate secondo il verso e ruotate attorno a un perno. Con o > 0 disegna la passata del contorno.
type drawer struct {
	dst       *ebiten.Image
	fx, fy, s float64
	m         float64 // verso: ±1, vicino a 0 mentre si gira
	o         float64
	rot       float64
	piv       pt2
}

func (d drawer) pt(x, y float64) (float32, float32) {
	x *= d.m
	if d.rot != 0 {
		px := d.piv.x * d.m
		x0, y0 := x-px, y-d.piv.y
		c, sn := math.Cos(d.rot), math.Sin(d.rot)
		x, y = px+x0*c-y0*sn, d.piv.y+x0*sn+y0*c
	}
	return float32(d.fx + x*d.s), float32(d.fy + y*d.s)
}

func (d drawer) col(c color.Color) color.Color {
	if d.o > 0 {
		return outline
	}
	return c
}

func (d drawer) path(pts []pt2, closed bool) *vector.Path {
	var p vector.Path
	for i, q := range pts {
		x, y := d.pt(q.x, q.y)
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	if closed {
		p.Close()
	}
	return &p
}

// poly traccia una spezzata con estremi e giunture arrotondati.
func (d drawer) poly(w float64, c color.Color, pts ...pt2) {
	so := &vector.StrokeOptions{Width: float32((w + 2*d.o) * d.s), LineCap: vector.LineCapRound, LineJoin: vector.LineJoinRound}
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(d.col(c))
	vector.StrokePath(d.dst, d.path(pts, false), so, op)
}

// fill riempie un poligono; nella passata del contorno lo allarga con un tratto scuro.
func (d drawer) fill(c color.Color, pts ...pt2) {
	p := d.path(pts, true)
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(d.col(c))
	if d.o > 0 {
		vector.StrokePath(d.dst, p, &vector.StrokeOptions{Width: float32(2 * d.o * d.s), LineJoin: vector.LineJoinRound}, op)
	}
	vector.FillPath(d.dst, p, nil, op)
}

func (d drawer) rect(x0, y0, x1, y1 float64, c color.Color) {
	d.fill(c, pt2{x0, y0}, pt2{x1, y0}, pt2{x1, y1}, pt2{x0, y1})
}

func (d drawer) circle(x, y, r float64, c color.Color) {
	a, b := d.pt(x, y)
	vector.FillCircle(d.dst, a, b, float32((r+d.o)*d.s), d.col(c), true)
}

func (d drawer) logo(img *ebiten.Image, x, y, k float64) {
	if d.o > 0 {
		return
	}
	a, b := d.pt(x, y)
	w := float64(img.Bounds().Dx())
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-w/2, -w/2)
	op.GeoM.Scale(k*math.Abs(d.m), k)
	op.GeoM.Translate(float64(a), float64(b))
	d.dst.DrawImage(img, op)
}

// two disegna una parte prima come contorno e poi a colori: le parti successive hanno il bordo sopra le precedenti.
func two(d drawer, part func(d drawer)) {
	d.o = 1.1
	part(d)
	d.o = 0
	part(d)
}

// ik: articolazione intermedia (gomito/ginocchio) di un arto a due segmenti da a a b, piegata verso pref.
func ik(a, b pt2, l1, l2 float64, pref pt2) pt2 {
	dx, dy := b.x-a.x, b.y-a.y
	dist := math.Hypot(dx, dy)
	if dist < 0.01 {
		return pt2{a.x + pref.x*l1, a.y + pref.y*l1}
	}
	ux, uy := dx/dist, dy/dist
	dist = math.Min(dist, l1+l2-0.01)
	along := (l1*l1 - l2*l2 + dist*dist) / (2 * dist)
	h := math.Sqrt(math.Max(0, l1*l1-along*along))
	bx, by := a.x+ux*along, a.y+uy*along
	c1, c2 := pt2{bx - uy*h, by + ux*h}, pt2{bx + uy*h, by - ux*h}
	if (c1.x-bx)*pref.x+(c1.y-by)*pref.y >= (c2.x-bx)*pref.x+(c2.y-by)*pref.y {
		return c1
	}
	return c2
}

const (
	kneeFwd = iota
	kneeOut
	kneeOutUp
)

type pose struct {
	hip            pt2
	lf, rf, lh, rh pt2
	lean           float64
	knee           int
	elbowsOut      bool
	back           bool // di spalle (si arrampica)
	headset        bool
	jet            bool
	mood           int // 1 contento, -1 preoccupato
	sleep          bool
	tired, yawn    bool
	drowsy         bool // palpebre a metà (sonno)
	w              wear // vestiti di stagione (solo il DevOps, non il collega)
}

// look: colori e dettagli che distinguono il DevOps dal collega.
type look struct {
	tee, hoodie, hoodieD, hair, jeans, jeansD color.Color
	beard, glasses, logo                      bool
	longHair                                  bool
}

var (
	mainLook      = look{orange, charcoal, charcoalD, hair, jeans, jeansDk, true, true, true, false}
	colleagueLook = look{color.RGBA{0x4C, 0xAF, 0x50, 0xff}, color.RGBA{0xB8, 0xBE, 0xC6, 0xff}, color.RGBA{0x95, 0x9C, 0xA6, 0xff},
		color.RGBA{0xC0, 0x6A, 0x2B, 0xff}, color.RGBA{0x2E, 0x2E, 0x33, 0xff}, color.RGBA{0x22, 0x22, 0x26, 0xff}, false, false, false, false}
	pmLook = look{color.RGBA{0xF2, 0xF2, 0xF2, 0xff}, color.RGBA{0x2F, 0x4E, 0x8C, 0xff}, color.RGBA{0x24, 0x3D, 0x6E, 0xff},
		color.RGBA{0x3A, 0x22, 0x18, 0xff}, color.RGBA{0x30, 0x30, 0x38, 0xff}, color.RGBA{0x24, 0x24, 0x2A, 0xff}, false, true, false, true}
	qaLook = look{color.RGBA{0xF4, 0xC4, 0x30, 0xff}, color.RGBA{0x6D, 0x4C, 0x9F, 0xff}, color.RGBA{0x55, 0x3A, 0x7D, 0xff},
		color.RGBA{0x1E, 0x1E, 0x1E, 0xff}, color.RGBA{0x4A, 0x6F, 0xA5, 0xff}, color.RGBA{0x3A, 0x58, 0x85, 0xff}, true, false, false, false}
	sysLook = look{color.RGBA{0x2B, 0x2B, 0x2B, 0xff}, color.RGBA{0x55, 0x6B, 0x2F, 0xff}, color.RGBA{0x43, 0x55, 0x24, 0xff},
		color.RGBA{0x8A, 0x8A, 0x8A, 0xff}, color.RGBA{0x3C, 0x3C, 0x3C, 0xff}, color.RGBA{0x2C, 0x2C, 0x2C, 0xff}, true, true, false, false}
	archLook = look{color.RGBA{0xE8, 0xE4, 0xDA, 0xff}, color.RGBA{0x8C, 0x3B, 0x2E, 0xff}, color.RGBA{0x6E, 0x2D, 0x23, 0xff},
		color.RGBA{0x4A, 0x36, 0x2A, 0xff}, color.RGBA{0x56, 0x4E, 0x44, 0xff}, color.RGBA{0x44, 0x3D, 0x35, 0xff}, true, true, false, false}
)

func stand() pose {
	return pose{hip: pt2{0, -24}, lf: pt2{-3, 0}, rf: pt2{3, 0}, lh: pt2{-6.5, -23}, rh: pt2{6.5, -23}}
}

func sitting() pose {
	return pose{hip: pt2{0, -7}, lf: pt2{-10, 0}, rf: pt2{10, 0}, lh: pt2{-4.5, -14}, rh: pt2{4.5, -14}, knee: kneeOutUp, elbowsOut: true}
}

// walkPose: ogni piede resta fermo a terra mentre l'altro avanza ad arco; la fase dipende dalla distanza percorsa.
func walkPose(p *Pet, s float64) pose {
	const cycle, step = 26.0, 13.0
	u := math.Mod(p.Dist/s/cycle, 1)
	foot := func(v float64) pt2 {
		v = math.Mod(v, 1)
		if v < 0.5 {
			return pt2{step/2 - step*v/0.5, 0}
		}
		t := (v - 0.5) / 0.5
		return pt2{-step/2 + step*t*t*(3-2*t), -math.Sin(math.Pi*t) * 3.5}
	}
	k := math.Min(1, p.Speed/(0.6*s)) // da fermo i piedi tornano uniti
	sw := math.Cos(2 * math.Pi * u)
	ps := stand()
	ps.lf = lerp(ps.lf, pt2{foot(u).x - 0.8, foot(u).y}, k)
	ps.rf = lerp(ps.rf, pt2{foot(u+0.5).x + 0.8, foot(u + 0.5).y}, k)
	ps.lh = pt2{-1.5 - 6*sw*k, -23 + math.Max(0, -sw)*1.5*k}
	ps.rh = pt2{1.5 + 6*sw*k, -23 + math.Max(0, sw)*1.5*k}
	ps.hip.y += 0.9*k*math.Cos(4*math.Pi*u) - 0.3*k // più basso quando i piedi sono divaricati
	ps.lean = 1.2 * k
	return ps
}

func (g *Game) Draw(screen *ebiten.Image) {
	if g.hidden || g.dnd {
		screen.Clear()
		return
	}
	g.frame++
	if g.frame%g.drawEvery() != 0 {
		return
	}
	screen.Clear()
	g.drawParticles(screen)
	g.drawProps(screen)
	g.drawCorner(screen)
	g.drawHoliday(screen)
	g.drawVivo(screen)
	g.drawIncident(screen)
	if b := g.buddy; b != nil {
		g.cur, g.look = b, g.buddyV.look
		g.drawPet(screen)
	}
	if c := g.colleague; c != nil {
		g.cur, g.look = c, g.visitor.look
		g.drawPet(screen)
	}
	if !g.pet.Away {
		g.cur, g.look = g.pet, g.dress(g.myLook, nil)
		g.drawPet(screen)
	}
	g.cur = g.pet
	g.drawTools(screen)
	g.drawBubbles(screen)
	g.drawMenu(screen)
	g.drawToast(screen)
	g.drawStats(screen)
	g.drawGuide(screen)
	g.drawForm(screen)
	g.capturePhoto(screen)
	g.snapDraw(screen)
}

// drawPet disegna g.cur con l'aspetto g.look.
func (g *Game) drawPet(screen *ebiten.Image) {
	p, s := g.cur, g.world.S
	f := float64(p.Frame)
	fx, fy := p.Feet()
	d := drawer{dst: screen, fx: fx, fy: fy, s: s, m: math.Copysign(1, p.Face)} // girata netta: scalare per Face lo schiacciava a metà giro
	breath := math.Sin(f*0.05) * 0.5
	moving := p.Speed > 0.25*s
	var ps pose
	switch {
	case p.Land > 0: // accovacciato dopo l'atterraggio
		c := float64(p.Land) / 14
		ps = stand()
		ps.hip.y += 9 * c
		ps.lf, ps.rf = pt2{-5, 0}, pt2{5, 0}
		ps.lh, ps.rh = pt2{-10, -26 + 5*c}, pt2{10, -26 + 5*c}
		ps.lean = 3 * c
	case p.St == walking && p.Carry:
		ps = walkPose(p, s)
		switch p.Load {
		case loadBag: // sacco della spazzatura in spalla
			ps.rh = pt2{-1, -54}
		case loadCart: // spinge il carrello
			ps.lh, ps.rh, ps.lean = pt2{11, -31}, pt2{13, -32}, 2.5
		default: // container sopra la testa
			ps.lh, ps.rh, ps.elbowsOut = pt2{-7, -62}, pt2{7, -62}, true
		}
	case p.St == walking || (p.St == idle && moving):
		ps = walkPose(p, s)
	case p.St == idle:
		el := p.Frame - p.ActAt
		switch p.Act {
		case actLaptop:
			ps = sitting()
			t := math.Sin(f * 1.3)
			ps.lh.y += t
			ps.rh.y -= t
			switch pipelineResult(el) {
			case 1: // deploy riuscito: esulta
				ps.rh, ps.mood = pt2{8, -57 + 2*math.Sin(f*0.4)}, 1
			case -1: // deploy fallito: mani nei capelli
				ps.lh, ps.rh, ps.mood, ps.lean = pt2{-5, -42}, pt2{5, -42}, -1, -1
			}
		case actServer:
			reach := math.Max(0, math.Sin(float64(el)*0.04)) * 4
			ps = stand()
			ps.rf = pt2{4, 0}
			ps.rh, ps.lean = pt2{11 + reach, -31}, 1+reach*0.3
		case actSleep: // dorme seduto col portatile chiuso
			ps = sitting()
			ps.lh, ps.rh = pt2{-4, -12}, pt2{4, -12}
			ps.lean, ps.sleep = 2+0.4*math.Sin(f*0.04), true
		case actFire: // spegne il rack con l'estintore
			ps = stand()
			ps.rf = pt2{4, 0}
			ps.lh, ps.rh, ps.lean, ps.mood = pt2{7, -27}, pt2{10, -31}, 1.5, -1
		case actCable: // prova a ricollegare il cavo di rete, grattandosi la testa
			reach := math.Max(0, math.Sin(float64(el)*0.05)) * 5
			ps = stand()
			ps.rf = pt2{4, 0}
			ps.rh, ps.lh, ps.lean, ps.mood = pt2{10 + reach, -24}, pt2{-4, -46}, 1.5+reach*0.3, -1
		case actLook: // mano sugli occhi, guarda la notifica
			ps = stand()
			ps.rh, ps.lh, ps.lean = pt2{7, -53}, pt2{-6, -27}, -1
		case actCall: // in call col portatile e le cuffie, parla
			ps = sitting()
			ps.headset = true
			if (p.Frame/20)%3 == 0 {
				ps.mood = 1
			}
		case actWatch: // seduto coi popcorn, ogni tanto ne mangia uno
			ps = sitting()
			ps.lh, ps.rh = pt2{-3, -20}, pt2{4, -21}
			if p.Frame%140 < 30 {
				ps.rh = pt2{5, -44}
			}
		case actEdge: // seduto sul bordo, gambe a penzoloni
			sw := math.Sin(f * 0.07)
			ps = pose{hip: pt2{0, -2}, lf: pt2{6, 12 + 2*sw}, rf: pt2{8, 11 - 2*sw}, lh: pt2{-4, -2}, rh: pt2{5, -2}, lean: 1.5, elbowsOut: true}
		case actLean: // di spalle al muro, mani in tasca, una gamba incrociata
			ps = stand()
			ps.lf, ps.rf = pt2{1, 0}, pt2{-3.5, 0}
			ps.lh, ps.rh, ps.lean = pt2{-3, -21}, pt2{3, -21}, -2.2
		case actPush: // spinge la finestra
			ps = stand()
			ps.lf, ps.rf = pt2{-7, 0}, pt2{3, 0}
			ps.lh, ps.rh, ps.lean = pt2{11, -42}, pt2{12, -35}, 4.5
		case actDesk: // alla scrivania, sulla sedia
			t := math.Sin(f * 1.3)
			ps = pose{hip: pt2{0, -15}, lf: pt2{7, 0}, rf: pt2{9, 0}, lh: pt2{10, -28 + t}, rh: pt2{12, -28 - t}, lean: 1.5}
		case actHammock: // sdraiato sull'amaca, mani dietro la testa
			ps = stand()
			ps.lf, ps.rf = pt2{-1, 0}, pt2{1.5, -1}
			ps.lh, ps.rh, ps.elbowsOut, ps.mood = pt2{-3, -60}, pt2{3, -61}, true, 1
			d.m, d.rot, d.piv = 1, -math.Pi/2, pt2{0, -26}
		case actDance: // venerdì pomeriggio
			b := math.Sin(f * 0.25)
			ps = stand()
			ps.hip.x, ps.hip.y = 2*b, -24+math.Abs(b)
			ps.lf, ps.rf = pt2{-4 + b, -math.Max(0, b) * 3}, pt2{4 + b, -math.Max(0, -b) * 3}
			ps.lh, ps.rh, ps.mood, ps.lean = pt2{-8, -50 - 8*b}, pt2{8, -50 + 8*b}, 1, b
		case actSulk: // braccia incrociate
			ps = stand()
			ps.lh, ps.rh, ps.mood = pt2{4, -36}, pt2{-1.5, -35}, -1
		case actLunch: // seduto col panino, ogni tanto un morso
			ps = sitting()
			ps.lh, ps.rh = pt2{-3, -20}, pt2{6, -26}
			if p.Frame%160 < 35 {
				ps.rh = pt2{5.5, -45}
			}
		case actSnack: // in piedi con la mela
			ps = stand()
			ps.rh = pt2{8, -30}
			if p.Frame%140 < 30 {
				ps.rh = pt2{5.5, -45}
			}
		case actWater: // annaffia la pianta
			ps = stand()
			ps.rh, ps.lean = pt2{11, -30}, 1.5
		case actBoard: // scrive alla lavagna
			ps = stand()
			ps.rf = pt2{4, 0}
			ps.rh, ps.lh = pt2{12 + 2*math.Sin(f*0.13), -46 + 3*math.Sin(f*0.21)}, pt2{-4, -26}
		case actMop: // piegato a strofinare per terra con lo straccio
			ps = stand()
			ps.hip.y += 5
			ps.lf, ps.rf, ps.lean = pt2{-5, 0}, pt2{5, 0}, 5
			ps.rh, ps.lh = pt2{13 + 3*math.Sin(f*0.25), -3}, pt2{6, -10}
		case actRead: // legge un libro
			ps = stand()
			ps.lh, ps.rh = pt2{6, -35}, pt2{9, -35}
		case actBattery: // col portatile, si guarda intorno cercando il caricatore
			ps = sitting()
			ps.mood = -1
			if (el/90)%2 == 1 {
				d.m = -d.m
			}
		default:
			ps = stand()
			ps.rh = pt2{8, -29}
			if p.Frame%150 < 45 { // sorso di caffè
				ps.rh = pt2{4.5, -45.5}
			}
		}
		ps.hip.y += breath
	case p.St == hacking:
		ps = sitting()
		t := math.Sin(f * 2.2)
		ps.lh.y += t
		ps.rh.y -= t
		ps.headset = true
		if float64(p.Timer)/hackTime < 0.18 { // accesso ottenuto
			ps.rh, ps.mood = pt2{8, -57}, 1
		}
	case p.St == climbing: // di fronte alla finestra, una mano dopo l'altra
		a := math.Sin(f * 0.12)
		ps = stand()
		ps.lh, ps.rh = pt2{-2, -58 + 4*a}, pt2{2, -58 - 4*a}
		ps.lf, ps.rf = pt2{-2, -3 + 3*a}, pt2{3, -3 - 3*a}
	case p.St == roping:
		if p.Timer > 0 { // lancia il rampino verso l'alto
			ps = stand()
			ps.rh, ps.lh = pt2{3, -62}, pt2{-6, -25}
		} else { // di spalle, risale la corda
			a := math.Sin(f * 0.15)
			ps = pose{hip: pt2{0, -24}, lh: pt2{-0.6, -58 + 4*a}, rh: pt2{0.6, -58 - 4*a},
				lf: pt2{-1.5, -5 + 2*a}, rf: pt2{1.5, -3 - 2*a}, knee: kneeOut, elbowsOut: true, back: true}
		}
	case p.St == laddering:
		if p.Timer > 0 {
			ps = stand()
			ps.lh, ps.rh = pt2{-4, -40}, pt2{5, -42}
		} else { // di spalle, un piolo alla volta: mano sinistra e piede destro insieme
			a := math.Sin((p.SY - p.Y) / s / 7 * math.Pi)
			ps = pose{hip: pt2{0, -24}, lh: pt2{-5.5, -58 - 3.5*a}, rh: pt2{5.5, -58 + 3.5*a},
				lf: pt2{-4, -1.5 + 3.5*a}, rf: pt2{4, -1.5 - 3.5*a}, knee: kneeOut, elbowsOut: true, back: true}
		}
	case p.St == rocketing:
		ps = stand()
		ps.jet = true
		if p.Timer > 0 { // si accuccia mentre il jetpack si accende
			ps.hip.y += 3
			ps.lf, ps.rf = pt2{-4, 0}, pt2{4, 0}
			ps.lh, ps.rh = pt2{-7, -28}, pt2{7, -28}
		} else {
			ps.lf, ps.rf = pt2{-2, 0.5}, pt2{1.5, -0.5}
			ps.lh, ps.rh = pt2{2, -31}, pt2{6, -30}
			d.rot, d.piv = clamp(p.VX/s*0.07, -0.45, 0.45), pt2{0, -30}
		}
	case p.St == parachute:
		sway := math.Sin(f * 0.04)
		g.drawCanopy(d, 1-float64(p.Timer)/20)
		ps = stand()
		ps.lh, ps.rh = pt2{-6, -58}, pt2{6, -58}
		ps.lf, ps.rf = pt2{-2, 0}, pt2{2, -1}
		d.rot, d.piv = sway*0.15, pt2{0, -58}
	case p.St == dragged: // pendola sotto al cursore
		a := math.Sin(f * 0.2)
		ps = stand()
		ps.lf, ps.rf = pt2{-2, 0}, pt2{2.5, -0.6}
		ps.lh, ps.rh = pt2{-9, -52 + 3*a}, pt2{9, -52 - 3*a}
		ps.mood = -1
		d.rot, d.piv = clamp(g.dvx/s*0.05, -0.7, 0.7)+math.Sin(f*0.08)*0.08, pt2{0, -56}
	default: // in caduta: agita braccia e gambe
		fl := math.Sin(f * 0.6)
		ps = stand()
		ps.lf, ps.rf = pt2{-6, -2 * fl}, pt2{6, -1 + 2*fl}
		ps.lh, ps.rh = pt2{-11, -55 + 5*fl}, pt2{11, -55 - 5*fl}
		ps.mood = -1
	}

	if p == g.pet {
		ps.w = g.wear
		g.dress(g.look, &ps)
		stand := p.St == walking || (p.St == idle && p.Act != actSleep && p.Act != actLaptop && p.Act != actCall && p.Act != actWatch && p.Act != actBattery)
		if p.Energy < 0.45 && stand { // stanco: spalle curve
			ps.lean += 1.2
			ps.hip.y += 0.6
		}
		ps.tired = p.Energy < 0.45
		ps.drowsy = g.st.Needs.Sleepy > 0.7
		if p.Surf > 0 && (p.St == walking || p.St == idle) { // la finestra si muove: braccia larghe, ginocchia piegate
			ps.lh, ps.rh = pt2{-14, -46}, pt2{14, -46}
			ps.hip.y += 3
			ps.lf.x, ps.rf.x = ps.lf.x-2, ps.rf.x+2
		}
		if p.St == idle && p.Act == actPeek { // si sporge dal bordo della finestra
			ps.lean += 2.5
			ps.rh = pt2{7, -42}
		}
		ps.yawn = g.tick < g.yawnUntil
		if p.St == walking && !p.Carry && p.FidT == 0 && p.Speed > 0.3*s { // l'umore si vede nel passo
			u := math.Mod(p.Dist/s/26, 1)
			switch {
			case g.angry(): // pestoni, busto in avanti
				ps.lean += 1.6
				ps.mood = -1
			case g.mood < -0.2: // giù di morale: spalle basse, braccia molli
				ps.lean += 2.2
				ps.hip.y += 1
				ps.lh.x *= 0.4
				ps.rh.x *= 0.4
			case g.mood > 0.5: // contento: passo saltellante
				ps.hip.y -= math.Abs(math.Sin(2*math.Pi*u)) * 1.8
				ps.lh.y -= 1.5
				ps.rh.y -= 1.5
			}
		}
		if g.grudge() && ps.mood == 0 && (p.St == walking || p.St == idle) {
			ps.mood = -1
		}
		if p.Dizzy > 0 && (p.St == walking || p.St == idle) { // barcolla
			d.rot, d.piv = math.Sin(f*0.12)*0.12, pt2{0, 0}
		}
	}
	if p == g.pet && ps.mood == 0 && (p.St == walking || p.St == idle) { // umore di fondo
		switch {
		case g.mood > 0.5:
			ps.mood = 1
		case g.mood < -0.5:
			ps.mood = -1
		}
	}
	if p == g.pet && g.tripT > 0 { // inciampato: giù a faccia avanti e su, come il collega
		k := math.Min(float64(75-g.tripT), float64(g.tripT)) / 37
		d.rot, d.piv, ps.mood = 1.25*math.Min(1, k)*math.Copysign(1, d.m), pt2{6, 0}, -1
	}
	if p == g.colleague && g.colTrip > 0 { // inciampa: cade in avanti e si rialza
		k := math.Min(float64(70-g.colTrip), float64(g.colTrip)) / 35
		d.rot, d.piv, ps.mood = 1.25*k*math.Copysign(1, d.m), pt2{6, 0}, -1
	}
	if p.FidT > 0 {
		switch p.Fidget {
		case fidScratch:
			ps.rh = pt2{2 + math.Sin(f*0.8), -58}
		case fidGlasses:
			ps.rh = pt2{5.5, -51.5}
		case fidWatch:
			ps.lh, ps.rh = pt2{3, -37}, pt2{6, -33}
		case fidStretch:
			ps.lh, ps.rh, ps.lean = pt2{-5, -68}, pt2{5, -68}, -1.5
		case fidKnock:
			ps.rh = pt2{13, -44 + 2*math.Sin(f*0.9)}
		case fidShake: // si scrolla come un cane bagnato
			ps.lh, ps.rh = pt2{-10, -30}, pt2{10, -30}
			d.rot, d.piv = math.Sin(f*1.1)*0.22, pt2{0, -8}
		case fidShiver: // braccia strette, trema
			ps.lh, ps.rh, ps.mood = pt2{4, -36}, pt2{-1.5, -35}, -1
			d.fx += math.Sin(f*2.3) * 0.5 * s
		case fidShh: // dito sulle labbra
			ps.rh = pt2{5.5, -46.5}
		case fidPetCat: // accovacciato, la mano che passa sulla schiena del gatto
			ps.hip, ps.lf, ps.rf, ps.knee = pt2{-2, -15}, pt2{-7, 0}, pt2{5, 0}, kneeFwd
			ps.rh, ps.lh, ps.lean, ps.mood = pt2{11 + 3*math.Sin(f*0.12), -12}, pt2{1, -16}, 3, 1
		case fidBelly: // mano sulla pancia
			ps.lh, ps.rh, ps.mood = pt2{3, -29}, pt2{6, -27 + 0.6*math.Sin(f*0.3)}, -1
		case fidTap: // tamburella con le dita sul fianco
			ps.rh = pt2{8, -23 + 1.2*math.Abs(math.Sin(f*0.6))}
		case fidFan: // si sventola con la mano davanti alla faccia
			ps.rh, ps.mood = pt2{6 + 2*math.Sin(f*0.9), -56}, -1
		case fidPose: // in posa: braccia in alto a V
			ps.lh, ps.rh, ps.mood = pt2{-10, -62}, pt2{10, -62}, 1
		case fidEars: // si tappa le orecchie
			ps.lh, ps.rh, ps.mood = pt2{-3.5, -51}, pt2{6.5, -51}, -1
		}
	}
	if p.Wave > 0 && (p.St == walking || p.St == idle) { // saluta
		ps.rh, ps.mood = pt2{7 + 2.5*math.Sin(f*0.5), -58}, 1
	} else if p.Mug && p.St == walking {
		ps.rh = pt2{8, -29}
	}
	switch p.St {
	case laddering:
		g.drawLadder(screen)
	case roping:
		g.drawRope(screen)
	}
	if p.St == walking || p.St == idle || p.St == hacking {
		g.drawShadow(screen, fx, fy)
	}
	lamp := p == g.pet && g.night && !(p.St == idle && (p.Act == actSleep || p.Act == actHammock))
	if lamp { // alone della lampada frontale
		cx, cy := d.pt(0, -32)
		vector.FillCircle(screen, cx, cy, float32(34*s), color.NRGBA{0xFF, 0xE8, 0x9A, 0x14}, true)
	}
	g.drawBehind(d, ps)
	g.drawMan(d, ps)
	g.drawProp(d, ps, f)
	if p == g.pet && g.cat.visible {
		c := &g.cat
		cd := drawer{dst: screen, fx: c.X, fy: c.Y, s: s, m: c.Dir}
		if c.Dir == 0 {
			cd.m = 1
		}
		g.paintCat(cd)
	}
	if lamp && !ps.back {
		g.drawHeadlamp(d, ps)
	}
	if p == g.pet && (g.sweat || g.tick < g.hotUntil) { // RAM satura: gocce di sudore
		for k := 0.0; k < 2; k++ {
			u := math.Mod(f*0.03+k*0.5, 1)
			x := (7 + 2*u) * (2*k - 1)
			r, al := 1.7*(1-u*0.3), uint8(255*(1-u))
			d.circle(x, -58+9*u, r+0.5, color.RGBA{0x1F, 0x5F, 0x9E, al})
			d.circle(x, -58+9*u, r, color.RGBA{0x8E, 0xC9, 0xF0, al})
		}
	}
	if p.Dizzy > 0 { // stelline che girano intorno alla testa
		for k := 0.0; k < 3; k++ {
			a := f*0.12 + k*2.1
			d.circle(8*math.Cos(a), -62+2.5*math.Sin(a), 1.6, outline)
			d.circle(8*math.Cos(a), -62+2.5*math.Sin(a), 1.1, ledAmber)
		}
	}
	g.occlude(screen)
	if p.St == hacking {
		g.drawHack(screen)
	}
}

// pipelineResult: ogni ciclo di 360 frame la pipeline fa build, test, deploy (90 frame l'una),
// poi per 90 frame mostra l'esito: 1 riuscito, -1 fallito (un ciclo su tre), 0 ancora in corso.
func pipelineResult(el int) int {
	if el%360 < 270 {
		return 0
	}
	if (el/360)%3 == 1 {
		return -1
	}
	return 1
}

func (g *Game) drawMan(d drawer, ps pose) {
	sh := pt2{ps.hip.x + ps.lean, ps.hip.y - 18} // centro delle spalle
	hd := pt2{sh.x + ps.lean*0.4, sh.y - 8.5}
	if ps.sleep { // testa ciondolante
		hd.y += 1.5
	} // centro della testa

	leg := func(side float64, foot pt2, c color.Color) {
		hp := pt2{ps.hip.x + side*2.8, ps.hip.y}
		ank := pt2{foot.x, foot.y - 2.2}
		pref := pt2{1, 0.2}
		switch ps.knee {
		case kneeOut:
			pref = pt2{side, 0.2}
		case kneeOutUp:
			pref = pt2{side * 0.6, -1}
		}
		kn := ik(hp, ank, 11.8, 11.8, pref)
		two(d, func(d drawer) {
			d.poly(5.4, c, hp, kn, ank)
			d.fill(white, pt2{foot.x - 2.6, foot.y - 3.4}, pt2{foot.x + 1.2, foot.y - 3.6}, pt2{foot.x + 3.8, foot.y - 2.1},
				pt2{foot.x + 5, foot.y - 0.9}, pt2{foot.x + 5, foot.y}, pt2{foot.x - 2.8, foot.y})
			if d.o == 0 {
				d.poly(1.1, sole, pt2{foot.x - 2.6, foot.y - 0.5}, pt2{foot.x + 4.8, foot.y - 0.5})
				d.poly(0.9, orange, pt2{foot.x - 0.6, foot.y - 2.4}, pt2{foot.x + 2.6, foot.y - 1.6})
			}
		})
	}
	arm := func(side float64, hand pt2, c color.Color) {
		sp := pt2{sh.x + side*5.6, sh.y + 1.6}
		pref := pt2{-1, 0.3} // gomito indietro
		if ps.elbowsOut {
			pref = pt2{side, 0.2}
		}
		el := ik(sp, hand, 9.5, 9, pref)
		two(d, func(d drawer) {
			d.poly(4.7, c, sp, el)
			d.poly(4.2, c, el, hand)
			d.circle(hand.x, hand.y, 2.1, skin)
			if d.o == 0 && side < 0 { // orologio
				w := lerp(hand, el, 0.25)
				d.circle(w.x, w.y, 1.3, dark)
				d.circle(w.x, w.y, 0.6, ledGreen)
			}
		})
	}

	if ps.jet { // jetpack sulla schiena
		two(d, func(d drawer) {
			d.rect(sh.x-11.5, sh.y+1, sh.x-5.5, sh.y+15, metalDk)
			d.rect(sh.x-11, sh.y+15, sh.x-9, sh.y+17, dark)
			d.rect(sh.x-8, sh.y+15, sh.x-6, sh.y+17, dark)
		})
		if g.cur.Timer == 0 || g.cur.Frame%4 < 2 { // fiamme tremolanti
			fl := 11 + 4*math.Sin(float64(g.cur.Frame)*1.7)
			if g.cur.Timer > 0 {
				fl *= 0.5 // in accensione
			}
			for _, x := range []float64{sh.x - 10, sh.x - 7} {
				d.fill(color.RGBA{0xFF, 0x6A, 0x1A, 0xd0}, pt2{x - 1.8, sh.y + 17}, pt2{x + 1.8, sh.y + 17}, pt2{x, sh.y + 17 + fl})
				d.fill(color.RGBA{0xFF, 0xE0, 0x6A, 0xff}, pt2{x - 0.8, sh.y + 17}, pt2{x + 0.8, sh.y + 17}, pt2{x, sh.y + 17 + fl*0.55})
			}
		}
	}

	leg(-1, ps.lf, g.look.jeansD) // gamba dietro, più scura
	leg(1, ps.rf, g.look.jeans)
	two(d, func(d drawer) { d.circle(sh.x-1.6, sh.y-0.5, 4.6, g.look.hoodieD) })                       // cappuccio
	two(d, func(d drawer) { d.poly(3.8, skin, pt2{sh.x + 0.4, sh.y + 1}, pt2{hd.x + 0.4, hd.y + 4}) }) // collo
	arm(-1, ps.lh, g.look.hoodieD)                                                                     // braccio dietro
	if ps.back {
		two(d, func(d drawer) {
			d.fill(g.look.hoodie, pt2{sh.x - 7.6, sh.y - 0.2}, pt2{sh.x + 7.6, sh.y - 0.2}, pt2{ps.hip.x + 6.6, ps.hip.y + 1.8}, pt2{ps.hip.x - 6.6, ps.hip.y + 1.8})
		})
		two(d, func(d drawer) {
			d.fill(g.look.hoodieD, pt2{sh.x - 4.5, sh.y}, pt2{sh.x + 4.5, sh.y}, pt2{sh.x + 2.5, sh.y + 6.5}, pt2{sh.x - 2.5, sh.y + 6.5})
		})
	} else {
		two(d, func(d drawer) {
			d.fill(g.look.tee, pt2{sh.x - 6.6, sh.y + 0.6}, pt2{sh.x + 6.6, sh.y + 0.6}, pt2{ps.hip.x + 5.7, ps.hip.y + 0.5}, pt2{ps.hip.x - 5.7, ps.hip.y + 0.5})
		})
		two(d, func(d drawer) { d.rect(ps.hip.x-5.9, ps.hip.y-0.8, ps.hip.x+5.9, ps.hip.y+1.1, belt) })
		d.rect(ps.hip.x+1.4, ps.hip.y-0.7, ps.hip.x+3.2, ps.hip.y+1, metal) // fibbia
		if g.look.logo {
			d.logo(g.spark, sh.x*0.6+ps.hip.x*0.4+0.2, sh.y+6.5, 0.2)
		}
		two(d, func(d drawer) {
			d.fill(g.look.hoodie, pt2{sh.x - 7.6, sh.y - 0.2}, pt2{sh.x - 2.4, sh.y + 0.4}, pt2{ps.hip.x - 3.4, ps.hip.y + 1.8}, pt2{ps.hip.x - 6.6, ps.hip.y + 1.8})
		})
		two(d, func(d drawer) {
			d.fill(g.look.hoodie, pt2{sh.x + 2.6, sh.y + 0.4}, pt2{sh.x + 7.6, sh.y - 0.2}, pt2{ps.hip.x + 6.6, ps.hip.y + 1.8}, pt2{ps.hip.x + 3.6, ps.hip.y + 1.8})
		})
		d.poly(0.6, white, pt2{sh.x - 2.2, sh.y + 1}, pt2{sh.x - 2.6, sh.y + 6}) // lacci del cappuccio
		d.poly(0.6, white, pt2{sh.x + 2.8, sh.y + 1}, pt2{sh.x + 3.1, sh.y + 5.5})
	}
	arm(1, ps.rh, g.look.hoodie)
	if !ps.headset { // cuffie al collo
		two(d, func(d drawer) {
			d.poly(1.6, dark, pt2{sh.x - 4.6, sh.y - 1.2}, pt2{sh.x + 0.3, sh.y + 2.4}, pt2{sh.x + 5, sh.y - 1.2})
			d.circle(sh.x-4.6, sh.y-1.2, 1.9, dark)
			d.circle(sh.x+5, sh.y-1.2, 1.9, dark)
		})
	}
	if ps.w.scarf { // sciarpa a righe con un lembo che pende
		red := color.RGBA{0xC8, 0x32, 0x32, 0xff}
		two(d, func(d drawer) {
			d.poly(3.4, red, pt2{sh.x - 3.6, sh.y - 1}, pt2{sh.x + 0.5, sh.y + 0.6}, pt2{sh.x + 4.2, sh.y - 1})
			if !ps.back {
				d.poly(2.6, red, pt2{sh.x + 2.4, sh.y}, pt2{sh.x + 3.2, sh.y + 8})
			}
		})
		d.poly(0.8, white, pt2{sh.x + 2.6, sh.y + 3}, pt2{sh.x + 3.5, sh.y + 3})
		d.poly(0.8, white, pt2{sh.x + 2.8, sh.y + 5.5}, pt2{sh.x + 3.7, sh.y + 5.5})
	}
	g.drawHead(d, ps, hd)
	g.drawHat(d, ps, hd)
}

func (g *Game) drawHead(d drawer, ps pose, hd pt2) {
	at := func(pts ...pt2) []pt2 { // coordinate relative al centro della testa
		for i := range pts {
			pts[i].x += hd.x
			pts[i].y += hd.y
		}
		return pts
	}
	if ps.back {
		two(d, func(d drawer) {
			d.circle(hd.x-6, hd.y+0.8, 1.5, skin)
			d.circle(hd.x+6, hd.y+0.8, 1.5, skin)
			d.circle(hd.x, hd.y-0.4, 6.6, g.look.hair)
		})
		return
	}
	if g.look.longHair { // capelli lunghi fino alle spalle
		two(d, func(d drawer) {
			d.fill(g.look.hair, at(pt2{-7, -2}, pt2{-3, -7.5}, pt2{3, -7.5}, pt2{6.5, -3}, pt2{5, 9}, pt2{-7.5, 9})...)
		})
	}
	two(d, func(d drawer) { d.circle(hd.x-0.8, hd.y-0.8, 6.6, g.look.hair) })
	two(d, func(d drawer) { d.circle(hd.x+0.6, hd.y+0.4, 6, skin) })
	d.circle(hd.x-2.8, hd.y+0.8, 1.5, skin) // orecchio
	d.circle(hd.x-2.8, hd.y+0.8, 0.6, skinDk)
	if g.look.beard {
		d.fill(beard, at(pt2{-3.8, 1.5}, pt2{-2.5, 4.5}, pt2{0.5, 6.4}, pt2{3.5, 6.4}, pt2{6, 4.6}, pt2{6.6, 2.5}, pt2{5.2, 3.4}, pt2{3.6, 4.3}, pt2{1.6, 4.1}, pt2{-1, 3.2})...)
	}
	two(d, func(d drawer) { // capelli con ciuffo
		d.fill(g.look.hair, at(pt2{-6.9, 0.5}, pt2{-6.6, -4}, pt2{-3, -7.4}, pt2{2, -7.8}, pt2{5.6, -5.8}, pt2{7, -3}, pt2{5.8, -3.3},
			pt2{3.5, -4.5}, pt2{0.5, -3.9}, pt2{-2.2, -4.3}, pt2{-3.8, -2}, pt2{-4.8, 1.5})...)
	})
	d.poly(0.7, skinDk, at(pt2{6.3, 0.6}, pt2{7.2, 2.4}, pt2{6.3, 2.6})...) // naso
	brow := 0.0
	if ps.mood < 0 {
		brow = 0.6
	}
	d.poly(0.7, g.look.hair, at(pt2{0.4, -2.3}, pt2{2.4, -2.7 - brow})...)
	d.poly(0.7, g.look.hair, at(pt2{4, -2.7 - brow}, pt2{5.8, -2.3})...)
	for _, x := range []float64{1.5, 4.9} { // occhiali e occhi
		a, b := d.pt(hd.x+x, hd.y+0.2)
		if ps.w.shades { // occhiali da sole
			vector.FillCircle(d.dst, a, b, float32(2*d.s), dark, true)
			continue
		}
		if g.look.glasses {
			vector.StrokeCircle(d.dst, a, b, float32(1.9*d.s), float32(0.75*d.s), outline, true)
		}
		if ps.tired { // occhiaie
			d.poly(0.5, color.RGBA{0x9C, 0x7A, 0x8C, 0xff}, at(pt2{x - 0.8, 2.1}, pt2{x + 1, 2.1})...)
		}
		if (g.cur.Frame+40)%230 < 6 || ps.sleep || ps.yawn {
			d.poly(0.5, outline, at(pt2{x - 0.6, 0.4}, pt2{x + 1, 0.4})...)
		} else {
			ox, oy := 0.4, 0.3
			if g.cur == g.pet && !ps.back { // segue il cursore con lo sguardo
				a, b := d.pt(hd.x+x, hd.y)
				dx, dy := (g.cx-float64(a))*math.Copysign(1, d.m), g.cy-float64(b)
				if math.Hypot(dx, dy) < 450*d.s {
					ox, oy = 0.25+clamp(dx/(90*d.s), -1, 1)*0.6, 0.3+clamp(dy/(90*d.s), -1, 1)*0.45
				}
			}
			d.circle(hd.x+x+ox, hd.y+oy, 0.65, outline)
			if ps.drowsy { // palpebra a metà
				d.poly(1.1, skin, at(pt2{x - 0.9, -0.5}, pt2{x + 1.2, -0.5})...)
				d.poly(0.5, outline, at(pt2{x - 0.8, 0.1}, pt2{x + 1.1, 0.1})...)
			}
		}
	}
	if g.look.glasses {
		d.poly(0.7, outline, at(pt2{3.3, 0}, pt2{3.1, 0})...)
		d.poly(0.7, outline, at(pt2{-0.4, 0}, pt2{-2, 0.3})...)
	}
	mouth := []pt2{{3.4, 4.6}, {4.3, 4.5}, {5.2, 4.4}}
	switch ps.mood {
	case 1:
		mouth = []pt2{{3.2, 4.2}, {4.2, 4.9}, {5.4, 4.2}}
	case -1:
		mouth = []pt2{{3.2, 4.9}, {4.2, 4.4}, {5.4, 4.9}}
	}
	if ps.yawn { // bocca spalancata
		d.circle(hd.x+4.3, hd.y+4.6, 1.5, color.RGBA{0x6A, 0x2B, 0x24, 0xff})
	} else {
		d.poly(0.7, color.RGBA{0x8A, 0x4B, 0x3A, 0xff}, at(mouth...)...)
	}
	if ps.headset { // cuffie in testa col microfono
		two(d, func(d drawer) {
			d.poly(1.5, dark, at(pt2{-3.4, -1}, pt2{-3, -6.8}, pt2{1, -8.4}, pt2{4.6, -7})...)
			d.circle(hd.x-2.8, hd.y+0.8, 2.6, dark)
			d.poly(0.8, dark, at(pt2{-1.8, 2.4}, pt2{1.5, 5.6}, pt2{3, 5.6})...)
		})
		d.circle(hd.x-2.8, hd.y+0.8, 1.1, orange)
	}
}

// drawBehind: oggetti dietro al personaggio (il rack di server).
func (g *Game) drawBehind(d drawer, ps pose) {
	p := g.cur
	if p.St != idle || (p.Act != actServer && p.Act != actFire && p.Act != actCable) || p.Speed > 0.25*g.world.S {
		return
	}
	two(d, func(d drawer) { d.rect(13, -42, 30, 0, color.RGBA{0x3A, 0x3F, 0x47, 0xff}) })
	for i := 0; i < 7; i++ { // unità del rack con LED che lampeggiano
		y := -39 + float64(i)*5.5
		d.rect(14.5, y, 28.5, y+4, rackDark)
		for j := 0; j < 3; j++ {
			c := ledGreen
			if (p.Frame/(7+i*3+j*5)+i+j)%4 == 0 {
				c = rackDark
			} else if (i+j)%5 == 3 {
				c = ledAmber
			}
			if p == g.pet && g.rackRed && p.Act == actServer { // un servizio non risponde: rack tutto rosso
				c = ledRed
				if (p.Frame/12+i)%2 == 0 {
					c = rackDark
				}
			}
			d.circle(16.5+float64(j)*2.2, y+2, 0.6, c)
		}
		d.rect(23, y+1.3, 27.5, y+2.7, color.RGBA{0x14, 0x17, 0x1B, 0xff}) // porte di rete
	}
	blue := color.RGBA{0x3B, 0x82, 0xF6, 0xff}
	f, el := float64(p.Frame), float64(p.Frame-p.ActAt)
	switch p.Act {
	case actServer:
		d.poly(0.9, blue, ps.rh, pt2{(ps.rh.x + 25) / 2, ps.rh.y + 7}, pt2{25, -23})
	case actCable: // cavo staccato che penzola fino alla sua mano
		d.poly(0.9, blue, pt2{25, -23}, pt2{24, -6}, pt2{ps.rh.x + 3, ps.rh.y + 4}, ps.rh)
	case actFire: // fiamme sul rack che si abbassano mentre le spegne
		k := clamp(1-el/360, 0, 1)
		for j := 0.0; j < 3; j++ {
			x := 16 + j*5.5
			h := (6 + 3*math.Sin(f*0.7+j*2)) * k
			d.fill(color.RGBA{0xFF, 0x5A, 0x1F, 0xe0}, pt2{x - 3, -42}, pt2{x + 3, -42}, pt2{x + math.Sin(f*0.3+j), -42 - h})
			d.fill(color.RGBA{0xFF, 0xD3, 0x4A, 0xff}, pt2{x - 1.4, -42}, pt2{x + 1.4, -42}, pt2{x, -42 - h*0.55})
		}
	}
}

func (g *Game) drawProp(d drawer, ps pose, f float64) {
	p := g.cur
	if p == g.colleague && g.colCake && g.colPhase == 1 {
		g.drawCake(d, f)
	}
	if p == g.pet && p.St == idle {
		if g.days.halloween {
			g.drawPumpkin(d)
		}
		if g.days.birthday && p.Act == actCoffee {
			g.drawCake(d, f)
		}
	}
	if ps.w.umbrella && !p.Carry && (p.St == walking || (p.St == idle && (p.Act == actCoffee || p.Act == actLook || p.Act == actSulk))) {
		g.drawUmbrella(d, ps.lh)
	}
	switch {
	case p.St == walking && p.Carry && p.Load == loadBag:
		g.drawBag(d, ps.rh)
	case p.St == walking && p.Carry && p.Load == loadCart:
		g.drawCart(d)
	case p.St == walking && p.Carry:
		g.drawContainer(d)
	case p.St == walking && p.Mug && p.Wave == 0:
		g.drawMug(d, ps.rh, true, f)
	case p.St == hacking:
		g.drawLaptop(d, f, true)
	case p.St != idle || p.Speed > 0.25*g.world.S:
	case p.Act == actLaptop:
		g.drawLaptop(d, f, false)
		g.drawPipeline(d, p.Frame-p.ActAt)
		if p.Duck {
			g.drawDuck(d)
		}
	case p.Act == actCoffee:
		g.drawMug(d, ps.rh, p.Frame%150 >= 45, f)
	case p.Act == actSleep:
		two(d, func(d drawer) { d.rect(-12, -13.5, 12, -10.5, metal) }) // portatile chiuso
		g.drawZ(d, f)
	case p.Act == actFire:
		g.drawExtinguisher(d, f)
	case p.Act == actCable:
		g.drawNetIcon(d)
	case p.Act == actCall:
		g.laptopBody(d)
	case p.Act == actWatch:
		g.drawPopcorn(d)
	case p.Act == actDance:
		for k := 0.0; k < 3; k++ {
			t := math.Mod(f*0.012+k/3, 1)
			x, y := d.pt(-14+k*12+math.Sin(f*0.1+k)*3, -50-t*30)
			g.uiText(d.dst, "♪", float64(x), float64(y), 13, color.NRGBA{0xE8, 0x5D, 0xC4, uint8(255 * (1 - t))})
		}
	case p.Act == actBattery:
		g.laptopBody(d)
		g.drawCharger(d)
		g.drawBatteryIcon(d)
	case p.Act == actLunch:
		g.drawSandwich(d, ps.rh)
	case p.Act == actSnack:
		g.drawApple(d, ps.rh)
	case p.Act == actWater:
		g.drawCan(d, ps.rh, f)
	case p.Act == actBoard:
		two(d, func(d drawer) { d.rect(ps.rh.x-0.6, ps.rh.y-3, ps.rh.x+0.6, ps.rh.y+0.5, ledRed) }) // pennarello
	case p.Act == actMop:
		two(d, func(d drawer) {
			d.fill(color.RGBA{0x5B, 0x8F, 0xC9, 0xff}, pt2{ps.rh.x - 3, ps.rh.y - 1}, pt2{ps.rh.x + 4, ps.rh.y - 1.5}, pt2{ps.rh.x + 4, ps.rh.y + 2.5}, pt2{ps.rh.x - 3, ps.rh.y + 2.5})
		})
	case p.Act == actRead:
		two(d, func(d drawer) {
			d.fill(color.RGBA{0x2F, 0x4E, 0x8C, 0xff}, pt2{4, -41}, pt2{11, -42}, pt2{11, -32}, pt2{4, -31})
		})
		d.poly(0.6, white, pt2{7.5, -41.5}, pt2{7.5, -31.5})
	}
}

// drawContainer: container navale portato sopra la testa (i deploy si spediscono così).
func (g *Game) drawContainer(d drawer) {
	y := -62 + math.Sin(g.cur.Dist/g.world.S*2*math.Pi/13)*0.6
	two(d, func(d drawer) { d.rect(-15, y-13, 15, y, color.RGBA{0x2D, 0x7F, 0xD3, 0xff}) })
	for x := -12.5; x <= 12.5; x += 3.1 {
		d.poly(0.7, color.RGBA{0x1F, 0x5F, 0xA3, 0xff}, pt2{x, y - 11.5}, pt2{x, y - 1.5})
	}
	d.rect(-15, y-13, 15, y-11.8, color.RGBA{0x6F, 0xB2, 0xF0, 0xff})
}

// drawPipeline: tre fasi (build, test, deploy) sopra la testa, grigie, gialle mentre girano, poi verdi o rosse.
func (g *Game) drawPipeline(d drawer, el int) {
	cyc := el % 360
	res := pipelineResult(el)
	gray := color.RGBA{0x9A, 0xA0, 0xA6, 0xff}
	const y = -50.0
	d.poly(0.8, gray, pt2{-8, y}, pt2{8, y})
	for i := 0; i < 3; i++ {
		c := gray
		switch stage := cyc / 90; {
		case i < stage:
			c = ledGreen
			if i == 2 && res == -1 {
				c = ledRed
			}
		case i == stage && math.Sin(float64(el)*0.25) > -0.3: // fase in corso: lampeggia
			c = ledAmber
		}
		x := -8 + float64(i)*8
		d.circle(x, y, 2.4, outline)
		d.circle(x, y, 1.8, c)
	}
}

// drawLaptop: portatile in grembo visto da dietro col logo; righe di codice che salgono o luce verde se sta hackerando.
func (g *Game) drawLaptop(d drawer, f float64, hack bool) {
	g.laptopBody(d)
	if hack {
		a := uint8(120 + 80*math.Sin(f*0.3))
		d.poly(1.2, color.NRGBA{hackGreen.R, hackGreen.G, hackGreen.B, a}, pt2{-12, -28.6}, pt2{12, -28.6})
		return
	}
	for k := 0; k < 4; k++ {
		t := math.Mod(f+float64(k)*37, 140) / 140
		x := -15 + float64(k)*9 + math.Sin(f*0.05+float64(k))*2
		y := -44 - t*30
		c := color.NRGBA{0x6C, 0xC6, 0x6C, uint8(230 * (1 - t))}
		if k%2 == 1 {
			c = color.NRGBA{orange.R, orange.G, orange.B, uint8(230 * (1 - t))}
		}
		d.poly(1.4, c, pt2{x, y}, pt2{x + 3 + float64(k%3)*2, y})
	}
}

func (g *Game) drawMug(d drawer, h pt2, steam bool, f float64) {
	two(d, func(d drawer) {
		d.rect(h.x-1, h.y-4.5, h.x+3.8, h.y+1.5, white)
		d.poly(1, white, pt2{h.x + 3.8, h.y - 3.2}, pt2{h.x + 5.3, h.y - 1.6}, pt2{h.x + 3.8, h.y})
	})
	d.poly(1, orange, pt2{h.x - 1, h.y - 2.2}, pt2{h.x + 3.8, h.y - 2.2})
	if steam {
		for k := 0.0; k < 2; k++ {
			t := math.Mod(f+k*30, 60) / 60
			x := h.x + 0.5 + k*2 + math.Sin(f*0.2+k)
			d.poly(0.9, color.NRGBA{0xDD, 0xDD, 0xDD, uint8(200 * (1 - t))}, pt2{x, h.y - 6.5 - t*7}, pt2{x, h.y - 8.5 - t*7})
		}
	}
}

// occlude cancella le parti coperte dalle finestre sopra quella su cui si trova: così ci passa dietro.
func (g *Game) occlude(screen *ebiten.Image) {
	p := g.cur
	if p.On == 0 || (p.St != walking && p.St != idle && p.St != climbing && p.St != hacking) {
		return
	}
	_, idx, ok := g.world.find(p.On)
	if !ok {
		return
	}
	for _, r := range g.world.Wins[:idx] {
		screen.SubImage(image.Rect(int(r.L), int(r.T), int(r.R), int(r.B))).(*ebiten.Image).Clear()
	}
}

func (g *Game) drawShadow(dst *ebiten.Image, fx, fy float64) {
	s := g.world.S
	w := float64(g.shadow.Bounds().Dx())
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-w/2, -w/2)
	op.GeoM.Scale(26*s/w, 5*s/w)
	op.GeoM.Translate(fx, fy)
	if g.night { // di notte l'ombra è più tenue
		op.ColorScale.ScaleAlpha(0.45)
	}
	dst.DrawImage(g.shadow, op)
}

func strokeLine(dst *ebiten.Image, x0, y0, x1, y1, w float64, c color.Color) {
	vector.StrokeLine(dst, float32(x0), float32(y0), float32(x1), float32(y1), float32(w), c, true)
}

func strokeQuad(dst *ebiten.Image, x0, y0, cx, cy, x1, y1, w float64, c color.Color) {
	var p vector.Path
	p.MoveTo(float32(x0), float32(y0))
	p.QuadTo(float32(cx), float32(cy), float32(x1), float32(y1))
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(c)
	vector.StrokePath(dst, &p, &vector.StrokeOptions{Width: float32(w), LineCap: vector.LineCapRound}, op)
}

// drawHook: rampino a tre punte agganciato al bordo.
func (g *Game) drawHook(dst *ebiten.Image, x, y float64) {
	d := drawer{dst: dst, fx: x, fy: y, s: g.world.S, m: 1}
	two(d, func(d drawer) {
		d.poly(1.4, metalDk, pt2{-3.5, -3}, pt2{-2.5, 0}, pt2{0, 1}, pt2{2.5, 0}, pt2{3.5, -3})
		d.poly(1.6, metalDk, pt2{0, 1}, pt2{0, 6})
	})
}

// drawRope: il rampino sale dritto fino al bordo, poi la corda pende verticale e lui ci si arrampica.
func (g *Game) drawRope(dst *ebiten.Image) {
	p, s := g.cur, g.world.S
	w := 1.7 * s
	if p.Timer > 0 {
		k := 1 - float64(p.Timer)/throwTime
		k = 1 - (1-k)*(1-k) // rallenta in cima
		hx, hy := p.X+3*p.Face*s, p.Y-62*s
		kx, ky := hx+(p.AX-hx)*k, hy+(p.AY-hy)*k
		strokeQuad(dst, hx, hy, (hx+kx)/2+4*s, (hy+ky)/2, kx, ky, w, rope)
		g.drawHook(dst, kx, ky)
		return
	}
	sw := math.Sin(float64(p.Frame)*0.07) * 4 * s
	strokeQuad(dst, p.AX, p.AY, p.AX, p.Y, p.AX+sw, p.Y+10*s, w, rope)
	g.drawHook(dst, p.AX, p.AY)
}

// drawLadder: scala telescopica che si allunga dal bordo di partenza fin sopra quello di arrivo.
func (g *Game) drawLadder(dst *ebiten.Image) {
	p, s := g.cur, g.world.S
	top := p.AY - 8*s
	if p.Timer > 0 {
		top = p.SY - (p.SY-top)*(1-float64(p.Timer)/ladderTime)
	}
	x := p.SX
	for pass, c := range []color.Color{outline, metal} {
		o := float64(1-pass) * 1.4 * s
		for _, dx := range []float64{-6, 6} {
			strokeLine(dst, x+dx*s, p.SY, x+dx*s, top, 1.8*s+o, c)
		}
		for y := p.SY - 5*s; y > top+3*s; y -= 10 * s {
			strokeLine(dst, x-6*s, y, x+6*s, y, 1.3*s+o, c)
		}
	}
}

// drawCanopy: vela che si apre (open 0..1) sopra le mani; ruota col corpo attorno al perno.
func (g *Game) drawCanopy(d drawer, open float64) {
	d.m = 1
	r := 32 * (0.25 + 0.75*open)
	cy := -58 - 44*(0.4+0.6*open)
	for _, k := range []float64{-0.96, -0.35, 0.35, 0.96} {
		d.poly(0.6, cord, pt2{math.Copysign(6, k), -58}, pt2{k * r, cy + 1})
	}
	cx, cyy := d.pt(0, cy)
	rr := float32(r * d.s)
	for i := 0; i < 6; i++ { // spicchi alternati arancio/bianco
		a0 := float32(math.Pi+float64(i)*math.Pi/6) + float32(d.rot)
		var p vector.Path
		p.MoveTo(cx, cyy)
		p.Arc(cx, cyy, rr, a0, a0+math.Pi/6, vector.Clockwise)
		p.Close()
		op := &vector.DrawPathOptions{AntiAlias: true}
		if i%2 == 0 {
			op.ColorScale.ScaleWithColor(orange)
		} else {
			op.ColorScale.ScaleWithColor(white)
		}
		vector.FillPath(d.dst, &p, nil, op)
	}
	var o vector.Path
	o.Arc(cx, cyy, rr, math.Pi+float32(d.rot), 2*math.Pi+float32(d.rot), vector.Clockwise)
	o.Close()
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(outline)
	vector.StrokePath(d.dst, &o, &vector.StrokeOptions{Width: float32(1.1 * d.s), LineJoin: vector.LineJoinRound}, op)
}

// text disegna una scritta col font di debug, ingrandita di k e centrata se center.
func (g *Game) text(dst *ebiten.Image, s string, x, y, k float64, c color.Color, center bool) {
	img, ok := g.texts[s]
	if !ok {
		img = ebiten.NewImage(len(s)*6+2, 16)
		ebitenutil.DebugPrint(img, s)
		g.texts[s] = img
	}
	op := &ebiten.DrawImageOptions{}
	if center {
		x -= float64(img.Bounds().Dx()) * k / 2
	}
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(c)
	dst.DrawImage(img, op)
}

// drawHack: collegamento dal portatile alla finestra nuova, pioggia di codice, barra di avanzamento e accesso ottenuto.
func (g *Game) drawHack(screen *ebiten.Image) {
	p, s := g.cur, g.world.S
	t, _, ok := g.world.find(p.Hack)
	if !ok {
		return
	}
	dpi := s / zoom
	k := 1 - float64(p.Timer)/hackTime
	f := float64(p.Frame)
	// collegamento: dal portatile al punto più vicino della finestra, con pacchetti che viaggiano
	lx, ly := p.X, p.Y-24*s
	tx, ty := clamp(lx, t.L, t.R), clamp(ly, t.T, t.B)
	reach := math.Min(1, k/0.1)
	ex, ey := lx+(tx-lx)*reach, ly+(ty-ly)*reach
	strokeLine(screen, lx, ly, ex, ey, 1.6*dpi, color.NRGBA{hackGreen.R, hackGreen.G, hackGreen.B, 150})
	if reach == 1 {
		for i := 0; i < 5; i++ {
			q := math.Mod(f*0.02+float64(i)/5, 1)
			vector.FillCircle(screen, float32(lx+(tx-lx)*q), float32(ly+(ty-ly)*q), float32(2.4*dpi), hackGreen, true)
		}
	}
	if k < 0.1 {
		return
	}
	a := math.Min(1, math.Min((k-0.1)/0.08, (1-k)/0.06)) // dissolvenza in entrata e in uscita
	sub := screen.SubImage(image.Rect(int(t.L), int(t.T), int(t.R), int(t.B))).(*ebiten.Image)
	vector.FillRect(sub, float32(t.L), float32(t.T), float32(t.R-t.L), float32(t.B-t.T), color.NRGBA{0, 24, 6, uint8(110 * a)}, false)
	// pioggia di 0 e 1
	cw, ch := 9*dpi, 14*dpi
	for i := 0; t.L+float64(i)*cw < t.R; i++ {
		speed := (2 + float64(i*7%5)) * dpi
		head := math.Mod(f*speed+float64(i*137), t.B-t.T+12*ch)
		for j := 0; j < 12; j++ {
			y := t.T + head - float64(j)*ch
			if y < t.T-ch || y > t.B {
				continue
			}
			ch := "01"[(i+j+p.Frame/6)%2 : (i+j+p.Frame/6)%2+1]
			c := color.NRGBA{0x3D, 0xF5, 0x6B, uint8(220 * a * (1 - float64(j)/12))}
			if j == 0 {
				c = color.NRGBA{0xCF, 0xFF, 0xDA, uint8(255 * a)}
			}
			g.text(sub, ch, t.L+float64(i)*cw, y, dpi, c, false)
		}
	}
	// riquadro centrale
	cx, cy := (t.L+t.R)/2, (t.T+t.B)/2
	bw, bh := math.Min(260*dpi, t.R-t.L-10), 66*dpi
	bx, by := cx-bw/2, cy-bh/2
	vector.FillRect(sub, float32(bx), float32(by), float32(bw), float32(bh), color.NRGBA{4, 16, 8, uint8(235 * a)}, false)
	vector.StrokeRect(sub, float32(bx), float32(by), float32(bw), float32(bh), float32(2*dpi), color.NRGBA{hackGreen.R, hackGreen.G, hackGreen.B, uint8(255 * a)}, false)
	green := color.NRGBA{hackGreen.R, hackGreen.G, hackGreen.B, uint8(255 * a)}
	if k > 0.82 {
		if p.Frame%30 < 22 {
			g.text(sub, "ACCESS GRANTED", cx, cy-16*dpi, 2*dpi, green, true)
		}
		return
	}
	prog := clamp((k-0.1)/0.72, 0, 1)
	label := "SCANNING PORTS..."
	switch {
	case prog > 0.66:
		label = "ESCALATING PRIVILEGES..."
	case prog > 0.33:
		label = "BYPASSING FIREWALL..."
	}
	g.text(sub, label, bx+10*dpi, by+8*dpi, dpi, green, false)
	g.text(sub, fmt.Sprintf("%3d%%", int(prog*100)), bx+bw-38*dpi, by+8*dpi, dpi, green, false)
	vector.StrokeRect(sub, float32(bx+10*dpi), float32(by+36*dpi), float32(bw-20*dpi), float32(16*dpi), float32(1*dpi), green, false)
	vector.FillRect(sub, float32(bx+13*dpi), float32(by+39*dpi), float32((bw-26*dpi)*prog), float32(10*dpi), green, false)
}

// laptopBody: portatile aperto in grembo, visto da dietro col logo.
func (g *Game) laptopBody(d drawer) {
	two(d, func(d drawer) { d.rect(-12, -28, 12, -13, metal) })
	two(d, func(d drawer) { d.rect(-13, -13.5, 13, -11, metalDk) })
	d.poly(0.6, white, pt2{-11, -27.3}, pt2{11, -27.3})
	d.logo(g.spark, 0, -20.5, 0.22)
}

// drawDuck: paperella di gomma per il rubber duck debugging.
func (g *Game) drawDuck(d drawer) {
	yellow := color.RGBA{0xFF, 0xD2, 0x3F, 0xff}
	two(d, func(d drawer) {
		d.circle(-20, -3.6, 4, yellow)
		d.circle(-17.6, -9, 2.8, yellow)
	})
	d.fill(color.RGBA{0xF2, 0x8C, 0x28, 0xff}, pt2{-15.2, -9.6}, pt2{-13, -8.7}, pt2{-15.2, -7.9})
	d.circle(-17, -9.6, 0.55, outline)
}

// drawZ: "z" che salgono mentre dorme.
func (g *Game) drawZ(d drawer, f float64) {
	for k := 0.0; k < 3; k++ {
		t := math.Mod(f*0.008+k/3, 1)
		x, y := d.pt(6+t*10, -42-t*26)
		g.uiText(d.dst, "z", float64(x), float64(y), 9+t*9, color.NRGBA{0x5A, 0x6B, 0x8C, uint8(230 * (1 - t))})
	}
}

// drawExtinguisher: estintore rosso con getto di schiuma verso le fiamme.
func (g *Game) drawExtinguisher(d drawer, f float64) {
	red := color.RGBA{0xD6, 0x2D, 0x2D, 0xff}
	two(d, func(d drawer) {
		d.rect(4, -36, 8.5, -20, red)
		d.rect(5, -38.5, 7.5, -36, dark)
		d.poly(1, dark, pt2{7, -37.5}, pt2{11, -38}, pt2{13, -36})
	})
	for i := 0.0; i < 7; i++ {
		t := math.Mod(f*0.06+i/7, 1)
		p := lerp(pt2{13, -36}, pt2{21 + 3*math.Sin(f*0.4+i), -44}, t)
		d.circle(p.x, p.y, 0.8+1.8*t, color.NRGBA{0xF4, 0xF6, 0xF8, uint8(210 * (1 - t))})
	}
}

// drawNetIcon: icona del Wi-Fi barrata sopra la testa.
func (g *Game) drawNetIcon(d drawer) {
	gray := color.RGBA{0x6E, 0x73, 0x79, 0xff}
	for _, r := range []float64{2.6, 5.2, 7.8} {
		var pts []pt2
		for a := -2.4; a <= -0.74; a += 0.2 {
			pts = append(pts, pt2{r * math.Cos(a), -66 + r*math.Sin(a)})
		}
		d.poly(1.2, gray, pts...)
	}
	d.circle(0, -66, 1, gray)
	d.poly(1.4, ledRed, pt2{-6, -75}, pt2{6, -64})
}

// drawBatteryIcon: batteria quasi scarica che lampeggia.
func (g *Game) drawBatteryIcon(d drawer) {
	two(d, func(d drawer) {
		d.rect(-5, -48, 4, -42, white)
		d.rect(4, -46.5, 5.4, -43.5, white)
	})
	if g.cur.Frame%40 < 25 {
		d.rect(-4, -47, -2.4, -43, ledRed)
	}
}

// drawCharger: cavo dal portatile alla presa sul bordo.
func (g *Game) drawCharger(d drawer) {
	d.poly(0.9, dark, pt2{12, -12}, pt2{16, -5}, pt2{20, -1.5}, pt2{24, -1.5})
	two(d, func(d drawer) { d.rect(24, -3.8, 28, 0, white) })
}

// drawHat: berretto di lana, cappello di Babbo Natale o cappellino estivo.
func (g *Game) drawHat(d drawer, ps pose, hd pt2) {
	if ps.headset && ps.w.hat != hatSanta {
		return // con le cuffie in testa niente cappello
	}
	switch ps.w.hat {
	case hatBeanie:
		c := color.RGBA{0x2E, 0x6F, 0x9E, 0xff}
		two(d, func(d drawer) {
			d.fill(c, pt2{hd.x - 7, hd.y - 2.5}, pt2{hd.x - 6, hd.y - 6.5}, pt2{hd.x - 2, hd.y - 9.3}, pt2{hd.x + 3, hd.y - 9.3}, pt2{hd.x + 6.4, hd.y - 6.5}, pt2{hd.x + 7.2, hd.y - 2.5})
			d.circle(hd.x, hd.y-10, 1.8, white)
		})
		d.rect(hd.x-7.2, hd.y-4, hd.x+7.4, hd.y-1.8, color.RGBA{0x24, 0x58, 0x7E, 0xff})
	case hatSanta:
		red := color.RGBA{0xD0, 0x2B, 0x2B, 0xff}
		tip := pt2{hd.x - 9, hd.y - 9 + math.Sin(float64(g.cur.Frame)*0.08)*0.8}
		two(d, func(d drawer) {
			d.fill(red, pt2{hd.x - 6.8, hd.y - 3.5}, pt2{hd.x - 3, hd.y - 10.5}, pt2{hd.x + 2, hd.y - 11}, pt2{hd.x + 6.8, hd.y - 3.5})
			d.poly(2.6, red, pt2{hd.x - 2.5, hd.y - 10}, pt2{hd.x - 6.5, hd.y - 11}, tip)
			d.circle(tip.x, tip.y+0.6, 1.9, white)
		})
		two(d, func(d drawer) { d.rect(hd.x-7.6, hd.y-5, hd.x+7.6, hd.y-2.2, white) })
	case hatParty: // cappellino da festa a pois
		two(d, func(d drawer) {
			d.fill(color.RGBA{0x3B, 0x82, 0xF6, 0xff}, pt2{hd.x - 4.5, hd.y - 5}, pt2{hd.x + 4.5, hd.y - 5.5}, pt2{hd.x + 0.5, hd.y - 17})
			d.circle(hd.x+0.5, hd.y-17.5, 1.6, ledAmber)
		})
		d.circle(hd.x-1, hd.y-8, 0.9, ledAmber)
		d.circle(hd.x+2, hd.y-11, 0.9, white)
	case hatHelmet: // casco rosso da pompiere con la cresta
		c := color.RGBA{0xD0, 0x2B, 0x2B, 0xff}
		two(d, func(d drawer) {
			d.fill(c, pt2{hd.x - 7, hd.y - 3}, pt2{hd.x - 5.5, hd.y - 8}, pt2{hd.x, hd.y - 10}, pt2{hd.x + 5.5, hd.y - 8}, pt2{hd.x + 7, hd.y - 3})
			d.poly(1.8, c, pt2{hd.x - 9, hd.y - 2.6}, pt2{hd.x + 9.5, hd.y - 2.6})
		})
		d.poly(1.2, ledAmber, pt2{hd.x - 1, hd.y - 9.6}, pt2{hd.x - 1, hd.y - 4})
	case hatWitch: // cappello da strega
		two(d, func(d drawer) {
			d.poly(2, dark, pt2{hd.x - 11, hd.y - 4.5}, pt2{hd.x + 11, hd.y - 5})
			d.fill(dark, pt2{hd.x - 6, hd.y - 5}, pt2{hd.x + 6, hd.y - 5}, pt2{hd.x - 4, hd.y - 19})
		})
		d.poly(1.4, color.RGBA{0x8E, 0x4F, 0xC9, 0xff}, pt2{hd.x - 5.6, hd.y - 6.5}, pt2{hd.x + 5.4, hd.y - 6.5})
	case hatCap:
		c := color.RGBA{0xE5, 0x6A, 0x2E, 0xff}
		two(d, func(d drawer) {
			d.fill(c, pt2{hd.x - 6.8, hd.y - 2.8}, pt2{hd.x - 5.5, hd.y - 7.4}, pt2{hd.x, hd.y - 9}, pt2{hd.x + 5.5, hd.y - 7.4}, pt2{hd.x + 6.8, hd.y - 2.8})
			if !ps.back {
				d.poly(1.6, c, pt2{hd.x + 5, hd.y - 3}, pt2{hd.x + 10.5, hd.y - 2.6})
			}
		})
	}
}

// drawUmbrella: ombrello tenuto con la mano dietro.
func (g *Game) drawUmbrella(d drawer, h pt2) {
	top := pt2{h.x + 1, -76}
	two(d, func(d drawer) {
		d.poly(1, dark, pt2{h.x, h.y + 2}, top)
		var pts []pt2
		for a := math.Pi; a <= 2*math.Pi+0.01; a += math.Pi / 12 {
			pts = append(pts, pt2{top.x + 17*math.Cos(a), top.y + 4 + 9*math.Sin(a)})
		}
		d.fill(color.RGBA{0x2D, 0x7F, 0xD3, 0xff}, pts...)
	})
	d.poly(1, dark, pt2{h.x, h.y + 2}, pt2{h.x - 1, h.y + 4}, pt2{h.x - 2.4, h.y + 3}) // manico
}

// drawPopcorn: secchiello a righe in grembo.
func (g *Game) drawPopcorn(d drawer) {
	red := color.RGBA{0xD6, 0x2D, 0x2D, 0xff}
	two(d, func(d drawer) {
		d.fill(white, pt2{-5, -27}, pt2{5, -27}, pt2{3.8, -14}, pt2{-3.8, -14})
		for _, x := range []float64{-3.5, 0, 3.5} {
			d.circle(x, -28, 2.2, color.RGBA{0xFF, 0xF1, 0xB8, 0xff})
		}
	})
	d.poly(1.4, red, pt2{-2.4, -26.5}, pt2{-1.9, -14.5})
	d.poly(1.4, red, pt2{2.4, -26.5}, pt2{1.9, -14.5})
}

// drawHeadlamp: lampada frontale accesa con il fascio di luce davanti.
func (g *Game) drawHeadlamp(d drawer, ps pose) {
	sh := pt2{ps.hip.x + ps.lean, ps.hip.y - 18}
	hd := pt2{sh.x + ps.lean*0.4, sh.y - 8.5}
	lx, ly := hd.x+5.5, hd.y-4.2
	d.fill(color.NRGBA{0xFF, 0xF0, 0xB0, 0x30}, pt2{lx, ly - 1}, pt2{lx + 70, ly - 18}, pt2{lx + 70, ly + 22}, pt2{lx, ly + 1})
	d.poly(1.2, dark, pt2{hd.x - 6, hd.y - 3.6}, pt2{lx, ly})
	d.circle(lx, ly, 1.5, color.RGBA{0xFF, 0xF4, 0xC0, 0xff})
}

// drawBag: sacco della spazzatura in spalla.
func (g *Game) drawBag(d drawer, h pt2) {
	green := color.RGBA{0x3E, 0x52, 0x3A, 0xff}
	two(d, func(d drawer) {
		d.circle(h.x-7, h.y+2, 7.5, green)
		d.poly(1.6, green, pt2{h.x - 2, h.y - 1}, h)
	})
	d.poly(0.6, color.RGBA{0x5C, 0x74, 0x56, 0xff}, pt2{h.x - 10, h.y - 1}, pt2{h.x - 6, h.y + 6})
}

// drawCart: carrello pieno di scatoloni.
func (g *Game) drawCart(d drawer) {
	box := color.RGBA{0xC8, 0x9B, 0x62, 0xff}
	two(d, func(d drawer) {
		d.rect(17, -30, 26, -22, box)
		d.rect(26.5, -28, 34, -22, box)
		d.poly(1.4, metalDk, pt2{12, -32}, pt2{15, -24}, pt2{15, -8}, pt2{36, -8}, pt2{37, -22})
		d.poly(1.2, metalDk, pt2{15, -22}, pt2{37, -22})
		d.circle(18, -3, 2.6, dark)
		d.circle(33, -3, 2.6, dark)
	})
	d.poly(0.7, color.RGBA{0x9C, 0x73, 0x42, 0xff}, pt2{17, -26}, pt2{26, -26})
}

// drawPumpkin: zucca di Halloween accanto a lui.
func (g *Game) drawPumpkin(d drawer) {
	o := color.RGBA{0xF0, 0x7A, 0x1A, 0xff}
	two(d, func(d drawer) {
		d.circle(-18, -4.5, 4.8, o)
		d.poly(1.4, color.RGBA{0x4C, 0x7A, 0x2C, 0xff}, pt2{-18, -9}, pt2{-17, -11})
	})
	glow := color.RGBA{0xFF, 0xE0, 0x6A, 0xff}
	d.fill(glow, pt2{-20.5, -6}, pt2{-19.5, -7}, pt2{-19, -5.5})
	d.fill(glow, pt2{-17, -5.5}, pt2{-16.5, -7}, pt2{-15.5, -6})
	d.poly(0.8, glow, pt2{-20, -3}, pt2{-18, -2.2}, pt2{-16, -3})
}

// drawCake: torta di compleanno con le candeline.
func (g *Game) drawCake(d drawer, f float64) {
	two(d, func(d drawer) {
		d.rect(13, -8, 25, 0, color.RGBA{0xF4, 0xD9, 0xE0, 0xff})
		d.rect(13, -9.5, 25, -7, color.RGBA{0xE8, 0x5D, 0xC4, 0xff})
	})
	for _, x := range []float64{16, 19, 22} {
		d.poly(0.9, ledAmber, pt2{x, -9.5}, pt2{x, -13})
		if math.Sin(f*0.5+x) > -0.6 {
			d.circle(x, -14, 0.9, color.RGBA{0xFF, 0xB0, 0x30, 0xff})
		}
	}
}

// drawProps: scrivania e amaca piazzate dall'utente, nascoste dalle finestre che ci stanno sopra.
func (g *Game) drawProps(screen *ebiten.Image) {
	s := g.world.S
	for _, pr := range g.world.Props {
		x, y, ok := g.world.propPos(pr)
		if !ok {
			continue
		}
		d := drawer{dst: screen, fx: x, fy: y, s: s, m: 1}
		if pr.Kind == propDesk {
			wood := color.RGBA{0x9C, 0x6B, 0x3E, 0xff}
			two(d, func(d drawer) {
				d.rect(-24, -15, -12, -13, dark) // sedia
				d.rect(-25.5, -32, -23.5, -13, dark)
				d.poly(1.4, dark, pt2{-18, -13}, pt2{-18, -2}, pt2{-22, 0})
				d.poly(1.4, dark, pt2{-18, -2}, pt2{-14, 0})
				d.rect(-12, -29, 18, -26.5, wood) // tavolo
				d.rect(-10, -26.5, -8.5, 0, wood)
				d.rect(14.5, -26.5, 16, 0, wood)
				d.rect(3, -49, 5.5, -32, dark) // monitor di profilo
				d.rect(2, -32, 7, -29, metalDk)
				d.rect(-9, -30.5, -1, -29, metal) // tastiera
			})
			d.poly(1, color.NRGBA{0x9F, 0xD8, 0xFF, 0xb0}, pt2{2.6, -48}, pt2{2.6, -33})
		} else {
			fabric := color.RGBA{0x2D, 0x9C, 0x8F, 0xff}
			two(d, func(d drawer) {
				d.rect(-38, -44, -35.5, 0, wood())
				d.rect(35.5, -44, 38, 0, wood())
				d.poly(0.8, rope, pt2{-36, -40}, pt2{-30, -34})
				d.poly(0.8, rope, pt2{36, -40}, pt2{30, -34})
				var pts []pt2
				for t := 0.0; t <= 1.001; t += 0.1 {
					pts = append(pts, pt2{-30 + 60*t, -34 + 14*math.Sin(math.Pi*t)})
				}
				for t := 1.0; t >= -0.001; t -= 0.1 {
					pts = append(pts, pt2{-30 + 60*t, -36 + 18*math.Sin(math.Pi*t)})
				}
				d.fill(fabric, pts...)
			})
		}
		if pr.On != 0 { // dietro alle finestre che coprono la sua
			if _, idx, ok := g.world.find(pr.On); ok {
				for _, r := range g.world.Wins[:idx] {
					screen.SubImage(image.Rect(int(r.L), int(r.T), int(r.R), int(r.B))).(*ebiten.Image).Clear()
				}
			}
		}
	}
}

func wood() color.RGBA { return color.RGBA{0x8A, 0x5A, 0x32, 0xff} }

// drawSandwich: panino in mano.
func (g *Game) drawSandwich(d drawer, h pt2) {
	two(d, func(d drawer) {
		d.fill(color.RGBA{0xE0, 0xB0, 0x6A, 0xff}, pt2{h.x - 1, h.y - 2.5}, pt2{h.x + 7, h.y - 2.5}, pt2{h.x + 7, h.y + 1.5}, pt2{h.x - 1, h.y + 1.5})
	})
	d.poly(1, color.RGBA{0x5C, 0xA0, 0x3C, 0xff}, pt2{h.x - 1, h.y - 0.4}, pt2{h.x + 7, h.y - 0.4})       // insalata
	d.poly(0.8, color.RGBA{0xC0, 0x4A, 0x4A, 0xff}, pt2{h.x - 0.5, h.y + 0.5}, pt2{h.x + 6.5, h.y + 0.5}) // salame
}

// drawApple: mela in mano.
func (g *Game) drawApple(d drawer, h pt2) {
	two(d, func(d drawer) { d.circle(h.x+1.5, h.y-1, 2.4, color.RGBA{0xD0, 0x30, 0x30, 0xff}) })
	d.poly(0.6, color.RGBA{0x5C, 0x3A, 0x1E, 0xff}, pt2{h.x + 1.5, h.y - 3.2}, pt2{h.x + 2, h.y - 4.6})
	d.circle(h.x+2.8, h.y-4.2, 0.8, color.RGBA{0x5C, 0xA0, 0x3C, 0xff})
}

// drawCan: annaffiatoio con le gocce.
func (g *Game) drawCan(d drawer, h pt2, f float64) {
	green := color.RGBA{0x3E, 0x8E, 0x5A, 0xff}
	two(d, func(d drawer) {
		d.fill(green, pt2{h.x, h.y - 3}, pt2{h.x + 6, h.y - 3}, pt2{h.x + 6, h.y + 3}, pt2{h.x, h.y + 3})
		d.poly(1.2, green, pt2{h.x + 6, h.y + 1}, pt2{h.x + 11, h.y - 2})
	})
	for k := 0.0; k < 3; k++ {
		t := math.Mod(f*0.05+k/3, 1)
		d.circle(h.x+11.5+t*2, h.y-1+t*14, 0.6, color.RGBA{0x7F, 0xA8, 0xD9, 0xff})
	}
}

// drawCorner: l'angolo ufficio sul pavimento del monitor principale, che cresce con i giorni insieme.
func (g *Game) drawCorner(screen *ebiten.Image) {
	s := g.world.S
	y, _, _ := g.world.floor(-g.ox + 1)
	wood := wood()
	for _, it := range cornerItems {
		if !g.st.has("angolo:" + it.name) {
			continue
		}
		d := drawer{dst: screen, fx: g.cornerPos(it.kind), fy: y, s: s, m: 1}
		switch it.kind {
		case cornerPlant:
			g.drawPlant(d)
		case cornerBoard:
			two(d, func(d drawer) {
				d.rect(-13, -52, 13, -30, white)
				d.poly(1.2, metalDk, pt2{-11, -30}, pt2{-14, 0})
				d.poly(1.2, metalDk, pt2{11, -30}, pt2{14, 0})
			})
			g.drawBoard(d) // si riempie durante la settimana
		case cornerCoffee:
			two(d, func(d drawer) {
				d.rect(-7, -28, 7, 0, dark)
				d.rect(-5, -14, 5, -12, metal)
			})
			d.rect(-4, -25, 4, -19, color.RGBA{0x40, 0x45, 0x4E, 0xff})
			d.circle(3, -23, 0.9, ledGreen)
		case cornerShelf:
			two(d, func(d drawer) {
				d.rect(-11, -46, 11, 0, wood)
			})
			for i, c := range []color.RGBA{{0xC9, 0x3A, 0x3A, 0xff}, {0x2F, 0x4E, 0x8C, 0xff}, orange, {0x3E, 0x8E, 0x5A, 0xff}} {
				x := -9 + float64(i)*4.5
				d.rect(x, -43, x+3.5, -32, c)
				d.rect(x, -28, x+3.5, -17, c)
			}
			d.poly(1, color.RGBA{0x5C, 0x3A, 0x1E, 0xff}, pt2{-11, -31}, pt2{11, -31})
			d.poly(1, color.RGBA{0x5C, 0x3A, 0x1E, 0xff}, pt2{-11, -16}, pt2{11, -16})
		}
	}
}

// drawEvery: ogni quanti fotogrammi ridisegnare. Il disegno vettoriale è la parte che costa:
// 60 al secondo solo quando si muove veloce, 30 di solito, 15 quando dorme. A batteria la metà.
func (g *Game) drawEvery() int {
	p, c := g.pet, g.cat.st
	n := 2
	switch {
	case g.snap != nil:
		return 1
	case p.St == dragged || p.St == rocketing || p.St == falling || p.St == parachute:
		n = 1
	case p.St == idle && p.Act == actSleep && (!g.set.Cat || c == catSit || c == catSleep || c == catLaptop):
		n = 4
	}
	if g.onBatt {
		n = min(4, n*2)
	}
	return n
}
