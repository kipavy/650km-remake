package game

import (
	"fmt"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// Use advances the clocks and consumes n units of a usable item. A refusal leaves s untouched.
// A buff item that is already active is refused rather than extended; only an item that
// leaves the coma works during one.
func Use(s *State, c *content.Content, cfg config.Config, item string, n int, now time.Time) (Result, error) {
	w := clone(*s)
	Advance(&w, c, cfg, now)
	if Paused(&w) {
		return Result{}, refuse(PausedMessage)
	}
	res := Result{}
	if err := use(&w, c, cfg, item, n, now, &res); err != nil {
		return Result{}, err
	}
	pruneWear(&w)
	*s = w
	return res, nil
}

func use(s *State, c *content.Content, cfg config.Config, item string, n int, now time.Time, res *Result) error {
	it, ok := c.Items[item]
	switch {
	case !ok:
		return refuse("Objet inconnu.")
	case s.Inventory[item] <= 0:
		return refuse("Vous ne possédez pas cet objet.")
	case it.Use == nil:
		return refuse("Cet objet ne s'utilise pas.")
	case n < 1:
		return refuse("Quantité invalide.")
	case n > MaxCraft:
		return refuse("Quantité trop grande.")
	case n > s.Inventory[item]:
		return refuse("Vous n'en avez pas assez : %s.", it.Name)
	}
	u := it.Use
	if s.InComa && !u.LeaveComa {
		return refuse("Vous êtes dans le coma.")
	}
	if u.LeaveComa && !s.InComa {
		return refuse("Vous n'êtes pas dans le coma.")
	}
	if u.MaxEnergy > 0 {
		// The condition is checked seed by seed: after the first one the energy may be above the limit.
		if s.Vitals[content.Energie] > u.MaxEnergy {
			return refuse("%s n'a d'effet que si votre énergie est de %d %% ou moins.", it.Name, u.MaxEnergy)
		}
		if n > 1 {
			return refuse("Une seule graine à la fois : %s n'a d'effet que si votre énergie est de %d %% ou moins.", it.Name, u.MaxEnergy)
		}
	}
	hasBuff := u.Timed()
	if hasBuff {
		if n > 1 {
			return refuse("Un seul exemplaire à la fois.")
		}
		for _, b := range s.Buffs {
			if b.Item == item {
				return refuse("Cet objet est déjà actif.")
			}
		}
	}
	for apt, d := range u.Aptitude { // idols of the Ancients: refused rather than wasted at the maximum
		if a, ok := c.Aptitudes[apt]; !ok || s.Aptitudes[apt]+d*n > a.Max {
			return refuse("Cette aptitude ne peut pas dépasser %d.", a.Max)
		}
	}
	if u.Clover {
		if n > 1 {
			return refuse("Un seul exemplaire à la fois.")
		}
		if err := useClover(s, c); err != nil {
			return err
		}
		res.Messages = append(res.Messages, "Il vous faut 15 % de ressources en moins pour votre objectif en cours.")
	}
	if u.FireHours > 0 {
		switch {
		case n > 1:
			return refuse("Un seul exemplaire à la fois.")
		case !atCamp(s) || firepitLevel(s, c) == 0:
			return refuse("Il faut être à votre campement, avec un protège feu.")
		}
		feedFire(s, cfg, float64(u.FireHours), now)
	}
	if u.RepairClothes > 0 || u.RepairWeapon > 0 { // refused rather than wasted
		if n > 1 {
			return refuse("Un seul exemplaire à la fois.")
		}
		if !repairEquipment(s, c, u) {
			return refuse("Aucun équipement porté n'a besoin de réparation.")
		}
		res.Messages = append(res.Messages, "Votre équipement gagne en solidité.")
	}
	if len(u.Cures) > 0 && u.ReduceDiseaseHours <= 0 {
		n = 1 // a full cure needs a single unit, the others stay
	}
	if s.Inventory[item] -= n; s.Inventory[item] <= 0 {
		delete(s.Inventory, item)
	}
	res.Messages = append(res.Messages, fmt.Sprintf("Vous utilisez %d x %s.", n, it.Name))
	if u.LeaveComa {
		wakeFromComa(s, c, cfg, res)
	}
	for _, v := range allVitals {
		if d, ok := u.Vital[v]; ok {
			addVital(s, v, d*n)
		}
	}
	for apt, d := range u.Aptitude {
		if s.Aptitudes == nil {
			s.Aptitudes = map[string]int{}
		}
		s.Aptitudes[apt] += d * n
	}
	if len(u.GiveOne) > 0 {
		giveOne(s, c, cfg, u, n, now, res)
	}
	for id, q := range u.Give {
		if res.Found == nil {
			res.Found = map[string]int{}
		}
		s.Inventory[id] += q * n
		res.Found[id] += q * n
	}
	if len(u.Cures) > 0 || u.ReduceDiseaseHours > 0 {
		res.Messages = append(res.Messages, applyCure(s, c, cfg, u, n, now))
	}
	if hasBuff {
		mult := cfg.TimeMultiplier
		if mult <= 0 {
			mult = 1
		}
		g := cloneMap(u.Gather)
		s.Buffs = append(s.Buffs, Buff{Item: item, Gather: g, Boost: u.Boost, VitalAction: u.VitalAction, Night: u.Night, MoveEnergy: u.MoveEnergy, Hourly: u.Hourly, GatherAll: u.GatherAll, Until: now.Add(time.Duration(float64(u.DurationHours) * float64(time.Hour) / mult))})
		res.Messages = append(res.Messages, "Son effet est actif.")
	}
	return nil
}

// repairEquipment applies a kit de couture or a pierre d'affûtage to the equipment worn (forum:45440: the clothes do not
// go beyond their base solidity, the weapon may); false when nothing changes.
func repairEquipment(s *State, c *content.Content, u *content.ItemUse) bool {
	done := false
	for slot, id := range s.Equipped {
		it, ok := c.Items[id]
		if !ok || it.Durability <= 0 {
			continue
		}
		if slot == WeaponSlot && u.RepairWeapon > 0 {
			startWear(s, c, id)
			s.Wear[id] += u.RepairWeapon
			done = true
		}
		if left, worn := s.Wear[id]; it.Category == "clothing" && u.RepairClothes > 0 && worn && left < it.Durability {
			s.Wear[id] = min(left+u.RepairClothes, it.Durability)
			done = true
		}
	}
	return done
}

// pruneBuffs drops the buffs that have expired at now.
func pruneBuffs(s *State, now time.Time) {
	if len(s.Buffs) == 0 {
		return
	}
	kept := s.Buffs[:0:0]
	for _, b := range s.Buffs {
		if now.Before(b.Until) {
			kept = append(kept, b)
		}
	}
	if len(kept) == 0 {
		kept = nil
	}
	s.Buffs = kept
}
