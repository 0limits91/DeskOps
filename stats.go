package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
)

// stats: contatori salvati accanto all'eseguibile.
type stats struct {
	Hacks, Deploys, Fails, Coffees, Fires, Throws, Notifs, Closed, Seconds int
	Meters                                                                 float64
	FridayDeploy                                                           bool
	Done                                                                   []string
	// memoria tra una sessione e l'altra
	Mood                  float64
	LastSeen              time.Time
	Day                   string // giorno dei contatori giornalieri (AAAA-MM-GG)
	DayThrows, PrevThrows int    // lanci di oggi e del giorno prima
	BirthdayYear          int    // ultimo anno in cui ha fatto gli auguri
	Props                 []Prop // scrivania e amaca piazzate sul pavimento
	// vita da NPC
	Needs     needs
	Affection float64            // rapporto con te, -1 diffidente ... 1 amici
	Days      int                // giorni passati insieme (fanno crescere l'angolo ufficio)
	DoneToday []string           // appuntamenti della giornata già fatti
	Apps      map[string]int     // aperture di oggi per programma
	LateDay   string             // ultimo giorno in cui hai lavorato fino a tardi
	LateHour  int                // e fino a che ora (25 = l'una di notte)
	Rel       map[string]float64 // simpatia per ogni collega
	// più vivo
	Traits     traits
	LastTouch  time.Time // l'ultima volta che lo hai cercato
	Breaks     [24]int   // quante volte sei andato in pausa a ogni ora
	LateByDay  [7]int    // serate lunghe per giorno della settimana
	Plant      plant
	BoardMarks int
	// diario, incidenti e guardaroba
	Today     dayLog
	Week      []dayLog
	Incidents int
	IncBest   float64 // incidente più veloce, in secondi
	Outfit    []string
	// abitudini che impara
	Seq    map[string]map[string]int // dopo il programma A, quante volte hai aperto B
	MeetAt [7][24]int                // riunioni iniziate per giorno della settimana e ora
}

// rollDay: a giorno nuovo i lanci di oggi diventano quelli di "ieri" (solo se era davvero ieri).
// true se il giorno è cambiato.
func (s *stats) rollDay(now time.Time) bool {
	today := now.Format("2006-01-02")
	if s.Day == today {
		return false
	}
	n := 1
	if prev, err := time.ParseInLocation("2006-01-02", s.Day, now.Location()); err == nil {
		n = max(1, int(time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).Sub(prev).Hours()/24+0.5))
	}
	s.newDay(now, n)
	s.rollLog(today)
	s.Days++
	s.DoneToday, s.Apps = nil, nil
	s.PrevThrows = 0
	if s.Day == now.AddDate(0, 0, -1).Format("2006-01-02") {
		s.PrevThrows = s.DayThrows
	}
	s.Day, s.DayThrows = today, 0
	return true
}

// greeting: saluto all'avvio che si ricorda dell'ultima volta ("" se non c'è niente da dire).
func (s *stats) greeting(now time.Time, name string) string {
	if s.LastSeen.IsZero() {
		if name != "" {
			return "Piacere, sono " + name + ", il tuo DevOps! Clic destro su di me per il menu."
		}
		return "Piacere, sono il tuo DevOps! Clic destro su di me per il menu."
	}
	if days := int(now.Sub(s.LastSeen).Hours() / 24); days >= 2 {
		return fmt.Sprintf("Bentornato! Mancavi da %d giorni.", days)
	}
	if s.PrevThrows > 5 {
		return fmt.Sprintf("Ieri mi hai lanciato %d volte... sto ancora girando.", s.PrevThrows)
	}
	return ""
}

type achievement struct {
	name, desc string
	ok         func(s *stats) bool
}

var achievements = []achievement{
	{"Primo accesso", "hackera una finestra", func(s *stats) bool { return s.Hacks >= 1 }},
	{"Hacker seriale", "hackera 25 finestre", func(s *stats) bool { return s.Hacks >= 25 }},
	{"Pipeline verde", "10 deploy riusciti", func(s *stats) bool { return s.Deploys >= 10 }},
	{"Venerdì pericoloso", "un deploy di venerdì", func(s *stats) bool { return s.FridayDeploy }},
	{"Caffeinomane", "20 caffè", func(s *stats) bool { return s.Coffees >= 20 }},
	{"Pompiere", "spegni 3 incendi", func(s *stats) bool { return s.Fires >= 3 }},
	{"Astronauta", "lancialo 10 volte", func(s *stats) bool { return s.Throws >= 10 }},
	{"Maratoneta", "cammina per 1 km", func(s *stats) bool { return s.Meters >= 1000 }},
	{"Stacanovista", "8 ore di lavoro", func(s *stats) bool { return s.Seconds >= 8*3600 }},
	{"Sempre connesso", "10 notifiche", func(s *stats) bool { return s.Notifs >= 10 }},
	{"Rancoroso", "chiudigli 5 finestre sotto i piedi", func(s *stats) bool { return s.Closed >= 5 }},
	{"Reperibile", "risolvi 5 incidenti", func(s *stats) bool { return s.Incidents >= 5 }},
}

