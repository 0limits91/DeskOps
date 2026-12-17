package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"fyne.io/systray"
)

// settings: preferenze salvate accanto all'eseguibile.
type settings struct {
	Hack  bool `json:"hack"`
	Sound bool `json:"sound"`
	// posizione per il meteo: se mancano non si scarica nulla
	Lat *float64 `json:"lat,omitempty"`
	Lon *float64 `json:"lon,omitempty"`
	// compleanno "MM-GG", facoltativo
	Birthday string  `json:"birthday,omitempty"`
	Cat      bool    `json:"cat"`
	Push     bool    `json:"pushWindows"` // può spingere le finestre piccole
	Guide    bool    `json:"guideSeen"`
	Name     string  `json:"name,omitempty"`
	UserName string  `json:"userName,omitempty"` // come ti chiama quando ti vuole bene
	Look     lookSet `json:"look"`
	Arrive   int     `json:"arriveHour"` // arriva in ufficio
	Leave    int     `json:"leaveHour"`  // va a casa
	// pomodoro, in minuti
	PomoWork  int `json:"pomodoroWork"`
	PomoBreak int `json:"pomodoroBreak"`
	// MouseJiggler: modalità presenza (muove davvero il cursore) dopo JiggleIdle minuti di inattività
	JigglePresence bool `json:"jigglePresence"`
	JiggleIdle     int  `json:"jiggleIdleMinutes"`
	// indirizzi da controllare ogni minuto
	Services []string `json:"services,omitempty"`
	// repository GitHub "proprietario/nome" da cui scaricare gli aggiornamenti (vuoto: nessun controllo)
	UpdateRepo string `json:"updateRepo,omitempty"`
	// promemoria post-it in attesa, in ordine di orario
	Memos []memo `json:"memos,omitempty"`
}

func settingsPath() string {
	exe, _ := os.Executable()
	return filepath.Join(filepath.Dir(exe), "claude-scalatori.json")
}

func defaultSettings() settings {
	return settings{Hack: true, Cat: true, Look: lookSet{Beard: true, Glasses: true}, Arrive: 7, Leave: 19,
		PomoWork: 25, PomoBreak: 5, JiggleIdle: 3}
}

func loadSettings() settings {
	s := defaultSettings()
	if b, err := os.ReadFile(settingsPath()); err == nil {
		_ = json.Unmarshal(b, &s)
	}
	return s
}

func (s settings) save() {
	b, _ := json.MarshalIndent(s, "", "  ")
	_ = os.WriteFile(settingsPath(), b, 0o644)
}

// traySync: il gioco aggiorna le spunte del menu quando un'opzione cambia da un'altra parte ("nome=1" o "nome=0";
// per il jiggler "jig=off|always|60|120|240|18h").
var traySync = make(chan string, 32)

func syncTray(name string, on bool) {
	v := "0"
	if on {
		v = "1"
	}
	select {
	case traySync <- name + "=" + v:
	default:
	}
}

// ico impacchetta un'immagine come file .ico con dentro un PNG (formato accettato da Windows Vista in poi).
func ico(img image.Image) []byte {
	var p bytes.Buffer
	_ = png.Encode(&p, img)
	var b bytes.Buffer
	w := func(v any) { _ = binary.Write(&b, binary.LittleEndian, v) }
	sz := img.Bounds().Dx()
	w([3]uint16{0, 1, 1})                   // riservato, tipo icona, numero immagini
	w([4]uint8{uint8(sz), uint8(sz), 0, 0}) // larghezza, altezza, colori, riservato
	w([2]uint16{1, 32})                     // piani, bit per pixel
	w([2]uint32{uint32(p.Len()), 22})       // dimensione e posizione dei dati
	b.Write(p.Bytes())
	return b.Bytes()
}

