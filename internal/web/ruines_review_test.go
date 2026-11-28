package web

import (
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"
)

// ajaxIDs are the ids ajax.js (original asset, byte for byte) reads with $('...'): each one must exist in jouer.html,
// or the script stops on a TypeError.
func ajaxIDs(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile("../../assets/javascript/ajax.js")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	var out []string
	for _, m := range regexp.MustCompile(`\$\('([^']+)'\)`).FindAllStringSubmatch(string(b), -1) {
		if !seen[m[1]] {
			seen[m[1]] = true
			out = append(out, m[1])
		}
	}
	if len(out) < 15 {
		t.Fatalf("ids of ajax.js: %v", out)
	}
	return out
}

func hasID(page, id string) bool { return strings.Contains(page, `id="`+id+`"`) }

// Every id filled by ajax.js is in jouer.html, outside and inside the ruins, once; the AJAX answer of a room action
// fills #manger with #manger-ruine.
func TestJouerHasAjaxIDsInAndOutOfRuins(t *testing.T) {
	e, c := ruinEnv(t)
	ids := ajaxIDs(t)
	check := func(where, page string) {
		for _, id := range ids {
			if n := strings.Count(page, `id="`+id+`"`); n != 1 {
				t.Errorf("%s: id %q found %d times", where, id, n)
			}
		}
	}
	check("outside", e.get(t, c, "/jeu/jouer.html"))
	e.ajaxID(t, c, "3998")
	if e.state(t).Ruin == nil {
		t.Fatal("not in the ruins")
	}
	page := e.get(t, c, "/jeu/jouer.html")
	check("in the ruins", page)
	if !regexp.MustCompile(`<div id="manger"[^>]*>\s*<div id="manger-ruine">`).MatchString(page) {
		t.Error("#manger-ruine is not inside #manger")
	}
	// The AJAX answer: block 14 is the content of #manger, i.e. #manger-ruine.
	r := e.ajaxID(t, c, "3999999") // unknown id: refused, the blocks show the current state
	if len(r.Blocks) != 18 || !hasID(r.Blocks[14], "manger-ruine") {
		t.Errorf("AJAX answer in the ruins: %d blocks, #manger block %q", len(r.Blocks), r.Blocks[min(14, len(r.Blocks)-1)])
	}
}

// ajax.js binds only #deplacement-fleche a: in the ruins, jouer.html loads ruines.js (ours, guess), which binds the
// arrows of #deplacement-fleche-ruine after ajax.js; outside it does not.
func TestRuinArrowsBound(t *testing.T) {
	e, c := ruinEnv(t)
	const tag = `<script type="text/javascript" src="/javascript/ruines.js?v=1"></script>`
	if strings.Contains(e.get(t, c, "/jeu/jouer.html"), "ruines.js") {
		t.Error("ruines.js loaded outside the ruins")
	}
	e.ajaxID(t, c, "3998")
	page := e.get(t, c, "/jeu/jouer.html")
	i, j := strings.Index(page, `src="/javascript/ajax.js`), strings.Index(page, tag)
	if j < 0 || i < 0 || j < i {
		t.Fatalf("ruines.js not loaded after ajax.js (%d, %d)", i, j)
	}
	rec := e.do(t, "GET", "/javascript/ruines.js", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "ajax_action('#deplacement-fleche-ruine a')") {
		t.Errorf("ruines.js: %d %q", rec.Code, rec.Body.String())
	}
}

// After a move in the ruins the page reloads: the arrows are those of the new cell.
func TestRuinMoveReloadsArrows(t *testing.T) {
	e, c := ruinEnv(t)
	e.ajaxID(t, c, "3998")
	r := e.ajaxID(t, c, "37")
	if r.Raw != "\n1\n###RAWR###\ntrue\n" || e.state(t).Ruin.Cell != "A2" {
		t.Fatalf("move: %q at %s", r.Raw, e.state(t).Ruin.Cell)
	}
	page := e.get(t, c, "/jeu/jouer.html")
	if hasID(page, "d37") { // A2 has no centre exit
		t.Error("the arrow of A1 is still a link on A2")
	}
}
