package game

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"testing"

	"km650/internal/config"
	"km650/internal/content"
)

// realAtLevel returns a fresh player on the real data at level n.
func realAtLevel(t *testing.T, c *content.Content, n int) State {
	t.Helper()
	island, row, col, err := c.StartPos()
	if err != nil {
		t.Fatal(err)
	}
	s := NewState(c, config.Default(), Pos{Island: island, Row: row, Col: col}, noon)
	s.Level = n
	return s
}

// satisfy fulfils every objective of the current level.
func satisfy(s *State, c *content.Content) {
	for _, p := range Progress(s, c) {
		o := p.Objective
		switch o.Kind {
		case "own_camp":
			camp := s.Pos
			s.Camp = &camp
		case "own_item":
			s.Inventory[o.Target] = max(s.Inventory[o.Target], o.Count)
		case "own_resource":
			s.Inventory[o.Target] = max(s.Inventory[o.Target], o.Count)
			addGathered(s, o.Target, o.Count-gathered(s, o.Target))
		case "kill":
			if s.Kills == nil {
				s.Kills = map[string]int{}
			}
			s.Kills[o.Target] = max(s.Kills[o.Target], o.Count)
		case "equipped":
			s.Inventory[o.Target] = max(s.Inventory[o.Target], 1)
			s.Equipped[c.Items[o.Target].Slot] = o.Target
		case "ap":
			s.AP = max(s.AP, o.Count)
		case "vital":
			s.Vitals[content.Vital(o.Target)] = max(s.Vitals[content.Vital(o.Target)], o.Count)
		}
	}
}

func TestGeneratedObjectivesDeterministic(t *testing.T) {
	c := loadReal(t)
	a := realAtLevel(t, c, 9)
	b := realAtLevel(t, c, 9)
	if ga, gb := generateObjectives(&a, c, 9), generateObjectives(&b, c, 9); !reflect.DeepEqual(ga, gb) {
		t.Errorf("same seed, different objectives:\n%v\n%v", ga, gb)
	}
	differs := false
	for n := 9; n < 30 && !differs; n++ {
		other := a
		other.Seed = a.Seed + 1
		differs = !reflect.DeepEqual(generateObjectives(&a, c, n), generateObjectives(&other, c, n))
	}
	if !differs {
		t.Error("the seed never changes the objectives")
	}
}

func TestGeneratedObjectivesShape(t *testing.T) {
	c := loadReal(t)
	bases := map[string]bool{}
	for _, b := range baseResources {
		bases[b.id] = true
	}
	kinds := map[string]int{}
	for seed := int64(1); seed <= 300; seed++ {
		s := realAtLevel(t, c, 9)
		s.Seed = seed
		s.Inventory["manuel_de_survie_1"] = 1
		n := 9 + int(seed%40)
		objs := generateObjectives(&s, c, n)
		if len(objs) < 2 || len(objs) > 6 {
			t.Fatalf("seed %d level %d: %d objectives", seed, n, len(objs))
		}
		seen := map[string]bool{}
		for _, o := range objs {
			kinds[o.Kind]++
			key := o.Kind + "/" + o.Target
			if seen[key] {
				t.Errorf("seed %d: duplicate objective %v", seed, o)
			}
			seen[key] = true
			if isBook(c, o.Target) {
				t.Errorf("seed %d: objective asks for a book %v", seed, o)
			}
			if o.Count < 1 {
				t.Errorf("seed %d: count %v", seed, o)
			}
			switch o.Kind {
			case "own_resource", "own_item":
				if _, ok := c.Resources[o.Target]; !ok {
					if _, ok := c.Items[o.Target]; !ok {
						t.Errorf("unknown target %v", o)
					}
				}
			case "kill":
				if a, ok := c.Animals[o.Target]; !ok || a.Level > n {
					t.Errorf("level %d: bad animal %v", n, o)
				}
			case "ap":
				if o.Target != "" {
					t.Errorf("ap with target %v", o)
				}
			case "vital":
				if !slices.Contains(objectiveVitals, content.Vital(o.Target)) || o.Count != VitalObjectivePercent {
					t.Errorf("bad vital %v", o)
				}
			default:
				t.Errorf("unexpected kind %v", o)
			}
		}
	}
	for _, k := range []string{"own_resource", "own_item", "kill", "ap", "vital"} {
		if kinds[k] == 0 {
			t.Errorf("kind %s never generated: %v", k, kinds)
		}
	}
}

