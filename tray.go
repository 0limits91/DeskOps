package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/png"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"

	"fyne.io/systray"
)

// settings: preferenze salvate accanto all'eseguibile.
type settings struct {
	Hack  bool `json:"hack"`
	Sound bool `json:"sound"`
	// posizione per il meteo: se mancano non si scarica nulla
	Lat *float64 `json:"lat,omitempty"`
	Lon *float64 `json:"lon,omitempty"`
	// città scritta nelle impostazioni: le coordinate qui sopra si cercano da lei
	City string `json:"city,omitempty"`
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
	// repository di cui seguire le pipeline, separati da virgola ("proprietario/nome" o "gitlab:gruppo/progetto"),
	// token facoltativi (repository privati e review) e server GitLab (vuoto: gitlab.com)
	CIRepo  string `json:"ciRepo,omitempty"`
	GHToken string `json:"githubToken,omitempty"`
	GLURL   string `json:"gitlabURL,omitempty"`
	GLToken string `json:"gitlabToken,omitempty"`
	Reviews bool   `json:"reviews"`
	// lingua: "it", "en" o vuota (quella di Windows)
	Lang string `json:"lang,omitempty"`
	// monitor su cui resta: 0 tutti, 1 il primo da sinistra...
	Monitor int `json:"monitor"`
	// calendario: file .ics o suo indirizzo (vuoto: niente)
	Calendar string `json:"calendar,omitempty"`
	// cartella git di cui commentare i commit
	GitDir string `json:"gitDir,omitempty"`
	// chat con Claude: va attivata; chiave facoltativa (altrimenti ANTHROPIC_API_KEY o "ant auth login")
	AIChat bool   `json:"aiChat"`
	AIKey  string `json:"aiKey,omitempty"`
	// cose che si possono spegnere se disturbano o leggono troppo (vedi flagInfo)
	Quiet     bool `json:"quiet"`
	Visits    bool `json:"visits"`
	Incidents bool `json:"incidents"`
	ReadWin   bool `json:"readWindows"`
	Roam      bool `json:"followActive"`
	Mic       bool `json:"micWatch"`
	Photos    bool `json:"photos"`
	// promemoria post-it in attesa, in ordine di orario
	Memos []memo `json:"memos,omitempty"`
}

// flagInfo: gli interruttori di "Privacy e disturbo", uguali nel menu della barra e nelle impostazioni.
var flagInfo = []struct{ key, label, help string }{
	{"quiet", "Silenzioso", "Parla solo quando lo clicchi: niente fumetti spontanei."},
	{"visits", "Visite dei colleghi", "Colleghi che passano a chiacchierare, pranzi di gruppo e cartoline."},
	{"incidents", "Incidenti a sorpresa", "Ogni tanto un rack prende fuoco e ti chiede di cliccare le fiamme."},
	{"readwin", "Legge le finestre", "Legge titolo e programma della finestra attiva per commentarli e imparare le tue abitudini. Tutto resta sul PC."},
	{"roam", "Segue quello che fai", "Vola sulla finestra attiva, corre alle notifiche, bussa sul vetro, gioca a nascondino e insegue il cursore."},
	{"mic", "Sente le riunioni", "Si accorge se microfono o webcam sono accesi e sta zitto. Legge solo il registro privacy di Windows."},
	{"photos", "Foto ricordo", "Salva una foto di lui (solo lui, non lo schermo) nella cartella ricordi quando sblocchi un obiettivo."},
}

// flags collega le chiavi di flagInfo ai campi.
func (s *settings) flags() map[string]*bool {
	return map[string]*bool{"quiet": &s.Quiet, "visits": &s.Visits, "incidents": &s.Incidents, "readwin": &s.ReadWin,
		"roam": &s.Roam, "mic": &s.Mic, "photos": &s.Photos}
}

// readWin e micWatch: letti dai sensori, che girano anche fuori dal ciclo di gioco.
var readWin, micWatch atomic.Bool

// syncFlags porta le opzioni dove servono: al mondo e ai sensori che girano in altri thread.
func (g *Game) syncFlags() {
	g.world.Push, g.world.Calm = g.set.Push, !g.set.Roam
	readWin.Store(g.set.ReadWin)
	micWatch.Store(g.set.Mic)
}

// isEnglish: la lingua scelta, o quella di Windows se non l'hai mai scelta.
func (s settings) isEnglish() bool {
	if s.Lang == "" {
		return !systemItalian()
	}
	return s.Lang == "en"
}

func settingsPath() string { return filepath.Join(dataDir(), "deskops.json") }

func defaultSettings() settings {
	return settings{Hack: true, Cat: true, Look: lookSet{Beard: true, Glasses: true}, Arrive: 7, Leave: 19,
		PomoWork: 25, PomoBreak: 5, JiggleIdle: 3,
		Reviews: true, Visits: true, Incidents: true, ReadWin: true, Roam: true, Mic: true, Photos: true}
}

