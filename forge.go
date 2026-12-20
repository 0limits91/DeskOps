package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// forge: GitHub e GitLab. Segue le pipeline dei repository scelti e le review che ti chiedono.
// I token restano sul PC e vanno solo al loro server (api.github.com o il GitLab indicato).

type forgeCfg struct {
	Repos   []string // "proprietario/nome" (GitHub) o "gitlab:gruppo/progetto"
	GHToken string
	GLURL   string // server GitLab senza "/" finale; vuoto: gitlab.com
	GLToken string
	Reviews bool
}

var forge atomic.Pointer[forgeCfg]

func (s settings) forgeCfg() *forgeCfg {
	return &forgeCfg{Repos: splitList(s.CIRepo), GHToken: s.GHToken, GLURL: s.GLURL, GLToken: s.GLToken, Reviews: s.Reviews}
}

func splitList(v string) []string {
	return strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ';' || r == ' ' })
}

// parseRepo riconosce "proprietario/nome", "gitlab:gruppo/sotto/progetto" e gli indirizzi completi.
// Restituisce "github" o "gitlab" e il percorso; kind vuoto se non è valido.
func parseRepo(v, glHost string) (kind, p string) {
	v = strings.TrimSpace(v)
	if rest, ok := strings.CutPrefix(v, "gitlab:"); ok {
		kind, p = "gitlab", rest
	} else if u, err := url.Parse(v); err == nil && u.Host != "" {
		switch {
		case u.Host == "github.com":
			kind = "github"
		case u.Host == glHost || u.Host == "gitlab.com" && glHost == "": // le API vanno a un solo server GitLab
			kind = "gitlab"
		default:
			return "", ""
		}
		p = u.Path
	} else {
		kind, p = "github", v
	}
	p = strings.TrimSuffix(strings.Trim(p, "/"), ".git")
	if i := strings.Index(p, "/-/"); i >= 0 { // indirizzo di una pagina di GitLab
		p = p[:i]
	}
	n := strings.Count(p, "/")
	if n < 1 || kind == "github" && n != 1 || strings.Contains(p, "..") || strings.ContainsAny(p, " ?#") {
		return "", ""
	}
	return kind, p
}

func glBase(c *forgeCfg) string {
	if c.GLURL != "" {
		return c.GLURL
	}
	return "https://gitlab.com"
}

// getJSON fa una GET con i token giusti e decodifica la risposta. Dà 200 se è andata,
// il codice HTTP se il server ha detto di no, 0 se la rete o il JSON non vanno.
func getJSON(cl *http.Client, c *forgeCfg, kind, u string, out any) int {
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return 0
	}
	req.Header.Set("User-Agent", "deskops-ci")
	if kind == "github" {
		req.Header.Set("Accept", "application/vnd.github+json")
		if c.GHToken != "" {
			req.Header.Set("Authorization", "Bearer "+c.GHToken)
		}
	} else if c.GLToken != "" {
		req.Header.Set("PRIVATE-TOKEN", c.GLToken)
	}
	resp, err := cl.Do(req)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return resp.StatusCode
	}
	if json.NewDecoder(resp.Body).Decode(out) != nil {
		return 0
	}
	return 200
}

// pipelines: le ultime esecuzioni di un repository, già nella forma di GitHub, e il codice di getJSON.
func pipelines(cl *http.Client, c *forgeCfg, kind, p string) ([]ciRun, int) {
	short := path.Base(p)
	if kind == "github" {
		var r struct {
			Runs []ciRun `json:"workflow_runs"`
		}
		if st := getJSON(cl, c, kind, "https://api.github.com/repos/"+p+"/actions/runs?per_page=10", &r); st != 200 {
			return nil, st
		}
		for i := range r.Runs {
			r.Runs[i].Name = short + " · " + r.Runs[i].Name
		}
		return r.Runs, 200
	}
	var r []struct {
		ID     int64  `json:"id"`
		Status string `json:"status"`
		Ref    string `json:"ref"`
	}
	if st := getJSON(cl, c, kind, glBase(c)+"/api/v4/projects/"+url.PathEscape(p)+"/pipelines?per_page=10", &r); st != 200 {
		return nil, st
	}
	runs := make([]ciRun, len(r))
	for i, x := range r {
		runs[i] = ciRun{ID: x.ID, Name: short + " · pipeline", Branch: x.Ref, Status: "running"}
		switch x.Status {
		case "success":
			runs[i].Status, runs[i].Conclusion = "completed", "success"
		case "failed":
			runs[i].Status, runs[i].Conclusion = "completed", "failure"
		}
	}
	return runs, 200
}

// review: una pull request (o merge request) in cui ti chiedono la revisione.
type review struct {
	ID          string
	Title, Repo string
}

