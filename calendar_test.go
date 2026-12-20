package main

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

const icsProva = "BEGIN:VCALENDAR\r\n" +
	"BEGIN:VEVENT\r\nDTSTART;TZID=Europe/Rome:20261215T150000\r\nDTEND;TZID=Europe/Rome:20261215T160000\r\n" +
	"SUMMARY:Sprint\r\n  review\\, team\r\nEND:VEVENT\r\n" +
	"BEGIN:VEVENT\r\nDTSTART:20261214T080000Z\r\nDTEND:20261214T081500Z\r\nRRULE:FREQ=WEEKLY;BYDAY=MO,WE,FR\r\n" +
	"EXDATE:20261216T080000Z\r\nSUMMARY:Stand-up\r\nEND:VEVENT\r\n" +
	"BEGIN:VEVENT\r\nDTSTART;VALUE=DATE:20261215\r\nSUMMARY:Ferie\r\nEND:VEVENT\r\n" +
	"END:VCALENDAR\r\n"

func TestCalendarioICS(t *testing.T) {
	rome, _ := time.LoadLocation("Europe/Rome")
	from := time.Date(2026, 12, 14, 0, 0, 0, 0, rome)
	evs := parseICS(strings.NewReader(icsProva), from, from.AddDate(0, 0, 8))
	var got []string
	for _, e := range evs {
		got = append(got, e.Start.In(rome).Format("Mon 15:04")+" "+e.Title)
	}
	want := "Mon 09:00 Stand-up|Tue 15:00 Sprint review, team|Fri 09:00 Stand-up|Mon 09:00 Stand-up"
	if strings.Join(got, "|") != want {
		t.Fatalf("%q", strings.Join(got, "|"))
	}
}

func TestRiunioneDaCalendario(t *testing.T) {
	g := &Game{world: World{W: 1920, Floor: 1040, S: zoom}, h: 1080, pet: NewPet(900, 1), st: &stats{}, cool: map[string]int{}}
	now := time.Now()
	g.calCmd(strings.Join([]string{
		strconv.FormatInt(now.Add(3*time.Minute).Unix(), 10) + "|" + strconv.FormatInt(now.Add(time.Hour).Unix(), 10) + "|Demo",
		"rotta"}, "\n"))
	if g.calNow(now) || len(g.bubbles) != 1 || !strings.Contains(g.bubbles[0].text, "Demo") {
		t.Fatalf("5 minuti prima deve solo avvisare: %+v", g.bubbles)
	}
	if !g.calNow(now.Add(4 * time.Minute)) {
		t.Fatal("durante la riunione deve risultare occupato")
	}
}

func TestRiepilogoSettimana(t *testing.T) {
	fri := time.Date(2026, 12, 18, 17, 30, 0, 0, time.Local)
	st := &stats{Week: []dayLog{
		{Day: "2026-12-11", Seconds: 9 * 3600, Commits: 50}, // venerdì scorso: non conta
		{Day: "2026-12-14", Seconds: 7 * 3600, Pomos: 4, Commits: 3, Green: 2, Meetings: 1, Coffees: 2},
		{Day: "2026-12-16", Seconds: 9 * 3600, Pomos: 2, Commits: 5, Red: 1, Coffees: 3},
	}, Today: dayLog{Day: "2026-12-18", Seconds: 4 * 3600, Commits: 1}}
	got := st.weekSummary(fri)
	for _, w := range []string{"20 h 00 min in 3 giorni", "Pomodori: 6", "Commit: 9", "2 verdi, 1 rosse", "mer (9 h 00 min)", "Caffè: 5"} {
		if !strings.Contains(got, w) {
			t.Fatalf("manca %q in %q", w, got)
		}
	}
	if (&stats{}).weekSummary(fri) != "" {
		t.Fatal("senza lavoro niente riepilogo")
	}
}

func TestSerieVecchia(t *testing.T) {
	ics := "BEGIN:VEVENT\nDTSTART:20220103T080000Z\nDTEND:20220103T083000Z\nRRULE:FREQ=WEEKLY;INTERVAL=2;BYDAY=MO\nSUMMARY:Quindicinale\nEND:VEVENT\n"
	from := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	evs := parseICS(strings.NewReader(ics), from, from.AddDate(0, 0, 14))
	// 2022-01-03 + 260 settimane = 2026-12-28, fuori; 258 settimane = 2026-12-14, dentro
	if len(evs) != 1 || evs[0].Start.Format("2006-01-02") != "2026-12-14" {
		t.Fatalf("serie di 5 anni fa: %v", evs)
	}
}
