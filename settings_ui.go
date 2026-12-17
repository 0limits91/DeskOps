package main

import (
	"image/color"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

const (
	rowHead = iota
	rowText
	rowNum
	rowBool
	rowChoice
)

type formRow struct {
	label        string
	kind         int
	txt          *string
	num          *int
	lo, hi, step int
	unit         string
	b            *bool
	ch           *int
	opts         []string
}

// form: la finestra delle impostazioni. Lavora su una copia, che diventa effettiva solo con Salva.
type form struct {
	s                 settings
	lat, lon, svc, bd string
	name, repo, you   string
	title             string
	memo              bool // modulo del promemoria invece delle impostazioni
	memoText, memoAt  string
	cols              [2][]formRow
	focus             *string
	err               string
	chars             []rune
}

func fmtCoord(v *float64) string {
	if v == nil {
		return ""
	}
	return strconv.FormatFloat(*v, 'f', -1, 64)
}

func newForm(s settings) *form {
	f := &form{title: "Impostazioni", s: s, lat: fmtCoord(s.Lat), lon: fmtCoord(s.Lon), svc: strings.Join(s.Services, ", "),
		bd: s.Birthday, name: s.Name, repo: s.UpdateRepo, you: s.UserName}
	l := &f.s.Look
	f.cols[0] = []formRow{
		{label: "Personaggio", kind: rowHead},
		{label: "Nome", kind: rowText, txt: &f.name},
		{label: "Felpa", kind: rowChoice, ch: &l.Hoodie, opts: names(hoodieColors)},
		{label: "Maglietta", kind: rowChoice, ch: &l.Tee, opts: names(teeColors)},
		{label: "Capelli", kind: rowChoice, ch: &l.Hair, opts: names(hairColors)},
		{label: "Capelli lunghi", kind: rowBool, b: &l.LongHair},
		{label: "Barba", kind: rowBool, b: &l.Beard},
		{label: "Occhiali", kind: rowBool, b: &l.Glasses},
		{label: "Giornata", kind: rowHead},
		{label: "Arriva alle", kind: rowNum, num: &f.s.Arrive, lo: 5, hi: 12, step: 1, unit: ":00"},
		{label: "Va a casa alle", kind: rowNum, num: &f.s.Leave, lo: 13, hi: 23, step: 1, unit: ":00"},
		{label: "Il tuo nome", kind: rowText, txt: &f.you},
		{label: "Compleanno (MM-GG)", kind: rowText, txt: &f.bd},
		{label: "Latitudine (meteo)", kind: rowText, txt: &f.lat},
		{label: "Longitudine (meteo)", kind: rowText, txt: &f.lon},
	}
	f.cols[1] = []formRow{
		{label: "Strumenti", kind: rowHead},
		{label: "Pomodoro: lavoro", kind: rowNum, num: &f.s.PomoWork, lo: 5, hi: 90, step: 5, unit: " min"},
		{label: "Pomodoro: pausa", kind: rowNum, num: &f.s.PomoBreak, lo: 1, hi: 30, step: 1, unit: " min"},
		{label: "Jiggler: presenza", kind: rowBool, b: &f.s.JigglePresence},
		{label: "Spinta dopo", kind: rowNum, num: &f.s.JiggleIdle, lo: 1, hi: 15, step: 1, unit: " min"},
		{label: "Servizi (virgole)", kind: rowText, txt: &f.svc},
		{label: "Aggiornamenti da", kind: rowText, txt: &f.repo},
		{label: "Comportamento", kind: rowHead},
		{label: "Hackera finestre", kind: rowBool, b: &f.s.Hack},
		{label: "Suoni", kind: rowBool, b: &f.s.Sound},
		{label: "Gatto", kind: rowBool, b: &f.s.Cat},
		{label: "Spinge finestre", kind: rowBool, b: &f.s.Push},
	}
	return f
}

// newMemoForm: modulo per un promemoria post-it.
func newMemoForm() *form {
	f := &form{title: "Nuovo promemoria", memo: true, memoAt: "+15"}
	f.cols[0] = []formRow{
		{label: "Cosa ricordarti", kind: rowHead},
		{label: "Testo", kind: rowText, txt: &f.memoText},
		{label: "Quando (15:30 o +10)", kind: rowText, txt: &f.memoAt},
	}
	f.focus = &f.memoText
	return f
}

// result controlla i campi e restituisce le impostazioni nuove, o un messaggio d'errore.
func (f *form) result() (settings, string) {
	s := f.s
	s.Name = strings.TrimSpace(f.name)
	s.UserName = strings.TrimSpace(f.you)
	s.Birthday = strings.TrimSpace(f.bd)
	if s.Birthday != "" {
		if _, err := time.Parse("01-02", s.Birthday); err != nil {
			return s, "Compleanno: scrivi mese-giorno, per esempio 03-21."
		}
	}
	coord := func(v string, lim float64) (*float64, bool) {
		v = strings.ReplaceAll(strings.TrimSpace(v), ",", ".")
		if v == "" {
			return nil, true
		}
		x, err := strconv.ParseFloat(v, 64)
		return &x, err == nil && math.Abs(x) <= lim
	}
	var ok1, ok2 bool
	s.Lat, ok1 = coord(f.lat, 90)
	s.Lon, ok2 = coord(f.lon, 180)
	if !ok1 || !ok2 || (s.Lat == nil) != (s.Lon == nil) {
		return s, "Meteo: servono latitudine e longitudine, per esempio 45.46 e 9.19."
	}
	s.Services = strings.FieldsFunc(f.svc, func(r rune) bool { return r == ',' || r == ';' || r == ' ' })
	s.UpdateRepo = strings.Trim(strings.TrimSpace(f.repo), "/")
	if s.UpdateRepo != "" && strings.Count(s.UpdateRepo, "/") != 1 {
		return s, "Aggiornamenti: scrivi proprietario/nome del repository GitHub."
	}
	if s.Arrive >= s.Leave {
		return s, "L'orario di arrivo deve venire prima di quello di uscita."
	}
	return s, ""
}

func (g *Game) openSettings() {
	g.hidden, g.menu, g.guideOn, g.statsUntil = false, nil, false, 0
	g.form = newForm(g.set)
	setActivatable(g.hwnd, true) // per scrivere nei campi la finestra deve poter prendere il focus
	g.repass = g.tick + 20       // il cambio di stile può sovrascrivere il passthrough: lo si riapplica
}

func (g *Game) openMemo() {
	g.hidden, g.menu, g.guideOn, g.statsUntil = false, nil, false, 0
	g.form = newMemoForm()
	setActivatable(g.hwnd, true)
	bringToFront(g.hwnd) // il cursore è già nel campo Testo: si può scrivere subito
	g.repass = g.tick + 20
}

func (g *Game) closeSettings() {
	g.form = nil
	setActivatable(g.hwnd, false)
	g.repass = g.tick + 20
}

// applySettings rende effettive le impostazioni salvate.
func (g *Game) applySettings(s settings) {
	old := g.set
	g.set = s
	s.save()
	g.world.Push = s.Push
	if s.Sound && g.snd == nil {
		g.snd = newSounds()
	}
	if s.Lat != nil && (old.Lat == nil || *old.Lat != *s.Lat || *old.Lon != *s.Lon) {
		g.wx.start(*s.Lat, *s.Lon)
	}
	g.myLook = s.Look.build()
	g.poll.svc.set(s.Services)
	g.updateWear()
	updateRepo.Store(s.UpdateRepo)
	for name, on := range map[string]bool{"hack": s.Hack, "sound": s.Sound, "cat": s.Cat, "push": s.Push, "presence": s.JigglePresence} {
		syncTray(name, on)
	}
}

// formGeom: rettangolo della finestra, centrata sul monitor dove si trova lui.
func (g *Game) formGeom() (x, y, w, h, colW, rowH float64) {
	dpi := g.world.S / zoom
	colW, rowH = 360*dpi, 27*dpi
	rows := max(len(g.form.cols[0]), len(g.form.cols[1]))
	w = 2*colW + 3*24*dpi
	if len(g.form.cols[1]) == 0 { // stretta: il messaggio va sopra i pulsanti, non accanto
		w, h = colW+2*24*dpi, h+34*dpi
	}
	h = 64*dpi + float64(rows)*rowH + 70*dpi
	_, l, r := g.world.floor(g.pet.X)
	x = clamp((l+r)/2-w/2, 4, g.world.W-w-4)
	y = clamp((g.h-h)/2, 4, math.Max(4, g.h-h-4))
	return
}

func (g *Game) formHit(cx, cy float64) bool {
	if g.form == nil {
		return false
	}
	x, y, w, h, _, _ := g.formGeom()
	return cx >= x && cx <= x+w && cy >= y && cy <= y+h
}

// formButtons: rettangoli di Salva e Annulla.
func (g *Game) formButtons() (save, cancel [4]float64) {
	dpi := g.world.S / zoom
	x, y, w, h, _, _ := g.formGeom()
	bw, bh := 110*dpi, 30*dpi
	by := y + h - bh - 20*dpi
	save = [4]float64{x + w - 24*dpi - bw, by, bw, bh}
	cancel = [4]float64{x + w - 24*dpi - 2*bw - 12*dpi, by, bw, bh}
	return
}

func inBox(b [4]float64, cx, cy float64) bool {
	return cx >= b[0] && cx <= b[0]+b[2] && cy >= b[1] && cy <= b[1]+b[3]
}

// rowAt: riga sotto il cursore e se il clic è nella metà destra del controllo.
func (g *Game) rowAt(cx, cy float64) (r *formRow, right bool) {
	dpi := g.world.S / zoom
	x, y, _, _, colW, rowH := g.formGeom()
	for i := range g.form.cols {
		rx := x + 24*dpi + float64(i)*(colW+24*dpi)
		for j := range g.form.cols[i] {
			ry := y + 64*dpi + float64(j)*rowH
			if cx >= rx && cx <= rx+colW && cy >= ry && cy < ry+rowH {
				ctl := rx + colW*0.48
				return &g.form.cols[i][j], cx > ctl+(colW*0.52)/2
			}
		}
	}
	return nil, false
}

func (g *Game) formClick(cx, cy float64) {
	f := g.form
	save, cancel := g.formButtons()
	switch {
	case inBox(save, cx, cy) && f.memo:
		m, err := f.memoResult(time.Now())
		if err != "" {
			f.err = err
			return
		}
		g.closeSettings()
		g.addMemo(m)
		return
	case inBox(save, cx, cy):
		s, err := f.result()
		if err != "" {
			f.err = err
			return
		}
		g.applySettings(s)
		g.closeSettings()
		g.say(g.pet, "Impostazioni salvate!", 120)
		return
	case inBox(cancel, cx, cy):
		g.closeSettings()
		return
	}
	f.focus = nil
	r, right := g.rowAt(cx, cy)
	if r == nil {
		return
	}
	d := -1
	if right {
		d = 1
	}
	switch r.kind {
	case rowText:
		f.focus = r.txt
		bringToFront(g.hwnd)
	case rowNum:
		*r.num = int(clamp(float64(*r.num+d*r.step), float64(r.lo), float64(r.hi)))
	case rowBool:
		*r.b = !*r.b
	case rowChoice:
		*r.ch = (*r.ch + d + len(r.opts)) % len(r.opts)
	}
}

// formKeys: tastiera nei campi di testo (la finestra ha il focus solo dopo un clic su di essa).
func (g *Game) formKeys() {
	f := g.form
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.closeSettings()
		return
	}
	if f.focus == nil {
		return
	}
	f.chars = ebiten.AppendInputChars(f.chars[:0])
	*f.focus += string(f.chars)
	if d := inpututil.KeyPressDuration(ebiten.KeyBackspace); (d == 1 || d > 30 && d%3 == 0) && *f.focus != "" {
		_, n := utf8.DecodeLastRuneInString(*f.focus)
		*f.focus = (*f.focus)[:len(*f.focus)-n]
	}
	if ebiten.IsKeyPressed(ebiten.KeyControl) && inpututil.IsKeyJustPressed(ebiten.KeyV) {
		*f.focus += strings.Join(strings.Fields(clipboardText()), " ")
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		f.focus = nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyTab) { // passa al campo di testo successivo
		var txts []*string
		for _, col := range f.cols {
			for _, r := range col {
				if r.kind == rowText {
					txts = append(txts, r.txt)
				}
			}
		}
		for i, t := range txts {
			if t == f.focus {
				f.focus = txts[(i+1)%len(txts)]
				break
			}
		}
	}
	if utf8.RuneCountInString(*f.focus) > 300 {
		*f.focus = string([]rune(*f.focus)[:300])
	}
}

