package main

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestCompleannoAllItaliana(t *testing.T) {
	for in, want := range map[string]string{"21/03": "03-21", "1-3": "03-01", "21.03": "03-21", "21 marzo": "03-21",
		"5 dic": "12-05", "29/02": "02-29", "21 March": "03-21", "4 dec": "12-04", "": ""} {
		if got, ok := parseBirthday(in); !ok || got != want {
			t.Fatalf("%q: %q %v, volevo %q", in, got, ok, want)
		}
	}
	for _, bad := range []string{"31/02", "21/13", "21 ma", "marzo", "0/3"} {
		if _, ok := parseBirthday(bad); ok {
			t.Fatalf("%q doveva essere rifiutato", bad)
		}
	}
	if birthdayText("03-21") != "21/03" {
		t.Fatal("il compleanno salvato va mostrato come giorno/mese")
	}
}

func TestCittaTolta(t *testing.T) {
	lat, lon := 45.0, 9.0
	s := defaultSettings()
	s.City, s.Lat, s.Lon = "Milano", &lat, &lon
	f := newForm(s)
	if r, _ := f.result(); r.Lat == nil { // città invariata: restano le coordinate
		t.Fatal("coordinate perse senza motivo")
	}
	f.city = ""
	if r, _ := f.result(); r.Lat != nil || r.City != "" {
		t.Fatal("togliendo la città il meteo deve spegnersi")
	}
}

func TestMenuRaggruppato(t *testing.T) {
	g := &Game{world: World{W: 1920, Floor: 1040, S: zoom}, h: 1080, pet: NewPet(900, 1), st: &stats{}, cool: map[string]int{}}
	g.openMenu(100, 100)
	if n := len(g.menu.items); n > 10 {
		t.Fatalf("il menu principale ha %d voci: troppe", n)
	}
	g.menu.items[0].do() // Azioni
	if g.menu.items[0].label != "‹ Indietro" || len(g.menu.items) < 8 {
		t.Fatalf("sotto-menu azioni: %+v", g.menu.items)
	}
	g.menu.items[0].do()
	if !strings.HasPrefix(g.menu.items[0].label, "Azioni") {
		t.Fatal("Indietro deve tornare al menu principale")
	}
}

func TestPromemoriaUnoAllaVolta(t *testing.T) {
	now := time.Now()
	a, b := memo{now.Add(time.Hour), "Chiamare Marco"}, memo{now.Add(2 * time.Hour), "Deploy"}
	g := &Game{world: World{W: 1920, Floor: 1040, S: zoom}, h: 1080, pet: NewPet(900, 1), cool: map[string]int{}}
	g.set.Memos = []memo{a, b}
	g.deleteMemo(a)
	if len(g.set.Memos) != 1 || g.set.Memos[0] != b || g.undo == nil {
		t.Fatalf("doveva togliere solo il primo e offrire Annulla: %+v", g.set.Memos)
	}
	g.undo.undo()
	if len(g.set.Memos) != 2 || g.set.Memos[0] != a {
		t.Fatal("Annulla deve rimetterlo al suo posto")
	}
	if l := memoLabel(memo{now, strings.Repeat("x", 50)}, now); len([]rune(l)) > 40 {
		t.Fatalf("etichetta troppo lunga: %q", l)
	}
}

func TestGuardarobaBloccato(t *testing.T) {
	g := &Game{world: World{W: 1920, Floor: 1040, S: zoom}, h: 1080, pet: NewPet(900, 1), st: &stats{Done: []string{"Caffeinomane"}}}
	g.wardrobeMenu(0, 0)
	var off, on int
	for _, it := range g.menu.items[1:] {
		if it.off {
			off++
			if !strings.Contains(it.label, "sblocca:") {
				t.Fatalf("manca come sbloccarlo: %q", it.label)
			}
		} else {
			on++
		}
	}
	if on != 1 || off != len(wardrobe)-1 {
		t.Fatalf("sbloccati %d, bloccati %d", on, off)
	}
}

func TestCIUltimaConclusa(t *testing.T) {
	runs := []ciRun{{ID: 9, Status: "in_progress"}, {ID: 8, Status: "completed", Conclusion: "cancelled"},
		{ID: 7, Status: "completed", Conclusion: "failure", Name: "build"}, {ID: 6, Status: "completed", Conclusion: "success"}}
	if r, ok := newestFinished(runs, 0); !ok || r.ID != 7 {
		t.Fatalf("doveva prendere la 7: %+v", r)
	}
	if _, ok := newestFinished(runs, 7); ok {
		t.Fatal("la 7 era già stata detta")
	}
}

func TestCommentoCommit(t *testing.T) {
	p := NewPet(0, 1)
	tue := time.Date(2026, 12, 15, 10, 0, 0, 0, time.Local)
	fri := time.Date(2026, 12, 18, 18, 0, 0, 0, time.Local)
	if l := commitLine(p, "fix login", tue); !strings.Contains(strings.ToLower(l), "fix") {
		t.Fatalf("fix: %q", l)
	}
	if l := commitLine(p, "aggiunge la pagina utenti", fri); !strings.Contains(l, "venerdì") {
		t.Fatalf("venerdì: %q", l)
	}
	if l := commitLine(p, "wip", tue); !strings.Contains(l, "WIP") {
		t.Fatalf("wip: %q", l)
	}
}