// findSeed returns a seed whose objectives at level n contain kind.
func findSeed(t *testing.T, c *content.Content, s State, n int, kind string) (int64, content.Objective) {
	t.Helper()
	for seed := int64(1); seed < 2000; seed++ {
		s.Seed = seed
		for _, o := range generateObjectives(&s, c, n) {
			if o.Kind == kind {
				return seed, o
			}
		}
	}
	t.Fatalf("no seed generates %s", kind)
	return 0, content.Objective{}
}

func TestGeneratedTargets(t *testing.T) {
	c := loadReal(t)
	s := realAtLevel(t, c, 12)
	seed, o := findSeed(t, c, s, 12, "own_resource")
	s.Seed = seed
	k := 40
	if o.Target == "coquillage" || o.Target == "tissu" {
		k = 120
	}
	if o.Count < int(0.8*float64(k*12)) || o.Count > int(1.2*float64(k*12))+1 {
		t.Errorf("%v: amount outside k*N*[0.8,1.2]", o)
	}
	// a resource is an amount to gather during the level, whatever the stock (retro « Niveau 10 »)
	s.Inventory[o.Target] = 1000
	after := generateObjectives(&s, c, 12)
	i := slices.IndexFunc(after, func(x content.Objective) bool { return x.Kind == o.Kind && x.Target == o.Target })
	if i < 0 || after[i].Count != o.Count {
		t.Errorf("resource target depends on the stock: before %v, after %v", o, after)
	}

	s = realAtLevel(t, c, 12)
	seed, o = findSeed(t, c, s, 12, "kill")
	s.Seed = seed
	if o.Count < 1 || o.Count > 2 {
		t.Errorf("%v: kills outside [1, 1+N/10]", o)
	}
	s.Kills = map[string]int{o.Target: 7}
	after = generateObjectives(&s, c, 12)
	i = slices.IndexFunc(after, func(x content.Objective) bool { return x.Kind == "kill" })
	if i < 0 || after[i].Target != o.Target || after[i].Count != o.Count+7 {
		t.Errorf("kill target ignores the kills: before %v, after %v", o, after)
	}

	s = realAtLevel(t, c, 12)
	seed, o = findSeed(t, c, s, 12, "ap")
	s.Seed = seed
	if o.Count < int(0.8*15*12) || o.Count > int(1.2*15*12)+1 {
		t.Errorf("%v: AP outside 15*N*[0.8,1.2]", o)
	}
	s.AP = 500
	after = generateObjectives(&s, c, 12)
	i = slices.IndexFunc(after, func(x content.Objective) bool { return x.Kind == "ap" })
	if i < 0 || after[i].Count != o.Count+500 {
		t.Errorf("AP target ignores the AP: before %v, after %v", o, after)
	}
}

// TestLevelUpRealData10To11: level 10 (lingette parfumée, retro) is the last of the data, 11 the first generated.
func TestLevelUpRealData10To11(t *testing.T) {
	c := loadReal(t)
	if !HasLevelData(c, 10) || HasLevelData(c, 11) {
		t.Fatal("the data should list levels 1 to 10 (Niveaux.wiki and the retro), not 11")
	}
	s := realAtLevel(t, c, 10)
	s.Inventory["coquillage"] = 100
	satisfy(&s, c)
	if err := LevelUp(&s, c, config.Default(), noon); err != nil {
		t.Fatal(err)
	}
	if s.Level != 11 || s.ObjectivesLevel != 11 || len(s.Objectives) < 2 || len(s.Objectives) > 6 {
		t.Fatalf("level %d, objectives %d %v", s.Level, s.ObjectivesLevel, s.Objectives)
	}
	if !GeneratedLevel(c, 11) || GeneratedLevel(c, 10) || GeneratedLevel(c, 9) {
		t.Error("GeneratedLevel")
	}
	// resources are kept on level-up (guess, to check on the retro)
	if s.Inventory["coquillage"] < 100 {
		t.Errorf("stock removed: %v", s.Inventory)
	}
	for _, p := range Progress(&s, c) {
		if o := p.Objective; o.Kind == "own_resource" && (p.Done || p.Have != 0) {
			t.Errorf("%v already met or started (%d) with stock %d", o, p.Have, s.Inventory[o.Target])
		}
	}

	// stable across a save/reload and a stock change
	want := slices.Clone(s.Objectives)
	raw, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var back State
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	Repair(&back, c)
	back.Inventory["bois"] += 5000
	back.AP += 5000
	Progress(&back, c)
	got := back.Objectives // stored as drawn; Progress may halve them (Journal des Anciens, from level 10)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("objectives changed after reload:\n%v\n%v", got, want)
	}

	// 11 -> 12 once the generated objectives are met
	satisfy(&back, c)
	if err := LevelUp(&back, c, config.Default(), noon); err != nil {
		t.Fatal(err)
	}
	if back.Level != 12 || back.ObjectivesLevel != 12 || reflect.DeepEqual(back.Objectives, want) {
		t.Errorf("level %d (%d) %v", back.Level, back.ObjectivesLevel, back.Objectives)
	}
}

