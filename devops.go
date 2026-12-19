package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// ciRepo e gitDir: cosa seguire, scelti nelle impostazioni (vuoti: niente controlli).
var ciRepo, gitDir atomic.Value

type ciRun struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Branch     string `json:"head_branch"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
}

// newestFinished: l'esecuzione conclusa più recente con id oltre seen (le run arrivano dalla più nuova).
func newestFinished(runs []ciRun, seen int64) (ciRun, bool) {
	for _, r := range runs {
		if r.Status == "completed" && r.ID > seen && (r.Conclusion == "success" || r.Conclusion == "failure") {
			return r, true
		}
	}
	return ciRun{}, false
}

// startCI controlla ogni 2 minuti le GitHub Actions del repository pubblico scelto e manda
// "ci:success|failure\nnome\nbranch". Al primo giro si annota solo dove si è arrivati.
func startCI(cmds chan<- string) {
	go func() {
		cl := &http.Client{Timeout: 20 * time.Second}
		var seen int64
		lastRepo := ""
		for ; ; time.Sleep(2 * time.Minute) {
			repo, _ := ciRepo.Load().(string)
			if repo == "" {
				continue
			}
			req, _ := http.NewRequest("GET", "https://api.github.com/repos/"+repo+"/actions/runs?per_page=10", nil)
			req.Header.Set("Accept", "application/vnd.github+json")
			req.Header.Set("User-Agent", "deskops-ci")
			resp, err := cl.Do(req)
			if err != nil {
				continue
			}
			var r struct {
				Runs []ciRun `json:"workflow_runs"`
			}
			ok := resp.StatusCode == 200 && json.NewDecoder(resp.Body).Decode(&r) == nil
			resp.Body.Close()
			if !ok {
				continue
			}
			run, found := newestFinished(r.Runs, seen)
			if !found {
				continue
			}
			first := repo != lastRepo
			lastRepo, seen = repo, run.ID
			if !first {
				cmds <- "ci:" + run.Conclusion + "\n" + run.Name + "\n" + run.Branch
			}
		}
	}()
}

// startCommits guarda ogni 20 secondi l'ultimo commit della cartella git scelta e manda "commit:<messaggio>".
func startCommits(cmds chan<- string) {
	go func() {
		last, lastDir := "", ""
		for ; ; time.Sleep(20 * time.Second) {
			dir, _ := gitDir.Load().(string)
			if dir == "" {
				continue
			}
			hash, subject, ok := gitHead(dir)
			if !ok {
				continue
			}
			if dir == lastDir && hash != last {
				cmds <- "commit:" + subject
			}
			last, lastDir = hash, dir
		}
	}()
}

// commitLine: il suo commento a un tuo commit.
func commitLine(p *Pet, subject string, now time.Time) string {
	low := strings.ToLower(subject)
	switch {
	case now.Weekday() == time.Friday && now.Hour() >= 17:
		return "Commit di venerdì sera? Coraggioso. Il push lo facciamo lunedì, vero?"
	case strings.Contains(low, "wip"):
		return "WIP: Work In Panico?"
	case strings.Contains(low, "fix"):
		return pick(p, "Ancora un 'fix'?", "Il fix del fix, classico.", "Fix! Speriamo sia l'ultimo.")
	case len([]rune(strings.TrimSpace(subject))) < 8:
		return "«" + subject + "»... un messaggio di commit un po' corto, eh."
	}
	return pick(p, "Commit: «"+subject+"». Bel lavoro!", "Un altro mattone nel repo.", "Committato! Ora i test.")
}

// --- chat con l'IA (facoltativa, con la tua chiave) ---

type chatter struct {
	mu   sync.Mutex
	busy bool
	hist []anthropic.BetaMessageParam
}

var chat chatter

// askAI manda il tuo messaggio a Claude e risponde con "chat:<testo>" o "chatfail:<motivo>".
// false se sta già aspettando una risposta.
func askAI(key, system, text string, cmds chan<- string) bool {
	chat.mu.Lock()
	if chat.busy {
		chat.mu.Unlock()
		return false
	}
	chat.busy = true
	hist := append(chat.hist, anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(text)))
	chat.mu.Unlock()
	go func() {
		reply, msg, err := callClaude(key, system, hist)
		chat.mu.Lock()
		chat.busy = false
		if err == nil {
			chat.hist = append(hist, msg)
			if n := len(chat.hist); n > 12 { // tiene le ultime 6 battute: domanda e risposta insieme
				chat.hist = chat.hist[n-12:]
			}
		}
		chat.mu.Unlock()
		if err != nil {
			cmds <- "chatfail:" + err.Error()
			return
		}
		cmds <- "chat:" + reply
	}()
	return true
}

func callClaude(key, system string, hist []anthropic.BetaMessageParam) (string, anthropic.BetaMessageParam, error) {
	var opts []option.RequestOption
	if key != "" {
		opts = append(opts, option.WithAPIKey(key))
	} // altrimenti ANTHROPIC_API_KEY o il login di "ant auth login"
	client := anthropic.NewClient(opts...)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	resp, err := client.Beta.Messages.New(ctx, anthropic.BetaMessageNewParams{
		Model:        "claude-opus-5-5",
		MaxTokens:    2000,
		System:       []anthropic.BetaTextBlockParam{{Text: system}},
		Messages:     hist,
		OutputConfig: anthropic.BetaOutputConfigParam{Effort: anthropic.BetaOutputConfigEffortLow},
		Betas:        []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01},
		Fallbacks:    anthropic.BetaFallbacksParamOfDefault(),
	})
	if err != nil {
		var apierr *anthropic.Error
		if errors.As(err, &apierr) {
			switch apierr.StatusCode {
			case 401:
				return "", anthropic.BetaMessageParam{}, fmt.Errorf("chiave non valida")
			case 429:
				return "", anthropic.BetaMessageParam{}, fmt.Errorf("troppe richieste, riprova tra poco")
			}
		}
		return "", anthropic.BetaMessageParam{}, fmt.Errorf("nessuna risposta (rete o credito?)")
	}
	if resp.StopReason == anthropic.BetaStopReasonRefusal {
		return "Preferisco non rispondere a questa.", resp.ToParam(), nil
	}
	var out []string
	for _, b := range resp.Content {
		if t, ok := b.AsAny().(anthropic.BetaTextBlock); ok {
			out = append(out, t.Text)
		}
	}
	return strings.TrimSpace(strings.Join(out, " ")), resp.ToParam(), nil
}

// chatSystem: chi è e cosa sa di oggi, per rispondere nel personaggio.
func (g *Game) chatSystem(now time.Time) string {
	name := g.set.Name
	if name == "" {
		name = "il DevOps"
	}
	mood := "di buon umore"
	if g.mood < -0.2 {
		mood = "un po' giù"
	}
	t := g.st.Today
	you := strings.TrimSpace(g.set.UserName)
	if you == "" {
		you = "(non te l'ha detto)"
	}
	return fmt.Sprintf(`Sei %s, un piccolo programmatore DevOps animato che vive sul desktop Windows dell'utente: cammini sulle finestre, bevi caffè, fai deploy e hai un gatto in ufficio.
