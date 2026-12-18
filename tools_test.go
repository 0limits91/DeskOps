package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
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

func TestStrumentiAppunti(t *testing.T) {
	loc := time.FixedZone("CET", 3600)
	cases := []struct {
		in, out, msg string
		ok           bool
	}{
		{"1700000000", "14/11/2023 23:13:20", "Timestamp", true},
		{"1700000000123", "14/11/2023 23:13:20", "Timestamp", true},
		{`{"a":1,"b":[2]}`, "{\n  \"a\": 1,\n  \"b\": [\n    2\n  ]\n}", "JSON formattato", true},
		{"{\n  \"a\": 1\n}", `{"a":1}`, "JSON compattato", true},
		{"aGVsbG8gbW9uZG8=", "hello mondo", "Base64", true},
		{"eyJ4Ijp0cnVlfQ", "{\n  \"x\": true\n}", "Base64 decodificato (era JSON)", true},
		// header {"alg":"HS256"} payload {"sub":"1","exp":1700000000}
		{"eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzAwMDAwMDAwfQ.firma", "", "JWT decodificato: scaduto il 14/11 23:13", true},
		{"ciao", "", "Non so", false},
		{"   ", "", "non c'è testo", false},
	}
	for _, c := range cases {
		out, msg, ok := clipTransform(c.in, loc)
		if ok != c.ok || !strings.Contains(msg, c.msg) || (c.out != "" && out != c.out) {
			t.Errorf("%q: got %q %q %v", c.in, out, msg, ok)
		}
	}
}

func TestOrarioPromemoria(t *testing.T) {
	now := time.Date(2026, 12, 17, 10, 0, 0, 0, time.Local)
	for in, want := range map[string]time.Time{
		"15:30":  time.Date(2026, 12, 17, 15, 30, 0, 0, time.Local),
		"15.30":  time.Date(2026, 12, 17, 15, 30, 0, 0, time.Local),
		"9":      time.Date(2026, 12, 18, 9, 0, 0, 0, time.Local),
		"10:00":  time.Date(2026, 12, 18, 10, 0, 0, 0, time.Local),
		"+10":    now.Add(10 * time.Minute),
		"10 min": now.Add(10 * time.Minute),
		"45m":    now.Add(45 * time.Minute),
	} {
		if got, ok := parseMemoTime(in, now); !ok || !got.Equal(want) {
			t.Errorf("%q: got %v %v, want %v", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "25:00", "12:60", "domani", "+0", "1:2:3"} {
		if _, ok := parseMemoTime(in, now); ok {
			t.Errorf("%q: doveva essere rifiutato", in)
		}
	}
}

func TestImpostazioniSalvateERicaricate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "deskops.json")
	s := defaultSettings()
	s.UserName, s.Memos = "Ada", []memo{{At: time.Date(2026, 12, 18, 15, 30, 0, 0, time.UTC), Text: "Chiamare il fornitore"}}
	if err := saveJSON(path, s); err != nil {
		t.Fatal(err)
	}
	got := defaultSettings()
	loadJSON(path, &got)
	if got.UserName != "Ada" || len(got.Memos) != 1 || got.Memos[0].Text != "Chiamare il fornitore" || !got.Memos[0].At.Equal(s.Memos[0].At) {
		t.Fatalf("promemoria persi al riavvio: %+v", got)
	}
	if err := os.WriteFile(path, []byte(`{"userName": "Ad`), 0o644); err != nil { // file troncato
		t.Fatal(err)
	}
	loadJSON(path, &got)
	if _, err := os.Stat(path + ".rotto"); err != nil {
		t.Fatal("il file illeggibile doveva essere messo da parte, non sovrascritto")
	}
}

func TestAggiornamentoSoloConImprontaGiusta(t *testing.T) {
	type asset = struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	}
	if _, _, _, err := pickAssets("v2.0.0", []asset{{"deskops.exe", "u"}}); err == nil {
		t.Fatal("senza .sha256 non deve proporre l'aggiornamento")
	}
	_, u, sum, err := pickAssets("v2.0.0", []asset{{"DeskOps.exe", "exe"}, {"deskops.exe.sha256", "sum"}})
	if err != nil || u != "exe" || sum != "sum" {
		t.Fatalf("asset: %q %q %v", u, sum, err)
	}
	b := []byte("MZ contenuto")
	h := sha256.Sum256(b)
	if checkSum(b, []byte(hex.EncodeToString(h[:])+"  deskops.exe\n")) != nil {
		t.Fatal("impronta giusta rifiutata")
	}
	if checkSum([]byte("MZ altro"), []byte(hex.EncodeToString(h[:]))) == nil || checkSum(b, nil) == nil {
		t.Fatal("impronta sbagliata o mancante accettata")
	}
}

func TestFormPromemoriaHaSpazioPerIlMessaggio(t *testing.T) {
	g := &Game{world: World{W: 1920, Floor: 1040, S: zoom}, h: 1080, pet: NewPet(900, 1)}
	g.form = newMemoForm()
	_, _, w, h, colW, rowH := g.formGeom()
	rows := float64(len(g.form.cols[0]))
	if want := 64 + rows*rowH + 70 + 34; h != want { // dpi = 1: 34 px in più per il messaggio sopra i pulsanti
		t.Fatalf("altezza del form stretto: %v, attesa %v", h, want)
	}
	if w != colW+48 {
		t.Fatalf("larghezza del form stretto: %v", w)
	}
}
