package main

import (
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// guideSections: tutte le funzionalità, mostrate nella schermata guida.
type guideSection struct {
	title string
	items []string
}

var guideSections = []guideSection{
	{"Come si muove", []string{
		"Cammina sulle finestre e sulla barra delle applicazioni",
		"Scala telescopica per le finestre poco più in alto",
		"Rampino per arrampicarsi in verticale",
		"Jetpack per le finestre lontane",
		"Paracadute per scendere, si cala lungo i lati",
		"Segue le finestre spostate, vola via se le strattoni",
		"Passa da un monitor all'altro, o resta su uno",
		"Si siede sul bordo con le gambe a penzoloni",
		"Si appoggia al lato delle finestre",
		"Spinge le finestre piccole (opzione nel menu)",
	}},
	{"Lavoro da DevOps", []string{
		"Pipeline build-test-deploy con esito vero o fallito",
		"Controlla il rack di server, porta i container",
		"Hackera le finestre appena aperte",
		"Rubber duck debugging con la paperella",
		"Coriandoli per i rilasci importanti",
		"Alla scrivania o sull'amaca, se le piazzi",
	}},
	{"Reagisce al PC", []string{
		"Guarda la finestra attiva, a volte ci vola sopra",
		"Se scrivi tanto scrive anche lui",
		"PC inattivo: si addormenta, si sveglia se torni",
		"CPU al massimo: spegne il rack in fiamme",
		"Rete assente: ricollega il cavo",
		"Batteria scarica: cerca il caricatore",
		"Notifica di Windows: corre a guardarla",
		"VS Code: programma; Teams/Zoom: in call",
		"YouTube, Netflix, Twitch: popcorn",
		"Commenta il sito aperto (GitHub, Jira...)",
		"Bussa sul vetro quando cambi finestra",
		"Cestino svuotato: porta fuori la spazzatura",
		"Copia di file: spinge il carrello",
		"App a schermo intero: si nasconde",
	}},
	{"Col mouse", []string{
		"Trascinalo: al rilascio apre il paracadute",
		"Lancialo: vola e poi apre il paracadute",
		"Clic: saluta e racconta una battuta",
		"Clic destro o doppio clic: menu a gruppi",
		"Scuotilo: gli gira la testa",
		"Fissalo 3 secondi: si offende",
		"Cursore a scatti: lo insegue e salta",
		"Cursore velocissimo: si spaventa",
	}},
	{"Carattere", []string{
		"Umore che dura: caffè, deploy e clic lo",
		"   alzano; lanci, build rotte e finestre",
		"   chiuse lo abbassano",
		"Energia: stanco la sera, il caffè lo ricarica",
		"Sbadigli, occhiaie, spalle curve",
		"Se gli chiudi la finestra sotto i piedi",
		"   ti tiene il broncio per un po'",
		"Si ricorda delle sessioni precedenti",
		"Si gratta la testa, sistema gli occhiali,",
		"   guarda l'orologio, si stiracchia",
		"Pensieri e fumetti",
	}},
	{"Il suo mondo", []string{
		"Il gatto: gli cammina dietro, lo raggiunge",
		"   saltando tra le finestre, gli si struscia,",
		"   fa le fusa se lo accarezza, chiede il panino",
		"Colleghi: Fabrizio (architetto), Andrea, Giulia",
		"   (PM), Marco (QA), Luca che inciampa nel cavo",
		"Arriva col caffè e va a casa all'ora scelta",
		"Statistiche e 11 obiettivi da sbloccare",
	}},
	{"Stagioni e calendario", []string{
		"Natale, inverno, estate: si veste di stagione",
		"Meteo vero: ombrello, neve (posizione nelle impostazioni)",
		"Compleanno (impostazioni): torta e festa",
		"Halloween, fuochi a Capodanno",
		"Venerdì pomeriggio balla",
		"Di notte lampada frontale, di giorno ombra netta",
	}},
	{"Vita da NPC", []string{
		"Fame, sete, noia e sonno salgono: sceglie lui",
		"   cosa fare (spuntino, caffè, lavagna, pisolino)",
		"Giornata: stand-up 9:30, caffè 11, pranzo 12:30,",
		"   merenda 16, riunione mar e gio alle 15",
		"Rapporto con te: carezze e richiami lo fanno",
		"   affezionare (ti saluta per nome), i lanci no",
		"Ricorda: fino a che ora hai lavorato ieri,",
		"   quante volte apri Excel, Outlook...",
		"Colleghi con nome e carattere, simpatie che",
		"   restano; a volte passano in due a spettegolare",
		"Angolo ufficio che cresce coi giorni insieme:",
		"   pianta, lavagna, macchinetta, libreria",
		"Ti segue con gli occhi, inciampa, si scrolla",
		"   la pioggia, trema dal freddo",
		"Volume alto: orecchie tappate; muto: \"shh\"",
		"Video a tutto schermo: popcorn nell'angolo",
	}},
	{"Ancora più vivo", []string{
		"Fame: pancia che brontola; sonno: palpebre",
		"   a metà e passo lento; noia: tamburella",
		"Carattere fisso: nottambulo o mattiniero,",
		"   ordinato o no, chiacchierone o silenzioso",
		"Umore nel passo: saltella e fischietta,",
		"   spalle basse, oppure pestoni",
		"Inciampa: il gatto scappa, il caffè si",
		"   rovescia e lui pulisce con lo straccio",
		"Ti cerca se non lo saluti da ore",
		"Impara le tue pause e le serate lunghe",
		"Biglietti per i giorni insieme, foto ricordo",
		"   degli obiettivi nella cartella ricordi",
		"Colleghi: dialoghi, compleanni, cartoline",
		"   dalle ferie, pranzo di gruppo il venerdì",
		"Gatto: pappa alle 8, 13 e 18, butta giù la",
		"   penna, dorme sulla finestra che usi",
		"Pallina (menu → Oggetti): cliccala, lui la ricalcia",
		"Post-it dagli appunti attaccato alla finestra",
		"Pianta da annaffiare, lavagna della settimana",
	}},
	{"Lui e il tuo PC", []string{
		"Riunione (microfono, webcam o calendario .ics):",
		"   ti avvisa 5 minuti prima, poi sta zitto",
		"Segue l'app: codice, terminale, documenti,",
		"   chat, browser, call e video",
		"Batteria scarica: si trascina; CPU sotto",
		"   sforzo: suda e si fa aria",
		"Incidente: clicca le fiamme entro 20 secondi",
		"   (anche dal menu: Simula un incidente)",
		"Feste: albero a Natale, zucca ad Halloween,",
		"   ventilatore d'estate, auguri del giorno",
		"Sogna le cose della giornata mentre dorme",
		"Diario alle 18; il venerdì il riepilogo settimanale",
		"Guardaroba: vestiti sbloccati con gli obiettivi;",
		"   impermeabile giallo quando piove",
	}},
	{"Come ragiona", []string{
		"Sceglie cosa fare a punteggio: energia, noia,",
		"   sete, umore e l'app che usi; evita di ripetersi",
		"Impara le tue sequenze di programmi",
		"   (\"Scommetto che adesso apri Teams\")",
		"Impara gli orari delle riunioni e ti avvisa",
		"Commenta progetto e file aperti nell'editor",
		"Si nasconde dietro le finestre e fa cucù",
		"Se trascini la finestra su cui sta, fa surf",
		"Non ripete le stesse frasi a breve",
	}},
	{"Strumenti", []string{
		"Tieni sveglio il PC: sempre, 1-2-4 ore, fino alle 18",
		"   (barra di sistema); si ferma col PC bloccato",
		"Modalità presenza: dopo qualche minuto fermo",
		"   corre dal cursore e gli dà una spintarella",
		"Pomodoro: mentre lavori sta zitto e niente visite;",
		"   in pausa consigli (acqua, schiena) e stretching",
		"CI di GitHub e GitLab, anche più repository;",
		"   con un token: privati e review da fare",
		"Commit nella tua cartella git: li commenta",
		"Parla con lui (Claude): chiedigli timer e azioni",
		"Timer 5, 10, 15 minuti (menu → Tempo)",
		"Promemoria: un post-it all'ora che scegli",
		"   (menu o barra di sistema), cancellabili uno a uno",
		"Ctrl+Alt+J sugli appunti: formatta JSON, decodifica",
		"   Base64 e JWT, converte timestamp Unix",
		"Servizi che non rispondono: rack rosso",
		"Disco quasi pieno: porta via gli scatoloni",
		"RAM satura: suda",
		"Aggiornamenti da GitHub: te li propone, con",
		"   impronta SHA-256 controllata; installi tu",
	}},
	{"Suoni (spenti di default)", []string{
		"Tastiera, jetpack, accesso ottenuto, atterraggio",
		"Voce a sillabe che cambia con l'umore",
		"Passi diversi su finestre e barra",
	}},
	{"Controlli", []string{
		"Icona nella barra di sistema: visibile, pausa,",
		"   Comportamento (hack, suoni, gatto, finestre,",
		"   avvio con Windows), jiggler, pomodoro,",
		"   aggiornamento, impostazioni, statistiche, guida",
		"Privacy e disturbo: spegni ciò che disturba",
		"Ctrl+Alt+D: mostra o nascondi",
		"Ctrl+Alt+J: strumenti sugli appunti",
		"Dopo una cancellazione: Annulla per 8 secondi",
		"Impostazioni: passa sulle righe per la spiegazione;",
		"   aspetto in anteprima, rotella per i numeri,",
		"   Invio salva, Esc chiude",
	}},
}

// guideLayout: colonne della guida, centrate sul monitor dove si trova lui.
const guideCols = 4

func (g *Game) guideLayout() (x, y, w, h float64, cols [][]string) {
	dpi := g.world.S / zoom
	lh := 11 * 1.35 * dpi
	var all [][]string
	secs := guideSections
	if english.Load() {
		secs = guideSectionsEN
	}
	for _, sec := range secs {
		blk := append([]string{"#" + sec.title}, sec.items...)
		all = append(all, blk)
	}
	// quattro colonne bilanciate per numero di righe
	total := 0
	for _, b := range all {
		total += len(b) + 1
	}
	cols = make([][]string, guideCols)
	c, n := 0, 0
	for _, b := range all {
		if n > 0 && n+len(b)/2 > total/guideCols && c < guideCols-1 {
			c, n = c+1, 0
		}
		cols[c] = append(cols[c], b...)
		cols[c] = append(cols[c], "")
		n += len(b) + 1
	}
	colW, rows := 0.0, 0
	for _, col := range cols {
		for _, l := range col {
			lw, _ := text.Measure(strings.TrimPrefix(l, "#"), g.face(11), 0)
			colW = math.Max(colW, lw)
		}
		rows = max(rows, len(col))
	}
	colW += 16 * dpi // il pallino davanti alle voci
	gap := 24 * dpi
	w = guideCols*colW + (guideCols-1)*gap + 48*dpi
	h = float64(rows)*lh + 90*dpi
	_, l, r := g.world.floor(g.pet.X)
	x = clamp((l+r)/2-w/2, 4, g.world.W-w-4)
	y = clamp((g.h-h)/2, 4, math.Max(4, g.h-h-4))
	return
}

func (g *Game) guideHit(cx, cy float64) bool {
	if !g.guideOn {
		return false
	}
	x, y, w, h, _ := g.guideLayout()
	return cx >= x && cx <= x+w && cy >= y && cy <= y+h
}

func (g *Game) drawGuide(dst *ebiten.Image) {
	if !g.guideOn {
		return
	}
	dpi := g.world.S / zoom
	x, y, w, h, cols := g.guideLayout()
	box := roundRect(x, y, w, h, 14*dpi)
	strokePath(dst, box, 2.5*dpi, outline)
	fillPath(dst, box, color.RGBA{0x22, 0x25, 0x2B, 0xFF})
	g.uiText(dst, appName+T(": tutto quello che sa fare"), x+24*dpi, y+16*dpi, 17, orange)
	g.uiText(dst, "clic per chiudere", x+w-130*dpi, y+22*dpi, 11, color.RGBA{0x9A, 0xA0, 0xA6, 0xff})
	lh := 11 * 1.35 * dpi
	colW := (w - 48*dpi - (guideCols-1)*24*dpi) / guideCols
	for i, col := range cols {
		cx := x + 24*dpi + float64(i)*(colW+24*dpi)
		for j, l := range col {
			ly := y + 60*dpi + float64(j)*lh
			switch {
			case strings.HasPrefix(l, "#"):
				g.uiText(dst, l[1:], cx, ly, 12, orange)
			case strings.HasPrefix(l, "   "):
				g.uiText(dst, l, cx+6*dpi, ly, 11, color.RGBA{0xD8, 0xDC, 0xE0, 0xff})
			case l != "":
				g.uiText(dst, "•  "+l, cx, ly, 11, color.RGBA{0xD8, 0xDC, 0xE0, 0xff})
			}
		}
	}
}
