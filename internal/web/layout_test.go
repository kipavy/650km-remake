package web

import (
	"bytes"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"km650/internal/game"
)

const captureDir = "../../sources/retro/2026-11-28-jeu/"

// capturedJouer is the retro jouer.html as captured (ISO-8859-15; the menus are ASCII-safe for the regexps below).
func capturedJouer(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(captureDir + "pages/jeu/jouer.html")
	if err != nil {
		t.Fatal(err)
	}
	rs := make([]rune, len(b)) // ISO-8859-15 to UTF-8; only the Latin-1 letters of the menus matter here
	for i, c := range b {
		rs[i] = rune(c)
	}
	return string(rs)
}

var (
	cssRe = regexp.MustCompile(`<link[^>]+href="([^"]+\.css[^"]*)"`)
	jsRe  = regexp.MustCompile(`<script[^>]+src="([^"]+\.js[^"]*)"`)
	// the origin of an absolute URL is dropped: only the path and ?v= count
	originRe = regexp.MustCompile(`^https?://[^/]+`)
)

// assetRefs lists the stylesheets and scripts of a page, without origin, in document order.
func assetRefs(page string) []string {
	var refs []string
	for _, re := range []*regexp.Regexp{cssRe, jsRe} {
		for _, m := range re.FindAllStringSubmatch(page, -1) {
			refs = append(refs, originRe.ReplaceAllString(m[1], ""))
		}
	}
	return refs
}

func TestLayoutLoadsOriginalAssets(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	page := e.get(t, c, "/jeu/jouer.html")
	have := assetRefs(page)
	for _, want := range []string{
		"/media/7/css/carac/carac.css?v=1",
		"/media/7/css/nourrir/nourrir.css?v=1",
		"/media/7/css/deplacement/deplacement.css?v=1",
		"/media/7/css/carte/carte.css?v=2",
		"/media/7/css/equipement/equipement.css?v=1",
		"/javascript/mootools.js",
		"/javascript/ajax.js?v=3",
		"/javascript/divers.js?v=1",
	} {
		found := false
		for _, h := range have {
			found = found || h == want
		}
		if !found {
			t.Errorf("jouer.html does not reference %s (has %v)", want, have)
		}
	}
	for _, ref := range have {
		path, _, _ := strings.Cut(ref, "?")
		if rec := e.do(t, "GET", path, nil); rec.Code != 200 {
			t.Errorf("%s: status %d", ref, rec.Code)
		}
	}
	// every asset the capture loads is served byte for byte, whatever the page
	for _, ref := range assetRefs(capturedJouer(t)) {
		path, q, _ := strings.Cut(ref, "?")
		if !strings.HasPrefix(path, "/media/7/css/") && !strings.HasPrefix(path, "/javascript/") || strings.HasSuffix(path, "/style.css") {
			continue
		}
		name := captureDir + "assets" + path
		if q != "" {
			name += "__" + q
		}
		want, err := os.ReadFile(name)
		if err != nil {
			t.Errorf("capture of %s: %v", ref, err)
			continue
		}
		if got := e.do(t, "GET", path, nil).Body.Bytes(); !bytes.Equal(got, want) {
			t.Errorf("%s differs from the capture", path)
		}
	}
}

var (
	extrasRe = regexp.MustCompile(`<li><a href="([^"]+)"[^>]*>(.*?)</a></li>`)
	tagRe    = regexp.MustCompile(`<[^>]*>`)
	// id, href, second argument of affiche() (the tooltip) and content of the <a>
	iconRe = regexp.MustCompile(`<li><a id="(a[a-z_]+)"[^>]*?href="([^"]+)"[^>]*onMouseOver="affiche\('',\s*'((?:[^'\\]|\\.)*)'\)"[^>]*>(.*?)</a></li>`)
)

type menuLink struct{ href, label string }

// section returns the part of page between two markers.
func section(t *testing.T, page, from, to string) string {
	t.Helper()
	i := strings.Index(page, from)
	if i < 0 {
		t.Fatalf("%q not found", from)
	}
	j := strings.Index(page[i:], to)
	if j < 0 {
		t.Fatalf("%q not found after %q", to, from)
	}
	return page[i : i+j]
}

func extras(t *testing.T, page string) []menuLink {
	var out []menuLink
	for _, m := range extrasRe.FindAllStringSubmatch(section(t, page, `<ul id="menu-extras">`, `</ul>`), -1) {
		label := strings.TrimSpace(tagRe.ReplaceAllString(m[2], ""))
		label = strings.TrimSpace(strings.TrimSuffix(label, "(1)")) // retro: pending friend requests, not a label
		out = append(out, menuLink{m[1], label})
	}
	return out
}

func icons(t *testing.T, page string) []menuLink {
	var out []menuLink
	for _, m := range iconRe.FindAllStringSubmatch(section(t, page, `<ul id="menu-jeu">`, `</ul>`), -1) {
		out = append(out, menuLink{m[2], m[1] + " | " + m[3] + " | " + m[4]})
	}
	return out
}

