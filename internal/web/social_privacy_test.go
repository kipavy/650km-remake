package web

import (
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// socialPages are the pages of the social plan, opened by a test player.
var socialPages = []string{"/jeu/amis.html", "/jeu/amis.html?nb=0", "/jeu/liste_noire.html", "/jeu/trouver_ami.html",
	"/jeu/messagerie.html", "/jeu/messagerie.html?id=1", "/jeu/ecrire_message.html", "/jeu/trocs.html", "/jeu/profil.html",
	"/jeu/options.html", "/jeu/reparer_compte.html", "/jeu/goodies.html"}

// renderSocialPages returns the body of each social page for Robinson.
func renderSocialPages(t *testing.T) map[string]string {
	t.Helper()
	e := newEnv(t, "../../assets")
	c := e.player(t)
	out := map[string]string{}
	for _, p := range socialPages {
		rec := e.ajaxGet(t, c, p, sameOrigin)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d", p, rec.Code)
		}
		out[p] = rec.Body.String()
	}
	return out
}

// capturedIdentity reads, at test time, the login, the numeric id and the e-mail of the account of the capture
// (profil.html, and the id of Desinscrire() in options.html), so that they are never written in the repository.
func capturedIdentity(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile("../../sources/retro/2026-11-28-coma/pages/jeu/profil.html")
	if err != nil {
		t.Skip("capture absent")
	}
	page := decodeLatin9(string(b))
	var vals []string
	if m := regexp.MustCompile(`<td><b>([^<]+)</b> \(ID: (\d+)\)</td>`).FindStringSubmatch(page); m != nil {
		vals = append(vals, m[1], m[2])
	}
	if m := regexp.MustCompile(`name="joueur\.email" value="([^"]+)"`).FindStringSubmatch(page); m != nil {
		vals = append(vals, m[1])
	}
	opts, _ := filepath.Glob("../../sources/retro/*/pages/jeu/options.html")
	for _, f := range opts {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if m := regexp.MustCompile(`action=desinscription&id=(\d+)`).FindStringSubmatch(string(b)); m != nil {
			vals = append(vals, m[1])
		}
	}
	if len(vals) < 3 {
		t.Fatalf("the identity of the capture was not found (%d values): the patterns of this test are out of date", len(vals))
	}
	seen := map[string]bool{}
	var out []string
	for _, v := range vals {
		if v = strings.TrimSpace(v); v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

// leak reports the first value of vals found in text: case-insensitive, and as a whole number for the ids.
func leak(text string, vals []string) (string, bool) {
	low := strings.ToLower(text)
	for _, v := range vals {
		if regexp.MustCompile(`^\d+$`).MatchString(v) {
			if regexp.MustCompile(`(^|\D)` + v + `(\D|$)`).MatchString(text) {
				return v, true
			}
			continue
		}
		if strings.Contains(low, strings.ToLower(v)) {
			return v, true
		}
	}
	return "", false
}

func TestNoCapturedIdentity(t *testing.T) {
	vals := capturedIdentity(t)
	var roots []string
	roots = append(roots, "templates", "../../data")
	filepath.WalkDir("..", func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() && d.Name() == "testdata" {
			roots = append(roots, p)
		}
		return nil
	})
	for _, root := range roots {
		filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			if _, ok := leak(string(b), vals); ok {
				t.Errorf("%s contains an identity of the capture", p) // the value itself is never printed
			}
			return nil
		})
	}
	for p, body := range renderSocialPages(t) {
		if _, ok := leak(body, vals); ok {
			t.Errorf("%s contains an identity of the capture", p)
		}
	}
}

func TestSocialPagesNoForbiddenContent(t *testing.T) {
	forbidden := regexp.MustCompile(`(?i)patreon|stripe|€|nemopointisland|nemo point|dekronia|discord`)
	for p, body := range renderSocialPages(t) {
		if m := forbidden.FindString(body); m != "" {
			t.Errorf("%s contains %q", p, m)
		}
	}
}

func TestSocialPagesUTF8(t *testing.T) {
	for p, body := range renderSocialPages(t) {
		for _, bad := range []string{"Ã©", "Ã¨", "�"} {
			if strings.Contains(body, bad) {
				t.Errorf("%s contains %q", p, bad)
			}
		}
	}
}

func TestGoodiesWallpapers(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	body := e.get(t, c, "/jeu/goodies.html")
	if n := strings.Count(body, `<div class="wallpaper">`); n != 4 {
		t.Errorf("%d .wallpaper", n)
	}
	if !strings.Contains(body, `<div id="wallpapers">`) || !strings.Contains(body, "Fonds d'écran") || !strings.Contains(body, "function changeWallpaper(couleur)") {
		t.Error("markup of the capture")
	}
	refs := regexp.MustCompile(`(?:href|src)="(/media/7/images/wallpapers/[^"]+\.jpg)"`).FindAllStringSubmatch(body, -1)
	if len(refs) != 4*6 {
		t.Errorf("%d wallpaper links", len(refs))
	}
	for _, m := range refs {
		if rec := e.do(t, "GET", m[1], nil); rec.Code != http.StatusOK {
			t.Errorf("%s: %d", m[1], rec.Code)
		}
	}
	if !strings.Contains(body, `id="miniABlanc"`) {
		t.Error("no link to the captured white wallpaper")
	}
	for _, id := range []string{"miniABleu", "miniAJaune", "miniANoir", "miniARouge", "miniAVert"} {
		if strings.Contains(body, id) {
			t.Errorf("link %s to a colour that is not captured", id)
		}
	}
	if strings.Contains(body, "nemopointisland") {
		t.Error("absolute URL of the retro")
	}
}
