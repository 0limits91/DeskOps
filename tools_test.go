package main

import (
	"testing"
	"time"
)

func TestScadenzaJiggler(t *testing.T) {
	now := time.Date(2026, 12, 17, 10, 30, 0, 0, time.Local)
	if got := jigUntilFor("60", now); !got.Equal(now.Add(time.Hour)) {
		t.Fatalf("1 ora: %v", got)
	}
	if got := jigUntilFor("18h", now); got.Hour() != 18 || got.Day() != 17 {
		t.Fatalf("fino alle 18: %v", got)
	}
	if got := jigUntilFor("18h", now.Add(9*time.Hour)); got.Day() != 18 { // dopo le 18: domani
		t.Fatalf("fino alle 18 di sera: %v", got)
	}
	if !jigUntilFor("always", now).IsZero() {
		t.Fatal("sempre deve essere senza scadenza")
	}
}

func TestImpostazioniValidate(t *testing.T) {
	f := newForm(defaultSettings())
	f.bd, f.lat, f.lon, f.svc, f.repo = "03-21", "45,46", "9.19", "api.example.com, https://x.dev/health;y.it", "me/app/"
	s, err := f.result()
	if err != "" || s.Birthday != "03-21" || *s.Lat != 45.46 || *s.Lon != 9.19 || len(s.Services) != 3 || s.UpdateRepo != "me/app" {
		t.Fatalf("valide: %q %+v", err, s)
	}
	for _, bad := range []func(f *form){
		func(f *form) { f.bd = "21/03" },
		func(f *form) { f.lat = "95" },
		func(f *form) { f.lon = "" }, // solo latitudine
		func(f *form) { f.repo = "solo-nome" },
		func(f *form) { f.s.Arrive, f.s.Leave = 20, 19 },
	} {
		f := newForm(defaultSettings())
		f.lat, f.lon = "45", "9"
		bad(f)
		if _, err := f.result(); err == "" {
			t.Fatalf("doveva essere rifiutata: %+v", f)
		}
	}
	if _, err := newForm(defaultSettings()).result(); err != "" { // tutto vuoto va bene
		t.Fatal(err)
	}
}

func TestVersioniAggiornamento(t *testing.T) {
	cases := []struct {
		tag, cur string
		want     bool
	}{{"v1.2.0", "1.1.9", true}, {"v1.0.0", "1.0.0", false}, {"1.0.10", "1.0.9", true}, {"v0.9.0", "1.0.0", false}, {"v2.0.0", "dev", false}, {"latest", "1.0.0", false}}
	for _, c := range cases {
		if newer(c.tag, c.cur) != c.want {
			t.Errorf("newer(%q, %q) != %v", c.tag, c.cur, c.want)
		}
	}
}

func TestAspettoEServizi(t *testing.T) {
	lk := lookSet{Hoodie: 99, Tee: 1, Beard: false, Glasses: true}.build()
	if lk.hoodie != mainLook.hoodie || lk.tee != teeColors[1].c || lk.beard || !lk.glasses {
		t.Fatalf("aspetto: %+v", lk)
	}
	if serviceName("api.example.com/health") != "api.example.com" || serviceURL("http://a.b") != "http://a.b" {
		t.Fatal("nome o indirizzo del servizio")
	}
}
