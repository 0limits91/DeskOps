package main

import (
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// mente: impara le tue sequenze di programmi e gli orari delle riunioni, commenta progetto e file aperti,
// sbuca da dietro le finestre e tiene l'equilibrio quando le trascini.
type mindState struct {
	candExe   string // programma in primo piano da poco (diventa "stabile" dopo 3 secondi)
	candSince int
	lastExe   string // ultimo programma stabile
	project   string
}

// programmi di sistema che passano in primo piano per un attimo: non contano come sequenze
var shellExe = map[string]bool{"explorer.exe": true, "searchhost.exe": true, "shellexperiencehost.exe": true,
	"startmenuexperiencehost.exe": true, "deskops.exe": true, "lockapp.exe": true, "applicationframehost.exe": true, "": true}

// learnSeq: dopo il programma a hai aperto b.
func (st *stats) learnSeq(a, b string) {
	if a == "" || b == "" || a == b {
		return
	}
	if st.Seq == nil {
		st.Seq = map[string]map[string]int{}
	}
	if st.Seq[a] == nil {
		if len(st.Seq) >= 60 { // shortcut: tetto fisso ai programmi ricordati, basta per un PC da lavoro
			return
		}
		st.Seq[a] = map[string]int{}
	}
	st.Seq[a][b]++
}

// predict: il programma che di solito apri dopo a (almeno 5 volte e 6 su 10).
func (st *stats) predict(a string) (string, bool) {
	best, n, tot := "", 0, 0
	for b, c := range st.Seq[a] {
		tot += c
		if c > n || (c == n && b < best) {
			best, n = b, c
		}
	}
	return best, n >= 5 && n*10 >= tot*6
}

// meetingSoon: negli ultimi minuti dell'ora, se di solito a quest'ora del giorno inizia una riunione.
func (st *stats) meetingSoon(now time.Time) (int, bool) {
	h := now.Hour() + 1
	if now.Minute() < 50 || h > 23 {
		return 0, false
	}
	return h, st.MeetAt[now.Weekday()][h] >= 3
}

// friendly: nome leggibile di un programma.
func friendly(exe string) string {
	if n, ok := appNames[exe]; ok {
		return n
	}
	n := strings.TrimSuffix(exe, ".exe")
	if n == "" {
		return exe
	}
	return strings.ToUpper(n[:1]) + n[1:]
}

// editorTitle: file e progetto dal titolo di VS Code, Cursor o di un IDE JetBrains.
func editorTitle(exe, title string) (file, project string) {
	title = strings.TrimSpace(strings.TrimPrefix(title, "●"))
	switch exe {
	case "code.exe", "cursor.exe":
		if p := strings.Split(title, " - "); len(p) >= 3 {
			return strings.TrimSpace(p[0]), strings.TrimSpace(p[len(p)-2])
		}
	case "idea64.exe", "goland64.exe", "pycharm64.exe", "webstorm64.exe", "rider64.exe", "clion64.exe", "phpstorm64.exe":
		if p := strings.Split(title, " – "); len(p) >= 2 {
			f := p[len(p)-1]
			if i := strings.Index(f, " ["); i >= 0 {
				f = f[:i]
			}
			return strings.TrimSpace(f), strings.TrimSpace(p[0])
		}
	}
	return "", ""
}

// fileLine: una battuta sul tipo di file che stai scrivendo.
func fileLine(file string) (key, line string) {
	ext := strings.ToLower(filepath.Ext(file))
	if strings.EqualFold(file, "dockerfile") {
		ext = "dockerfile"
	}
	line = map[string]string{
		".go":        "Go! Il mio linguaggio preferito.",
		".yaml":      "YAML... occhio agli spazi.",
		".yml":       "YAML... occhio agli spazi.",
		"dockerfile": "Un Dockerfile! Qui mi sento a casa.",
		".tf":        "Terraform: prima plan, poi apply. Sempre.",
		".py":        "Python: attento all'indentazione.",
		".js":        "JavaScript... undefined is not a function.",
		".ts":        "TypeScript: almeno i tipi ci sono.",
		".sql":       "SQL: ricordati il WHERE prima del DELETE.",
		".sh":        "Uno script bash: set -e, mi raccomando.",
		".md":        "Documentazione! Rara come un deploy senza intoppi.",
		".json":      "JSON: occhio alla virgola finale.",
	}[ext]
	return "file:" + ext, line
}

// mindTick: da chiamare a ogni frame dopo extraTick.
func (g *Game) mindTick() {
	p, s, st := g.pet, g.world.S, g.st

	// nascosto dietro la finestra: ogni tanto sbuca fuori
	if p.St == idle && p.Act == actPeek {
		c := (p.Frame - p.ActAt) % 150
		out := c >= 70 && c < 120
		tx := p.PeekX - p.PeekD*16*s
		if out {
			tx = p.PeekX + p.PeekD*7*s
		}
		p.X += clamp(tx-p.X, -1.2*s, 1.2*s)
		p.Dir = p.PeekD
		if c == 70 && p.rng.Intn(3) == 0 {
			g.say(p, pick(p, "Cucù!", "Bu!", "Mi hai visto?", "Non ci sono...", "Qui dietro si sta benissimo."), 70)
		}
	}
	// finestra trascinata mentre ci sta sopra
	if p.Surf == 39 && g.ready("surf", 60*30) {
		g.say(p, pick(p, "Wooo! Guida piano!", "Ehi, mi stai trasportando!", "Surf sulle finestre!"), 110)
	}

	if g.tick%60 != 0 {
		return
	}
	n := st.Needs
	p.Ctx = mind{Energy: p.Energy, Mood: g.mood, Bored: n.Bored, Thirst: n.Thirst, Sleepy: n.Sleepy, App: g.appCat}

	fg := foregroundWindow()
	if fg == 0 {
		return
	}
	exe := strings.ToLower(processName(fg))
	if exe != g.candExe {
		g.candExe, g.candSince = exe, g.tick
	}
	if shellExe[exe] || g.tick-g.candSince < 3*60 || exe == g.lastExe {
		g.editorLines(exe, fg)
		return
	}
	prev := g.lastExe
	g.lastExe = exe
	st.learnSeq(prev, exe)
	if b, ok := st.predict(exe); ok && !g.meeting && p.Free() && g.ready("predict:"+exe, 60*60*30) {
		if appCategory(b, "") == "call" {
			g.say(p, "Dopo "+friendly(exe)+" di solito c'è una call. Mi preparo le cuffie.", 180)
		} else {
			g.say(p, "Scommetto che adesso apri "+friendly(b)+".", 160)
		}
	}
	g.editorLines(exe, fg)
}

// editorLines: commenti su progetto e file aperti nell'editor, una volta al giorno ciascuno.
func (g *Game) editorLines(exe string, fg uintptr) {
	p, st := g.pet, g.st
	now := time.Now()
	if h, ok := st.meetingSoon(now); ok && !st.doneToday("prima-riunione") && p.Free() && !g.meeting {
		st.DoneToday = append(st.DoneToday, "prima-riunione")
		g.say(p, "Tra poco c'è la riunione delle "+strconv.Itoa(h)+", giusto? Prendo un caffè prima.", 200)
		p.StartAct(actCoffee, 60*20)
		return
	}
	file, project := editorTitle(exe, windowTitle(fg))
	if project == "" || g.meeting || !p.Free() || !g.ready("editor", 60*60*5) {
		return
	}
	switch {
	case project != g.project && !st.doneToday("progetto:"+project):
		st.DoneToday = append(st.DoneToday, "progetto:"+project)
		if g.project == "" {
			g.say(p, "Oggi si lavora su "+project+"? Ti seguo.", 160)
		} else {
			g.say(p, "Cambio progetto: da "+g.project+" a "+project+".", 160)
		}
	default:
		if k, line := fileLine(file); line != "" && !st.doneToday(k) {
			st.DoneToday = append(st.DoneToday, k)
			g.say(p, line, 160)
		} else {
			g.cool["editor"] = 0 // niente da dire: riprova al prossimo giro
		}
	}
	g.project = project
}
