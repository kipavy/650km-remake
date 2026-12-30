package game

import (
	"fmt"
	"slices"
	"sort"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// WeaponSlot is the equipment slot of the weapon.
const WeaponSlot = "arme"

const (
	OutcomeWin  = "victoire"
	OutcomeFlee = "fuite"
	OutcomeComa = "coma"
)

// Combat is the round-by-round sheet of a fight with an animal (research §2).
type Combat struct {
	Animal        string         `json:"a"`
	Attack        int            `json:"aa"` // animal attack, drawn in [min, max]
	Life          int            `json:"al"` // animal life, drawn in [min, max]
	PlayerAttack  int            `json:"pa"`
	PlayerDefense int            `json:"pd"`
	Rounds        []CombatRound  `json:"r"`
	Outcome       string         `json:"o"`
	Loot          map[string]int `json:"l,omitempty"`
	AP            int            `json:"ap,omitempty"`
	Left          int            `json:"lf,omitempty"` // life the animal flees with
}

type CombatRound struct {
	PlayerHit    int      `json:"p,omitempty"` // the player's blow, struck first, 0 = missed
	AnimalStruck bool     `json:"s,omitempty"` // false on the round the animal dies
	AnimalHit    int      `json:"h"`           // power of the animal's blow, 0 = missed
	Damage       int      `json:"d,omitempty"`
	Ammo         string   `json:"u,omitempty"`
	Broken       []string `json:"b,omitempty"` // items destroyed this round
}

// owned returns the equipped items still in the inventory, by slot.
func owned(s *State, c *content.Content) map[string]content.Item {
	out := map[string]content.Item{}
	for slot, id := range s.Equipped {
		if it, ok := c.Items[id]; ok && s.Inventory[id] > 0 {
			out[slot] = it
		}
	}
	return out
}

// ammoFor is the first owned ammo of weapon in preference order, "" when none.
func ammoFor(s *State, weapon content.Item) string {
	for _, a := range weapon.Ammo {
		if s.Inventory[a] > 0 {
			return a
		}
	}
	return ""
}

// Attack = floor(santé/10) + secret du chasseur + equipment attack; an ammo weapon counts
// only with ammo, which adds its own attack (wiki:Chasse).
func Attack(s *State, c *content.Content) int {
	bonus, _, _ := ancientCombatBonus(s, c)
	a := s.Vitals[content.Sante]/10 + Aptitude(s, "secret_du_chasseur") + bonus
	for slot, it := range owned(s, c) {
		if slot == WeaponSlot && len(it.Ammo) > 0 {
			ammo := ammoFor(s, it)
			if ammo == "" {
				continue
			}
			a += c.Items[ammo].Attack
		}
		a += it.Attack
	}
	return a
}

// Defense = floor(santé/10) + equipment defense; a two-handed weapon's malus is its negative
// defense from the wiki (no extra malus otherwise).
func Defense(s *State, c *content.Content) int {
	_, bonus, _ := ancientCombatBonus(s, c)
	d := s.Vitals[content.Sante]/10 + bonus
	for _, it := range owned(s, c) {
		d += it.Defense
	}
	return d
}

// Hunt = aptitudes chasse (with the artefacts de chasse) and secret du chasseur + equipment hunt bonus.
func Hunt(s *State, c *content.Content) int {
	_, _, bonus := ancientCombatBonus(s, c)
	h := Aptitude(s, "chasse") + Aptitude(s, "secret_du_chasseur") + bonus
	for _, it := range owned(s, c) {
		h += it.Hunt
	}
	return h
}

// marineWeapon reports whether the equipped weapon is a hast or throwing (distance) weapon.
func marineWeapon(s *State, c *content.Content) bool {
	it, ok := owned(s, c)[WeaponSlot]
	return ok && (it.WeaponType == "hast" || it.WeaponType == "distance")
}

// huntAction is « Chasser » (land animals up to the player's level) or its marine variant.
func huntAction(s *State, c *content.Content, cfg config.Config, r RNG, act content.Action, now time.Time, res *Result) error {
	marine := act.Kind == "hunt_marine"
	if marine && !marineWeapon(s, c) {
		return refuse("Il vous faut une arme d'hast ou de jet équipée.")
	}
	s.Vitals[content.Energie] -= act.Energy
	if t, _ := playerTerrain(s, c, s.Pos); questBeast(s, c, cfg, r, t.ID, now, res) {
		return nil
	}
	h := cfg.Hunt
	p := min(h.EncounterMax, h.EncounterBase+float64(Hunt(s, c))*h.EncounterPerHunt)
	if r.Float64() >= p {
		res.Messages = append(res.Messages, "Vous n'avez trouvé aucun animal.")
		return nil
	}
	t, _ := playerTerrain(s, c, s.Pos)
	var cands []content.Animal
	for _, id := range t.Animals {
		if a, ok := c.Animals[id]; ok && a.Level <= s.Level && a.Marine == marine {
			cands = append(cands, a)
		}
	}
	a, ok := pickAnimal(cands, r)
	if !ok {
		res.Messages = append(res.Messages, "Vous n'avez trouvé aucun animal.")
		return nil
	}
	a = ghostOf(c, cfg, r, a, now)
	res.Messages = append(res.Messages, "Vous rencontrez : "+a.Name+".")
	fight(s, c, cfg, r, a, now, res)
	return nil
}

// pickAnimal draws with weight 1/max(1, level) (guess, research §2).
func pickAnimal(cands []content.Animal, r RNG) (content.Animal, bool) {
	if len(cands) == 0 {
		return content.Animal{}, false
	}
	sort.Slice(cands, func(i, j int) bool { return cands[i].ID < cands[j].ID })
	total := 0.0
	for _, a := range cands {
		total += 1 / float64(max(1, a.Level))
	}
	x := r.Float64() * total
	for _, a := range cands {
		if x -= 1 / float64(max(1, a.Level)); x < 0 {
			return a, true
		}
	}
	return cands[len(cands)-1], true
}

// moveEncounter: from cfg.Hunt.MoveAttackMinLevel on, any animal of the new cell may attack.
func moveEncounter(s *State, c *content.Content, cfg config.Config, r RNG, now time.Time, res *Result) {
	h := cfg.Hunt
	if s.InComa {
		return
	}
	// The beasts of a quest are met « en parcourant l'île » where one cannot hunt (the python of the sources).
	if t, _ := playerTerrain(s, c, s.Pos); !slices.Contains(t.Actions, "chasser") && !slices.Contains(t.Actions, "chasser_un_animal_marin") &&
		questBeast(s, c, cfg, r, t.ID, now, res) {
		return
	}
	if s.Level < h.MoveAttackMinLevel {
		return
	}
	if r.Float64() >= h.MoveBase+float64(Hunt(s, c))*h.MovePerHunt {
		return
	}
	t, _ := playerTerrain(s, c, s.Pos)
	var ids []string
	for _, id := range t.Animals {
		if _, ok := c.Animals[id]; ok {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return
	}
	sort.Strings(ids)
	a := ghostOf(c, cfg, r, c.Animals[ids[r.Intn(len(ids))]], now)
	res.Messages = append(res.Messages, "Un animal vous attaque : "+a.Name+" !")
	fight(s, c, cfg, r, a, now, res)
}

func drawRange(r RNG, lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + r.Intn(hi-lo+1)
}

// fight plays at most cfg.Hunt.Rounds rounds. As on the retro (combat.html, joueur/pages *-combat, 2026-11-29), the
// player strikes first with randint(0, Attack), 0 being a miss; the animal dies once the blows add up to its life (20
// dealt kills a 20-life spider) and then does not strike back; otherwise it strikes with randint(0, attack), 0 being a
// miss, parried up to the defense. Attack and defense are fixed at the start, so an item destroyed during the fight keeps
// its bonus until the end (wiki:Chasse).
func fight(s *State, c *content.Content, cfg config.Config, r RNG, a content.Animal, now time.Time, res *Result) {
	cb := &Combat{Animal: a.ID, PlayerAttack: Attack(s, c), PlayerDefense: Defense(s, c)}
	res.Combat = cb
	cb.Attack = drawRange(r, a.AttackMin, a.AttackMax)
	cb.Life = drawRange(r, a.LifeMin, a.LifeMax)
	weapon, armed := owned(s, c)[WeaponSlot]
	// An ammo weapon without ammo at the start does not take part (and does not wear).
	useWeapon := armed && (len(weapon.Ammo) == 0 || ammoFor(s, weapon) != "")
	dealt := 0
	for n := 0; n < max(cfg.Hunt.Rounds, 1); n++ {
		var rd CombatRound
		rd.PlayerHit = r.Intn(max(cb.PlayerAttack, 0) + 1)
		dealt += rd.PlayerHit
		if useWeapon && s.Equipped[WeaponSlot] == weapon.ID { // not once destroyed
			if len(weapon.Ammo) > 0 {
				if rd.Ammo = ammoFor(s, weapon); rd.Ammo != "" {
					removeOne(s, rd.Ammo)
				}
			}
			wearSlot(s, c, WeaponSlot, 1, &rd)
		}
		if dealt >= cb.Life {
			cb.Rounds = append(cb.Rounds, rd)
			cb.Left = 0
			cb.Outcome = OutcomeWin
			a.AP = eventAP(c, cfg, now, a)
			win(s, a, cb)
			addLoot(s, cb, eventLoot(s, c, cfg, now, a))
			return
		}
		rd.AnimalStruck = true
		rd.AnimalHit = r.Intn(max(cb.Attack, 0) + 1)
		if rd.AnimalHit > 0 {
			before := s.Vitals[content.Sante]
			addVital(s, content.Sante, -max(0, rd.AnimalHit-cb.PlayerDefense))
			rd.Damage = before - s.Vitals[content.Sante] // health actually lost
			wearClothes(s, c, cfg, r, &rd)
		}
		cb.Rounds = append(cb.Rounds, rd)
		if s.Vitals[content.Sante] == 0 {
			cb.Outcome = OutcomeComa
			enterComa(s, cfg, now)
			return
		}
	}
	cb.Left = cb.Life - dealt
	cb.Outcome = OutcomeFlee
}

func win(s *State, a content.Animal, cb *Combat) {
	if len(a.Loot) > 0 {
		cb.Loot = cloneMap(a.Loot)
		if s.Inventory == nil {
			s.Inventory = map[string]int{}
		}
		for id, q := range a.Loot {
			s.Inventory[id] += q
		}
	}
	cb.AP = a.AP
	s.AP += a.AP
	if s.Kills == nil {
		s.Kills = map[string]int{}
	}
	s.Kills[a.ID]++
}

// addLoot adds extra loot (events) to the inventory and to the fight sheet.
func addLoot(s *State, cb *Combat, loot map[string]int) {
	for id, q := range loot {
		if q <= 0 {
			continue
		}
		if cb.Loot == nil {
			cb.Loot = map[string]int{}
		}
		if s.Inventory == nil {
			s.Inventory = map[string]int{}
		}
		cb.Loot[id] += q
		s.Inventory[id] += q
	}
}

// enterComa is the coma rule shared with Advance: from at, for cfg.ComaDuration / multiplier.
func enterComa(s *State, cfg config.Config, at time.Time) {
	mult := cfg.TimeMultiplier
	if mult <= 0 {
		mult = 1
	}
	s.InComa = true
	s.ComaUntil = at.Add(time.Duration(float64(cfg.ComaDuration) / mult))
	appendLog(s, comaLog)
}

// wearClothes: each worn clothing or shield loses randint(0, ClothesWearMax), in slot order.
func wearClothes(s *State, c *content.Content, cfg config.Config, r RNG, rd *CombatRound) {
	worn := owned(s, c)
	var slots []string
	for slot, it := range worn {
		if slot != WeaponSlot && (it.Category == "clothing" || it.Category == "shield") {
			slots = append(slots, slot)
		}
	}
	sort.Strings(slots)
	for _, slot := range slots {
		wearSlot(s, c, slot, r.Intn(max(cfg.Hunt.ClothesWearMax, 0)+1), rd)
	}
}

// startWear gives the worn exemplar of id its full durability unless it already has a wear.
func startWear(s *State, c *content.Content, id string) {
	it, ok := c.Items[id]
	if !ok || it.Durability <= 0 {
		return
	}
	if s.Wear == nil {
		s.Wear = map[string]int{}
	}
	if _, ok := s.Wear[id]; !ok {
		s.Wear[id] = it.Durability
	}
}

// wearSlot removes loss durability from the worn exemplar of the item in slot; at 0 that
// exemplar is destroyed and the next unit, if any, starts fresh. Items without a durability
// never wear.
func wearSlot(s *State, c *content.Content, slot string, loss int, rd *CombatRound) {
	id := s.Equipped[slot]
	if wearItem(s, c, id, loss) {
		delete(s.Equipped, slot)
		rd.Broken = append(rd.Broken, id)
	}
}

// wearItem removes loss durability from the worn exemplar of id and reports whether it
// broke; a broken exemplar leaves the inventory and the next unit, if any, starts fresh.
// Items without a durability never wear.
func wearItem(s *State, c *content.Content, id string, loss int) bool {
	it, ok := c.Items[id]
	if !ok || it.Durability <= 0 || loss <= 0 {
		return false
	}
	startWear(s, c, id)
	if s.Wear[id] -= loss; s.Wear[id] > 0 {
		return false
	}
	delete(s.Wear, id)
	removeOne(s, id)
	return true
}

func removeOne(s *State, id string) {
	if s.Inventory[id]--; s.Inventory[id] <= 0 {
		delete(s.Inventory, id)
	}
}

// pruneWear drops the wear and the equipment slots of items no longer owned (broken,
// consumed or placed outside a fight).
func pruneWear(s *State) {
	for id := range s.Wear {
		if s.Inventory[id] <= 0 {
			delete(s.Wear, id)
		}
	}
	for slot, id := range s.Equipped {
		if s.Inventory[id] <= 0 {
			delete(s.Equipped, slot)
		}
	}
}

// CombatMessage is the outcome line of a combat sheet.
func CombatMessage(c *content.Content, cb *Combat) string {
	name := cb.Animal
	if a, ok := c.Animals[cb.Animal]; ok {
		name = a.Name
	}
	switch cb.Outcome {
	case OutcomeWin:
		return fmt.Sprintf("Vous avez abattu : %s.", name)
	case OutcomeComa:
		return comaLog
	}
	return "L'animal s'enfuit."
}
