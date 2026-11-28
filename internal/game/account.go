package game

import (
	"encoding/json"

	"km650/internal/content"
)

// RepairAccount is the « correcteur de compte » of profil.html ([C]profil.html:336-340: « objectif de ressources en
// négatif, stocks de ressources non valide »): it drops the stocks that are not positive, brings the gauges back into
// [0, 100], then applies Repair. It reports whether the state changed.
func RepairAccount(s *State, c *content.Content) bool {
	before, _ := json.Marshal(s)
	for id, q := range s.Inventory {
		if q <= 0 {
			delete(s.Inventory, id)
		}
	}
	for v, n := range s.Vitals {
		s.Vitals[v] = min(max(n, 0), 100)
	}
	Repair(s, c)
	after, _ := json.Marshal(s)
	return string(before) != string(after)
}
