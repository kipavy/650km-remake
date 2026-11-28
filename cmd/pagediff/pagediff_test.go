package main

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func mustSelectors(t *testing.T, ss ...string) []Selector {
	t.Helper()
	var out []Selector
	for _, s := range ss {
		sel, err := ParseSelector(s)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, sel)
	}
	return out
}

func norm(t *testing.T, page string, sels []Selector) []Element {
	t.Helper()
	els, err := Normalize(strings.NewReader(page), sels)
	if err != nil {
		t.Fatal(err)
	}
	return els
}

func TestStructureExcludesNPI(t *testing.T) {
	sels := mustSelectors(t, "li.patreon-badge", "#ile-npi")
	capture := `<html><body><div id="page"><ul id="menu-jeu"><li class="patreon-badge"><a id="soutenir" href="#">x</a></li><li><a id="aobjectifs"></a></li></ul>
		<div id="ile-npi"><p id="npi-texte">Soutenir</p></div></div></body></html>`
	ours := `<html><body><div id="page"><ul id="menu-jeu"><li><a id="aobjectifs"></a></li></ul></div></body></html>`
	d := Compare(norm(t, capture, sels), norm(t, ours, sels))
	if len(d.OnlyCapture)+len(d.OnlyOurs)+len(d.Classes)+len(d.OutOfOrder)+len(d.Children) != 0 || d.Score() != 1 {
		t.Errorf("excluded subtrees reported: %+v", d)
	}
}

func TestStructureDiffIDs(t *testing.T) {
	capture := `<div id="a" class="x y"></div><div id="b"></div><div id="c"></div><div id="d"></div>`
	ours := `<div id="a" class="y z"></div><div id="c"></div><div id="b"></div>`
	d := Compare(norm(t, capture, nil), norm(t, ours, nil))
	if !slices.Equal(d.OnlyCapture, []string{"d"}) || len(d.OnlyOurs) != 0 {
		t.Errorf("ids: %v / %v", d.OnlyCapture, d.OnlyOurs)
	}
	if len(d.Classes) != 1 || !strings.HasPrefix(d.Classes[0], "a :") {
		t.Errorf("classes %v", d.Classes)
	}
	if len(d.OutOfOrder) != 1 {
		t.Errorf("order %v", d.OutOfOrder)
	}
	if d.CommonIDs != 3 || d.CaptureIDs != 4 {
		t.Errorf("counts %d/%d", d.CommonIDs, d.CaptureIDs)
	}
}

func TestStructureMasksActionIDs(t *testing.T) {
	capture := `<div id="actions"><a id="26" href="#"></a><a id="d36" href="#"></a></div>`
	ours := `<div id="actions"><a id="1012" href="#"></a><a id="d36" href="#"></a></div>`
	d := Compare(norm(t, capture, nil), norm(t, ours, nil))
	if d.Score() != 1 || len(d.OnlyCapture)+len(d.OnlyOurs) != 0 {
		t.Errorf("%+v", d)
	}
}

func TestDecodeISO885915(t *testing.T) {
	got := DecodeISO885915([]byte{'d', 0xE9, 'j', 0xE0, ' ', 0xA4, ' ', 0x9C, 0xBD, 'u', 'f'})
	if got != "déjà € \u009cœuf" {
		t.Errorf("%q", got)
	}
	if strings.Contains(got, "Ã") {
		t.Error("double decoding")
	}
	if got := DecodeISO885915([]byte("déjà")); got != "déjà" {
		t.Errorf("UTF-8 input changed: %q", got)
	}
}

