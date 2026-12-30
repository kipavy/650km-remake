package web

import (
	"fmt"
	"net/http"
	"strings"

	"km650/internal/content"
	"km650/internal/game"
)

// objectifs.html lists every objective of the level with its state, after the captures
// sources/retro/2026-11-28-details/pages/jeu/objectifs.html:268-372 (level 0), joueur/pages crawl-jeu_objectifs.html (level 1)
// and joueur/pages *-goto-jeu_objectifs.html (« niveau 2 » to « niveau 12 »). A card is a title, an optional hint and a
// state line. Kill objectives have no capture and their wording is a guess. jouer.html keeps the short
// « Objectifs restants » block.

type objectifCard struct {
	Image, Name string
	Class       string // objectif-atteint / objectif-non-atteint
	Verb, Qty   string // « Posséder », « 50 »
	Vital       bool   // « Atteindre <span>87% de sante</span>. », « Posséder <span>3 ami(s)</span>. »
	Unit        string // « unités de » (resources, counted items, adventure points)
	Equip       bool   // « Etre équipé d'un(e) <span>name</span>. »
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

const friendsObjectiveImage = "/media/7/images/amis.gif"

// Hints of the retro objectifs.html (joueur/pages captures).
const (
	hintResource = "Certaines compétences et artefacts peuvent vous aider à ramasser cette ressource."
	hintCamp     = "Vous pouvez construire cet élément dans votre campement."
	hintRecipe   = "Vous pouvez construire cet élément si vous possédez le livre adéquat." // collet tranchant
	hintBook     = "Les livres se trouvent au hasard de vos déplacements sur l'île."
	hintFriends  = "Vous pouvez trouver des amis en faisant un appel à l'aide sur les sites de crash."
	hintVital    = "L'entrainement à la survie n'est pas chose aisée."
	hintEquip    = "Vous pouvez trouver cet objet ou le fabriquer si vous possédez le livre adéquat."
)

func (s *server) objectifCard(p game.ObjectiveProgress) objectifCard {
	o := p.Objective
	need := max(o.Count, 1)
	name := strings.ToLower(s.name(o.Target))
	c := objectifCard{Image: s.image(o.Target), Name: name, Class: "objectif-non-atteint", Done: p.Done, Qty: fmt.Sprint(need), Verb: "Posséder"}
	if p.Done {
		c.Class = "objectif-atteint"
	}
	missing := max(need-p.Have, 0)
	units := func() {
		c.Unit = "unités de"
		c.MissingQty, c.MissingTail = fmt.Sprintf("%d unité(s)", missing), " de "+c.Name+" pour remplir cet objectif."
	}
	switch o.Kind {
	case "own_camp":
		c.Name, c.Image = "campement", campObjectiveImage
		c.Hint = "Vous pouvez installer votre campement où cela vous semble judicieux."
	case "own_resource":
		units()
		c.Hint = hintResource
	case "own_item":
		_, recipe := recipeOf(s.content, o.Target)
		switch cat := s.content.Items[o.Target].Category; {
		case need > 1:
			units() // « 10 unités de ficelle », « 5 unités de hameçon »: no hint
		case cat == "camp":
			c.Hint = hintCamp
		case cat == "book":
			c.Hint = hintBook
		case recipe:
			c.Hint = hintRecipe // seen for the collet tranchant only; guess for the other crafted items
			c.Guess = o.Target != "collet_tranchant"
		}
		// no recipe (lingette parfumée): no hint
	case "equipped":
		c.Equip, c.Hint = true, hintEquip // seen for fronde, canne à pêche, veste and pantalon en tissu
		if _, recipe := recipeOf(s.content, o.Target); !recipe {
			c.Guess = true
		}
	case "kill":
		c.Verb, c.Guess = "Tuer", true
		c.MissingQty, c.MissingTail = fmt.Sprint(missing), " "+name+" pour remplir cet objectif."
	case "ap":
		c.Name = "point d'aventure"
		units()
	case "vital":
		// retro, level 11 (joueur/pages 2026-12-13T12-17-22-016Z): « sante », « hygiene » without accents
		_, c.Image = vitalName(content.Vital(o.Target))
		c.Vital, c.Verb, c.Qty, c.Name, c.Hint = true, "Atteindre", fmt.Sprintf("%d%% de", need), o.Target, hintVital
		c.MissingQty = fmt.Sprintf("%d%% de %s", missing, o.Target)
	case "friends":
		// retro, level 7 (joueur/pages 2026-12-01T21-17-38-856Z); the line of a missing friend is not captured (guess)
		c.Vital, c.Name, c.Image, c.Hint = true, "ami(s)", friendsObjectiveImage, hintFriends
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
