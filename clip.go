package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var reStamp = regexp.MustCompile(`^\d{10}(\d{3})?$`)

// clipTransform riconosce cosa c'è negli appunti e lo trasforma: timestamp Unix, JWT, JSON, Base64.
// ok=false: il testo resta com'è e msg spiega perché. Tutto in locale, niente esce dal PC.
func clipTransform(s string, loc *time.Location) (out, msg string, ok bool) {
	s = strings.TrimSpace(s)
	switch {
	case s == "":
		return "", "Negli appunti non c'è testo.", false
	case reStamp.MatchString(s):
		n, _ := strconv.ParseInt(s, 10, 64)
		t := time.Unix(n, 0)
		if len(s) == 13 {
			t = time.UnixMilli(n)
		}
		out = t.In(loc).Format("02/01/2006 15:04:05")
		return out, Tf("Timestamp convertito: %s", out), true
	}
	if parts := strings.Split(s, "."); len(parts) == 3 {
		h, err1 := b64(parts[0])
		p, err2 := b64(parts[1])
		if err1 == nil && err2 == nil && json.Valid(h) && json.Valid(p) {
			out = pretty(h) + "\n\n" + pretty(p)
			msg = "JWT decodificato"
			var c struct {
				Exp float64 `json:"exp"`
			}
			if json.Unmarshal(p, &c) == nil && c.Exp > 0 {
				exp := time.Unix(int64(c.Exp), 0).In(loc)
				if exp.Before(time.Now()) {
					msg = Tf("JWT decodificato: scaduto il %s", exp.Format("02/01 15:04"))
				} else {
					msg = Tf("JWT decodificato: scade il %s", exp.Format("02/01 15:04"))
				}
			}
			return out, msg + ".", true
		}
	}
	if (s[0] == '{' || s[0] == '[') && json.Valid([]byte(s)) {
		if strings.Contains(s, "\n") { // già formattato: lo compatta
			var b bytes.Buffer
			_ = json.Compact(&b, []byte(s))
			return b.String(), "JSON compattato su una riga.", true
		}
		return pretty([]byte(s)), "JSON formattato.", true
	}
	if b, err := b64(s); err == nil && len(s) >= 4 && readable(b) {
		if json.Valid(b) {
			return pretty(b), "Base64 decodificato (era JSON).", true
		}
		return string(b), "Base64 decodificato.", true
	}
	return "", "Non so cosa farci: copia un JSON, un testo Base64, un JWT o un timestamp.", false
}

// b64 prova le varianti di Base64 (con o senza padding, standard o URL).
func b64(s string) ([]byte, error) {
	var err error
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
		var b []byte
		if b, err = enc.DecodeString(s); err == nil {
			return b, nil
		}
	}
	return nil, err
}

func pretty(b []byte) string {
	var out bytes.Buffer
	if json.Indent(&out, b, "", "  ") != nil {
		return string(b)
	}
	return out.String()
}

// readable: testo vero (UTF-8 stampabile), non byte a caso decodificati da una parola qualsiasi.
func readable(b []byte) bool {
	if len(b) == 0 || !utf8.Valid(b) {
		return false
	}
	for _, r := range string(b) {
		if !unicode.IsPrint(r) && !unicode.IsSpace(r) {
			return false
		}
	}
	return true
}

// clipPreview: inizio del risultato su una riga, per il fumetto.
func clipPreview(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > 50 {
		s = string([]rune(s)[:50]) + "…"
	}
	return s
}

// memo: promemoria post-it, salvato nelle impostazioni così sopravvive a un riavvio.
type memo struct {
	At   time.Time `json:"at"`
	Text string    `json:"text"`
}