func TestLevelUpGeneratedRefusedIncomplete(t *testing.T) {
	c := loadReal(t)
	s := realAtLevel(t, c, 11)
	Repair(&s, c)
	if s.ObjectivesLevel != 11 || len(s.Objectives) == 0 {
		t.Fatalf("Repair did not generate: %d %v", s.ObjectivesLevel, s.Objectives)
	}
	before := clone(s)
	if err := LevelUp(&s, c, config.Default(), noon); !errors.Is(err, ErrRefused) {
		t.Fatalf("err %v", err)
	}
	if !reflect.DeepEqual(s, before) {
		t.Error("state changed")
	}
}

func TestProgressGeneratedKinds(t *testing.T) {
	c := huntMini(t) // lapin (2 AP) on plage, requin on lagon
	c.Levels = levelContent().Levels
	pl := c.Terrains["plage"]
	pl.Animals = append(pl.Animals, "tigre")
	c.Terrains["plage"] = pl
	rq := c.Animals["requin"]
	rq.AP = 1
	c.Animals["requin"] = rq
	s := newBeach(c)
	s.Level = 3
	s.ObjectivesLevel = 3
	s.Objectives = []content.Objective{
		{Kind: "kill", Target: "lapin", Count: 3},
		{Kind: "ap", Count: 100},
		{Kind: "vital", Target: "faim", Count: 80},
	}
	s.Kills = map[string]int{"lapin": 3}
	s.AP = 40
	s.Vitals[content.Faim] = 79
	ps := Progress(&s, c)
	if len(ps) != 3 || !ps[0].Done || ps[0].Have != 3 || ps[1].Done || ps[1].Have != 40 || ps[2].Done || ps[2].Have != 79 {
		t.Errorf("progress %v", ps)
	}
}

func TestObjectivesDroppedOnDataLevel(t *testing.T) {
	c := levelContent()
	s := levelState()
	s.Objectives = []content.Objective{{Kind: "ap", Count: 1}}
	s.ObjectivesLevel = 1
	Repair(&s, c)
	if s.Objectives != nil || s.ObjectivesLevel != 0 {
		t.Errorf("stale objectives kept: %v", s.Objectives)
	}
}

func TestStaleGeneratedObjectivesRegenerated(t *testing.T) {
	c := loadReal(t)
	s := realAtLevel(t, c, 11)
	s.Objectives = []content.Objective{{Kind: "ap", Count: 1}}
	s.ObjectivesLevel = 10
	Repair(&s, c)
	if s.ObjectivesLevel != 11 || reflect.DeepEqual(s.Objectives, []content.Objective{{Kind: "ap", Count: 1}}) {
		t.Errorf("objectives of another level kept: %d %v", s.ObjectivesLevel, s.Objectives)
	}
	s.Objectives = []content.Objective{{Kind: "own_resource", Target: "licorne", Count: 1}}
	Repair(&s, c)
	if s.Objectives[0].Target == "licorne" {
		t.Error("objective with an unknown target kept")
	}
}

