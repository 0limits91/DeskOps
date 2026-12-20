package main

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	_ "time/tzdata" // i fusi orari dei calendari anche sui PC senza database dei fusi
)

// calendario: legge un file .ics (o il suo indirizzo, per esempio il link privato di Outlook o Google)
// e si mette le cuffie per le riunioni, avvisandoti qualche minuto prima.

type calEvent struct {
	Start, End time.Time
	Title      string
}

var calSource atomic.Value // percorso o indirizzo scelto nelle impostazioni

// unfold: righe del file .ics, con quelle spezzate (che iniziano con spazio) già riunite.
func unfold(r io.Reader) []string {
	var out []string
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1<<20)
	for sc.Scan() {
		l := strings.TrimRight(sc.Text(), "\r")
		if (strings.HasPrefix(l, " ") || strings.HasPrefix(l, "\t")) && len(out) > 0 {
			out[len(out)-1] += l[1:]
			continue
		}
		out = append(out, l)
	}
	return out
}

// icsTime legge "20261215T150000Z", "20261215T150000" con TZID o una data intera ("20261215": allday).
// shortcut: i fusi con nomi di Windows ("W. Europe Standard Time") non si trovano e valgono come ora locale.
func icsTime(params, v string) (t time.Time, allday, ok bool) {
	loc := time.Local
	for _, p := range strings.Split(params, ";") {
		if tz, found := strings.CutPrefix(p, "TZID="); found {
			if l, err := time.LoadLocation(strings.Trim(tz, `"`)); err == nil {
				loc = l
			}
		}
	}
	switch {
	case strings.HasSuffix(v, "Z"):
		t, err := time.Parse("20060102T150405Z", v)
		return t.Local(), false, err == nil
	case len(v) == 8:
		t, err := time.ParseInLocation("20060102", v, time.Local)
		return t, true, err == nil
	}
	t, err := time.ParseInLocation("20060102T150405", v, loc)
	return t, false, err == nil
}