func statsPath() string { return filepath.Join(dataDir(), "deskops-stats.json") }

// dataDir: la cartella dei dati. Accanto all'eseguibile se ci si può scrivere (comodo da copiare con l'app),
// altrimenti (per esempio in Programmi) %APPDATA%\DeskOps, dove al primo uso si copiano i file vecchi.
var dataDir = sync.OnceValue(func() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	dir := filepath.Dir(exe)
	probe := filepath.Join(dir, "deskops-prova.tmp")
	if os.WriteFile(probe, nil, 0o644) == nil {
		_ = os.Remove(probe)
		return dir
	}
	cfg, err := os.UserConfigDir()
	if err != nil {
		return dir
	}
	alt := filepath.Join(cfg, "DeskOps")
	if os.MkdirAll(alt, 0o755) != nil {
		return dir
	}
	for _, f := range []string{"deskops.json", "deskops-stats.json"} {
		if _, err := os.Stat(filepath.Join(alt, f)); os.IsNotExist(err) {
			if b, err := os.ReadFile(filepath.Join(dir, f)); err == nil {
				_ = os.WriteFile(filepath.Join(alt, f), b, 0o644)
			}
		}
	}
	return alt
})

// saveFailed: cartella in cui l'ultimo salvataggio non è riuscito; il gioco lo dice con un fumetto.
var saveFailed atomic.Value

func loadStats() *stats {
	s := &stats{}
	loadJSON(statsPath(), s)
	return s
}

func (s *stats) save() {
	s.LastSeen = time.Now()
	_ = saveJSON(statsPath(), s)
}

// saveJSON scrive in un file temporaneo e poi lo rinomina: un crash a metà non lascia il file troncato.
func saveJSON(path string, v any) (err error) {
	defer func() {
		if err != nil {
			saveFailed.Store(filepath.Dir(path))
		}
	}()
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// loadJSON legge path in v; un file illeggibile viene messo da parte (.rotto) invece di essere
// sovrascritto al salvataggio successivo, così si può ancora recuperare.
func loadJSON(path string, v any) {
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	if json.Unmarshal(b, v) != nil {
		_ = os.Rename(path, path+".rotto")
	}
}

// unlock restituisce gli obiettivi appena raggiunti e li segna come fatti.
func (s *stats) unlock() []achievement {
	var out []achievement
	for _, a := range achievements {
		if a.ok(s) && !s.has(a.name) {
			s.Done = append(s.Done, a.name)
			out = append(out, a)
		}
	}
	return out
}

func (s *stats) has(name string) bool {
	for _, d := range s.Done {
		if d == name {
			return true
		}
	}
	return false
}

func (s *stats) deploy(ok bool, now time.Time) {
	if !ok {
		s.Fails++
		return
	}
	s.Deploys++
	s.FridayDeploy = s.FridayDeploy || now.Weekday() == time.Friday
}

// text: riepilogo per il pannello.
func (s *stats) text() string {
	h := s.Seconds / 3600
	t := fmt.Sprintf("Statistiche\n\nFinestre hackerate: %d\nDeploy riusciti: %d  falliti: %d\nCaffè: %d\nIncendi spenti: %d\nLanci: %d\nNotifiche controllate: %d\nFinestre chiuse sotto i piedi: %d\nStrada fatta: %.0f m\nOre di lavoro: %d h %02d min\n\nObiettivi (%d/%d)\n",
		s.Hacks, s.Deploys, s.Fails, s.Coffees, s.Fires, s.Throws, s.Notifs, s.Closed, s.Meters, h, s.Seconds%3600/60, len(s.Done), len(achievements))
	for _, a := range achievements {
		mark := "[  ]"
		if s.has(a.name) {
			mark = "[OK]"
		}
		t += fmt.Sprintf("%s %s - %s\n", mark, a.name, a.desc)
	}
	n := s.Needs
	t += fmt.Sprintf("\nCarattere: %s\nRapporto con te: %s\nGiorni insieme: %d\nFame %d%%  Sete %d%%  Noia %d%%  Sonno %d%%",
		s.Traits.text(), bond(s.Affection), s.Days, int(n.Hunger*100), int(n.Thirst*100), int(n.Bored*100), int(n.Sleepy*100))
	if s.Incidents > 0 {
		t += fmt.Sprintf("\nIncidenti risolti: %d (record %.1f s)", s.Incidents, s.IncBest)
	}
	t += s.weekText()
	return t
}