func (g *Game) drawForm(dst *ebiten.Image) {
	f := g.form
	if f == nil {
		return
	}
	dpi := g.world.S / zoom
	x, y, w, h, colW, rowH := g.formGeom()
	box := roundRect(x, y, w, h, 14*dpi)
	strokePath(dst, box, 2.5*dpi, outline)
	fillPath(dst, box, color.RGBA{0x22, 0x25, 0x2B, 0xFF})
	g.uiText(dst, f.title, x+24*dpi, y+18*dpi, 17, orange)
	esc := "Esc per chiudere senza salvare"
	g.uiText(dst, esc, x+w-24*dpi-textWidth(g, esc)*11/12, y+24*dpi, 11, uiGray)
	light := color.RGBA{0xD8, 0xDC, 0xE0, 0xff}
	field := color.RGBA{0x33, 0x37, 0x3E, 0xff}
	for i, col := range f.cols {
		rx := x + 24*dpi + float64(i)*(colW+24*dpi)
		for j, r := range col {
			ry := y + 64*dpi + float64(j)*rowH
			if r.kind == rowHead {
				g.uiText(dst, r.label, rx, ry+6*dpi, 12, orange)
				continue
			}
			g.uiText(dst, r.label, rx+4*dpi, ry+5*dpi, 12, light)
			cx, cw := rx+colW*0.48, colW*0.52
			fy, fh := ry+2*dpi, rowH-5*dpi
			switch r.kind {
			case rowText:
				c := field
				if f.focus == r.txt {
					c = color.RGBA{0x40, 0x45, 0x4E, 0xff}
					strokePath(dst, roundRect(cx, fy, cw, fh, 5*dpi), 1.5*dpi, orange)
				}
				fillPath(dst, roundRect(cx, fy, cw, fh, 5*dpi), c)
				v := *r.txt
				for utf8.RuneCountInString(v) > 0 && textWidth(g, v+"|") > cw-14*dpi { // mostra la parte finale
					_, n := utf8.DecodeRuneInString(v)
					v = v[n:]
				}
				if f.focus == r.txt && g.tick/30%2 == 0 {
					v += "|"
				}
				g.uiText(dst, v, cx+7*dpi, ry+5*dpi, 12, white)
			case rowNum, rowChoice:
				fillPath(dst, roundRect(cx, fy, cw, fh, 5*dpi), field)
				v := ""
				if r.kind == rowNum {
					v = strconv.Itoa(*r.num) + r.unit
				} else {
					v = r.opts[*r.ch%len(r.opts)]
				}
				g.uiText(dst, "‹", cx+8*dpi, ry+3*dpi, 14, orange)
				g.uiText(dst, "›", cx+cw-16*dpi, ry+3*dpi, 14, orange)
				g.uiText(dst, v, cx+cw/2-textWidth(g, v)/2, ry+5*dpi, 12, white)
			case rowBool:
				on := *r.b
				c, lbl := field, "No"
				if on {
					c, lbl = color.RGBA{0x3F, 0x8F, 0x52, 0xff}, "Sì"
				}
				fillPath(dst, roundRect(cx, fy, 64*dpi, fh, fh/2), c)
				g.uiText(dst, lbl, cx+24*dpi, ry+5*dpi, 12, white)
			}
		}
	}
	my := y + h - 46*dpi
	if len(f.cols[1]) == 0 {
		my = y + h - 84*dpi
	}
	if f.err != "" {
		g.uiText(dst, f.err, x+24*dpi, my, 12, ledRed)
	} else {
		g.uiText(dst, "Clic su un campo per scrivere, Ctrl+V per incollare.", x+24*dpi, my, 11, uiGray)
	}
	save, cancel := g.formButtons()
	for _, b := range []struct {
		r     [4]float64
		label string
		c     color.Color
	}{{save, "Salva", orange}, {cancel, "Annulla", field}} {
		fillPath(dst, roundRect(b.r[0], b.r[1], b.r[2], b.r[3], 8*dpi), b.c)
		g.uiText(dst, b.label, b.r[0]+b.r[2]/2-textWidth(g, b.label)/2, b.r[1]+7*dpi, 13, white)
	}
}

var uiGray = color.RGBA{0x9A, 0xA0, 0xA6, 0xff}

func textWidth(g *Game, s string) float64 {
	w, _ := text.Measure(s, g.face(12), 0)
	return w
}
