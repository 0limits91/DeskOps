package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Il catalogo inglese: stessi segnaposto della frase italiana, e nessuna chiave che il codice non usa più.
func TestCatalogoInglese(t *testing.T) {
	verbs := regexp.MustCompile(`%[-+#0-9.]*[a-zA-Z%]`)
	var src strings.Builder
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		if f != "i18n_en.go" && !strings.HasSuffix(f, "_test.go") {
			b, _ := os.ReadFile(f)
			src.Write(b)
		}
	}
	code := src.String()
	for it, e := range en {
		if a, b := verbs.FindAllString(it, -1), verbs.FindAllString(e, -1); strings.Join(a, "") != strings.Join(b, "") {
			t.Errorf("segnaposto diversi: %q → %q", it, e)
		}
		if q := strconv.Quote(it); !strings.Contains(code, q[1:len(q)-1]) {
			t.Errorf("chiave non più usata: %q", it)
		}
	}
	english.Store(true)
	defer english.Store(false)
	if T("Impostazioni") != "Settings" || Tf("Timer %d minuti", 5) != "5-minute timer" || T("frase sconosciuta") != "frase sconosciuta" {
		t.Fatal("traduzione")
	}
}

func TestGuidaInglese(t *testing.T) {
	if len(guideSectionsEN) != len(guideSections) {
		t.Fatal("la guida inglese deve avere le stesse sezioni")
	}
	english.Store(true)
	defer english.Store(false)
	g := &Game{pet: NewPet(900, 1), world: World{W: 1920, Floor: 1040, S: zoom}, h: 1080}
	if _, y, w, h, _ := g.guideLayout(); y < 0 || y+h > 1080 || w > 1920 {
		t.Fatalf("la guida inglese esce dallo schermo: %v %v %v", y, w, h)
	}
}
