package web

import (
	"strings"
	"testing"
)

// Every game page opens in the modern interface once it is chosen, and the original one comes back when it is not.
func TestModernInterface(t *testing.T) {
	e := newEnv(t, "../../assets")
	c, uid := e.robinson(t)
	const mark = `class="m-corps"`
	if strings.Contains(e.get(t, c, "/jeu/jouer.html"), mark) {
		t.Fatal("modern interface by default")
	}
	e.sameSite(t, c, "/jeu/options.html?action=moderne")
	if o, err := e.st.Options(uid); err != nil || !o.Modern {
		t.Fatalf("options: %+v %v", o, err)
	}
	for _, p := range []string{"jouer", "carte", "campement", "objectifs", "aptitudes", "presence", "inventaire", "fabrication", "equipement",
		"livres", "artefacts", "bidouilles", "outils", "objets_quete", "amis", "chat", "messagerie", "trocs", "parrainage", "extras",
		"boutique", "haka", "devotions", "goodies", "accueil", "options", "profil"} {
		body := e.get(t, c, "/jeu/"+p+".html")
		if !strings.Contains(body, mark) || !strings.Contains(body, "</html>") || strings.Contains(body, `id="maincol"`) {
			t.Errorf("%s: not in the modern layout", p)
		}
	}
	body := e.get(t, c, "/jeu/jouer.html")
	for _, want := range []string{"m-voisins", "Que faire ici ?", "Dernière action", "Se nourrir", `name="_csrf"`, `data-act="37"`} {
		if !strings.Contains(body, want) {
			t.Errorf("jouer lacks %q", want)
		}
	}
	e.sameSite(t, c, "/jeu/options.html?action=moderne")
	if strings.Contains(e.get(t, c, "/jeu/jouer.html"), mark) {
		t.Error("the original interface did not come back")
	}
}

// Both interfaces offer the same recipes, with the same ids.
func TestModernSameRecipes(t *testing.T) {
	e := newEnv(t, "../../assets")
	c, uid := e.robinson(t)
	ids := func(body string) map[string]bool {
		out := map[string]bool{}
		for _, part := range strings.Split(body, `name="fabricable" value="`)[1:] {
			out[part[:strings.IndexByte(part, '"')]] = true
		}
		return out
	}
	old := map[string]bool{}
	for _, id := range []string{"7", "11", "12", "13", "15", "16"} {
		for k := range ids(e.get(t, c, "/jeu/fabrication.html?id="+id)) {
			old[k] = true
		}
	}
	e.st.ToggleOption(uid, "moderne")
	got := ids(e.get(t, c, "/jeu/fabrication.html"))
	if len(got) != len(old) {
		t.Errorf("%d recipes, the original pages have %d", len(got), len(old))
	}
	for k := range old {
		if !got[k] {
			t.Errorf("recipe %s missing", k)
		}
	}
}