// parseICS: gli eventi tra from e to, con le ripetizioni giornaliere e settimanali già espanse.
// shortcut: delle regole di ripetizione capisce DAILY e WEEKLY (INTERVAL, BYDAY, UNTIL, COUNT, EXDATE);
// le mensili e annuali vengono ignorate.
func parseICS(r io.Reader, from, to time.Time) []calEvent {
	var out []calEvent
	var ev calEvent
	var rule string
	var allday, in bool
	ex := map[int64]bool{}
	for _, l := range unfold(r) {
		name, val, ok := strings.Cut(l, ":")
		if !ok {
			continue
		}
		key, params, _ := strings.Cut(name, ";")
		switch strings.ToUpper(key) {
		case "BEGIN":
			if val == "VEVENT" {
				ev, rule, allday, in = calEvent{}, "", false, true
				clear(ex)
			}
		case "END":
			if val == "VEVENT" && in && !allday && !ev.Start.IsZero() {
				if ev.End.Before(ev.Start) || ev.End.IsZero() {
					ev.End = ev.Start.Add(30 * time.Minute)
				}
				out = append(out, expand(ev, rule, ex, from, to)...)
			}
			in = false
		case "DTSTART":
			ev.Start, allday, _ = icsTime(params, val)
		case "DTEND":
			ev.End, _, _ = icsTime(params, val)
		case "SUMMARY":
			ev.Title = strings.NewReplacer(`\,`, ",", `\;`, ";", `\n`, " ", `\\`, `\`).Replace(val)
		case "RRULE":
			rule = val
		case "EXDATE":
			for _, v := range strings.Split(val, ",") {
				if t, _, ok := icsTime(params, v); ok {
					ex[t.Unix()] = true
				}
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Start.Before(out[j].Start) })
	return out
}

var icsDays = map[string]time.Weekday{"SU": 0, "MO": 1, "TU": 2, "WE": 3, "TH": 4, "FR": 5, "SA": 6}

func expand(ev calEvent, rule string, ex map[int64]bool, from, to time.Time) []calEvent {
	in := func(e calEvent) bool { return e.End.After(from) && e.Start.Before(to) }
	if rule == "" {
		if in(ev) {
			return []calEvent{ev}
		}
		return nil
	}
	f := map[string]string{}
	for _, kv := range strings.Split(rule, ";") {
		k, v, _ := strings.Cut(kv, "=")
		f[k] = v
	}
	step := 1
	switch f["FREQ"] {
	case "DAILY":
	case "WEEKLY":
		step = 7
	default:
		return nil
	}
	if n, err := strconv.Atoi(f["INTERVAL"]); err == nil && n > 0 {
		step *= n
	}
	days := map[time.Weekday]bool{}
	for _, d := range strings.Split(f["BYDAY"], ",") {
		if wd, ok := icsDays[d]; ok {
			days[wd] = true
		}
	}
	var until time.Time
	if u := f["UNTIL"]; u != "" {
		until, _, _ = icsTime("", u)
		if len(u) == 8 {
			until = until.AddDate(0, 0, 1)
		}
	}
	count, _ := strconv.Atoi(f["COUNT"])
	dur := ev.End.Sub(ev.Start)
	var out []calEvent
	n := 0
	// giorno per giorno dalla prima volta: i giorni di BYDAY valgono nelle settimane "buone" dell'intervallo.
	// Senza COUNT si salta avanti fino a una settimana prima di from, restando allineati al passo.
	d0 := 0
	if count == 0 {
		d0 = max(0, int(from.Sub(ev.Start).Hours()/24)-7) / step * step
	}
	for d := d0; d < d0+3*366; d++ {
		s := ev.Start.AddDate(0, 0, d)
		if s.After(to) || !until.IsZero() && s.After(until) || count > 0 && n >= count {
			break
		}
		var hit bool
		if step%7 == 0 && len(days) > 0 {
			hit = days[s.Weekday()] && (d/7)%(step/7) == 0
		} else {
			hit = d%step == 0
		}
		if !hit {
			continue
		}
		n++
		e := calEvent{s, s.Add(dur), ev.Title}
		if !ex[s.Unix()] && in(e) {
			out = append(out, e)
		}
	}
	return out
}

// readCalendar apre il file o scarica l'indirizzo.
func readCalendar(src string, cl *http.Client) (io.ReadCloser, error) {
	if strings.HasPrefix(src, "webcal://") {
		src = "https://" + src[len("webcal://"):]
	}
	if !strings.HasPrefix(src, "https://") && !strings.HasPrefix(src, "http://") {
		return os.Open(src)
	}
	req, err := http.NewRequest("GET", src, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "deskops-calendar")
	resp, err := cl.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 {
		resp.Body.Close()
		return nil, fmt.Errorf("risposta %d", resp.StatusCode)
	}
	return resp.Body, nil
}

// startCalendar rilegge il calendario ogni 10 minuti (o subito se cambia) e manda
// "cal:" con una riga "inizio|fine|titolo" (secondi Unix) per ogni evento delle prossime 24 ore.
func startCalendar(cmds chan<- string) {
	go func() {
		cl := &http.Client{Timeout: 30 * time.Second}
		last, lastAt, warned := "", time.Time{}, ""
		for ; ; time.Sleep(15 * time.Second) {
			src, _ := calSource.Load().(string)
			if src == last && time.Since(lastAt) < 10*time.Minute {
				continue
			}
			last, lastAt = src, time.Now()
			if src == "" {
				cmds <- "cal:"
				continue
			}
			rc, err := readCalendar(src, cl)
			if err != nil {
				if warned != src { // un avviso per indirizzo, non uno ogni 10 minuti
					warned = src
					cmds <- "warn:" + T("Non riesco a leggere il calendario: controlla il file o il link .ics.")
				}
				continue
			}
			now := time.Now()
			evs := parseICS(io.LimitReader(rc, 20<<20), now.Add(-12*time.Hour), now.Add(24*time.Hour))
			rc.Close()
			var b strings.Builder
			for _, e := range evs {
				fmt.Fprintf(&b, "%d|%d|%s\n", e.Start.Unix(), e.End.Unix(), strings.ReplaceAll(e.Title, "\n", " "))
			}
			cmds <- "cal:" + b.String()
		}
	}()
}

// calCmd sostituisce gli eventi conosciuti con quelli appena letti.
func (g *Game) calCmd(arg string) {
	g.cal = g.cal[:0]
	for _, l := range strings.Split(arg, "\n") {
		f := strings.SplitN(l, "|", 3)
		if len(f) != 3 {
			continue
		}
		s, _ := strconv.ParseInt(f[0], 10, 64)
		e, _ := strconv.ParseInt(f[1], 10, 64)
		g.cal = append(g.cal, calEvent{time.Unix(s, 0), time.Unix(e, 0), f[2]})
	}
}

// calNow: c'è una riunione in corso adesso; avvisa 5 minuti prima di ognuna.
func (g *Game) calNow(now time.Time) bool {
	busy := false
	for _, e := range g.cal {
		if !now.Before(e.Start) && now.Before(e.End) {
			busy = true
		}
		key := "cal-" + strconv.FormatInt(e.Start.Unix(), 10)
		if d := e.Start.Sub(now); d > 0 && d <= 5*time.Minute && !g.st.doneToday(key) {
			g.st.DoneToday = append(g.st.DoneToday, key)
			title := e.Title
			if title == "" {
				title = "riunione"
			}
			g.note(g.pet, Tf("Alle %s: «%s». Mi preparo le cuffie.", e.Start.Format("15:04"), title), 60*30)
		}
	}
	return busy
}
