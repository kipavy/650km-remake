package game

import (
	"slices"
	"strings"
	"testing"
	"time"

	"km650/internal/content"
)

func templeHealed(s *State) {
	s.InComa, s.Disease = false, nil
	for _, v := range allVitals {
		s.Vitals[v] = 100
	}
}

// inTemple puts the player in a cell of the temple of the given kind, in a new game.
func inTemple(t *testing.T, c *content.Content, s *State, kind string, seed int64) {
	t.Helper()
	for _, cell := range c.Ruins.Plans[templeIsland].Cells {
		if cell.Kind == kind {
			s.Ruin = &RuinRun{Island: templeIsland, Cell: cell.Cell, Session: "2026-12-30", Seed: seed}
			return
		}
	}
	t.Fatalf("no cell %s", kind)
}

func templePlayer(t *testing.T, c *content.Content, inv map[string]int, at time.Time) State {
	s := campAt(t, c, inv, at)
	row, col, _ := content.ParseCell("E3")
	s.Pos = Pos{Island: templeIsland, Row: row, Col: col}
	s.Level = 30
	return s
}

// Temple des devs.wiki: the mud, the entry at 30 %, 20 % back at the notice.
func TestTempleEntry(t *testing.T) {
	c, cfg := loadReal(t), quietCfg()
	at := paris(2026, 12, 30, 12, 0) // a Wednesday: open all week
	s := templePlayer(t, c, nil, at)
	r := NewRNG(1)
	do := func(id string) error {
		templeHealed(&s)
		_, err := Do(&s, c, cfg, r, Input{Action: id}, at)
		return err
	}
	for id, a := range templeActionsAll {
		if got, ok := WorldActionID(c, a.RetroID); !ok || got != id {
			t.Errorf("retro id %d: %q", a.RetroID, got)
		}
	}
	if do("temple_entrer") == nil {
		t.Fatal("entered through the mud")
	}
	for n := 0; templeState(&s).Mud < templeMud; n++ {
		if err := do("temple_deblayer"); err != nil || n > 30 {
			t.Fatalf("mud %d: %v", n, err)
		}
	}
	if s.Inventory[devPoint] != templeMud/mudPerPoint || do("temple_deblayer") == nil {
		t.Errorf("points %d", s.Inventory[devPoint])
	}
	if err := do("temple_entrer"); err != nil || s.Ruin == nil || s.Vitals[content.Energie] != 70 {
		t.Fatalf("entry: %v %+v", err, s.Ruin)
	}
	Advance(&s, c, cfg, at.Add(26*time.Hour))
	if s.Ruin == nil {
		t.Fatal("the temple closed at night")
	}
	at = at.Add(26 * time.Hour)
	s.Vitals[content.Energie] = 50
	if _, err := Do(&s, c, cfg, r, Input{Action: "temple_entree__lire_la_pancarte"}, at); err != nil || s.Ruin != nil || s.Vitals[content.Energie] != 70 {
		t.Errorf("notice: %v, energy %d", err, s.Vitals[content.Energie])
	}
}

// Plan_du_temple_des_dévotions_complet.jpg: every room can be reached from the entrance, both ways of a shared door included.
func TestTemplePlan(t *testing.T) {
	c := loadReal(t)
	plan := c.Ruins.Plans[templeIsland]
	seen, todo := map[string]bool{content.RuinEntrance: true}, []string{content.RuinEntrance}
	for len(todo) > 0 {
		cell, _ := plan.Cell(todo[0])
		todo = todo[1:]
		for _, d := range content.RuinExits {
			for _, to := range []string{cell.Exit(d), cell.Or[d]} {
				if to != "" && !seen[to] {
					seen[to], todo = true, append(todo, to)
				}
			}
		}
	}
	if len(plan.Cells) != 81 || len(seen) != 81 {
		t.Errorf("%d cells, %d reached", len(plan.Cells), len(seen))
	}
	cell, _ := plan.Cell("D2")
	s, cfg, got := NewState(c, quietCfg(), Pos{Island: "shaolan"}, noon), quietCfg(), map[string]bool{}
	for n := range 40 {
		got[exitTo(&s, cfg, cell, "D", noon.Add(time.Duration(n)*time.Second))] = true
	}
	if !got["D1"] || !got["B7"] || len(got) != 2 {
		t.Errorf("D2 leads to %v", got)
	}
	for kind, want := range map[string]string{"D8": "temple_botaniste", "D9": "temple_starlette", "E3": "temple_marine", "F4": "temple_survivant", "G7": "temple_sataniste", "H1": "temple_vieux", "I7": "temple_loup_garou"} {
		if cell, _ := plan.Cell(kind); cell.Kind != want {
			t.Errorf("%s: %s, want %s", kind, cell.Kind, want)
		}
	}
}

