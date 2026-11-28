package web

import (
	"html/template"
	"io/fs"
	"net/http"
	"strings"
	"testing"
	"testing/fstest"

	"km650/internal/game"
)

// withBientot replaces routeGroups and bientotPages for a test with two fictitious placeholder pages, so that the test
// does not depend on the pages the plans serve.
func withBientot(t *testing.T, groups ...func(*server)) {
	t.Helper()
	oldG, oldB := routeGroups, bientotPages
	t.Cleanup(func() { routeGroups, bientotPages = oldG, oldB })
	routeGroups = groups
	bientotPages = []string{"zz_servie", "zz_libre"}
}

func TestRouteGroupServedSkipsBientot(t *testing.T) {
	withBientot(t, func(s *server) {
		s.handle("GET /jeu/zz_servie.html", s.jeuPage(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("PAGE SERVIE"))
		})))
	})
	e := newEnv(t, "../../assets") // a duplicate registration would panic in ServeMux
	c := e.player(t)
	rec := e.do(t, "GET", "/jeu/zz_servie.html", nil, c)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "PAGE SERVIE") || strings.Contains(rec.Body.String(), "Bientôt") {
		t.Errorf("served: status %d, body %q", rec.Code, rec.Body.String())
	}
	if rec := e.do(t, "GET", "/jeu/zz_libre.html", nil, c); !strings.Contains(rec.Body.String(), "Bientôt") {
		t.Error("the free page lost its placeholder")
	}
}

// A route group that serves only another method of a Bientôt path keeps the placeholder for GET.
func TestRouteGroupOtherMethodKeepsBientot(t *testing.T) {
	withBientot(t, func(s *server) { s.handle("POST /jeu/zz_servie.html", http.NotFoundHandler()) })
	e := newEnv(t, "../../assets")
	if rec := e.do(t, "GET", "/jeu/zz_servie.html", nil, e.player(t)); !strings.Contains(rec.Body.String(), "Bientôt") {
		t.Error("the page lost its placeholder")
	}
}

func TestTemplatesDiscovered(t *testing.T) {
	pages := loadTemplates()
	for _, p := range append(append([]string{"blocs"}, publicPages...), jeuPages...) {
		if pages[p] == nil {
			t.Errorf("template %q not loaded", p)
		}
	}
	// a file added to the folder is a game page, without touching public.go; a bloc_* file joins every page and "blocs"
	fsys := embeddedCopy(t)
	fsys["templates/zz_nouvelle.tmpl"] = &fstest.MapFile{Data: []byte(`{{define "content"}}<p id="zz">{{template "bloc_zz" .}}</p>{{end}}`)}
	fsys["templates/bloc_zz.tmpl"] = &fstest.MapFile{Data: []byte(`{{define "bloc_zz"}}ZZBLOC{{end}}`)}
	got := loadTemplatesFS(fsys)
	if got["zz_nouvelle"] == nil || got["blocs"].Lookup("bloc_zz") == nil {
		t.Fatal("added template not discovered")
	}
	if templateRoot("zz_nouvelle") != "layout_jeu.tmpl" || templateRoot("accueil") != "layout_public.tmpl" {
		t.Error("templateRoot")
	}
	// rendered by s.render with the layout around it: the new page serves through a route group of the test
	withBientot(t, func(s *server) {
		s.handle("GET /jeu/zz_nouvelle.html", s.jeuPage(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			st, ok := s.loadState(w, r, nil)
			if !ok {
				return
			}
			s.render(w, "zz_nouvelle", struct{ pageBase }{s.base(w, r, &st)})
		})))
	})
	e := newEnv(t, "../../assets")
	e.h.(*server).pages = got
	body := e.do(t, "GET", "/jeu/zz_nouvelle.html", nil, e.player(t)).Body.String()
	for _, want := range []string{`id="bloc-carte"`, `id="zz"`, "ZZBLOC"} {
		if !strings.Contains(body, want) {
			t.Errorf("rendered page lacks %q", want)
		}
	}
}

func embeddedCopy(t *testing.T) fstest.MapFS {
	t.Helper()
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
	return fsys
}

