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
