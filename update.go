package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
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

// latestRelease: tag, indirizzo dell'eseguibile e del suo file .sha256 nell'ultima release pubblicata.
func latestRelease(repo string) (tag, url, sumURL string, err error) {
	req, _ := http.NewRequest("GET", "https://api.github.com/repos/"+repo+"/releases/latest", nil)
	req.Header.Set("User-Agent", "deskops-updater")
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return "", "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", "", "", errors.New(resp.Status)
	}
	var r struct {
		Tag    string `json:"tag_name"`
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return "", "", "", err
	}
	return pickAssets(r.Tag, r.Assets)
}

// pickAssets: l'eseguibile e il file "<nome>.exe.sha256" che lo accompagna (senza, niente aggiornamento).
func pickAssets(tag string, assets []struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
}) (string, string, string, error) {
	urls := map[string]string{}
	for _, a := range assets {
		urls[strings.ToLower(a.Name)] = a.URL
	}
	for name, u := range urls {
		if strings.HasSuffix(name, ".exe") {
			if sum, ok := urls[name+".sha256"]; ok {
				return tag, u, sum, nil
			}
			return tag, "", "", errors.New("manca " + name + ".sha256 nella release")
		}
	}
	return tag, "", "", errors.New("nessun .exe nella release")
}

// download legge al massimo max byte da url.
func download(url string, max int64) ([]byte, error) {
	resp, err := (&http.Client{Timeout: 5 * time.Minute}).Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, errors.New(resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, max))
}

// checkSum: il file .sha256 inizia con l'impronta esadecimale del file (formato di sha256sum e di build.ps1).
func checkSum(b, sumFile []byte) error {
	f := strings.Fields(string(sumFile))
	h := sha256.Sum256(b)
	if len(f) == 0 || !strings.EqualFold(f[0], hex.EncodeToString(h[:])) {
		return errors.New("impronta SHA-256 diversa: aggiornamento scartato")
	}
	return nil
}

// installUpdate scarica il nuovo eseguibile, controlla l'impronta SHA-256 e lo mette al posto di quello in uso
// (Windows permette di rinominare un .exe in esecuzione, non di sovrascriverlo). Parte al riavvio.
func installUpdate(url, sumURL string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	sum, err := download(sumURL, 4<<10)
	if err != nil {
		return err
	}
	b, err := download(url, 200<<20)
	if err != nil {
		return err
	}
	if err := checkSum(b, sum); err != nil {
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

// startUpdater controlla la release più recente all'avvio e poi ogni 6 ore. Non installa da solo:
// manda "update:<tag>\n<url>\n<url sha256>" al gioco, che la propone; l'installazione la decidi tu dal menu.
func startUpdater(cmds chan<- string) {
	if exe, err := os.Executable(); err == nil {
		_ = os.Remove(exe + ".old") // resto dell'aggiornamento precedente
	}
	go func() {
		time.Sleep(30 * time.Second)
		last, lastRepo, told := time.Time{}, "", ""
		for ; ; time.Sleep(time.Minute) {
			repo, _ := updateRepo.Load().(string)
			if repo == "" || (repo == lastRepo && time.Since(last) < 6*time.Hour) {
				continue
			}
			last, lastRepo = time.Now(), repo
			tag, url, sum, err := latestRelease(repo)
			if err != nil || !newer(tag, version) || tag == told {
				continue
			}
			told = tag
			cmds <- "update:" + tag + "\n" + url + "\n" + sum
		}
	}()
}

// applyUpdate installa l'aggiornamento scelto dal menu, fuori dal ciclo di gioco.
func applyUpdate(cmds chan<- string, tag, url, sum string) {
	go func() {
		if err := installUpdate(url, sum); err != nil {
			cmds <- "updatefail:" + err.Error()
			return
		}
		cmds <- "updated:" + tag
	}()
}

// restartSelf avvia di nuovo l'eseguibile (dopo un aggiornamento).
func restartSelf() {
	if exe, err := os.Executable(); err == nil {
		_ = exec.Command(exe).Start()
	}
}