// jouerIDs are the ids of TestJouerMarkupMatchesCapture (internal/web/jouer_test.go, plan 3b).
var jouerIDs = []string{
	"jouer-top", "deplacer-stats-maladie", "deplacement", "deplacement-fleche",
	"d36", "d37", "d38", "d40", "deplacement-case", "d39", "d41", "d42", "d43",
	"deplacement-texte", "meteo",
	"stats-joueur", "info-joueur", "info-joueur-nom", "info-joueur-ile", "info-joueur-nom-ile",
	"stats-energie", "energie-texte", "icone-energie", "energie-barre", "energie",
	"etat-sante", "survivant-sante", "icone-sante", "survivant-faim", "icone-faim",
	"survivant-hygiene", "icone-hygiene", "survivant-soif", "icone-soif", "maladie",
	"inventaire-joueur", "inventaire-attaque", "inventaire-tete", "inventaire-defense", "inventaire-arme",
	"inventaire-torse", "inventaire-bouclier", "inventaire-main-droite", "inventaire-jambes",
	"inventaire-main-gauche", "inventaire-bottes",
	"jouer-bottom", "actions", "actions-environnement", "actions-objet",
	"resultat", "loading", "bloc-resultat-message",
	"jouer-middle", "objectifs", "manger", "seNourrir", "manger-icone", "manger-champs", "icone-coquillage",
	"icone-fruit", "icone-poisson", "icone-viande",
}

func runPagediff(t *testing.T) (string, []Result) {
	t.Helper()
	cfg, sels, err := loadConfig("pages.yaml")
	if err != nil {
		t.Fatal(err)
	}
	f, err := newFixture(filepath.Join(t.TempDir(), "p.db"), "../../data", "../../assets")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	res := comparePages(f, cfg, sels, "../..")
	return Report(cfg, res), res
}

func TestPagediffJouerMatches(t *testing.T) {
	_, res := runPagediff(t)
	var jouer *Result
	for i := range res {
		if res[i].Err != nil {
			t.Errorf("%s: %v", res[i].Page.Name, res[i].Err)
		}
		if res[i].Page.Name == "jouer" {
			jouer = &res[i]
		}
	}
	if jouer == nil {
		t.Fatal("no jouer page in pages.yaml")
	}
	for _, id := range jouerIDs {
		if slices.Contains(jouer.Diff.OnlyCapture, id) {
			t.Errorf("%s not common", id)
		}
	}
	if jouer.Diff.Score() != 1 {
		t.Errorf("jouer score %.2f, missing %v", jouer.Diff.Score(), jouer.Diff.OnlyCapture)
	}
}

var emailRe = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)

// TestPagediffNoPersonalData: the committed report holds neither the login of the captured account (read from the
// capture at test time, never written in the repository) nor any e-mail, nor the strings of testdata/forbidden.txt
// when that file exists (it stays out of the repository).
func TestPagediffNoPersonalData(t *testing.T) {
	report, err := os.ReadFile("../../docs/pagediff.md")
	if err != nil {
		t.Fatal(err)
	}
	var forbidden []string
	raw, err := os.ReadFile("../../sources/retro/2026-11-28-jeu/pages/jeu/jouer.html")
	if err != nil {
		t.Fatal(err)
	}
	if m := regexp.MustCompile(`id="info-joueur-nom">([^<]+)<`).FindSubmatch(raw); m != nil {
		forbidden = append(forbidden, strings.TrimSpace(DecodeISO885915(m[1])))
	} else {
		t.Fatal("login not found in the capture")
	}
	if b, err := os.ReadFile("testdata/forbidden.txt"); err == nil {
		sc := bufio.NewScanner(bytes.NewReader(b))
		for sc.Scan() {
			if s := strings.TrimSpace(sc.Text()); s != "" && !strings.HasPrefix(s, "#") {
				forbidden = append(forbidden, s)
			}
		}
	}
	for _, s := range forbidden {
		if bytes.Contains(report, []byte(s)) {
			t.Errorf("docs/pagediff.md contains a forbidden string (%d chars)", len(s))
		}
	}
	if m := emailRe.Find(report); m != nil {
		t.Error("docs/pagediff.md contains an e-mail address")
	}
	// and it is up to date
	got, _ := runPagediff(t)
	if got != string(report) {
		t.Error("docs/pagediff.md is stale: go run ./cmd/pagediff > docs/pagediff.md")
	}
}
