package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRiconosceRepository(t *testing.T) {
	for in, want := range map[string]string{
		"me/app":                                  "github me/app",
		"https://github.com/me/app.git":           "github me/app",
		"gitlab:grp/sub/proj":                     "gitlab grp/sub/proj",
		"https://gitlab.com/grp/proj/-/pipelines": " ", // c'è un server aziendale: gitlab.com non si raggiunge
		"https://git.azienda.it/team/api":         "gitlab team/api",
		"solo-nome":                               " ",
		"a/b/c":                                   " ",
		"gitlab:../x":                             " ",
		"https://evil.example.com/a/b":            " ",
	} {
		k, p := parseRepo(in, "git.azienda.it")
		if k+" "+p != want {
			t.Fatalf("%q: %q %q, volevo %q", in, k, p, want)
		}
	}
	if k, p := parseRepo("https://gitlab.com/grp/proj/-/pipelines", ""); k+" "+p != "gitlab grp/proj" {
		t.Fatalf("gitlab.com senza server aziendale: %q %q", k, p)
	}
}

func TestPipelineGitLabEReview(t *testing.T) {
	var token string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token = r.Header.Get("PRIVATE-TOKEN")
		switch r.URL.EscapedPath() {
		case "/api/v4/projects/grp%2Fapi/pipelines":
			fmt.Fprint(w, `[{"id":9,"status":"running","ref":"main"},{"id":8,"status":"failed","ref":"dev"}]`)
		case "/api/v4/user":
			fmt.Fprint(w, `{"id":42}`)
		case "/api/v4/merge_requests":
			if r.URL.Query().Get("reviewer_id") != "42" {
				http.Error(w, "", 400)
				return
			}
			fmt.Fprint(w, `[{"id":7,"title":"Nuovo login","references":{"full":"grp/api!3"}}]`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := &forgeCfg{GLURL: srv.URL, GLToken: "glpat-x", Reviews: true}
	runs, st := pipelines(srv.Client(), c, "gitlab", "grp/api")
	run, found := newestFinished(runs, 0)
	if _, st404 := pipelines(srv.Client(), c, "gitlab", "grp/nope"); st404 != 404 {
		t.Fatalf("un progetto che non esiste deve dare 404, non %d", st404)
	}
	ok := st == 200
	if !ok || !found || run.ID != 8 || run.Conclusion != "failure" || run.Branch != "dev" || token != "glpat-x" {
		t.Fatalf("%v %+v %q", ok, run, token)
	}
	var me int64
	rs, ok := reviews(srv.Client(), c, &me)
	if !ok || len(rs) != 1 || rs[0].Repo != "api" || me != 42 {
		t.Fatalf("%v %+v", ok, rs)
	}
	fresh, seen := newReviews(rs, nil)
	if len(fresh) != 0 {
		t.Fatal("al primo giro le review vanno solo annotate")
	}
	rs = append(rs, review{"gl8", "Fix", "api"})
	if fresh, _ = newReviews(rs, seen); len(fresh) != 1 || fresh[0].ID != "gl8" {
		t.Fatalf("%+v", fresh)
	}
}

func TestImpostazioniPiuRepository(t *testing.T) {
	f := newForm(defaultSettings())
	f.ci, f.glu, f.ght = "me/app/ , gitlab:grp/api", "https://git.azienda.it/", " ghp_x "
	s, err := f.result()
	if err != "" || s.CIRepo != "me/app, gitlab:grp/api" || s.GLURL != "https://git.azienda.it" || s.GHToken != "ghp_x" {
		t.Fatalf("%q %+v", err, s)
	}
	if c := s.forgeCfg(); len(c.Repos) != 2 || !c.Reviews {
		t.Fatalf("%+v", c)
	}
	f.glu = "git.azienda.it"
	if _, err := f.result(); err == "" {
		t.Fatal("server GitLab senza https:// accettato")
	}
}

func TestUnSoloMonitor(t *testing.T) {
	floors := []Rect{{L: 0, T: 0, R: 1920, B: 1040}, {L: 1920, T: 0, R: 3840, B: 1040}}
	wins := []Rect{{L: 100, T: 100, R: 600, B: 500}, {L: 2000, T: 100, R: 2600, B: 500}, {L: 1800, T: 100, R: 2400, B: 500}}
	if got := keepMonitor(append([]Rect(nil), wins...), floors, 2); len(got) != 2 || got[0].L != 2000 {
		t.Fatalf("%+v", got)
	}
	if got := keepMonitor(append([]Rect(nil), wins...), floors, 0); len(got) != 3 {
		t.Fatal("con Tutti restano tutte le finestre")
	}
	if n := monitorNames(1, 2); len(n) != 3 || n[2] != "2° da sinistra" {
		t.Fatalf("%q", n)
	}
}