// parseMemoTime: "15:30", "15.30", "15" (oggi, o domani se già passato) oppure "+10" / "10 min" (tra 10 minuti).
func parseMemoTime(s string, now time.Time) (time.Time, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	rel := strings.HasPrefix(s, "+")
	for _, suf := range []string{"minuti", "min", "m"} {
		if strings.HasSuffix(s, suf) {
			s, rel = strings.TrimSpace(strings.TrimSuffix(s, suf)), true
			break
		}
	}
	s = strings.TrimPrefix(s, "+")
	if rel {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > 24*60 {
			return time.Time{}, false
		}
		return now.Add(time.Duration(n) * time.Minute), true
	}
	hm := strings.FieldsFunc(s, func(r rune) bool { return r == ':' || r == '.' })
	if len(hm) == 0 || len(hm) > 2 {
		return time.Time{}, false
	}
	h, err := strconv.Atoi(hm[0])
	m := 0
	if err == nil && len(hm) == 2 {
		m, err = strconv.Atoi(hm[1])
	}
	if err != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return time.Time{}, false
	}
	t := time.Date(now.Year(), now.Month(), now.Day(), h, m, 0, 0, now.Location())
	if !t.After(now) {
		t = t.AddDate(0, 0, 1)
	}
	return t, true
}

func (f *form) memoResult(now time.Time) (memo, string) {
	txt := strings.TrimSpace(f.memoText)
	if txt == "" {
		return memo{}, "Scrivi cosa ricordarti."
	}
	at, ok := parseMemoTime(f.memoAt, now)
	if !ok {
		return memo{}, "Quando: un orario (15:30) o dei minuti (+10)."
	}
	return memo{at, txt}, ""
}

func (g *Game) addMemo(m memo) {
	g.set.Memos = append(g.set.Memos, m)
	sort.Slice(g.set.Memos, func(i, j int) bool { return g.set.Memos[i].At.Before(g.set.Memos[j].At) })
	g.set.save()
	if m.At.YearDay() != time.Now().YearDay() {
		g.say(g.pet, Tf("Ok, te lo ricordo domani alle %s.", m.At.Format("15:04")), 150)
	} else {
		g.say(g.pet, Tf("Ok, te lo ricordo alle %s.", m.At.Format("15:04")), 150)
	}
}

// memoTick: mostra i promemoria scaduti (anche quelli scaduti mentre l'app era chiusa).
func (g *Game) memoTick(now time.Time) {
	ms := g.set.Memos
	if len(ms) == 0 || now.Before(ms[0].At) {
		return
	}
	m := ms[0]
	g.set.Memos = ms[1:]
	g.set.save()
	p := g.pet
	g.hidden, g.paused = false, false
	syncTray("show", true)
	syncTray("pause", false)
	if p.Away || p.Exit {
		p.Arrive(&g.world, false)
	} else {
		p.EndAct(actSleep)
		p.Wave = 70
	}
	g.note(p, Tf("Promemoria delle %s\n%s", m.At.Format("15:04"), m.Text), 60*30)
	g.ding()
}

// memoLabel: "15:30 Chiamare Marco" (o "dom 09:00 ..."), accorciato per stare nel menu.
func memoLabel(m memo, now time.Time) string {
	when := m.At.Format("15:04")
	if m.At.YearDay() != now.YearDay() || m.At.Year() != now.Year() {
		when = Tf("domani %s", when)
	}
	t := []rune(m.Text)
	if len(t) > 32 {
		t = append(t[:31], '…')
	}
	return when + "  " + string(t)
}

// deleteMemo toglie un promemoria e offre di rimetterlo.
func (g *Game) deleteMemo(m memo) {
	i := slices.Index(g.set.Memos, m)
	if i < 0 {
		return
	}
	g.set.Memos = slices.Delete(g.set.Memos, i, i+1)
	g.set.save()
	g.offerUndo("Promemoria cancellato.", func() {
		g.set.Memos = append(g.set.Memos, m)
		sort.Slice(g.set.Memos, func(i, j int) bool { return g.set.Memos[i].At.Before(g.set.Memos[j].At) })
		g.set.save()
	})
}
