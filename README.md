<div align="center">

# 🧗 DeskOps

**Il collega DevOps che vive sopra le tue finestre.**

Cammina sulla barra delle applicazioni, si arrampica sulle finestre, vola col jetpack, lancia pipeline,
spegne i rack in fiamme e ti ricorda di bere. Nel frattempo ti tiene sveglio il PC, conta i pomodori e
decodifica i JWT dagli appunti.

![Windows 10/11](https://img.shields.io/badge/Windows-10%20%7C%2011-0078D6?logo=windows&logoColor=white)
![Go 1.27+](https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go&logoColor=white)
![Ebitengine](https://img.shields.io/badge/Ebitengine-v2-E85D3C)
![Privacy](https://img.shields.io/badge/dati-solo%20in%20locale-2EA043)

[Galleria](#-galleria) · [Installazione](#-installazione) · [Cosa sa fare](#-cosa-sa-fare) · [Comandi](#%EF%B8%8F-comandi) · [Privacy](#-privacy) · [Sviluppo](#%EF%B8%8F-sviluppo)

<br>

<img src="docs/img/jetpack.gif" alt="DeskOps vola col jetpack da una finestra all'altra" width="820">

<sub>Le immagini sono catturate dall'app stessa, su un desktop dimostrativo.</sub>

</div>

---

## Perché DeskOps

I desktop pet di solito fanno una cosa sola: girano a vuoto. DeskOps è un **NPC vero**, con una giornata,
dei bisogni e una memoria. E fa anche cose utili.

- 🎭 **Vivo:** ha fame, sete, noia e sonno, e sceglie da solo come rimediare. Fa lo stand-up alle 9:30, pranza
  alle 12:30, la merenda alle 16. Il venerdì pomeriggio balla.
- 🖥️ **Integrato con Windows:** cammina sulle finestre vere, le segue quando le sposti e cade se gliele
  chiudi sotto i piedi (e se la lega al dito). Reagisce a notifiche, CPU, rete, batteria e volume.
- 🧰 **Utile:** tieni-sveglio (MouseJiggler), pomodoro, timer, promemoria, controllo dei servizi web,
  strumenti sugli appunti per sviluppatori.
- 🧠 **Ragiona:** sceglie cosa fare a punteggio, impara le tue abitudini al PC e non ripete sempre le stesse
  battute.
- 🔒 **Rispettoso:** niente telemetria, niente account. Tutto resta sul tuo PC.

## 📸 Galleria

<table>
<tr>
<td width="50%"><img src="docs/img/angolo.png" alt="Al lavoro nell'angolo ufficio con il gatto"><br><sub><b>Angolo ufficio</b>: pianta, lavagna, macchinetta, libreria e albero di Natale. Il gatto non lo molla mai.</sub></td>
<td width="50%"><img src="docs/img/colleghi.png" alt="Fabrizio e Andrea passano a trovarlo"><br><sub><b>Colleghi</b>: Fabrizio e Andrea passano per un caffè e una discussione sull'architettura.</sub></td>
</tr>
<tr>
<td><img src="docs/img/incidente.png" alt="Incidente in produzione: fiamme da cliccare"><br><sub><b>Incidente in produzione</b>: hai 20 secondi per cliccare tutte le fiamme.</sub></td>
<td><img src="docs/img/guardaroba.png" alt="Felpa rossa e occhiali dal guardaroba"><br><sub><b>Guardaroba</b>: vestiti sbloccati con gli obiettivi.</sub></td>
</tr>
<tr>
<td><img src="docs/img/pallina.png" alt="Gioca con la pallina"><br><sub><b>Pallina</b>: tirala, lui la rincorre e te la ricalcia.</sub></td>
<td><img src="docs/img/sogno.png" alt="Dorme e sogna la giornata"><br><sub><b>Sogni</b>: quando dorme rivede le cose successe oggi.</sub></td>
</tr>
</table>

## 📦 Installazione

### Da release

1. Scarica `deskops.exe` dall'[ultima release](https://github.com/0limits91/DeskOps/releases/latest).
2. Avvialo. Il personaggio arriva dal bordo dello schermo con il suo caffè. Al primo avvio ti mostra la guida
   e ti chiede come ti chiami e in che città sei (facoltativo). L'icona nella barra di sistema ha tutte le opzioni.

### Dal codice

Serve [Go 1.27+](https://go.dev/dl/).

```powershell
git clone https://github.com/0limits91/DeskOps.git
cd DeskOps
.\build.ps1                 # crea deskops.exe (senza console) e la sua impronta SHA-256
.\install.ps1 -Autostart    # installa per l'utente corrente, menu Start e avvio con Windows
```

`install.ps1` non richiede diritti di amministratore. `.\install.ps1 -Uninstall` rimuove tutto, impostazioni
comprese.

## ✨ Cosa sa fare

<details open>
<summary><b>🧗 Si muove come un vero scalatore</b></summary>

- Cammina su finestre e barra delle applicazioni, passa da un monitor all'altro (o resta su quello che scegli).
- Per raggiungere le altre finestre usa una scala telescopica, un rampino (solo in verticale), il jetpack per
  le distanze lunghe e il paracadute per scendere.
- Segue le finestre che sposti; se le strattoni vola via.
- Si siede sul bordo con le gambe a penzoloni, si appoggia ai lati e, se glielo permetti, spinge le finestre
  piccole.
- Puoi trascinarlo (apre il paracadute) o lanciarlo (meglio di no: se lo ricorda).

</details>

<details>
<summary><b>🛠️ Fa il DevOps</b></summary>

- Lancia pipeline build → test → deploy, con esiti veri e coriandoli per i rilasci.
- Controlla il rack di server, trasporta container navali, fa rubber duck debugging con la paperella.
- Quando apri una finestra nuova si collega per "hackerarla" (SCANNING PORTS… ACCESS GRANTED).
- CPU al massimo: spegne il rack in fiamme. Rete assente: cerca il cavo. Batteria scarica: cerca il
  caricatore.

</details>

<details>
<summary><b>🎭 Ha una vita da NPC</b></summary>

- **Bisogni:** fame, sete, noia e sonno salgono col tempo. Quando uno diventa forte sceglie lui: spuntino,
  caffè, lavagna, un libro o un pisolino.
- **Giornata:** stand-up, caffè delle 11, pranzo, riunione del martedì e giovedì, merenda. Arriva e va a
  casa agli orari che scegli.
- **Carattere suo:** al primo avvio diventa nottambulo o mattiniero, ordinato o disordinato, chiacchierone o
  silenzioso. Cambiano energia, battute e quanto spesso combina guai.
- **Si vede come sta:** pancia che brontola, palpebre a metà e passo lento quando ha sonno, dita che
  tamburellano quando si annoia. Se è contento saltella e fischietta, se è giù cammina a spalle basse, se è
  arrabbiato pesta i piedi.
- **Reazioni a catena:** inciampa, il gatto scappa spaventato e lui lo rincorre; il caffè finisce per terra e
  va a prendere lo straccio.
- **Sogni e diario:** quando dorme sogna le cose successe oggi; alle 18 ti lascia il diario della giornata, e
  la settimana si vede nelle statistiche.
- **Guardaroba:** felpa del team, cuffie, occhiali, cappellino e casco da pompiere si sbloccano con gli
  obiettivi. Quando piove mette l'impermeabile giallo.

</details>

<details>
<summary><b>🧠 Ragiona e impara</b></summary>

- **Ragiona, non tira i dadi:** sceglie cosa fare dando un punteggio a ogni azione in base a energia, noia,
  sete, umore e al programma che usi, e scarta quello che ha appena fatto. Le frasi non si ripetono a breve.
- **Impara le tue abitudini al PC:** si accorge che dopo Outlook apri sempre Teams ("Scommetto che adesso
  apri Teams"), impara a che ora del giorno iniziano le riunioni e ti avvisa qualche minuto prima. Commenta
  il progetto e il tipo di file aperti in VS Code, Cursor e negli IDE JetBrains.
- **Segue quello che fai:** programma con te, nel terminale ti ricorda di non lanciare `rm -rf`, coi
  documenti prepara grafici, in chat ti lascia leggere, nel browser si legge un libro.
- **Rispetta le tue riunioni:** quando microfono o webcam sono accesi si mette le cuffie e sta zitto. Niente
  fumetti, niente colleghi; i tuoi promemoria si vedono lo stesso.
- **Gioca con le finestre:** si nasconde dietro quella in primo piano e sbuca fuori a fare cucù; se trascini
  la finestra su cui sta, allarga le braccia e fa surf.

</details>

<details>
<summary><b>💛 Si ricorda di te</b></summary>

- **Rapporto con te:** carezze e richiami lo fanno affezionare, e allora ti saluta per nome. I lanci lo
  rendono diffidente. Si ricorda tutto tra un avvio e l'altro.
- **Ti cerca:** se non lo saluti da ore viene a bussare; se lo ignori per giorni, la prima volta te lo fa
  notare. Impara le tue pause ("Di solito verso le 16 fai pausa") e le tue serate lunghe.
- **Ricordi:** "Ieri hai lavorato fino a mezzanotte, oggi riposati un po'." · "È la terza volta che torni
  su Excel stamattina."
- **Biglietti e foto:** biglietti dopo una settimana, un mese, cento giorni. Ogni obiettivo sbloccato diventa una foto
  ricordo in posa, salvata in `ricordi/` (dentro c'è solo lui: le tue finestre no).

</details>

<details>
<summary><b>🏢 Ufficio, colleghi e gatto</b></summary>

- **Colleghi con carattere:** Fabrizio l'architetto, Andrea, Giulia la PM, Marco del QA e Luca dei sistemi
  (che inciampa sempre nel cavo). Fanno veri dialoghi, che cambiano con la simpatia: con Fabrizio scherza,
  con Marco discute. Festeggiano i compleanni con la torta, mandano cartoline dalle ferie e il venerdì si
  pranza tutti insieme.
- **Il gatto dell'ufficio:** lo segue, lo raggiunge saltando tra le finestre, gli si struscia sulle gambe,
  fa le fusa e a pranzo chiede un pezzetto di panino. Vuole la pappa alle 8, alle 13 e alle 18, butta giù
  la penna dal bordo delle finestre e dorme sulla finestra su cui stai lavorando.
- **Angolo ufficio:** pianta, lavagna, macchinetta del caffè e libreria arrivano con i giorni passati
  insieme, e lui li usa. La pianta cresce se la annaffia e appassisce se se ne dimentica; la lavagna si
  riempie durante la settimana e il lunedì si cancella.
- **Incidenti in produzione:** ogni tanto il server prende fuoco e hai 20 secondi per cliccare tutte le
  fiamme. Il tempo record finisce nelle statistiche.
- **Feste e stagioni:** albero di Natale, zucca di Halloween, ventilatore d'estate, auguri a Natale,
  Capodanno, San Valentino e Ferragosto.

</details>

<details>
<summary><b>👀 Reagisce a quello che fai</b></summary>

- Ti segue con gli occhi, si gira a guardare la finestra attiva, bussa sul vetro quando cambi finestra.
- Se scrivi tanto scrive anche lui; se il PC resta inattivo si addormenta.
- VS Code: programma. Teams o Zoom: si mette le cuffie. Video a tutto schermo: si siede nell'angolo coi
  popcorn.
- Volume troppo alto: si tappa le orecchie. Audio muto: "shh".
- Meteo vero: ombrello, neve, sciarpa. Si scrolla la pioggia di dosso e trema dal freddo.
- Calendario: Natale, Halloween, fuochi a Capodanno, torta per il tuo compleanno.
- Statistiche, diario della settimana e 12 obiettivi da sbloccare (Pompiere, Maratoneta, Reperibile…).

</details>

<details>
<summary><b>🧰 Strumenti utili</b></summary>

| Strumento | Cosa fa |
|---|---|
| **Tieni sveglio il PC** | Sempre, per 1, 2 o 4 ore, o fino alle 18. Si ferma col PC bloccato. |
| **Modalità presenza** | Dopo qualche minuto fermo dà una spintarella al cursore. ⚠️ Verifica che la tua azienda lo permetta. |
| **Pomodoro** | 25 + 5 minuti (configurabili). Mentre lavori sta zitto e i colleghi non passano; in pausa consigli: acqua, schiena, sguardo lontano. |
| **CI di GitHub e GitLab** | Uno o più repository (`proprietario/nome` o `gitlab:gruppo/progetto`, anche GitLab aziendali): quando la pipeline passa esulta, quando fallisce spegne l'incendio dicendo quale. Con un token in sola lettura segue anche i repository privati. |
| **Review da fare** | Con un token GitHub o GitLab ti avvisa con un post-it quando qualcuno ti chiede di rivedere una pull request o una merge request. |
| **Calendario** | Un file `.ics` o il link iCal privato di Outlook o Google: 5 minuti prima di una riunione ti avvisa, poi si mette le cuffie e sta zitto. |
| **Riepilogo settimanale** | Il venerdì pomeriggio un post-it con ore di lavoro, pomodori, commit, build verdi e rosse, riunioni. Anche dal menu → Tempo e promemoria. |
| **Commit locali** | Indica una cartella git: commenta ogni tuo commit ("Ancora un 'fix'?"), e il venerdì sera ti fa notare l'orario. Tutto in locale. |
| **Parla con lui** | Facoltativo: attiva "Chat con l'IA" e gli scrivi dal menu; risponde Claude, nel personaggio. Puoi anche chiedergli di fare cose: "timer di 10 minuti", "ricordami il deploy alle 15", "avvia il pomodoro", "stai zitto". Usa la tua chiave Anthropic, `ANTHROPIC_API_KEY` o `ant auth login`. |
| **Timer** | 5, 10 o 15 minuti dal menu → Tempo e promemoria. |
| **Promemoria** | Un post-it giallo all'ora scelta (`15:30`) o tra qualche minuto (`+10`). Restano salvati; nel menu li vedi tutti e li cancelli uno per uno. |
| **Appunti per sviluppatori** | `Ctrl+Alt+J`: formatta o compatta JSON, decodifica Base64 e JWT (con la scadenza), converte i timestamp Unix. |
| **Servizi** | Controlla ogni minuto gli URL che scegli. Se uno non risponde il rack diventa rosso. |
| **Disco e RAM** | Disco quasi pieno: porta via gli scatoloni. RAM satura: suda. |

</details>

## ⌨️ Comandi

| Azione | Come |
|---|---|
| Menu (Azioni, Oggetti, Tempo e promemoria, Guardaroba) | Clic destro o doppio clic sul personaggio |
| Saluto e battuta | Clic sul personaggio |
| Pallina da calciare | Menu → Oggetti → Lancia la pallina, poi clicca la pallina |
| Vestiti | Menu → Guardaroba (quelli bloccati dicono come sbloccarli) |
| Mini-gioco incidente | Menu → Azioni → Simula un incidente, poi clicca le fiamme |
| Post-it su una finestra | Copia un testo, menu → Oggetti → Post-it sulla finestra (clic sul post-it per staccarlo) |
| Ripensamenti | Dopo aver tolto scrivania, amaca o promemoria compare **Annulla** per 8 secondi |
| Mostra o nascondi | `Ctrl+Alt+D` (se un altro programma la usa già, te lo dice) |
| Strumenti sugli appunti | `Ctrl+Alt+J` |
| Opzioni, impostazioni, statistiche, guida | Icona nella barra di sistema (le opzioni sono in **Comportamento** e **Privacy e disturbo**) |
| Esci | Barra di sistema → Esci, oppure menu → Esci |

Nelle **impostazioni** passa col mouse su una riga per sapere a cosa serve. Felpa, capelli e barba cambiano
subito addosso a lui; la rotella del mouse cambia numeri e colori. **Invio** salva, **Esc** chiude (se hai
modifiche non salvate, al primo Esc te lo ricorda).

In **Privacy e disturbo** (barra di sistema o impostazioni) spegni quello che non vuoi: fumetti spontanei, visite
dei colleghi, incidenti a sorpresa, lettura delle finestre, inseguimenti della finestra attiva e del cursore,
modalità riunione col microfono, foto ricordo.

**English:** DeskOps speaks English too. It follows the Windows language; change it in Settings → Language.

La guida completa è dentro l'app: barra di sistema → **Guida alle funzionalità**.

## 🔒 Privacy

- **Niente telemetria.** Impostazioni (`deskops.json`) e statistiche (`deskops-stats.json`) restano accanto
  all'eseguibile, o in `%APPDATA%\DeskOps` se in quella cartella non si può scrivere (per esempio in Programmi).
- **Meteo:** solo se scrivi una città nelle impostazioni. Il nome della città va a
  [Open-Meteo](https://open-meteo.com/) per trovarne le coordinate, poi si chiede il meteo di quelle coordinate.
- **Servizi:** controlla solo gli indirizzi che scrivi tu.
- **CI e review:** solo se scrivi dei repository; ogni 2 minuti chiede a GitHub o al tuo GitLab le ultime pipeline
  (senza token GitHub rallenta, per restare nel limite di 60 richieste l'ora; se un repository o un token non
  vanno te lo dice).
  I token sono facoltativi, restano in chiaro in `deskops.json` e vanno solo al loro server.
- **Calendario:** solo se indichi un file o un link `.ics`; titoli e orari restano sul PC.
- **Chat con l'IA:** spenta di default. Se la accendi, quello che gli scrivi (con nome, ora e un riassunto della
  giornata) va ad Anthropic. La chiave, se la metti nelle impostazioni, resta in chiaro in `deskops.json`.
- **Aggiornamenti:** solo se imposti un repository GitHub. DeskOps **propone** la nuova versione, la installi
  tu dal menu, e solo se l'impronta SHA-256 allegata alla release corrisponde.
- Finestre attive, volume, batteria e appunti vengono letti **in locale** e non lasciano mai il PC. Titoli delle
  finestre e microfono si possono spegnere in **Privacy e disturbo**.

## 🚀 Pubblicare una versione

```powershell
git tag v1.1.0
.\build.ps1        # crea deskops.exe e deskops.exe.sha256 con la versione del tag
```

Crea la release `v1.1.0` su GitHub allegando **entrambi** i file. Chi ha scritto `0limits91/DeskOps` in
"Aggiornamenti da" vedrà la proposta di aggiornamento entro qualche ora.

## 🏗️ Sviluppo

```powershell
go vet ./...
go test ./...
```

Le immagini del README si rigenerano con la modalità snapshot: l'app mette in scena alcune situazioni su
finestre finte e salva PNG e GIF. Cattura solo quello che disegna lei, sopra un desktop dimostrativo: le tue
finestre non finiscono mai nelle immagini.

```powershell
$env:DESKOPS_SNAP = "$PWD\docs\img"; go run .; Remove-Item Env:DESKOPS_SNAP
```

| File | Contenuto |
|---|---|
| `main.go` | Ciclo di gioco, sensori del PC, menu, colleghi |
| `world.go` | Fisica e movimenti: finestre, scale, rampino, jetpack, paracadute |
| `draw.go` | Il personaggio disegnato a vettori, pose e oggetti |
| `npc.go` | Bisogni, giornata, rapporto, ricordi, angolo ufficio |
| `vivo.go` | Carattere, umore nel passo, reazioni a catena, abitudini, pallina, post-it, foto ricordo |
| `colleghi.go` | Dialoghi e ricorrenze dei colleghi |
| `extra.go` | Riunioni, incidenti, feste, sogni, diario, guardaroba |
| `mind.go` | Sequenze di programmi, orari delle riunioni, commenti sull'editor, nascondino |
| `snap.go` | Modalità snapshot per le immagini del README |
| `cat.go` | Il gatto: percorso a tappe e interazioni |
| `life.go`, `alive.go` | Umore, energia, reazioni alle app e al calendario |
| `tools.go`, `clip.go` | Jiggler, pomodoro, timer, promemoria, appunti |
| `sys_*.go`, `win_windows.go`, `audio_windows.go` | API di Windows: finestre, registro, Core Audio |
| `tray.go`, `settings_ui.go` | Barra di sistema, impostazioni salvate e finestra delle impostazioni |
| `sound.go`, `weather.go` | Suoni generati al volo, meteo da Open-Meteo |
| `update.go` | Aggiornamenti con controllo SHA-256 |
| `devops.go`, `forge.go` | Commit locali, chat con azioni, CI e review di GitHub e GitLab |
| `calendar.go`, `monitor.go` | Calendario `.ics` e scelta del monitor |
| `i18n*.go`, `guide_en.go` | Lingua inglese: catalogo delle frasi e guida |

È una sola finestra trasparente grande quanto tutti i monitor, disegnata con
[Ebitengine](https://ebitengine.org/). I clic passano alle app sotto, tranne quando il cursore è sopra il
personaggio. Le chiamate di Windows che possono bloccare (appunti, focus, stile della finestra) girano fuori
dal ciclo di gioco. Per consumare poco disegna 30 fotogrammi al secondo (60 in volo o mentre lo trascini, 15
quando dorme), la metà a batteria; quando è nascosto o un'app è a schermo intero la finestra sparisce del tutto.

## 🤝 Contribuire

Idee, bug e nuove animazioni sono benvenuti: apri una issue o una pull request. Prima di inviare, esegui
`go vet ./...` e `go test ./...`.

---

<div align="center">
<sub>Fatto con ☕, Go e un numero imbarazzante di deploy di venerdì.</sub>
</div>
