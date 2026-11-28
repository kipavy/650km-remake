package web

import (
	"net/http"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"km650/internal/content"
	"km650/internal/game"
	"km650/internal/store"
)

// The socle places three empty slots of plan 4 in the game layout; a sub-plan fills them by defining its fragment.
func TestMondeSlots(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	for _, p := range []string{"/jeu/jouer.html", "/jeu/objectifs.html"} {
		body := e.do(t, "GET", p, nil, c).Body.String()
		for _, mark := range []string{"ZZBANDEAU", "ZZRUINE", "ZZMENU"} {
			if strings.Contains(body, mark) {
				t.Errorf("%s: %s without a sub-plan", p, mark)
			}
		}
	}

	fsys := embeddedCopy(t)
	fsys["templates/bloc_monde_bandeau.tmpl"] = &fstest.MapFile{Data: []byte(`{{define "bloc_monde_bandeau"}}ZZBANDEAU{{end}}`)}
	fsys["templates/bloc_monde_ruine_deplacement.tmpl"] = &fstest.MapFile{Data: []byte(`{{define "bloc_monde_ruine_deplacement"}}ZZRUINE{{end}}`)}
	fsys["templates/bloc_monde_menu.tmpl"] = &fstest.MapFile{Data: []byte(`{{define "bloc_monde_menu"}}ZZMENU{{end}}`)}
	e.h.(*server).pages = loadTemplatesFS(fsys)
	body := e.do(t, "GET", "/jeu/jouer.html", nil, c).Body.String()
	order := []string{`id="main-menu-div"`, "ZZMENU", `id="maincol"`, "ZZBANDEAU", `id="environnement"`, `id="deplacement"`, "ZZRUINE", `id="deplacement-fleche"`}
	at := 0
	for _, s := range order {
		i := strings.Index(body[at:], s)
		if i < 0 {
			t.Fatalf("jouer.html: %q missing or out of order (%v)", s, order)
		}
		at += i
	}
	body = e.do(t, "GET", "/jeu/objectifs.html", nil, c).Body.String()
	if !strings.Contains(body, "ZZBANDEAU") || !strings.Contains(body, "ZZMENU") || strings.Contains(body, "ZZRUINE") {
		t.Error("objectifs.html: the banner and the menu are on every game page, the ruin arrows only on jouer.html")
	}
}

// The server reads the world overrides of the store at each request (cfg.World.OverridesAt).
func TestWorldOverridesFromStore(t *testing.T) {
	e := newEnv(t, "../../assets")
	srv := e.h.(*server)
	if srv.cfg.World.OverridesAt == nil {
		t.Fatal("OverridesAt not set")
	}
	tue := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	if game.WorldAt(srv.content, srv.cfg, tue).RuinsOpen {
		t.Fatal("ruins open on a Tuesday")
	}
	if _, err := e.st.PutWorldOverride(store.WorldOverride{Kind: store.OverrideRuins, Open: true, From: tue, Until: tue.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if !game.WorldAt(srv.content, srv.cfg, tue).RuinsOpen || game.WorldAt(srv.content, srv.cfg, tue.Add(time.Hour)).RuinsOpen {
		t.Error("store override not applied in its window only")
	}
}

// The aptitudes of the Ancients are listed only once the player has some.
func TestAncientAptitudesHidden(t *testing.T) {
	edit := func(c *content.Content) {
		c.Aptitudes["symbiose"] = content.Aptitude{ID: "symbiose", Name: "Symbiose ancienne", Max: 30, Ancient: true, Source: "wiki"}
	}
	e := newEnvWith(t, "../../assets", "../content/testdata/mini", nil, edit)
	c := e.player(t)
	if body := e.do(t, "GET", "/jeu/aptitudes.html", nil, c).Body.String(); strings.Contains(body, "Symbiose ancienne") {
		t.Error("ancient aptitude listed at 0")
	}
	e.setState(t, func(s *game.State) { s.Aptitudes["symbiose"] = 1 })
	rec := e.do(t, "GET", "/jeu/aptitudes.html", nil, c)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Symbiose ancienne") {
		t.Error("ancient aptitude hidden at 1")
	}
}
