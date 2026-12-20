package main

import (
	"image/color"
	"math"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

const (
	rowHead = iota
	rowText
	rowNum
	rowBool
	rowChoice
)

type formRow struct {
	label        string
	kind         int
	txt          *string
	num          *int
	lo, hi, step int
	unit         string
	b            *bool
	ch           *int
	opts         []string
	help         string // spiegazione mostrata in basso quando ci passi sopra
	secret       bool   // campo nascosto (chiave): si vedono solo pallini
}

// form: la finestra delle impostazioni. Lavora su una copia, che diventa effettiva solo con Salva.
type form struct {
	s                settings
	city, svc, bd    string
	name, repo, you  string
	title            string
	memo             bool // modulo del promemoria invece delle impostazioni
	chat             bool // casella per parlare con lui (usa memoText)
	ci, git, key     string
	ght, glu, glt    string // token GitHub, server e token GitLab
	cal              string
	lang             int  // indice in langNames
	welcome          bool // primo avvio: solo le domande essenziali
	memoText, memoAt string
	cols             [3][]formRow
	focus            *string
	cur              int  // posizione del cursore nel campo, in caratteri
	all              bool // tutto il campo selezionato (Ctrl+A)
	err              string
	dirty, escArmed  bool // ci sono modifiche; il primo Esc ha già avvisato
	chars            []rune
}

var mesi = []string{"gennaio", "febbraio", "marzo", "aprile", "maggio", "giugno", "luglio", "agosto",
	"settembre", "ottobre", "novembre", "dicembre"}

// parseBirthday accetta "21/03", "21-3", "21.03", "21 marzo" o "21 mar" e restituisce "03-21" (mese-giorno).
func parseBirthday(v string) (string, bool) {
	v = strings.ToLower(strings.TrimSpace(v))
	if v == "" {
		return "", true
	}
	f := strings.FieldsFunc(v, func(r rune) bool { return r == '/' || r == '-' || r == '.' || r == ' ' })
	if len(f) != 2 {
		return "", false
	}
	d, err := strconv.Atoi(f[0])
	if err != nil {
		return "", false
	}
	m, err := strconv.Atoi(f[1])
	if err != nil {
		m = 0
		for i, n := range mesi {
			if len(f[1]) >= 3 && strings.HasPrefix(n, f[1]) {
				m = i + 1
			}
		}
	}
	t := time.Date(2024, time.Month(m), d, 0, 0, 0, 0, time.UTC) // anno bisestile: il 29/02 vale
	if m < 1 || m > 12 || d < 1 || t.Day() != d {
		return "", false
	}
	return t.Format("01-02"), true
}

// birthdayText: "03-21" salvato diventa "21/03" da mostrare.
func birthdayText(s string) string {
	if m, d, ok := strings.Cut(s, "-"); ok {
		return d + "/" + m
	}
	return s
}

const (
	helpLook      = "Clic sulle frecce o rotella del mouse: lo vedi subito addosso a lui."
	helpCity      = "Per il meteo (ombrello, impermeabile, neve). Il nome viene inviato a open-meteo.com per trovarla; vuoto: niente meteo."
	helpOnOff     = "Clic per accendere o spegnere."
	helpOnOffLook = "Clic per accendere o spegnere. Lo vedi subito addosso a lui."
)

func newForm(s settings) *form {
	f := &form{title: "Impostazioni", s: s, city: s.City, svc: strings.Join(s.Services, ", "),
		bd: birthdayText(s.Birthday), name: s.Name, repo: s.UpdateRepo, you: s.UserName, ci: s.CIRepo, git: s.GitDir, key: s.AIKey,
		ght: s.GHToken, glu: s.GLURL, glt: s.GLToken, cal: s.Calendar}
	if s.isEnglish() {
		f.lang = 1
	}
	l := &f.s.Look
	f.cols[0] = []formRow{
		{label: "Personaggio", kind: rowHead},
		{label: "Nome", kind: rowText, txt: &f.name, help: "Come si chiama il tuo DevOps."},
		{label: "Felpa", kind: rowChoice, ch: &l.Hoodie, opts: names(hoodieColors), help: helpLook},
		{label: "Maglietta", kind: rowChoice, ch: &l.Tee, opts: names(teeColors), help: helpLook},
		{label: "Capelli", kind: rowChoice, ch: &l.Hair, opts: names(hairColors), help: helpLook},
		{label: "Capelli lunghi", kind: rowBool, b: &l.LongHair, help: helpOnOffLook},
		{label: "Barba", kind: rowBool, b: &l.Beard, help: helpOnOffLook},
		{label: "Occhiali", kind: rowBool, b: &l.Glasses, help: helpOnOffLook},
		{label: "Giornata", kind: rowHead},
		{label: "Arriva alle", kind: rowNum, num: &f.s.Arrive, lo: 5, hi: 12, step: 1, unit: ":00",
			help: "A che ora arriva in ufficio la mattina, col caffè."},
		{label: "Va a casa alle", kind: rowNum, num: &f.s.Leave, lo: 13, hi: 23, step: 1, unit: ":00",
			help: "A che ora saluta e va a casa."},
		{label: "Il tuo nome", kind: rowText, txt: &f.you, help: "Come ti chiama lui quando ti vuole bene. Facoltativo."},
		{label: "Compleanno", kind: rowText, txt: &f.bd, help: "Per esempio 21/03 o 21 marzo: quel giorno ti fa la festa. Facoltativo."},
		{label: "Città (meteo)", kind: rowText, txt: &f.city, help: helpCity},
		{label: "Lingua (Language)", kind: rowChoice, ch: &f.lang, opts: langNames,
			help: "Italiano o English. Il menu della barra di sistema cambia al prossimo avvio."},
		{label: "Monitor", kind: rowChoice, ch: &f.s.Monitor, opts: monitorNames(len(workAreas()), s.Monitor),
			help: "Su quale schermo vive: tutti, oppure solo uno (contati da sinistra). Le finestre degli altri schermi le ignora."},
	}
	f.cols[1] = []formRow{
		{label: "Strumenti", kind: rowHead},
		{label: "Pomodoro: lavoro", kind: rowNum, num: &f.s.PomoWork, lo: 5, hi: 90, step: 5, unit: " min",
			help: "Quanto dura il lavoro in un pomodoro."},
		{label: "Pomodoro: pausa", kind: rowNum, num: &f.s.PomoBreak, lo: 1, hi: 30, step: 1, unit: " min",
			help: "Quanto dura la pausa in un pomodoro."},
		{label: "Modalità presenza", kind: rowBool, b: &f.s.JigglePresence,
			help: "Muove davvero il cursore se sei fermo, per non risultare assente: verifica che la tua azienda lo permetta."},
		{label: "Presenza dopo", kind: rowNum, num: &f.s.JiggleIdle, lo: 1, hi: 15, step: 1, unit: " min",
			help: "Dopo quanti minuti senza toccare il PC la modalità presenza muove il cursore."},
		{label: "Siti da controllare", kind: rowText, txt: &f.svc,
			help: "Indirizzi web separati da virgola, controllati ogni minuto: se uno non risponde, il rack diventa rosso."},
		{label: "Aggiornamenti da", kind: rowText, txt: &f.repo,
			help: "Repository GitHub (proprietario/nome) da cui proporti le versioni nuove. Vuoto: nessun controllo."},
		{label: "Calendario", kind: rowText, txt: &f.cal,
			help: "Un file .ics o il suo indirizzo (il link privato iCal di Outlook o Google): 5 minuti prima di una riunione ti avvisa, poi si mette le cuffie e sta zitto."},
		{label: "Privacy e disturbo", kind: rowHead},
	}
	fl := f.s.flags()
	for _, x := range flagInfo {
		f.cols[1] = append(f.cols[1], formRow{label: x.label, kind: rowBool, b: fl[x.key], help: x.help})
	}
	f.cols[2] = []formRow{
		{label: "DevOps e IA", kind: rowHead},
		{label: "Repository da seguire", kind: rowText, txt: &f.ci,
			help: "Uno o più, separati da virgola: proprietario/nome per GitHub, gitlab:gruppo/progetto per GitLab (va bene anche l'indirizzo). Esulta quando la pipeline passa, spegne l'incendio quando fallisce."},
		{label: "Token GitHub", kind: rowText, txt: &f.ght, secret: true,
			help: "Facoltativo: serve per i repository privati e per le review. Basta un token in sola lettura. Resta in chiaro in deskops.json e va solo a api.github.com."},
		{label: "Server GitLab", kind: rowText, txt: &f.glu,
			help: "Vuoto: gitlab.com. Per un GitLab aziendale scrivi il suo indirizzo, per esempio https://gitlab.azienda.it."},
		{label: "Token GitLab", kind: rowText, txt: &f.glt, secret: true,
			help: "Facoltativo: repository privati e merge request da rivedere. Basta lo scope read_api. Resta in chiaro in deskops.json e va solo al server GitLab."},
		{label: "Avvisa per le review", kind: rowBool, b: &f.s.Reviews,
			help: "Con un token: ti avvisa con un post-it quando qualcuno ti chiede di rivedere una pull request o una merge request."},
		{label: "Cartella git", kind: rowText, txt: &f.git,
			help: "Percorso di un tuo progetto git, per esempio D:\\progetti\\app: commenta ogni tuo commit. Tutto in locale."},
		{label: "Chat con l'IA", kind: rowBool, b: &f.s.AIChat,
			help: "Aggiunge \"Parla con lui\" al menu: risponde Claude, nel personaggio. Quello che scrivi va ad Anthropic."},
		{label: "Chiave Anthropic", kind: rowText, txt: &f.key, secret: true,
			help: "Facoltativa: senza, usa ANTHROPIC_API_KEY o il login di \"ant auth login\". Resta salvata in chiaro in deskops.json."},
		{label: "Comportamento", kind: rowHead},
		{label: "Hackera finestre", kind: rowBool, b: &f.s.Hack, help: "Quando apri una finestra nuova, lui finge di hackerarla."},
		{label: "Suoni", kind: rowBool, b: &f.s.Sound, help: "Tastiera, jetpack, passi e una voce a sillabe."},
		{label: "Gatto", kind: rowBool, b: &f.s.Cat, help: "Il gatto dell'ufficio che gira per il desktop."},
		{label: "Spinge finestre", kind: rowBool, b: &f.s.Push, help: "Può spostare davvero le finestre piccole quando ci cammina contro."},
	}
	return f
}

// newWelcomeForm: al primo avvio, dopo la guida, solo le domande che servono davvero.
func newWelcomeForm(s settings) *form {
	f := newForm(s)
	f.title, f.welcome = "Piacere! Due cose su di te", true
	f.cols[0] = []formRow{
		{label: "Facoltativo, lo cambi quando vuoi", kind: rowHead},
		{label: "Il tuo nome", kind: rowText, txt: &f.you, help: "Come ti chiama lui quando ti vuole bene."},
		{label: "Città (meteo)", kind: rowText, txt: &f.city, help: helpCity},
		{label: "Arriva alle", kind: rowNum, num: &f.s.Arrive, lo: 5, hi: 12, step: 1, unit: ":00",
			help: "A che ora arriva in ufficio la mattina, col caffè."},
		{label: "Va a casa alle", kind: rowNum, num: &f.s.Leave, lo: 13, hi: 23, step: 1, unit: ":00",
			help: "A che ora saluta e va a casa."},
	}
	f.cols[1], f.cols[2] = nil, nil
	f.setFocus(&f.you)
	return f
}

// newMemoForm: modulo per un promemoria post-it.
func newMemoForm() *form {
	f := &form{title: "Nuovo promemoria", memo: true, memoAt: "+15"}
	f.cols[0] = []formRow{
		{label: "Cosa ricordarti", kind: rowHead},
		{label: "Testo", kind: rowText, txt: &f.memoText, help: "Cosa vuoi che ti ricordi."},
		{label: "Quando", kind: rowText, txt: &f.memoAt, help: "Un orario (15:30) o tra quanti minuti (+10)."},
	}
	f.setFocus(&f.memoText)
	return f
}

func (f *form) setFocus(p *string) {
	f.focus, f.all = p, false
	if p != nil {
		f.cur = utf8.RuneCountInString(*p)
	}
}

// result controlla i campi e restituisce le impostazioni nuove, o un messaggio d'errore.
func (f *form) result() (settings, string) {
	s := f.s
	s.Name = strings.TrimSpace(f.name)
	s.UserName = strings.TrimSpace(f.you)
	bd, ok := parseBirthday(f.bd)
	if !ok {
		return s, "Compleanno: scrivi giorno e mese, per esempio 21/03 o 21 marzo."
	}
	s.Birthday = bd
	s.City = strings.TrimSpace(f.city)
	if s.City == "" && f.s.City != "" { // città tolta: niente più meteo
		s.Lat, s.Lon = nil, nil
	}
	s.Services = strings.FieldsFunc(f.svc, func(r rune) bool { return r == ',' || r == ';' || r == ' ' })
	s.UpdateRepo = strings.Trim(strings.TrimSpace(f.repo), "/")
	s.GHToken, s.GLToken = strings.TrimSpace(f.ght), strings.TrimSpace(f.glt)
	s.GLURL = strings.TrimRight(strings.TrimSpace(f.glu), "/")
	if u, err := url.Parse(s.GLURL); s.GLURL != "" && (err != nil || u.Host == "" || u.Scheme != "https" && u.Scheme != "http") {
		return s, "Server GitLab: scrivi l'indirizzo completo, per esempio https://gitlab.azienda.it."
	}
	repos := splitList(f.ci)
	for i, r := range repos {
		repos[i] = strings.Trim(r, "/")
		if k, _ := parseRepo(r, hostOf(s.GLURL)); k == "" {
			return s, Tf("Repository «%s»: scrivi proprietario/nome (GitHub) o gitlab:gruppo/progetto.", r)
		}
	}
	s.CIRepo = strings.Join(repos, ", ")
	s.GitDir = strings.Trim(strings.TrimSpace(f.git), "\"")
	s.Calendar = strings.Trim(strings.TrimSpace(f.cal), "\"")
	if (f.lang == 1) != f.s.isEnglish() || f.s.Lang != "" { // si salva solo se l'hai cambiata (o scelta prima)
		s.Lang = []string{"it", "en"}[f.lang]
	}
	s.AIKey = strings.TrimSpace(f.key)
	if s.UpdateRepo != "" && strings.Count(s.UpdateRepo, "/") != 1 {
		return s, "Aggiornamenti: scrivi proprietario/nome del repository GitHub."
	}
	if s.Arrive >= s.Leave {
		return s, "L'orario di arrivo deve venire prima di quello di uscita."
	}
	return s, ""
}

func (g *Game) showForm(f *form) {
	g.hidden, g.menu, g.guideOn, g.statsUntil = false, nil, false, 0
	g.form = f
	setActivatable(g.hwnd, true) // per scrivere nei campi la finestra deve poter prendere il focus
	if f.focus != nil {
		bringToFront(g.hwnd) // il cursore è già nel campo: si può scrivere subito
	}
	g.repass = g.tick + 20 // il cambio di stile può sovrascrivere il passthrough: lo si riapplica
}

func (g *Game) openSettings() { g.showForm(newForm(g.set)) }
func (g *Game) openMemo()     { g.showForm(newMemoForm()) }
func (g *Game) openWelcome()  { g.showForm(newWelcomeForm(g.set)) }

func (g *Game) closeSettings() {
	g.form = nil
	g.myLook = g.set.Look.build() // toglie l'anteprima se non hai salvato
	setActivatable(g.hwnd, false)
	g.repass = g.tick + 20
}

// formSave: Salva o Invio.
func (g *Game) formSave() {
	f := g.form
	if f.chat {
		txt := strings.TrimSpace(f.memoText)
		if txt == "" {
			f.err = "Scrivi qualcosa."
			return
		}
		g.closeSettings()
		g.sendChat(txt)
		return
	}
	if f.memo {
		m, err := f.memoResult(time.Now())
		if err != "" {
			f.err = err
			return
		}
		g.closeSettings()
		g.addMemo(m)
		return
	}
	s, err := f.result()
	if err != "" {
		f.err = err
		return
	}
	g.applySettings(s)
	g.closeSettings()
	if f.welcome {
		g.say(g.pet, Tf("Grazie%s! Doppio clic o clic destro su di me per il menu.", g.you()), 300)
	} else {
		g.say(g.pet, "Impostazioni salvate!", 120)
	}
}

// formCancel: Annulla o Esc. Con modifiche non salvate il primo Esc avvisa soltanto.
func (g *Game) formCancel(esc bool) {
	f := g.form
	if esc && f.dirty && !f.escArmed {
		f.escArmed = true
		f.err = "Ci sono modifiche non salvate: Invio per salvarle, ancora Esc per scartarle."
		return
	}
	g.closeSettings()
	if f.welcome {
		g.say(g.pet, "Va bene! Se cambi idea: clic destro su di me → Impostazioni.", 240)
	}
}

// applySettings rende effettive le impostazioni salvate.
func (g *Game) applySettings(s settings) {
	old := g.set
	g.set = s
	s.save()
	english.Store(s.isEnglish())
	g.syncFlags()
	if s.Sound && g.snd == nil {
		g.snd = newSounds()
	}
	switch {
	case s.City != "" && s.City != old.City:
		findCity(s.City, old.City, g.cmds) // le coordinate arrivano col comando "geo:"
	case s.Lat == nil && old.Lat != nil:
		g.wx.off()
	case s.Lat != nil && (old.Lat == nil || *old.Lat != *s.Lat || *old.Lon != *s.Lon):
		g.wx.start(*s.Lat, *s.Lon)
	}
	g.myLook = s.Look.build()
	g.poll.svc.set(s.Services)
	g.updateWear()
	updateRepo.Store(s.UpdateRepo)
	forge.Store(s.forgeCfg())
	gitDir.Store(s.GitDir)
	calSource.Store(s.Calendar)
	for name, on := range map[string]bool{"hack": s.Hack, "sound": s.Sound, "cat": s.Cat, "push": s.Push, "presence": s.JigglePresence} {
		syncTray(name, on)
	}
	for name, b := range s.flags() {
		syncTray(name, *b)
	}
	syncPomo(s)
}

// cityFound: risposta della ricerca della città ("ok", nome, lat, lon oppure "fail", cercata, di prima).
func (g *Game) cityFound(f []string) {
	if len(f) == 4 && f[0] == "ok" {
		lat, e1 := strconv.ParseFloat(f[2], 64)
		lon, e2 := strconv.ParseFloat(f[3], 64)
		if e1 == nil && e2 == nil {
			g.set.Lat, g.set.Lon = &lat, &lon
			g.set.save()
			g.wx.start(lat, lon)
			g.say(g.pet, Tf("Meteo di %s attivo!", f[1]), 200)
			return
		}
	}
	if len(f) == 3 && g.set.City == f[1] { // non trovata: torna la città di prima
		g.set.City = f[2]
		g.set.save()
		g.say(g.pet, Tf("Non trovo la città «%s»: controlla il nome nelle impostazioni (o manca la rete).", f[1]), 300)
	}
}

// warnTick dice gli avvisi in sospeso, uno alla volta, quando non sta già parlando.
func (g *Game) warnTick() {
	if v, _ := saveFailed.Swap("").(string); v != "" {
		g.warns = append(g.warns, Tf("Non riesco a salvare in %s: impostazioni e statistiche andranno perse all'uscita.", v))
	}
	if len(g.warns) == 0 || g.tick < 60*10 || g.tick%60 != 0 || !g.ready("avviso", 60*6) {
		return
	}
	g.say(g.pet, g.warns[0], 360)
	g.warns = g.warns[1:]
}

// formGeom: rettangolo della finestra, centrata sul monitor dove si trova lui.
func (g *Game) formGeom() (x, y, w, h, colW, rowH float64) {
	dpi := g.world.S / zoom
	colW, rowH = 360*dpi, 27*dpi
	rows, n := 0, 0
	for _, c := range g.form.cols {
		if len(c) > 0 {
			rows, n = max(rows, len(c)), n+1
		}
	}
	colW = math.Min(colW, (g.world.W-8-float64(n+1)*24*dpi)/float64(n)) // schermi stretti: colonne più strette
	w, h = float64(n)*colW+float64(n+1)*24*dpi, 64*dpi+float64(rows)*rowH+84*dpi
	if n == 1 { // stretta: il messaggio va sopra i pulsanti, non accanto
		w, h = colW+2*24*dpi, h+34*dpi
	}
	_, l, r := g.world.floor(g.pet.X)
	x = clamp((l+r)/2-w/2, 4, g.world.W-w-4)
	y = clamp((g.h-h)/2, 4, math.Max(4, g.h-h-4))
	return
}

func (g *Game) formHit(cx, cy float64) bool {
	if g.form == nil {
		return false
	}
	x, y, w, h, _, _ := g.formGeom()
	return cx >= x && cx <= x+w && cy >= y && cy <= y+h
}

// formButtons: rettangoli di Salva e Annulla.
func (g *Game) formButtons() (save, cancel [4]float64) {
	dpi := g.world.S / zoom
	x, y, w, h, _, _ := g.formGeom()
	bw, bh := 110*dpi, 30*dpi
	by := y + h - bh - 20*dpi
	save = [4]float64{x + w - 24*dpi - bw, by, bw, bh}
	cancel = [4]float64{x + w - 24*dpi - 2*bw - 12*dpi, by, bw, bh}
	return
}

func inBox(b [4]float64, cx, cy float64) bool {
	return cx >= b[0] && cx <= b[0]+b[2] && cy >= b[1] && cy <= b[1]+b[3]
}

// rowAt: riga sotto il cursore e il rettangolo orizzontale del suo controllo.
func (g *Game) rowAt(cx, cy float64) (r *formRow, ctlX, ctlW float64) {
	dpi := g.world.S / zoom
	x, y, _, _, colW, rowH := g.formGeom()
	for i := range g.form.cols {
		rx := x + 24*dpi + float64(i)*(colW+24*dpi)
		for j := range g.form.cols[i] {
			ry := y + 64*dpi + float64(j)*rowH
			if cx >= rx && cx <= rx+colW && cy >= ry && cy < ry+rowH {
				return &g.form.cols[i][j], rx + colW*0.48, colW * 0.52
			}
		}
	}
	return nil, 0, 0
}

// step cambia di d un numero o una scelta; per gli interruttori d non conta.
func (g *Game) step(r *formRow, d int) {
	f := g.form
	switch r.kind {
	case rowNum:
		*r.num = int(clamp(float64(*r.num+d*r.step), float64(r.lo), float64(r.hi)))
	case rowBool:
		*r.b = !*r.b
	case rowChoice:
		*r.ch = (*r.ch + d + len(r.opts)) % len(r.opts)
	default:
		return
	}
	f.dirty, f.escArmed, f.err = true, false, ""
	if !f.memo {
		g.myLook = f.s.Look.build() // anteprima dal vivo
	}
}

func (g *Game) formClick(cx, cy float64) {
	f := g.form
	save, cancel := g.formButtons()
	switch {
	case inBox(save, cx, cy):
		g.formSave()
		return
	case inBox(cancel, cx, cy):
		g.formCancel(false)
		return
	}
	f.setFocus(nil)
	r, ctlX, ctlW := g.rowAt(cx, cy)
	if r == nil {
		return
	}
	if r.kind == rowText {
		if *r.txt != "" && cx > ctlX+ctlW-22*g.world.S/zoom { // la × svuota il campo
			*r.txt, f.dirty = "", true
		}
		f.setFocus(r.txt)
		bringToFront(g.hwnd)
		return
	}
	d := -1
	if cx > ctlX+ctlW/2 {
		d = 1
	}
	g.step(r, d)
}

// formKeys: tastiera e rotella (la finestra ha il focus solo dopo un clic su di essa).
func (g *Game) formKeys() {
	f := g.form
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.formCancel(true)
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) {
		g.formSave()
		return
	}
	if _, wy := ebiten.Wheel(); wy != 0 {
		if r, _, _ := g.rowAt(g.cx, g.cy); r != nil && r.kind != rowBool {
			g.step(r, int(math.Copysign(1, wy)))
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyTab) && f.hasText() { // passa al campo di testo successivo (Maiusc: al precedente)
		var txts []*string
		for _, col := range f.cols {
			for _, r := range col {
				if r.kind == rowText {
					txts = append(txts, r.txt)
				}
			}
		}
		d := 1
		if ebiten.IsKeyPressed(ebiten.KeyShift) {
			d = len(txts) - 1
		}
		i := slices.Index(txts, f.focus) // -1 se nessuno: si parte dal primo
		f.setFocus(txts[(i+d+len(txts))%len(txts)])
		return
	}
	if f.focus != nil {
		f.edit()
	}
}

func (f *form) hasText() bool {
	for _, col := range f.cols {
		for _, r := range col {
			if r.kind == rowText {
				return true
			}
		}
	}
	return false
}

// edit: scrittura nel campo col cursore, frecce, Inizio/Fine, Canc, Ctrl+A e Ctrl+V.
func (f *form) edit() {
	r := []rune(*f.focus)
	f.cur = min(f.cur, len(r))
	clearAll := func() bool {
		if f.all {
			r, f.cur, f.all = nil, 0, false
			return true
		}
		return false
	}
	ins := func(s []rune) {
		clearAll()
		r = slices.Insert(r, f.cur, s...)
		f.cur += len(s)
	}
	rep := func(k ebiten.Key) bool { // tasto tenuto premuto: si ripete
		d := inpututil.KeyPressDuration(k)
		return d == 1 || d > 30 && d%3 == 0
	}
	ctrl := ebiten.IsKeyPressed(ebiten.KeyControl)
	if f.chars = ebiten.AppendInputChars(f.chars[:0]); len(f.chars) > 0 && !ctrl {
		ins(f.chars)
	}
	switch {
	case ctrl && inpututil.IsKeyJustPressed(ebiten.KeyA):
		f.all = len(r) > 0
	case ctrl && inpututil.IsKeyJustPressed(ebiten.KeyV):
		ins([]rune(strings.Join(strings.Fields(clipboardText()), " ")))
	case rep(ebiten.KeyBackspace):
		if !clearAll() && f.cur > 0 {
			r = slices.Delete(r, f.cur-1, f.cur)
			f.cur--
		}
	case rep(ebiten.KeyDelete):
		if !clearAll() && f.cur < len(r) {
			r = slices.Delete(r, f.cur, f.cur+1)
		}
	case rep(ebiten.KeyArrowLeft):
		f.cur, f.all = max(0, f.cur-1), false
	case rep(ebiten.KeyArrowRight):
		f.cur, f.all = min(len(r), f.cur+1), false
	case inpututil.IsKeyJustPressed(ebiten.KeyHome):
		f.cur, f.all = 0, false
	case inpututil.IsKeyJustPressed(ebiten.KeyEnd):
		f.cur, f.all = len(r), false
	}
	if len(r) > 300 {
		r = r[:300]
		f.cur = min(f.cur, 300)
	}
	if v := string(r); v != *f.focus {
		*f.focus = v
		f.dirty, f.escArmed, f.err = true, false, ""
	}
}

// fieldView: la parte del testo che entra nel campo, sempre col cursore in vista, e dove sta il cursore.
func (g *Game) fieldView(v []rune, cur int, wmax float64) (string, float64) {
	start := 0
	for start < cur && textWidth(g, string(v[start:cur])) > wmax {
		start++
	}
	end := cur
	for end < len(v) && textWidth(g, string(v[start:end+1])) <= wmax {
		end++
	}
	return string(v[start:end]), textWidth(g, string(v[start:cur]))
}

// wrap spezza s in righe larghe al massimo w (font da 11).
func (g *Game) wrap(s string, w float64) []string {
	s = T(s)
	var out []string
	line := ""
	for _, word := range strings.Fields(s) {
		try := strings.TrimSpace(line + " " + word)
		if lw, _ := text.Measure(try, g.face(11), 0); lw > w && line != "" {
			out = append(out, line)
			try = word
		}
		line = try
	}
	return append(out, line)
}

func (g *Game) drawForm(dst *ebiten.Image) {
	f := g.form
	if f == nil {
		return
	}
	dpi := g.world.S / zoom
	x, y, w, h, colW, rowH := g.formGeom()
	box := roundRect(x, y, w, h, 14*dpi)
	strokePath(dst, box, 2.5*dpi, outline)
	fillPath(dst, box, color.RGBA{0x22, 0x25, 0x2B, 0xFF})
	g.uiText(dst, f.title, x+24*dpi, y+18*dpi, 17, orange)
	keys := "Invio salva · Esc chiude"
	g.uiText(dst, keys, x+w-24*dpi-textWidth(g, keys)*11/12, y+24*dpi, 11, uiGray)
	light := color.RGBA{0xD8, 0xDC, 0xE0, 0xff}
	field := color.RGBA{0x33, 0x37, 0x3E, 0xff}
	hot := color.RGBA{0x45, 0x4A, 0x53, 0xff}
	hover, _, _ := g.rowAt(g.cx, g.cy)
	for i, col := range f.cols {
		rx := x + 24*dpi + float64(i)*(colW+24*dpi)
		for j := range col {
			r := &col[j]
			ry := y + 64*dpi + float64(j)*rowH
			if r.kind == rowHead {
				g.uiText(dst, r.label, rx, ry+6*dpi, 12, orange)
				continue
			}
			g.uiText(dst, r.label, rx+4*dpi, ry+5*dpi, 12, light)
			cx, cw := rx+colW*0.48, colW*0.52
			fy, fh := ry+2*dpi, rowH-5*dpi
			over := hover == r
			switch r.kind {
			case rowText:
				c := field
				focused := f.focus == r.txt
				if focused || over {
					c = hot
				}
				fillPath(dst, roundRect(cx, fy, cw, fh, 5*dpi), c)
				if focused {
					strokePath(dst, roundRect(cx, fy, cw, fh, 5*dpi), 1.5*dpi, orange)
				}
				v := []rune(*r.txt)
				if r.secret {
					v = []rune(strings.Repeat("•", len(v)))
				}
				cur := len(v)
				if focused {
					cur = min(f.cur, len(v))
				}
				clearW := 0.0
				if len(v) > 0 { // × per svuotare
					clearW = 20 * dpi
					g.uiText(dst, "×", cx+cw-15*dpi, ry+3*dpi, 14, uiGray)
				}
				vis, caret := g.fieldView(v, cur, cw-14*dpi-clearW)
				if focused && f.all {
					fillPath(dst, roundRect(cx+6*dpi, fy+3*dpi, textWidth(g, vis)+2*dpi, fh-6*dpi, 3*dpi),
						color.RGBA{0x8A, 0x4B, 0x1E, 0xff})
				}
				g.uiText(dst, vis, cx+7*dpi, ry+5*dpi, 12, white)
				if focused && !f.all && g.tick/30%2 == 0 {
					fillPath(dst, roundRect(cx+7*dpi+caret, fy+4*dpi, 1.5*dpi, fh-8*dpi, 0), white)
				}
			case rowNum, rowChoice:
				fillPath(dst, roundRect(cx, fy, cw, fh, 5*dpi), field)
				if over { // si illumina la metà che il clic cambierebbe
					hx := cx
					if g.cx > cx+cw/2 {
						hx = cx + cw/2
					}
					fillPath(dst, roundRect(hx, fy, cw/2, fh, 5*dpi), hot)
				}
				v := ""
				if r.kind == rowNum {
					v = strconv.Itoa(*r.num) + r.unit
				} else {
					v = r.opts[*r.ch%len(r.opts)]
				}
				g.uiText(dst, "‹", cx+8*dpi, ry+3*dpi, 14, orange)
				g.uiText(dst, "›", cx+cw-16*dpi, ry+3*dpi, 14, orange)
				g.uiText(dst, v, cx+cw/2-textWidth(g, v)/2, ry+5*dpi, 12, white)
			case rowBool:
				on := *r.b
				c, lbl := field, "No"
				if over {
					c = hot
				}
				if on {
					c, lbl = color.RGBA{0x3F, 0x8F, 0x52, 0xff}, "Sì"
				}
				fillPath(dst, roundRect(cx, fy, 64*dpi, fh, fh/2), c)
				g.uiText(dst, lbl, cx+24*dpi, ry+5*dpi, 12, white)
			}
		}
	}
	// in basso: l'errore, o la spiegazione della riga sotto al mouse
	msg, mc := "Clic su un campo per scrivere, Tab per passare al successivo, Ctrl+V per incollare.", color.Color(uiGray)
	if hover != nil && hover.help != "" {
		msg, mc = hover.help, light
	}
	if f.err != "" {
		msg, mc = f.err, ledRed
	}
	mx, mw, my := x+24*dpi, w-48*dpi-2*110*dpi-24*dpi, y+h-58*dpi
	if len(f.cols[1]) == 0 {
		mw, my = w-48*dpi, y+h-100*dpi
	}
	for i, l := range g.wrap(msg, mw) {
		if i < 3 {
			g.uiText(dst, l, mx, my+float64(i)*15*dpi, 11, mc)
		}
	}
	save, cancel := g.formButtons()
	cl := "Annulla"
	if f.welcome {
		cl = "Salta"
	}
	for _, b := range []struct {
		r     [4]float64
		label string
		c     color.Color
	}{{save, "Salva", orange}, {cancel, cl, field}} {
		c := b.c
		if inBox(b.r, g.cx, g.cy) && c == field {
			c = hot
		}
		fillPath(dst, roundRect(b.r[0], b.r[1], b.r[2], b.r[3], 8*dpi), c)
		g.uiText(dst, b.label, b.r[0]+b.r[2]/2-textWidth(g, b.label)/2, b.r[1]+7*dpi, 13, white)
	}
}

var uiGray = color.RGBA{0x9A, 0xA0, 0xA6, 0xff}

func textWidth(g *Game, s string) float64 {
	w, _ := text.Measure(T(s), g.face(12), 0)
	return w
}

// pomoTip: descrizione del pomodoro col tempo scelto nelle impostazioni.
func pomoTip(s settings) string {
	return Tf("%d minuti di lavoro e %d di pausa", s.PomoWork, s.PomoBreak)
}