Rispondi sempre in italiano, nel personaggio, con al massimo due frasi brevi, tono simpatico da collega. Niente markdown, niente emoji, niente elenchi.
Contesto: sono le %s di %s; sei %s. Oggi l'utente ha lavorato %d minuti, hai bevuto %d caffè e ricevuto %d visite. Nome dell'utente: %s.`,
		name, now.Format("15:04"), giorni[now.Weekday()], mood, t.Seconds/60, t.Coffees, t.Visits, you)
}

var giorni = [...]string{"domenica", "lunedì", "martedì", "mercoledì", "giovedì", "venerdì", "sabato"}

// openChat apre la casella per scrivergli.
func (g *Game) openChat() {
	f := &form{title: "Parla con " + map[bool]string{true: "lui", false: g.set.Name}[g.set.Name == ""], memo: true, chat: true}
	f.cols[0] = []formRow{
		{label: "Il tuo messaggio", kind: rowHead},
		{label: "Messaggio", kind: rowText, txt: &f.memoText,
			help: "Invio per mandarlo. Il testo va ad Anthropic (Claude) con la tua chiave: non scrivere dati riservati."},
	}
	f.setFocus(&f.memoText)
	g.showForm(f)
}

func (g *Game) sendChat(text string) {
	if !askAI(g.set.AIKey, g.chatSystem(time.Now()), text, g.cmds) {
		g.say(g.pet, "Un attimo, sto ancora pensando alla risposta di prima!", 150)
		return
	}
	g.lastPoke = g.tick
	g.say(g.pet, "Mmh, ci penso...", 60*90)
}

// ciResult: esito di una GitHub Action ("success" o "failure", nome, branch).
func (g *Game) ciResult(f []string) {
	if len(f) != 3 {
		return
	}
	p := g.pet
	g.st.event("ci")
	if f[0] == "success" {
		g.confetti(p.X, p.Y-60*g.world.S)
		g.feel(0.1)
		g.say(p, "Build verde: «"+f[1]+"» su "+f[2]+"!", 240)
		return
	}
	p.EndAct(actSleep)
	p.StartAct(actFire, 60*8)
	g.feel(-0.1)
	g.say(p, "Build rossa: «"+f[1]+"» su "+f[2]+". Spengo l'incendio!", 300)
}