func loadSettings() settings {
	s := defaultSettings()
	loadJSON(settingsPath(), &s)
	return s
}

func (s settings) save() { _ = saveJSON(settingsPath(), s) }

// traySync: il gioco aggiorna le spunte del menu quando un'opzione cambia da un'altra parte ("nome=1" o "nome=0";
// per il jiggler "jig=off|always|60|120|240|18h").
var traySync = make(chan string, 32)

func syncTray(name string, on bool) {
	v := "0"
	if on {
		v = "1"
	}
	traySet(name, v)
}

// traySet manda al menu un valore qualsiasi ("pomotip=testo", "update=v1.2" o "update=" per nasconderlo).
func traySet(name, v string) {
	select {
	case traySync <- name + "=" + v:
	default:
	}
}

// syncPomo aggiorna la descrizione del pomodoro nel menu coi tempi scelti.
func syncPomo(s settings) { traySet("pomotip", pomoTip(s)) }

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
			systray.SetTooltip(appName + T(" (Ctrl+Alt+D per mostrarlo o nasconderlo)"))
			checks := map[string]*systray.MenuItem{
				"show":  systray.AddMenuItemCheckbox(T("Visibile"), T("Mostra o nascondi il DevOps (Ctrl+Alt+D)"), true),
				"pause": systray.AddMenuItemCheckbox(T("In pausa"), T("Ferma le animazioni"), false),
			}
			mBeh := systray.AddMenuItem(T("Comportamento"), T("Cosa può fare sul tuo desktop"))
			checks["hack"] = mBeh.AddSubMenuItemCheckbox(T("Hackera le finestre nuove"), T("Quando apri una finestra, finge di hackerarla"), st.Hack)
			checks["sound"] = mBeh.AddSubMenuItemCheckbox(T("Suoni"), T("Tastiera, jetpack, passi e voce"), st.Sound)
			checks["cat"] = mBeh.AddSubMenuItemCheckbox(T("Gatto"), T("Il gatto dell'ufficio"), st.Cat)
			checks["push"] = mBeh.AddSubMenuItemCheckbox(T("Può spingere le finestre piccole"), T("Le sposta davvero"), st.Push)
			mAuto := mBeh.AddSubMenuItemCheckbox(T("Avvia con Windows"), T(""), autostartEnabled())
			mPriv := systray.AddMenuItem(T("Privacy e disturbo"), T("Cosa può leggere e quanto può interromperti"))
			fl := st.flags()
			for _, f := range flagInfo {
				checks[f.key] = mPriv.AddSubMenuItemCheckbox(T(f.label), T(f.help), *fl[f.key])
			}
			mJig := systray.AddMenuItem(T("Tieni sveglio il PC"), T("MouseJiggler"))
			jigKeys := []string{"off", "always", "60", "120", "240", "18h"}
			jigLabels := []string{"Spento", "Sempre", "Per 1 ora", "Per 2 ore", "Per 4 ore", "Fino alle 18"}
			jig := map[string]*systray.MenuItem{}
			for i, k := range jigKeys {
				jig[k] = mJig.AddSubMenuItemCheckbox(T(jigLabels[i]), "", k == "off")
			}
			checks["presence"] = mJig.AddSubMenuItemCheckbox(T("Modalità presenza (muove il cursore)"),
				T("Per non risultare assente in Teams o Slack: verifica che la tua azienda lo permetta"), st.JigglePresence)
			checks["pomo"] = systray.AddMenuItemCheckbox(T("Pomodoro"), pomoTip(st), false)
			systray.AddSeparator()
			mCall := systray.AddMenuItem(T("Richiama il DevOps"), T("Lo fa tornare se è andato via"))
			mMemo := systray.AddMenuItem(T("Nuovo promemoria..."), T("Un post-it che ti mostra all'ora che scegli"))
			mUpd := systray.AddMenuItem(T("Installa aggiornamento"), T("Scarica la versione nuova e ne controlla l'impronta"))
			mUpd.Hide() // compare quando esce una versione nuova
			mSet := systray.AddMenuItem(T("Impostazioni..."), T(""))
			mStats := systray.AddMenuItem(T("Statistiche e obiettivi"), T(""))
			mGuide := systray.AddMenuItem(T("Guida alle funzionalità"), T(""))
			mQuit := systray.AddMenuItem(T("Esci"), T(""))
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
			fwd(mUpd, "install")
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
					switch {
					case name == "jig":
						setJig(v)
					case name == "pomotip":
						checks["pomo"].SetTooltip(v)
					case name == "update" && v == "":
						mUpd.Hide()
					case name == "update":
						mUpd.SetTitle(T("Installa aggiornamento") + " " + v)
						mUpd.Show()
					default:
						if it := checks[name]; it != nil {
							if v == "1" {
								it.Check()
							} else {
								it.Uncheck()
							}
						}
					}
				}
			}
		}, nil)
	}()
}
