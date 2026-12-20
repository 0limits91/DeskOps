package main

import "time"

// line: una battuta di un dialogo. who: 0 il collega, 1 il DevOps, 2 il secondo collega.
type line struct {
	who  int
	text string
}

const lineFrames = 150 // durata di una battuta

// script: il dialogo della visita, che cambia con la simpatia: con chi gli è simpatico scherza, con chi no taglia corto.
func (g *Game) script(v visitor) []line {
	name, short := v.name, v.short()
	rel := g.st.Rel[short]
	var out []line
	switch {
	case rel > 0.3:
		out = append(out, line{1, Tf("Ehi %s! Che piacere.", short)})
	case rel < -0.3:
		out = append(out, line{1, Tf("Ah... sei tu, %s.", short)})
	}
	if g.colCake {
		out = append(out, line{0, T(name) + ": " + T("Oggi compio gli anni! Ho portato la torta.")}, line{1, Tf("Tanti auguri %s! Una fetta grande, grazie.", short)})
	}
	for i, t := range g.colLines {
		if i == 0 {
			t = T(name) + ": " + T(t)
		}
		out = append(out, line{i % 2, t})
	}
	if g.buddy != nil {
		out = append(out, line{2, g.buddyV.short() + ": " + T(g.buddyV.gossip)},
			line{0, map[bool]string{true: "Non me ne parlare...", false: "Ahah, tipico!"}[v.grumpy]})
	}
	switch {
	case rel > 0.3:
		out = append(out, line{1, Tf("Grazie %s, passa quando vuoi.", short)})
	case rel < -0.3:
		out = append(out, line{1, "Sì sì... ora però devo lavorare."})
	}
	return out
}

// pickVisitor: un collega a caso, diverso da except e non in ferie oggi.
func (g *Game) pickVisitor(except int) int {
	p := g.pet
	for range 20 {
		i := p.rng.Intn(len(visitors))
		if i != except && !(g.holidayDay == g.st.Day && visitors[i].short() == g.holiday) {
			return i
		}
	}
	return (except + 1) % len(visitors)
}

// startVisit fa entrare il collega i (e j, se >= 0) dal lato più lontano.
func (g *Game) startVisit(i, j int, lines []string, cake bool) {
	p, w, s := g.pet, &g.world, g.world.S
	g.visitor, g.colLines, g.colCake, g.colLunch = visitors[i], lines, cake, false
	_, l, r := w.floor(p.X)
	c := NewPet(l-25*s, 99)
	c.Dir = 1
	if p.X-l < r-p.X {
		c.X, c.Dir = r+25*s, -1
	}
	c.Face, c.St, c.Act = c.Dir, walking, actCoffee // in piedi con la tazza mentre parla
	g.colleague, g.colPhase, g.colTrip, g.buddy = c, 0, 0, nil
	if j >= 0 {
		g.buddyV = visitors[j]
		g.buddy = NewPet(c.X-c.Dir*30*s, 98)
		g.buddy.Dir, g.buddy.Face, g.buddy.St, g.buddy.Act = c.Dir, c.Dir, walking, actCoffee
	}
}

// occasions: le ricorrenze dell'ufficio: cartoline dalle ferie, compleanni con la torta, pranzo di gruppo il venerdì.
func (g *Game) occasions() {
	p, st := g.pet, g.st
	now := time.Now()
	h, wd := now.Hour(), now.Weekday()
	workday := wd != time.Saturday && wd != time.Sunday
	if h >= 10 && !st.doneToday("cartolina") {
		st.DoneToday = append(st.DoneToday, "cartolina")
		if workday && p.rng.Intn(12) == 0 {
			v := visitors[p.rng.Intn(len(visitors))]
			spots := v.trips
			if len(spots) == 0 {
				spots = holidaySpots
			}
			g.holiday, g.holidayDay = v.short(), st.Day
			g.note(p, Tf("Cartolina da %s:\n«Saluti da %s!\nNon rompete la produzione\nmentre sono in ferie.»", v.short(), T(spots[p.rng.Intn(len(spots))])), 1500)
			return
		}
	}
	for i, v := range visitors {
		key := "compleanno-" + v.short()
		if v.bday == now.Format("01-02") && h >= 10 && h < 17 && !st.doneToday(key) && !(g.holidayDay == st.Day && g.holiday == v.short()) {
			st.DoneToday = append(st.DoneToday, key)
			g.startVisit(i, -1, nil, true)
			return
		}
	}
	if wd == time.Friday && h == 12 && now.Minute() >= 30 && !st.doneToday("pranzo-gruppo") {
		st.DoneToday = append(st.DoneToday, "pranzo-gruppo")
		i := g.pickVisitor(-1)
		g.startVisit(i, g.pickVisitor(i), []string{"Venerdì: pranzo di gruppo!", "Arrivo! Porto il panino.", "Chi prende il dolce?", "Io! Tiramisù per tutti."}, false)
		g.colLunch = true
	}
}
