package main

import (
	"image/color"
	"math"
)

// cat: il gatto dell'ufficio. Sta vicino al DevOps: gironzola, si siede, dorme accanto a lui,
// gli sale sul portatile; quando lui cambia superficie lo raggiunge con un salto.
type cat struct {
	X, Y, Dir   float64
	st          int
	timer       int
	frame       int
	jx, jy      float64 // partenza del salto
	tx          float64 // arrivo del salto (x relativa al DevOps)
	jt, jdur    int
	on          uintptr // superficie su cui sta (come Pet.On)
	visible     bool
	onLaptopSay bool
}

const (
	catWalk = iota
	catSit
	catSleep
	catJump
	catLaptop
)

func (c *cat) update(w *World, p *Pet) {
	s := w.S
	c.frame++
	if p.Away || p.St == dragged || p.St == falling || p.St == parachute || p.St == rocketing || p.St == roping || p.St == laddering || p.St == climbing {
		if c.st != catJump {
			c.st = catSit // lo aspetta dove si trova
		}
		if p.Away {
			c.visible = false
		}
		return
	}
	if !c.visible { // compare entrando accanto a lui
		c.visible, c.X, c.Y, c.on, c.st = true, p.X-30*s, p.Y, p.On, catWalk
	}
	_, l, r := w.floor(p.X)
	if p.On != 0 {
		if rr, _, ok := w.find(p.On); ok {
			l, r = rr.L, rr.R
		}
	}
	if c.st != catJump && (c.on != p.On || math.Abs(c.Y-p.Y) > 2*s || math.Abs(c.X-p.X) > 400*s) {
		// lui è su un'altra superficie: salto per raggiungerlo
		c.st, c.jx, c.jy, c.jt = catJump, c.X, c.Y, 0
		c.tx = -25 * s
		if p.X+c.tx < l {
			c.tx = 25 * s
		}
		c.jdur = int(clamp(math.Hypot(p.X+c.tx-c.X, p.Y-c.Y)/(4*s), 25, 70))
		c.Dir = math.Copysign(1, p.X+c.tx-c.X)
	}
	switch c.st {
	case catJump:
		c.jt++
		k := float64(c.jt) / float64(c.jdur)
		tx, ty := p.X+c.tx, p.Y
		c.X = c.jx + (tx-c.jx)*k
		c.Y = c.jy + (ty-c.jy)*k - math.Sin(math.Pi*k)*(40*s+0.3*math.Abs(ty-c.jy))
		if c.jt >= c.jdur {
			c.X, c.Y, c.on, c.st, c.timer = tx, ty, p.On, catSit, 60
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
	c.Y = p.Y
	if c.timer--; c.timer <= 0 {
		switch n := int(c.frame*7919) % 10; {
		case p.St == idle && p.Act == actLaptop && n < 2 && math.Abs(c.X-p.X) < 80*s:
			c.st, c.timer, c.onLaptopSay = catLaptop, 360, true
		case p.St == idle && (p.Act == actSleep || p.Act == actHammock || p.Act == actEdge) || n < 3:
			c.st, c.timer = catSleep, 600
		case n < 6:
			c.st, c.timer = catSit, 240
		default:
			c.st, c.timer = catWalk, 200
			c.Dir = math.Copysign(1, p.X+float64(n-7)*30*s-c.X)
		}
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
	walk := c.st == catWalk || c.st == catJump
	legs := []float64{-5, -3, 3.5, 5.5}
	for i, x := range legs {
		dy := 0.0
		if walk {
			dy = math.Max(0, math.Sin(f*0.35+float64(i)*math.Pi/2)) * 1.6
		}
		if c.st == catSit && i < 2 {
			continue // seduto: zampe posteriori nascoste sotto il corpo
		}
		two(d, func(d drawer) { d.poly(1.5, fur, pt2{x, -5}, pt2{x, -dy}) })
	}
	tail := math.Sin(f * 0.08)
	if c.st == catSit {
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
	if c.st == catSit {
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