// Every action of every room, many times: no refusal once the price is owned, and the points come.
func TestTempleRooms(t *testing.T) {
	c, cfg := loadReal(t), quietCfg()
	at := paris(2026, 12, 30, 12, 0)
	points, rooms := 0, 0
	for _, id := range sortedRooms(c) {
		room := c.Ruins.Rooms[id]
		if !strings.HasPrefix(id, "temple_") {
			continue
		}
		rooms++
		for _, a := range room.Actions {
			if len(a.Outcomes) == 0 {
				t.Errorf("%s: no outcome", a.ID)
			}
			for seed := range int64(12) {
				s := templePlayer(t, c, map[string]int{}, at)
				templeHealed(&s)
				for ref, n := range a.Consumes {
					s.Inventory[ref] = n
				}
				s.Ruin = &RuinRun{Island: templeIsland, Cell: "I2", Session: "x", Seed: seed}
				if len(a.Riddle) > 0 {
					s.Inventory[riddlePiece(s.Ruin, a.Riddle)] = 1
					s.Equipped = map[string]string{"corps": riddlePiece(s.Ruin, a.Riddle)}
				}
				var res Result
				act := content.Action{ID: a.ID, Name: a.Name, Energy: a.Energy}
				if err := doRuinRoom(&s, c, cfg, NewRNG(seed), act, at, &res); err != nil {
					t.Errorf("%s: %v", a.ID, err)
				}
				points += s.Inventory[devPoint]
			}
		}
	}
	if rooms != 33 || points < 200 {
		t.Errorf("%d rooms, %d points", rooms, points)
	}
}