func reviews(cl *http.Client, c *forgeCfg, glUser *int64) (out []review, ok bool) {
	ok = true
	if c.GHToken != "" {
		var r struct {
			Items []struct {
				ID      int64  `json:"id"`
				Title   string `json:"title"`
				RepoURL string `json:"repository_url"`
			} `json:"items"`
		}
		if getJSON(cl, c, "github", "https://api.github.com/search/issues?q="+url.QueryEscape("is:open is:pr review-requested:@me")+"&per_page=20", &r) == 200 {
			for _, x := range r.Items {
				out = append(out, review{"gh" + strconv.FormatInt(x.ID, 10), x.Title, path.Base(x.RepoURL)})
			}
		} else {
			ok = false
		}
	}
	if c.GLToken != "" {
		if *glUser == 0 {
			var me struct {
				ID int64 `json:"id"`
			}
			if getJSON(cl, c, "gitlab", glBase(c)+"/api/v4/user", &me) != 200 {
				return out, false
			}
			*glUser = me.ID
		}
		var r []struct {
			ID    int64  `json:"id"`
			Title string `json:"title"`
			Ref   struct {
				Full string `json:"full"`
			} `json:"references"`
		}
		if getJSON(cl, c, "gitlab", fmt.Sprintf("%s/api/v4/merge_requests?state=opened&scope=all&reviewer_id=%d&per_page=20", glBase(c), *glUser), &r) == 200 {
			for _, x := range r {
				repo, _, _ := strings.Cut(x.Ref.Full, "!")
				out = append(out, review{"gl" + strconv.FormatInt(x.ID, 10), x.Title, path.Base(repo)})
			}
		} else {
			ok = false
		}
	}
	return out, ok
}

// newReviews: quelle mai viste. La prima volta (seen nil) le annota soltanto.
func newReviews(rs []review, seen map[string]bool) (fresh []review, next map[string]bool) {
	next = map[string]bool{}
	for _, r := range rs {
		next[r.ID] = true
		if seen != nil && !seen[r.ID] {
			fresh = append(fresh, r)
		}
	}
	return
}

// startCI controlla ogni 2 minuti le pipeline dei repository scelti e manda "ci:success|failure\nnome\nbranch";
// con un token avvisa anche delle review nuove con "review:titolo\nrepository". Al primo giro annota soltanto.
func startCI(cmds chan<- string) {
	go func() {
		cl := &http.Client{Timeout: 20 * time.Second}
		seen := map[string]int64{}
		var seenRev map[string]bool
		var glUser int64
		lastGL := ""
		warned := map[string]bool{}
		round := -1
		for ; ; time.Sleep(2 * time.Minute) {
			round++
			c := forge.Load()
			if c == nil {
				continue
			}
			nGH := 0 // senza token GitHub dà 60 richieste l'ora: ogni repository GitHub una volta ogni nGH giri
			for _, r := range c.Repos {
				if k, _ := parseRepo(r, hostOf(c.GLURL)); k == "github" {
					nGH++
				}
			}
			for _, r := range c.Repos {
				kind, p := parseRepo(r, hostOf(c.GLURL))
				if kind == "" || kind == "github" && c.GHToken == "" && round%nGH != 0 {
					continue
				}
				runs, st := pipelines(cl, c, kind, p)
				if key := kind + ":" + p + c.GHToken + c.GLToken; st == 401 || st == 403 || st == 404 {
					if !warned[key] {
						warned[key] = true
						cmds <- "warn:" + Tf("La CI di %s non risponde (errore %d): controlla il nome del repository o il token.", p, st)
					}
					continue
				}
				if st != 200 {
					continue
				}
				last, known := seen[kind+":"+p]
				if run, found := newestFinished(runs, last); found {
					seen[kind+":"+p] = run.ID
					if known {
						cmds <- "ci:" + run.Conclusion + "\n" + run.Name + "\n" + run.Branch
					}
				} else if !known {
					seen[kind+":"+p] = 0
				}
			}
			if lastGL != glBase(c)+c.GLToken { // server o token cambiati: l'utente GitLab va riletto
				lastGL, glUser = glBase(c)+c.GLToken, 0
			}
			if !c.Reviews || c.GHToken == "" && c.GLToken == "" {
				seenRev = nil
				continue
			}
			if rs, ok := reviews(cl, c, &glUser); ok {
				var fresh []review
				fresh, seenRev = newReviews(rs, seenRev)
				for _, r := range fresh {
					cmds <- "review:" + r.Title + "\n" + r.Repo
				}
			}
		}
	}()
}

func hostOf(u string) string {
	if p, err := url.Parse(u); err == nil {
		return p.Host
	}
	return ""
}
