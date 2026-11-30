package web

import (
	"net/http"
	"time"

	"km650/internal/content"
	"km650/internal/game"
)

// combatData is GET /jeu/combat.html, the fight sheet the retro shows after « Chasser » (ajax.js: first block 11).
// Source: joueur/pages 2026-11-29T23-26-02-004Z-combat (victoire) and 2026-11-29T23-27-06-228Z-combat (fuite).
type combatData struct {
	pageBase
	Attack, Defense int
	Slots           map[string]*slotView // by retro slot name (retroEquipSlots), after the fight
	Combat          *combatView
	Sante           int    // health after the fight
	ComaDelay       string // « Vous allez être ramené à votre campement dans un délai de <b>1 heure</b> »
}

// Slot is the box of the retro slot name (combat.tmpl, as equipement.tmpl).
func (d combatData) Slot(name string) eqCell { return eqCell{Name: name, View: d.Slots[name]} }

// combat shows the fight sheet kept in the flash by the action. Without one (reload, direct visit) it goes back to the
// game, so a sheet is shown once.
func (s *server) combat(w http.ResponseWriter, r *http.Request) {
	f := takeFlash(w, r)
	st, ok := s.loadState(w, r, nil)
	if !ok {
		return
	}
	if f == nil || f.Combat == nil || st.InComa != (f.Combat.Outcome == game.OutcomeComa) {
		http.Redirect(w, r, "/jeu/jouer.html", http.StatusFound) // jouer.html goes on to coma.html during a coma
		return
	}
	d := combatData{pageBase: s.base(w, r, &st), Combat: s.combatView(f.Combat), ComaDelay: "1 heure"}
	if dur := time.Duration(float64(s.cfg.ComaDuration) / max(s.cfg.TimeMultiplier, 1)); dur != time.Hour {
		d.ComaDelay = frenchDuration(dur)
	}
	d.Attack, d.Defense = game.Attack(&st, s.content), game.Defense(&st, s.content)
	d.Sante = st.Vitals[content.Sante]
	d.Slots = map[string]*slotView{}
	for slot, id := range st.Equipped {
		if name, ok := retroEquipSlots[slot]; ok && id != "" {
			v := s.equippedView(&st, slot, id)
			d.Slots[name] = &v
		}
	}
	s.render(w, "combat", d)
}