func sortedRooms(c *content.Content) []string {
	var out []string
	for id := range c.Ruins.Rooms {
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}

func TestTempleSpecials(t *testing.T) {
	c, cfg := loadReal(t), quietCfg()
	at := paris(2026, 12, 30, 12, 0)
	r := NewRNG(9)
	s := templePlayer(t, c, map[string]int{devPoint: 480}, at)
	do := func(id string) (Result, error) {
		templeHealed(&s)
		return Do(&s, c, cfg, r, Input{Action: id}, at)
	}
	// the fountain
	inTemple(t, c, &s, "temple_fontaine", 1)
	const throw = "temple_fontaine__jeter_mes_points_de_dev_dans_la_fontaine"
	res, err := do(throw)
	if err != nil || s.Inventory[devPoint] != 0 || !strings.Contains(strings.Join(res.Messages, " "), "INAMICAL") {
		t.Fatalf("fountain: %v %v", err, res.Messages)
	}
	s.Inventory[devPoint] = 20
	if res, err = do(throw); err != nil || s.Temple.Devs != 500 || !strings.Contains(strings.Join(res.Messages, " "), "NEUTRE") {
		t.Errorf("fountain, 500 points: %v %v", err, res.Messages)
	}
	// the riddle: the answer is in the source once the inscription is read
	inTemple(t, c, &s, "temple_enigme", 4000)
	if RuinRiddle(c, cfg, s.Ruin) != "" {
		t.Error("answer before the reading")
	}
	if _, err := do("temple_enigme__lire_l_inscription"); err != nil {
		t.Fatal(err)
	}
	answer := RuinRiddle(c, cfg, s.Ruin)
	const solve = "temple_enigme__tenter_la_resolution_de_l_enigme"
	if _, err := do(solve); err == nil {
		t.Error("solved naked")
	}
	piece := riddlePiece(s.Ruin, c.Ruins.Actions[solve].Riddle)
	if !strings.Contains(answer, strings.ToLower(Name(c, piece))) {
		t.Errorf("answer %q for %s", answer, piece)
	}
	s.Inventory[piece], s.Equipped = 1, map[string]string{c.Items[piece].Slot: piece}
	if _, err := do(solve); err != nil || s.Inventory["bisou_de_yapadesouci"] != 1 {
		t.Errorf("riddle: %v", err)
	}
	// the statue: 50 bows, 5 points
	for _, cell := range c.Ruins.Plans[templeIsland].Cells {
		s.Ruin = &RuinRun{Island: templeIsland, Cell: cell.Cell, Session: "2026-12-30"}
		if RuinRoom(c, cfg, s.Ruin, cell.Cell) == "temple_statue" {
			break
		}
	}
	before := s.Inventory[devPoint]
	for n := range 50 {
		if _, err := do("temple_statue__se_prosterner_devant_la_statue"); err != nil {
			t.Fatalf("bow %d: %v", n, err)
		}
	}
	if s.Inventory[devPoint] != before+5 {
		t.Errorf("50 bows give %d", s.Inventory[devPoint]-before)
	}
}

// Méchant loup-garou.wiki, from the survivor to the tooth: 185 development points promised, 156 listed step by step.
func TestWerewolf(t *testing.T) {
	c, cfg := loadReal(t), quietCfg()
	at := paris(2026, 12, 30, 12, 0)
	q := c.Quests.ByID["mechant_loup_garou"]
	s := templePlayer(t, c, map[string]int{"lingette_parfumee": 20, "guimauve": 60, "epee_de_ceremonie": 1}, at)
	r := NewRNG(3)
	do := func(id string) error {
		templeHealed(&s)
		_, err := Do(&s, c, cfg, r, Input{Action: content.QuestActionID(q.ID, id)}, at)
		return err
	}
	where := map[string]string{}
	for _, st := range q.Steps {
		where[st.ID] = st.Where.Ruin
	}
	pass := func(id string) {
		t.Helper()
		if s.Ruin == nil || cellKind(c, s.Ruin) != where[id] {
			inTemple(t, c, &s, where[id], 1)
		}
		if err := do(id); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
	}
	pass("survivant")
	inTemple(t, c, &s, "temple_starlette", 1)
	if do("starlette") == nil {
		t.Error("the starlette talks to a tramp")
	}
	s.Equipped = map[string]string{}
	for slot, id := range map[string]string{"tete": "calot_argente", "corps": "veste_argentee", "jambes": "pantalon_argente", "main_droite": "gant_droit_argente", "main_gauche": "gant_gauche_argente", "pieds": "chaussettes_argentees"} {
		s.Equipped[slot], s.Inventory[id] = id, 1
	}
	for _, id := range []string{"starlette", "courte_echelle", "lingettes", "livre", "cadeau", "vieux", "porter"} {
		pass(id)
	}
	if do("panier") == nil {
		t.Error("the old man is still there")
	}
	inTemple(t, c, &s, "temple_vieux", 2)
	pass("panier")
	if s.Inventory["fruits_et_legumes"] < 5000 {
		t.Error("no fruit")
	}
	inTemple(t, c, &s, "temple_marine", 2)
	if do("marine") == nil {
		t.Error("the marine talks to an unarmed man")
	}
	s.Equipped[WeaponSlot] = "epee_de_ceremonie"
	for _, id := range []string{"marine", "tentative", "parlementer", "combat"} {
		pass(id)
	}
	points := s.Inventory[devPoint]
	if do("combat") == nil {
		t.Error("a second knife")
	}
	delete(s.Inventory, "couteau_de_chasse")
	if err := do("combat"); err != nil || s.Inventory["couteau_de_chasse"] != 1 || s.Inventory[devPoint] != points {
		t.Errorf("lost knife: %v, %d points more", err, s.Inventory[devPoint]-points)
	}
	s.Equipped[WeaponSlot] = "couteau_de_chasse"
	pass("loup")
	if s.Vitals[content.Sante] != 1 || s.InComa {
		t.Errorf("health %d", s.Vitals[content.Sante])
	}
	for _, id := range []string{"sataniste", "marche", "botaniste", "potion"} {
		pass(id)
	}
	inTemple(t, c, &s, "temple_loup_garou", 3)
	ap := s.AP
	for n := 0; !QuestDone(&s, q.ID); n++ {
		if s.Inventory["couteau_empoisonne"] == 0 { // worn out: the botanist gives another one
			inTemple(t, c, &s, "temple_botaniste", 4)
			if err := do("potion"); err != nil {
				t.Fatalf("another poisoned knife: %v", err)
			}
			inTemple(t, c, &s, "temple_loup_garou", 5)
		}
		s.Equipped[WeaponSlot] = "couteau_empoisonne"
		if err := do("vaincre"); err != nil || n > 60 {
			t.Fatalf("duel %d: %v", n, err)
		}
	}
	if s.Inventory["dent_de_loup_garou"] != 1 || s.AP != ap+100 || s.Inventory[devPoint] != 156 {
		t.Errorf("rewards: %d points of development, %d of adventure", s.Inventory[devPoint], s.AP-ap)
	}
}

func cellKind(c *content.Content, run *RuinRun) string {
	cell, _ := c.Ruins.Plans[run.Island].Cell(run.Cell)
	return cell.Kind
}