func TestTemplateDefineCollisionPanics(t *testing.T) {
	fsys := embeddedCopy(t)
	fsys["templates/bloc_a.tmpl"] = &fstest.MapFile{Data: []byte(`{{define "bloc_x"}}A{{end}}`)}
	fsys["templates/bloc_b.tmpl"] = &fstest.MapFile{Data: []byte(`{{define "bloc_x"}}B{{end}}`)}
	defer func() {
		if recover() == nil {
			t.Error("no panic on a name defined by two files")
		}
	}()
	loadTemplatesFS(fsys)
}

// A page redefining a shared name panics too; "content" alone repeats from page to page.
func TestTemplateDefineCollisionWithPage(t *testing.T) {
	fsys := embeddedCopy(t)
	fsys["templates/zz_page.tmpl"] = &fstest.MapFile{Data: []byte(`{{define "content"}}x{{end}}{{define "bloc_energie"}}y{{end}}`)}
	defer func() {
		if recover() == nil {
			t.Error("no panic on a page redefining a shared block")
		}
	}()
	loadTemplatesFS(fsys)
}

func hookEnv(t *testing.T) (ajaxResp, *testEnv) {
	e := newEnvWith(t, "../../assets", "../content/testdata/mini", nil, nil, WithRNG(minRNG{}))
	return e.act(t, e.player(t), "ramasser_des_feuilles"), e
}

func withHooks(t *testing.T) {
	old := actionHooks
	t.Cleanup(func() { actionHooks = old })
	actionHooks = map[string][]actionHook{}
}

func TestActionHookCalled(t *testing.T) {
	withHooks(t)
	base, _ := hookEnv(t)
	if base.Err() {
		t.Fatalf("base action failed: %q", base.Text())
	}
	var order []string
	registerActionHook("ramasser_des_feuilles", func(s *server, r *http.Request, uid int64, st *game.State, res *game.Result) []template.HTML {
		order = append(order, "id1")
		if uid == 0 || st == nil || res == nil {
			t.Errorf("hook args: %d %v %v", uid, st, res)
		}
		return []template.HTML{`<p id="hook-bloc">HOOK</p>`}
	})
	registerActionHook("ramasser_des_feuilles", func(*server, *http.Request, int64, *game.State, *game.Result) []template.HTML {
		order = append(order, "id2")
		return nil
	})
	registerActionHook("*", func(*server, *http.Request, int64, *game.State, *game.Result) []template.HTML {
		order = append(order, "star")
		return nil
	})
	got, _ := hookEnv(t)
	if strings.Join(order, ",") != "star,id1,id2" {
		t.Fatalf("hook order %v", order)
	}
	if len(got.Blocks) != len(base.Blocks) {
		t.Errorf("blocks %d, want %d", len(got.Blocks), len(base.Blocks))
	}
	if !strings.Contains(got.Blocks[2], "hook-bloc") || strings.Contains(base.Blocks[2], "hook-bloc") {
		t.Errorf("result block: %q", got.Blocks[2])
	}
}

// A hook runs before the answer is built: it can replace the messages of the result.
func TestActionHookReplacesMessage(t *testing.T) {
	withHooks(t)
	registerActionHook("ramasser_des_feuilles", func(_ *server, _ *http.Request, _ int64, _ *game.State, res *game.Result) []template.HTML {
		res.Messages = []string{"Message du hook."}
		return nil
	})
	got, _ := hookEnv(t)
	if !strings.Contains(got.Text(), "Message du hook.") {
		t.Errorf("result: %q", got.Text())
	}
}

func TestActionHookPanicIsContained(t *testing.T) {
	withHooks(t)
	registerActionHook("*", func(*server, *http.Request, int64, *game.State, *game.Result) []template.HTML { panic("boum") })
	registerActionHook("ramasser_des_feuilles", func(*server, *http.Request, int64, *game.State, *game.Result) []template.HTML {
		return []template.HTML{"<i id=\"apres\"></i>"}
	})
	got, _ := hookEnv(t)
	if got.Code != 200 || !strings.Contains(got.Blocks[2], `id="apres"`) {
		t.Errorf("status %d, block %q", got.Code, got.Blocks[2])
	}
}
