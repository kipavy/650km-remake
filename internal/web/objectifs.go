package web

import (
	"fmt"
	"net/http"
	"strings"

	"km650/internal/content"
	"km650/internal/game"
)

// objectifs.html lists every objective of the level with its state, after the captures
// sources/retro/2026-11-28-details/pages/jeu/objectifs.html:268-372 (level 0) and joueur/pages crawl-jeu_objectifs.html (level 1).
// The texts are the retro's for resources, the camp and constructions; the other kinds (equipment, kill, adventure
// points, gauge) have no capture and their wording is a guess. jouer.html keeps the short « Objectifs restants » block.

type objectifCard struct {
	Image, Name string
	Class       string // objectif-atteint / objectif-non-atteint
	Verb, Qty   string // « Posséder », « 50 »
	Unit        string // « unités de » (resources)
	Hint        string
	Done        bool
	MissingQty  string // « 50 unité(s) » when something is missing
	MissingTail string // « de feuille pour remplir cet objectif. »
	Guess       bool
}

type objectifsData struct {
	pageBase
	LevelShown int
	Cards      []objectifCard
	CanLevelUp bool
	LastLevel  bool
}

func (s *server) objectifCard(p game.ObjectiveProgress) objectifCard {
	o := p.Objective
	need := max(o.Count, 1)
	name := strings.ToLower(s.name(o.Target))
	c := objectifCard{Image: s.image(o.Target), Name: name, Class: "objectif-non-atteint", Done: p.Done, Qty: fmt.Sprint(need), Verb: "Posséder"}
	if p.Done {
		c.Class = "objectif-atteint"
	}
	missing := max(need-p.Have, 0)
	switch o.Kind {
	case "own_camp":
		c.Name, c.Image = "campement", campObjectiveImage
		c.Hint = "Vous pouvez installer votre campement où cela vous semble judicieux."
	case "own_resource":
		c.Unit = "unités de"
		c.Hint = "Certaines compétences et artefacts peuvent vous aider à ramasser cette ressource."
		c.MissingQty, c.MissingTail = fmt.Sprintf("%d unité(s)", missing), " de "+name+" pour remplir cet objectif."
	case "own_item":
		if s.content.Items[o.Target].Category == "camp" {
			c.Hint = "Vous pouvez construire cet élément dans votre campement."
		} else if s.content.Items[o.Target].Category == "book" {
			c.Hint, c.Guess = "Les livres se trouvent sur l'île.", true // guess: the retro does not say where
		} else {
			c.Hint, c.Guess = "Vous pouvez fabriquer cet objet.", true
		}
	case "equipped":
		c.Verb, c.Guess = "Équiper", true
	case "kill":
		c.Verb, c.Guess = "Tuer", true
		c.MissingQty, c.MissingTail = fmt.Sprint(missing), " "+name+" pour remplir cet objectif."
	case "ap":
		c.Verb, c.Name, c.Guess = "Gagner", "points d'aventure", true
		c.MissingQty, c.MissingTail = fmt.Sprint(missing), " points d'aventure pour remplir cet objectif."
	case "vital":
		vn, img := vitalName(content.Vital(o.Target))
		c.Verb, c.Qty, c.Name, c.Image, c.Guess = "Atteindre", fmt.Sprintf("%d %% de", need), strings.ToLower(vn), img, true
		c.MissingQty, c.MissingTail = fmt.Sprintf("%d %%", missing), " de "+strings.ToLower(vn)+" pour remplir cet objectif."
	}
	return c
}

func (s *server) objectifs(w http.ResponseWriter, r *http.Request) {
	st, ok := s.loadState(w, r, nil)
	if !ok {
		return
	}
	d := objectifsData{pageBase: s.base(w, r, &st), LevelShown: max(st.Level-1, 0)}
	allDone := true
	for _, p := range game.Progress(&st, s.content) {
		allDone = allDone && p.Done
		d.Cards = append(d.Cards, s.objectifCard(p))
	}
	allDone = allDone && len(d.Cards) > 0
	d.CanLevelUp = allDone && game.HasLevel(s.content, st.Level+1)
	d.LastLevel = len(d.Cards) == 0 || !game.HasLevel(s.content, st.Level+1)
	s.render(w, "objectifs", d)
}