func TestImpostazioniCIeChat(t *testing.T) {
	f := newForm(defaultSettings())
	f.ci, f.git, f.key = "me/app/", ` "D:\progetti\app" `, " sk-test "
	s, err := f.result()
	if err != "" || s.CIRepo != "me/app" || s.GitDir != `D:\progetti\app` || s.AIKey != "sk-test" {
		t.Fatalf("%q %+v", err, s)
	}
	f.ci = "solo-nome"
	if _, err := f.result(); err == "" {
		t.Fatal("CI senza proprietario/nome accettata")
	}
	g := &Game{st: &stats{}, set: defaultSettings()}
	g.set.Name, g.set.UserName = "Bit", "Francesca"
	sys := g.chatSystem(time.Date(2026, 12, 15, 10, 30, 0, 0, time.Local))
	for _, w := range []string{"Bit", "Francesca", "10:30", "martedì", "italiano"} {
		if !strings.Contains(sys, w) {
			t.Fatalf("manca %q nel contesto della chat", w)
		}
	}
}

func TestInterruttoriPrivacy(t *testing.T) {
	s := defaultSettings()
	if s.Quiet || !s.Visits || !s.ReadWin || !s.Roam || !s.Mic {
		t.Fatal("di default deve comportarsi come prima")
	}
	g := &Game{world: World{W: 1920, Floor: 1040, S: zoom}, h: 1080, pet: NewPet(900, 1), st: &stats{}, cool: map[string]int{}, set: s}
	g.command("readwin-off")
	g.command("roam-off")
	if g.set.ReadWin || readWin.Load() || !g.world.Calm {
		t.Fatal("gli interruttori della barra devono arrivare ai sensori e al mondo")
	}
	g.command("readwin-on")
	if !readWin.Load() {
		t.Fatal("riacceso: deve tornare a leggere")
	}
	n := 0
	for _, c := range newForm(s).cols {
		for _, r := range c {
			if r.kind == rowBool && r.b == nil {
				t.Fatalf("riga %q senza valore", r.label)
			}
			n++
		}
	}
	if n < 30 {
		t.Fatalf("solo %d righe nelle impostazioni", n)
	}
}

func TestChatConAzioni(t *testing.T) {
	now := time.Date(2026, 12, 15, 10, 0, 0, 0, time.Local)
	for _, c := range []struct{ tool, in, cmd string }{
		{"timer", `{"minuti":10}`, "ai:timer 10"},
		{"azione", `{"nome":"caffe"}`, "ai:act caffe"},
		{"pomodoro", `{"acceso":true}`, "pomo-on"},
		{"interruttore", `{"nome":"quiet","acceso":true}`, "quiet-on"},
		{"promemoria", `{"testo":"Deploy  in prod","quando":"+30"}`, "ai:memo\n" + strconv.FormatInt(now.Add(30*time.Minute).Unix(), 10) + "\nDeploy in prod"},
	} {
		if cmd, _, bad := chatAct(c.tool, []byte(c.in), now); bad || cmd != c.cmd {
			t.Fatalf("%s: %q %v", c.tool, cmd, bad)
		}
	}
	for _, c := range [][2]string{{"timer", `{"minuti":0}`}, {"azione", `{"nome":"rm -rf"}`}, {"interruttore", `{"nome":"hack","acceso":true}`},
		{"promemoria", `{"testo":"x","quando":"domani"}`}, {"shell", `{}`}} {
		if cmd, _, bad := chatAct(c[0], []byte(c[1]), now); !bad || cmd != "" {
			t.Fatalf("%v doveva essere rifiutato", c)
		}
	}
	g := &Game{world: World{W: 1920, Floor: 1040, S: zoom}, h: 1080, pet: NewPet(900, 1), st: &stats{}, cool: map[string]int{}, set: defaultSettings()}
	g.command("ai:timer 10")
	g.command("ai:memo\n" + strconv.FormatInt(now.Add(time.Hour).Unix(), 10) + "\nDeploy")
	if g.timerEnd.IsZero() || len(g.set.Memos) != 1 || g.set.Memos[0].Text != "Deploy" {
		t.Fatal("i comandi della chat non arrivano al gioco")
	}
}

func TestFotogrammiVariabili(t *testing.T) {
	g := &Game{pet: NewPet(900, 1)}
	g.pet.St = walking
	if g.drawEvery() != 2 {
		t.Fatal("di solito 30 fotogrammi al secondo")
	}
	g.pet.St = rocketing
	if g.drawEvery() != 1 {
		t.Fatal("in volo 60")
	}
	g.onBatt = true
	if g.drawEvery() != 2 {
		t.Fatal("a batteria la metà")
	}
	g.pet.St, g.pet.Act = idle, actSleep
	if g.drawEvery() != 4 {
		t.Fatal("quando dorme 15")
	}
}
