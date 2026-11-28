package web

import (
	"io/fs"
	"net/http"
	"strings"
	"testing"
	"testing/fstest"

	"km650/internal/game"
)

func TestRouteGroupServedSkipsBientot(t *testing.T) {
	old := routeGroups
	t.Cleanup(func() { routeGroups = old })
	routeGroups = append(routeGroups, func(s *server) {
		s.handle("GET /jeu/amis.html", s.jeuPage(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("PAGE AMIS"))
		})))
	})
	e := newEnv(t, "../../assets") // a duplicate registration would panic in ServeMux
	c := e.player(t)
	rec := e.do(t, "GET", "/jeu/amis.html", nil, c)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "PAGE AMIS") || strings.Contains(rec.Body.String(), "Bientôt") {
		t.Errorf("amis: status %d, body %q", rec.Code, rec.Body.String())
	}
	if rec := e.do(t, "GET", "/jeu/messagerie.html", nil, c); !strings.Contains(rec.Body.String(), "Bientôt") {
		t.Error("messagerie lost its placeholder")
	}
}

// A route group that serves only another method of a Bientôt path keeps the placeholder for GET.
func TestRouteGroupOtherMethodKeepsBientot(t *testing.T) {
	old := routeGroups
	t.Cleanup(func() { routeGroups = old })
	routeGroups = append(routeGroups, func(s *server) {
		s.handle("POST /jeu/trocs.html", http.NotFoundHandler())
	})
	e := newEnv(t, "../../assets")
	if rec := e.do(t, "GET", "/jeu/trocs.html", nil, e.player(t)); !strings.Contains(rec.Body.String(), "Bientôt") {
		t.Error("trocs lost its placeholder")
	}
}

func TestTemplatesDiscovered(t *testing.T) {
	pages := loadTemplates()
	for _, p := range append(append([]string{"blocs"}, publicPages...), jeuPages...) {
		if pages[p] == nil {
			t.Errorf("template %q not loaded", p)
		}
	}
	// a file added to the folder is a game page, without touching public.go; a bloc_* file joins "blocs"
	fsys := fstest.MapFS{}
	err := fs.WalkDir(templateFS, "templates", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := templateFS.ReadFile(p)
		fsys[p] = &fstest.MapFile{Data: b}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	fsys["templates/zz_nouvelle.tmpl"] = &fstest.MapFile{Data: []byte(`{{define "layout_jeu.tmpl"}}x{{end}}`)}
	fsys["templates/bloc_zz.tmpl"] = &fstest.MapFile{Data: []byte(`{{define "bloc_zz"}}ZZ{{.}}{{end}}`)}
	got := loadTemplatesFS(fsys)
	if got["zz_nouvelle"] == nil {
		t.Fatal("added template not discovered")
	}
	if got["blocs"].Lookup("bloc_zz") == nil {
		t.Error("bloc_zz not in blocs")
	}
	if templateRoot("zz_nouvelle") != "layout_jeu.tmpl" || templateRoot("accueil") != "layout_public.tmpl" {
		t.Error("templateRoot")
	}
}

func TestActionHookCalled(t *testing.T) {
	old := actionHooks
	t.Cleanup(func() { actionHooks = old })
	count := func() (ajaxResp, *testEnv) {
		e := newEnvWith(t, "../../assets", "../content/testdata/mini", nil, nil, WithRNG(minRNG{}))
		return e.act(t, e.player(t), "ramasser_des_feuilles"), e
	}
	base, _ := count()
	if base.Err() {
		t.Fatalf("base action failed: %q", base.Text())
	}
	var called int
	actionHooks = map[string]actionHook{"ramasser_des_feuilles": func(s *server, r *http.Request, uid int64, st *game.State, res *game.Result) []string {
		called++
		if uid == 0 || st == nil || res == nil {
			t.Errorf("hook args: %d %v %v", uid, st, res)
		}
		return []string{`<p id="hook-bloc">HOOK</p>`}
	}}
	got, _ := count()
	if called != 1 {
		t.Fatalf("hook called %d times", called)
	}
	if len(got.Blocks) != len(base.Blocks) {
		t.Errorf("blocks %d, want %d", len(got.Blocks), len(base.Blocks))
	}
	if !strings.Contains(got.Blocks[2], "hook-bloc") || strings.Contains(base.Blocks[2], "hook-bloc") {
		t.Errorf("result block: %q", got.Blocks[2])
	}
}