// huntableOracle reports whether animal id can be hunted somewhere on island at level n.
func huntableOracle(c *content.Content, island, id string, n int) bool {
	a, ok := c.Animals[id]
	if !ok || a.Level > n {
		return false
	}
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			t, ok := terrainAt(c, Pos{Island: island, Row: row, Col: col})
			if !ok || !slices.Contains(t.Animals, id) {
				continue
			}
			for _, act := range t.Actions {
				if k := c.Actions[act].Kind; (k == "hunt" && !a.Marine) || (k == "hunt_marine" && a.Marine) {
					return true
				}
			}
		}
	}
	return false
}

// islandStart is a valid cell of island.
func islandStart(t *testing.T, c *content.Content, island string) Pos {
	t.Helper()
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			if _, ok := terrainAt(c, Pos{Island: island, Row: row, Col: col}); ok {
				return Pos{Island: island, Row: row, Col: col}
			}
		}
	}
	t.Fatalf("island %s has no cell", island)
	return Pos{}
}

func TestGeneratedKillTargetsHuntableRealData(t *testing.T) {
	c := loadReal(t)
	for island := range c.Islands {
		for n := 9; n <= 30; n++ {
			for _, id := range islandAnimals(c, island, n) {
				if !huntableOracle(c, island, id, n) {
					t.Errorf("%s level %d: candidate %s cannot be hunted there", island, n, id)
				}
			}
			s := realAtLevel(t, c, n)
			s.Pos = islandStart(t, c, island)
			for seed := int64(1); seed <= 40; seed++ {
				s.Seed = seed
				for _, o := range generateObjectives(&s, c, n) {
					if o.Kind == "kill" && !huntableOracle(c, island, o.Target, n) {
						t.Errorf("%s level %d seed %d: kill objective %v cannot be hunted there", island, n, seed, o)
					}
				}
			}
		}
	}
}

func TestNoAPObjectiveWithoutAPAnimals(t *testing.T) {
	c := loadReal(t)
	if n := len(apAnimals(c, "shaolan", 9)); n >= 3 {
		t.Skipf("shaolan has %d AP animals at level 9 now", n)
	}
	s := realAtLevel(t, c, 9)
	for seed := int64(1); seed <= 500; seed++ {
		s.Seed = seed
		objs := generateObjectives(&s, c, 9)
		if len(objs) < minObjectives {
			t.Fatalf("seed %d: %d objectives", seed, len(objs))
		}
		for _, o := range objs {
			if o.Kind == "ap" {
				t.Fatalf("seed %d: AP objective on shaolan level 9: %v", seed, objs)
			}
		}
	}
}

func TestStoredUnhuntableKillRegenerated(t *testing.T) {
	c := loadReal(t)
	s := realAtLevel(t, c, 11)
	s.ObjectivesLevel = 11
	s.Objectives = []content.Objective{{Kind: "kill", Target: "pelican", Count: 1}, {Kind: "own_resource", Target: "bois", Count: 5}}
	if huntableOracle(c, s.Pos.Island, "pelican", 11) {
		t.Skip("pelican is huntable on the start island now")
	}
	Repair(&s, c)
	if slices.ContainsFunc(s.Objectives, func(o content.Objective) bool { return o.Target == "pelican" }) {
		t.Fatalf("unhuntable kill objective kept: %v", s.Objectives)
	}
	if s.ObjectivesIsland != s.Pos.Island {
		t.Errorf("objectives island %q", s.ObjectivesIsland)
	}
	want := slices.Clone(s.Objectives)
	Repair(&s, c)
	if !reflect.DeepEqual(s.Objectives, want) {
		t.Errorf("not idempotent:\n%v\n%v", s.Objectives, want)
	}
	// a huntable kill drawn on the start island is kept, even once the player stands elsewhere
	var huntable string
	for _, id := range islandAnimals(c, s.Pos.Island, 11) {
		huntable = id
		break
	}
	keep := []content.Objective{{Kind: "kill", Target: huntable, Count: 1}, {Kind: "own_resource", Target: "bois", Count: 5}}
	s.Objectives = slices.Clone(keep)
	for island := range c.Islands {
		if island != s.Start.Island {
			s.Pos = islandStart(t, c, island)
			break
		}
	}
	Repair(&s, c)
	if !reflect.DeepEqual(s.Objectives, keep) {
		t.Errorf("huntable kill objective regenerated: %v", s.Objectives)
	}
}
