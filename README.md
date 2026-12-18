# DeskOps

Un DevOps che vive sopra le finestre di Windows: cammina, si arrampica, vola col jetpack, hackera le finestre
nuove e reagisce a quello che succede sul PC. Ha anche strumenti utili: tieni sveglio il PC (MouseJiggler),
pomodoro, timer, controllo dei servizi, avvisi su disco e RAM.

Tutte le funzionalità sono descritte nella guida dentro l'app (icona nella barra di sistema → Guida).

## Compilare e installare

Serve Go 1.27 o successivo.

```powershell
.\build.ps1      # crea deskops.exe
.\install.ps1    # lo installa per l'utente corrente e crea il collegamento nel menu Start
```

`install.ps1 -Autostart` lo avvia insieme a Windows, `install.ps1 -Uninstall` lo rimuove.

## Vita da NPC

Ha dei bisogni (fame, sete, noia, sonno) che salgono col tempo e sceglie da solo come soddisfarli. Segue un
programma della giornata (stand-up, caffè, pranzo, merenda, riunioni) e si ricorda di te: l'affetto sale con
carezze e richiami e scende coi lanci; se gli dici come ti chiami (impostazioni → "Il tuo nome") ti saluta per
nome. Ricorda fino a che ora hai lavorato e quante volte apri gli stessi programmi. I colleghi hanno un
carattere e lui ha simpatie e antipatie. Con i giorni passati insieme si costruisce un angolo ufficio. Il
volume di Windows lo legge in locale con Core Audio. Le statistiche (rapporto, giorni insieme, bisogni) sono
nel pannello Statistiche.

## Comandi

- Doppio clic sul personaggio: menu delle azioni (pomodoro, timer, impostazioni...)
- Ctrl+Alt+D: mostra o nasconde il personaggio
- Ctrl+Alt+J: lavora sul testo copiato e rimette il risultato negli appunti. Formatta (o compatta) il JSON,
  decodifica Base64 e JWT (con la scadenza), converte un timestamp Unix in data. Tutto in locale.
- Nuovo promemoria (doppio clic o barra di sistema): un post-it giallo all'orario scelto (`15:30`) o tra
  qualche minuto (`+10`). I promemoria restano salvati anche se chiudi l'app.
- Esci: dall'icona nella barra di sistema o dal menu del doppio clic

## Impostazioni

Dal menu del doppio clic o dalla barra di sistema → Impostazioni. Vengono salvate in `deskops.json`
accanto all'eseguibile, le statistiche in `deskops-stats.json`.

## Aggiornamento automatico

Facoltativo. Nelle impostazioni scrivi in "Aggiornamenti da" il repository GitHub (`proprietario/nome`):
ogni 6 ore l'app controlla l'ultima release e, se ha un tag più recente della versione in uso e un file `.exe`
allegato, lo scarica e si riavvia. Per pubblicare una versione: tag `vX.Y.Z`, `.\build.ps1`, release su GitHub
con allegato `deskops.exe`.

## Test

```powershell
go test ./...
go test -tags fgtest -run TestFg ./...   # prova manuale del blocco con la finestra in primo piano
```
