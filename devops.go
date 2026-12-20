package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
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

// askAI manda il tuo messaggio a Claude e risponde con "chat:<testo>" o "chatfail:<motivo>"; le azioni che
// Claude sceglie arrivano prima, come comandi normali. false se sta già aspettando una risposta.
func askAI(key, system, text string, cmds chan<- string) bool {
	chat.mu.Lock()
	if chat.busy {
		chat.mu.Unlock()
		return false
	}
	chat.busy = true
	hist := append(slices.Clip(chat.hist), anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(text)))
	chat.mu.Unlock()
	go func() {
		reply, err := callClaude(key, system, hist, func(name string, in []byte) (string, bool) {
			cmd, res, bad := chatAct(name, in, time.Now())
			if cmd != "" {
				cmds <- cmd
			}
			return res, bad
		})
		chat.mu.Lock()
		chat.busy = false
		if err == nil {
			// la storia tiene solo i testi: niente pensieri né strumenti da rimandare, così si può accorciare
			chat.hist = append(hist, anthropic.BetaMessageParam{OfAssistant: &anthropic.BetaAssistantMessageParam{
				Content: []anthropic.BetaContentBlockParamUnion{anthropic.NewBetaTextBlock(reply)}}})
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

func tool(name, desc string, props map[string]any) anthropic.BetaToolUnionParam {
	req := make([]string, 0, len(props))
	for k := range props {
		req = append(req, k)
	}
	slices.Sort(req)
	return anthropic.BetaToolUnionParam{OfTool: &anthropic.BetaToolParam{Name: name, Description: anthropic.String(desc),
		Strict: anthropic.Bool(true), InputSchema: anthropic.BetaToolInputSchemaParam{Properties: props, Required: req,
			ExtraFields: map[string]any{"additionalProperties": false}}}}
}

var chatActions = []string{"deploy", "server", "caffe", "pisolino", "container", "vola", "hackera", "battuta", "incidente"}

// chatTools: cosa può fare quando glielo chiedi in chat. Solo comandi che esistono già nel menu.
var chatTools = func() []anthropic.BetaToolUnionParam {
	keys := make([]string, len(flagInfo))
	for i, f := range flagInfo {
		keys[i] = f.key
	}
	str := map[string]any{"type": "string"}
	return []anthropic.BetaToolUnionParam{
		tool("azione", "Fa una cosa sul desktop: deploy, controlla i server, pausa caffè, pisolino, porta un container, vola sulla finestra attiva, la hackera per finta, racconta una battuta, simula un incidente.",
			map[string]any{"nome": map[string]any{"type": "string", "enum": chatActions}}),
		tool("timer", "Avvia un timer: allo scadere chiama l'utente.",
			map[string]any{"minuti": map[string]any{"type": "integer", "description": "da 1 a 240"}}),
		tool("promemoria", "Crea un promemoria post-it.",
			map[string]any{"testo": str, "quando": map[string]any{"type": "string", "description": "un orario come 15:30, oppure +10 per tra 10 minuti"}}),
		tool("pomodoro", "Avvia o ferma il pomodoro.", map[string]any{"acceso": map[string]any{"type": "boolean"}}),
		tool("interruttore", "Accende o spegne un'opzione: quiet (silenzioso), visits (visite dei colleghi), incidents (incidenti a sorpresa), readwin (legge le finestre), roam (segue quello che fai), mic (sente le riunioni), photos (foto ricordo).",
			map[string]any{"nome": map[string]any{"type": "string", "enum": keys}, "acceso": map[string]any{"type": "boolean"}}),
	}
}()

// chatAct traduce uno strumento chiamato da Claude nel comando per il gioco e nel risultato da rimandargli.
func chatAct(name string, raw []byte, now time.Time) (cmd, res string, bad bool) {
	var in struct {
		Nome, Testo, Quando string
		Minuti              int
		Acceso              bool
	}
	if json.Unmarshal(raw, &in) != nil {
		return "", "input non valido", true
	}
	switch name {
	case "azione":
		if !slices.Contains(chatActions, in.Nome) {
			return "", "azione sconosciuta", true
		}
		return "ai:act " + in.Nome, "fatto, se non era impegnato", false
	case "timer":
		if in.Minuti < 1 || in.Minuti > 240 {
			return "", "minuti da 1 a 240", true
		}
		return fmt.Sprintf("ai:timer %d", in.Minuti), "timer avviato", false
	case "promemoria":
		at, ok := parseMemoTime(in.Quando, now)
		txt := strings.Join(strings.Fields(in.Testo), " ")
		if !ok || txt == "" {
			return "", "serve un testo e un orario (15:30) o dei minuti (+10)", true
		}
		return fmt.Sprintf("ai:memo\n%d\n%s", at.Unix(), txt), "promemoria per le " + at.Format("15:04"), false
	case "pomodoro":
		return map[bool]string{true: "pomo-on", false: "pomo-off"}[in.Acceso], "fatto", false
	case "interruttore":
		var s settings
		if s.flags()[in.Nome] == nil {
			return "", "opzione sconosciuta", true
		}
		return in.Nome + map[bool]string{true: "-on", false: "-off"}[in.Acceso], "fatto", false
	}
	return "", "strumento sconosciuto", true
}

func callClaude(key, system string, hist []anthropic.BetaMessageParam, act func(string, []byte) (string, bool)) (string, error) {
	var opts []option.RequestOption
	if key != "" {
		opts = append(opts, option.WithAPIKey(key))
	} // altrimenti ANTHROPIC_API_KEY o il login di "ant auth login"
	client := anthropic.NewClient(opts...)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	msgs := slices.Clone(hist)
	var said []string
	for range 4 { // al massimo qualche giro di strumenti per messaggio
		resp, err := client.Beta.Messages.New(ctx, anthropic.BetaMessageNewParams{
			Model:        "claude-opus-5-5",
			MaxTokens:    2000,
			System:       []anthropic.BetaTextBlockParam{{Text: system}},
			Messages:     msgs,
			Tools:        chatTools,
			OutputConfig: anthropic.BetaOutputConfigParam{Effort: anthropic.BetaOutputConfigEffortLow},
			Betas:        []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01},
			Fallbacks:    anthropic.BetaFallbacksParamOfDefault(),
		})
		if err != nil {
			var apierr *anthropic.Error
			if errors.As(err, &apierr) {
				switch apierr.StatusCode {
				case 401:
					return "", fmt.Errorf("chiave non valida")
				case 429:
					return "", fmt.Errorf("troppe richieste, riprova tra poco")
				}
			}
			return "", fmt.Errorf("nessuna risposta (rete o credito?)")
		}
		if resp.StopReason == anthropic.BetaStopReasonRefusal {
			return "Preferisco non rispondere a questa.", nil
		}
		var results []anthropic.BetaContentBlockParamUnion
		for _, b := range resp.Content {
			switch v := b.AsAny().(type) {
			case anthropic.BetaTextBlock:
				said = append(said, v.Text)
			case anthropic.BetaToolUseBlock:
				in, _ := json.Marshal(v.Input)
				res, bad := act(v.Name, in)
				results = append(results, anthropic.NewBetaToolResultBlock(v.ID, res, bad))
			}
		}
		if resp.StopReason != anthropic.BetaStopReasonToolUse || len(results) == 0 {
			break
		}
		msgs = append(msgs, resp.ToParam(), anthropic.NewBetaUserMessage(results...))
	}
	reply := strings.TrimSpace(strings.Join(said, " "))
	if reply == "" {
		reply = "Fatto!"
	}
	return reply, nil
}

// aiCmd esegue sul gioco quello che Claude ha chiesto in chat ("act nome", "timer N", "memo\nunix\ntesto").
func (g *Game) aiCmd(c string) {
	p, w := g.pet, &g.world
	verb, arg, _ := strings.Cut(c, " ")
	switch {
	case verb == "timer":
		var m int
		fmt.Sscan(arg, &m)
		g.timerEnd = time.Now().Add(time.Duration(m) * time.Minute)
	case strings.HasPrefix(c, "memo\n"):
		f := strings.SplitN(c, "\n", 3)
		var at int64
		if len(f) == 3 {
			fmt.Sscan(f[1], &at)
			g.addMemo(memo{time.Unix(at, 0), f[2]})
		}
	case verb == "act":
		ok := false
		switch arg {
		case "deploy":
			ok = p.StartAct(actLaptop, 720)
		case "server":
			ok = p.StartAct(actServer, 500)
		case "caffe":
			ok = p.StartAct(actCoffee, 400)
		case "pisolino":
			ok = p.StartAct(actSleep, 900)
		case "container":
			if ok = p.Free(); ok {
				p.walk()
				p.Carry = true
			}
		case "vola":
			ok = p.Free() && p.RocketTo(w, g.appFg)
		case "hackera":
			ok = p.StartHack(g.appFg, w)
		case "battuta":
			ok = true // la battuta la scrive Claude nella risposta
		case "incidente":
			ok = g.startIncident()
		}
		g.busy(ok)
	}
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
Se l'utente ti chiede di fare qualcosa (timer, promemoria, pomodoro, un'azione, spegnere o accendere un'opzione) usa lo strumento adatto; se non lo chiede, non usarli.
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