// startTray mostra l'icona nella barra di sistema; i comandi arrivano al gioco sul canale cmds.
func startTray(icon []byte, st settings, cmds chan<- string) {
	go func() {
		runtime.LockOSThread() // il menu di Windows vuole sempre lo stesso thread
		systray.Run(func() {
			systray.SetIcon(icon)
			systray.SetTooltip("Claude Scalatori (Ctrl+Alt+D per mostrarlo o nasconderlo)")
			checks := map[string]*systray.MenuItem{
				"show":  systray.AddMenuItemCheckbox("Visibile", "Mostra o nascondi il DevOps (Ctrl+Alt+D)", true),
				"pause": systray.AddMenuItemCheckbox("In pausa", "Ferma le animazioni", false),
				"hack":  systray.AddMenuItemCheckbox("Hackera le finestre nuove", "", st.Hack),
				"sound": systray.AddMenuItemCheckbox("Suoni", "", st.Sound),
				"cat":   systray.AddMenuItemCheckbox("Gatto", "Il gatto dell'ufficio", st.Cat),
				"push":  systray.AddMenuItemCheckbox("Può spingere le finestre piccole", "Le sposta davvero", st.Push),
			}
			mAuto := systray.AddMenuItemCheckbox("Avvia con Windows", "", autostartEnabled())
			systray.AddSeparator()
			mJig := systray.AddMenuItem("Tieni sveglio il PC", "MouseJiggler")
			jigKeys := []string{"off", "always", "60", "120", "240", "18h"}
			jigLabels := []string{"Spento", "Sempre", "Per 1 ora", "Per 2 ore", "Per 4 ore", "Fino alle 18"}
			jig := map[string]*systray.MenuItem{}
			for i, k := range jigKeys {
				jig[k] = mJig.AddSubMenuItemCheckbox(jigLabels[i], "", k == "off")
			}
			checks["presence"] = mJig.AddSubMenuItemCheckbox("Modalità presenza (muove il cursore)",
				"Per non risultare assente in Teams o Slack: verifica che la tua azienda lo permetta", st.JigglePresence)
			checks["pomo"] = systray.AddMenuItemCheckbox("Pomodoro", "25 minuti di lavoro e 5 di pausa", false)
			systray.AddSeparator()
			mCall := systray.AddMenuItem("Richiama il DevOps", "Lo fa tornare se è andato via")
			mMemo := systray.AddMenuItem("Nuovo promemoria...", "Un post-it che ti mostra all'ora che scegli")
			mSet := systray.AddMenuItem("Impostazioni...", "")
			mStats := systray.AddMenuItem("Statistiche e obiettivi", "")
			mGuide := systray.AddMenuItem("Guida alle funzionalità", "")
			mQuit := systray.AddMenuItem("Esci", "")
			setJig := func(key string) {
				for k, m := range jig {
					if k == key {
						m.Check()
					} else {
						m.Uncheck()
					}
				}
			}
			toggle := func(name string) {
				m := checks[name]
				if m.Checked() {
					m.Uncheck()
					cmds <- name + "-off"
				} else {
					m.Check()
					cmds <- name + "-on"
				}
			}
			// un canale unico per tutti i clic, così il ciclo resta semplice
			clicks := make(chan string)
			fwd := func(m *systray.MenuItem, name string) {
				go func() {
					for range m.ClickedCh {
						clicks <- name
					}
				}()
			}
			for name, m := range checks {
				fwd(m, name)
			}
			for k, m := range jig {
				fwd(m, "jig:"+k)
			}
			fwd(mAuto, "auto")
			fwd(mCall, "call")
			fwd(mMemo, "memo")
			fwd(mSet, "settings")
			fwd(mStats, "stats")
			fwd(mGuide, "guide")
			fwd(mQuit, "quit")
			for {
				select {
				case c := <-clicks:
					switch {
					case checks[c] != nil:
						toggle(c)
					case strings.HasPrefix(c, "jig:"):
						setJig(c[4:])
						cmds <- c
					case c == "auto":
						if setAutostart(!mAuto.Checked()) == nil {
							if mAuto.Checked() {
								mAuto.Uncheck()
							} else {
								mAuto.Check()
							}
						}
					case c == "quit":
						cmds <- "quit"
						return
					default:
						cmds <- c
					}
				case m := <-traySync:
					name, v, _ := strings.Cut(m, "=")
					if name == "jig" {
						setJig(v)
					} else if it := checks[name]; it != nil {
						if v == "1" {
							it.Check()
						} else {
							it.Uncheck()
						}
					}
				}
			}
		}, nil)
	}()
}
