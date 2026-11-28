package web

// Plan 4c owns this file: the devotions page of the Réveil des Anciens (« Dévotions » link of #main-menu-div).

import (
	"net/http"

	"km650/internal/game"
)

type devotionAncient struct {
	Name, Speciality, Aptitude string
	Points                     int
	Allies, Enemies            []devotionOther
}

type devotionOther struct {
	Name   string
	Points int
}

type devotionsData struct {
	pageBase
	Ancients []devotionAncient
	Offering string // « Ancien de X : 10 Bois, ... », "" without an offering in progress
}

// devotions is GET /jeu/devotions.html: the circle of devotions (style.css #imageAncien, Cercle_des_Devotions.gif) with
// the points of each Ancient, then its allies and enemies (#detailBas .colorAmi / .colorEnnemi). The markup is a guess
// built on the rules of style.css: no capture shows the page.
func (s *server) devotions(w http.ResponseWriter, r *http.Request) {
	st, ok := s.loadState(w, r, nil)
	if !ok {
		return
	}
	d := devotionsData{pageBase: s.base(w, r, &st)}
	for _, rel := range game.Relations(&st, s.content) {
		a := devotionAncient{Name: rel.Ancient.Name, Speciality: rel.Ancient.Speciality,
			Aptitude: s.content.Aptitudes[rel.Ancient.Aptitude].Name, Points: rel.Points}
		for i, o := range rel.Allies {
			a.Allies = append(a.Allies, devotionOther{o.Name, rel.AllyPts[i]})
		}
		for i, o := range rel.Enemies {
			a.Enemies = append(a.Enemies, devotionOther{o.Name, rel.EnemyPts[i]})
		}
		d.Ancients = append(d.Ancients, a)
	}
	if o := st.Offering; o != nil {
		if a, ok := s.content.Ancients.Ancient(o.Ancient); ok {
			d.Offering = "Ancien de " + a.Name + " : " + game.NeedsText(s.content, o.Needs)
		}
	}
	s.render(w, "devotions", d)
}
