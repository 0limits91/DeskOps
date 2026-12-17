package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// version: sovrascritta da build.ps1 con il tag git (-X main.version=...).
var version = "1.0.0"

// updateRepo: repository GitHub "proprietario/nome" da cui aggiornarsi; vuoto = nessun controllo.
var updateRepo atomic.Value

// semver: "v1.2.3" → [1 2 3]; ok=false se non è una versione.
func semver(v string) (out [3]int, ok bool) {
	parts := strings.Split(strings.TrimPrefix(strings.TrimSpace(v), "v"), ".")
	if len(parts) != 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

// newer: tag è una versione successiva a cur (una build di sviluppo senza versione non si aggiorna mai).
func newer(tag, cur string) bool {
	a, ok1 := semver(tag)
	b, ok2 := semver(cur)
	if !ok1 || !ok2 {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}

// latestRelease: tag e indirizzo dell'eseguibile dell'ultima release pubblicata.
func latestRelease(repo string) (tag, url string, err error) {
	req, _ := http.NewRequest("GET", "https://api.github.com/repos/"+repo+"/releases/latest", nil)
	req.Header.Set("User-Agent", "claude-scalatori-updater")
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", "", errors.New(resp.Status)
	}
	var r struct {
		Tag    string `json:"tag_name"`
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return "", "", err
	}
	for _, a := range r.Assets {
		if strings.HasSuffix(strings.ToLower(a.Name), ".exe") {
			return r.Tag, a.URL, nil
		}
	}
	return r.Tag, "", errors.New("nessun .exe nella release")
}

// installUpdate scarica il nuovo eseguibile e lo mette al posto di quello in uso
// (Windows permette di rinominare un .exe in esecuzione, non di sovrascriverlo). Parte al riavvio.
func installUpdate(url string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	resp, err := (&http.Client{Timeout: 5 * time.Minute}).Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return errors.New(resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 200<<20))
	if err != nil {
		return err
	}
	if !bytes.HasPrefix(b, []byte("MZ")) { // non è un eseguibile Windows: meglio non toccare niente
		return errors.New("il file scaricato non è un eseguibile")
	}
	if err := os.WriteFile(exe+".new", b, 0o755); err != nil {
		return err
	}
	_ = os.Remove(exe + ".old")
	if err := os.Rename(exe, exe+".old"); err != nil {
		return err
	}
	if err := os.Rename(exe+".new", exe); err != nil {
		_ = os.Rename(exe+".old", exe) // rimette a posto la versione in uso
		return err
	}
	return nil
}

// startUpdater controlla la release più recente all'avvio e poi ogni 6 ore; quando ne installa una
// manda "updated:<tag>" al gioco, che riavvia l'app.
func startUpdater(cmds chan<- string) {
	if exe, err := os.Executable(); err == nil {
		_ = os.Remove(exe + ".old") // resto dell'aggiornamento precedente
	}
	go func() {
		time.Sleep(30 * time.Second)
		last, lastRepo := time.Time{}, ""
		for ; ; time.Sleep(time.Minute) {
			repo, _ := updateRepo.Load().(string)
			if repo == "" || (repo == lastRepo && time.Since(last) < 6*time.Hour) {
				continue
			}
			last, lastRepo = time.Now(), repo
			tag, url, err := latestRelease(repo)
			if err != nil || !newer(tag, version) || installUpdate(url) != nil {
				continue
			}
			cmds <- "updated:" + tag
			return
		}
	}()
}

// restartSelf avvia di nuovo l'eseguibile (dopo un aggiornamento).
func restartSelf() {
	if exe, err := os.Executable(); err == nil {
		_ = exec.Command(exe).Start()
	}
}