func TestMenusMatchCapture(t *testing.T) {
	cap := capturedJouer(t)
	wantExtras, wantIcons := extras(t, cap), icons(t, cap)
	if len(wantExtras) != 7 || len(wantIcons) != 11 {
		t.Fatalf("capture parsed as %d extras, %d icons: %v %v", len(wantExtras), len(wantIcons), wantExtras, wantIcons)
	}
	e := newEnv(t, "../../assets")
	c := e.player(t)
	page := e.get(t, c, "/jeu/jouer.html")
	if got := extras(t, page); !equalLinks(got, wantExtras) {
		t.Errorf("menu-extras\n got  %v\n want %v", got, wantExtras)
	}
	if got := icons(t, page); !equalLinks(got, wantIcons) {
		t.Errorf("menu-jeu\n got  %v\n want %v", got, wantIcons)
	}
	if strings.Contains(page, "adevotion") {
		t.Error("the Dévotion tab is hidden in the retro")
	}
	for _, id := range []string{`id="mma2"`, `id="mma6" href="/jeu/options.html"`, `id="mma7" href="/jeu/profil.html"`, `id="mma8" href="/j_acegi_logout"`} {
		if !strings.Contains(page, id) {
			t.Errorf("main-menu-div lacks %s", id)
		}
	}
	// jouer.html has no active tab; the other pages mark theirs
	if strings.Contains(section(t, page, `<ul id="menu-jeu">`, `</ul>`), `class="active"`) {
		t.Error("jouer.html: an icon is active")
	}
	// every page of menuIcons marks its icon; those still redirected (tasks 5 and 6) are covered by TestPageRedirects
	for path, id := range menuIcons {
		rec := e.do(t, "GET", path, nil, c)
		if rec.Code == http.StatusFound {
			continue
		}
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), `id="`+id+`" class="active"`) {
			t.Errorf("%s: status %d, %s is not active", path, rec.Code, id)
		}
	}
	// admins get one more link
	adm := e.get(t, e.admin(t), "/jeu/jouer.html")
	if got := extras(t, adm); len(got) != 8 || got[7].href != "/admin/" {
		t.Errorf("admin menu-extras: %v", got)
	}
}

func equalLinks(a, b []menuLink) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// The original ajax.js carries a comment signed by the publisher. Assets are kept byte for byte, as served by the
// retro (TestLayoutLoadsOriginalAssets), so only the pages the remake renders are checked here, not the assets.
func TestNoForbiddenRetroContent(t *testing.T) {
	forbidden := regexp.MustCompile(`(?i)patreon|stripe|€|nemopointisland|nemo point|dekronia|discord`)
	e := newEnv(t, "../../assets")
	c := e.player(t)
	var pages []string
	for _, p := range jeuPages {
		if p == "admin" || p == "nouveau" || p == "bientot" || p == "coma" {
			continue // /admin/ is checked below; the others are templates, not URLs
		}
		pages = append(pages, "/jeu/"+p+".html")
	}
	for _, p := range bientotPages {
		pages = append(pages, "/jeu/"+p+".html")
	}
	for _, p := range pages {
		if m := forbidden.FindString(e.get(t, c, p)); m != "" {
			t.Errorf("%s contains %q", p, m)
		}
	}
	e.setState(t, func(s *game.State) { s.InComa, s.ComaUntil = true, e.clock.Add(time.Hour) })
	if m := forbidden.FindString(e.get(t, c, "/jeu/coma.html")); m != "" {
		t.Errorf("coma.html contains %q", m)
	}
	if m := forbidden.FindString(e.get(t, e.admin(t), "/admin/")); m != "" {
		t.Errorf("/admin/ contains %q", m)
	}
}

func TestPageRedirects(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	want := map[string]string{
		"/jeu/artefacts.html":    "/jeu/inventaire.html#artefacts",
		"/jeu/livres.html":       "/jeu/inventaire.html#livres",
		"/jeu/equipement.html":   "/jeu/inventaire.html#equipements",
		"/jeu/bidouilles.html":   "/jeu/inventaire.html#bidouilles",
		"/jeu/outils.html":       "/jeu/inventaire.html#outils",
		"/jeu/objets_quete.html": "/jeu/inventaire.html#objets-quete",
	}
	for path, to := range want {
		rec := e.do(t, "GET", path, nil, c)
		if rec.Code != http.StatusFound || rec.Header().Get("Location") != to {
			t.Errorf("%s: status %d, Location %q, want 302 %q", path, rec.Code, rec.Header().Get("Location"), to)
		}
	}
	for _, p := range bientotPages {
		if rec := e.do(t, "GET", "/jeu/"+p+".html", nil, c); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Bientôt") {
			t.Errorf("%s: status %d, no placeholder", p, rec.Code)
		}
	}
	if rec := e.do(t, "GET", "/jeu/artefacts.html", nil); rec.Code != http.StatusFound || rec.Header().Get("Location") == want["/jeu/artefacts.html"] {
		t.Errorf("anonymous: status %d, Location %q", rec.Code, rec.Header().Get("Location"))
	}
}
