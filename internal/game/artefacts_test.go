package game

import (
	"errors"
	"maps"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

func owner(t *testing.T, inv map[string]int) (*content.Content, config.Config, State) {
	t.Helper()
	c, cfg := loadData(t), config.Default()
	s := NewState(c, cfg, Pos{Island: "shaolan"}, noon)
	s.Inventory = maps.Clone(inv)
	return c, cfg, s
}

// The artefacts lend their points while they last (forum:45440: boussole +30 Chasse, 3 days).
func TestTimedArtefacts(t *testing.T) {
	c, cfg, s := owner(t, map[string]int{"boussole_electronique": 2, "boite_d_asticots": 1})
	hunt := Hunt(&s, c)
	if _, err := Use(&s, c, cfg, "boussole_electronique", 1, noon); err != nil {
		t.Fatal(err)
	}
	if got := Hunt(&s, c); got != hunt+30 {
		t.Errorf("hunt %d, want %d", got, hunt+30)
	}
	if _, err := Use(&s, c, cfg, "boussole_electronique", 1, noon); !errors.Is(err, ErrRefused) || s.Inventory["boussole_electronique"] != 1 {
		t.Errorf("two of the same: %v", err)
	}
	before := FishChance(&s, c, cfg, "canne_a_peche")
	if _, err := Use(&s, c, cfg, "boite_d_asticots", 1, noon); err != nil {
		t.Fatal(err)
	}
	if got := FishChance(&s, c, cfg, "canne_a_peche"); got <= before {
		t.Errorf("fishing %v, was %v", got, before)
	}
	Advance(&s, c, cfg, noon.Add(3*24*time.Hour+time.Minute))
	if len(s.Buffs) != 0 || Aptitude(&s, "chasse") != 0 {
		t.Errorf("still active after 3 days: %+v", s.Buffs)
	}
}

func TestBoxesAndRepairs(t *testing.T) {
	c, cfg, s := owner(t, map[string]int{"boite_de_pansements": 1, "armoire_normande": 1, "kit_de_couture": 2, "pierre_d_affutage": 1, "veste_en_tissu": 1, "fronde": 1})
	for _, id := range []string{"boite_de_pansements", "armoire_normande"} {
		if _, err := Use(&s, c, cfg, id, 1, noon); err != nil {
			t.Fatal(err)
		}
	}
	if s.Inventory["pansement"] != 5 || s.Inventory["bois"] != 500 || s.Inventory["armoire_normande"] != 0 {
		t.Errorf("contents: %v", s.Inventory)
	}
	s.Equipped = map[string]string{c.Items["veste_en_tissu"].Slot: "veste_en_tissu", WeaponSlot: "fronde"}
	if _, err := Use(&s, c, cfg, "kit_de_couture", 1, noon); !errors.Is(err, ErrRefused) || s.Inventory["kit_de_couture"] != 2 {
		t.Errorf("kit on new clothes: %v", err)
	}
	s.Wear = map[string]int{"veste_en_tissu": 1}
	if _, err := Use(&s, c, cfg, "kit_de_couture", 1, noon); err != nil {
		t.Fatal(err)
	}
	if got, want := s.Wear["veste_en_tissu"], min(31, c.Items["veste_en_tissu"].Durability); got != want {
		t.Errorf("clothes %d, want %d", got, want)
	}
	if _, err := Use(&s, c, cfg, "pierre_d_affutage", 1, noon); err != nil {
		t.Fatal(err)
	}
	if got, want := s.Wear["fronde"], c.Items["fronde"].Durability+10; got != want {
		t.Errorf("weapon %d, want %d", got, want)
	}
}

// Recherche raises the chance of the crash-site search (« augmente les chances de trouver un artefact civilisé »).
func TestRechercheFindsArtefacts(t *testing.T) {
	c, cfg, s := owner(t, nil)
	r, finds := NewRNG(5), [2]int{}
	for i, pts := range []int{0, 30} {
		s.Aptitudes = map[string]int{"recherche": pts}
		for range 2000 {
			var res Result
			if civilFind(&s, c, cfg, r, &res) {
				finds[i]++
				for id := range res.Found {
					if c.Items[id].Rarity == "" && cfg.MoveFinds.Items[id] == 0 {
						t.Fatalf("%s is not findable", id)
					}
				}
			}
		}
	}
	if finds[0] < 15 || finds[0] > 70 || finds[1] < 550 || finds[1] > 730 {
		t.Errorf("finds %v in 2000 searches, want about 40 and 640", finds)
	}
}

// Premiers soins: +1 health per point in a nap; logistique: less food lost at the change of day.
func TestDormantAptitudes(t *testing.T) {
	c, cfg, s := owner(t, map[string]int{"poisson": 1000})
	plain := clone(s)
	s.Aptitudes = map[string]int{"logistique": 30}
	Advance(&plain, c, cfg, noon.Add(24*time.Hour))
	Advance(&s, c, cfg, noon.Add(24*time.Hour))
	if lost, all := 1000-s.Inventory["poisson"], 1000-plain.Inventory["poisson"]; all <= 0 || lost >= all {
		t.Errorf("fish lost %d with logistique, %d without", lost, all)
	}
	_, _, s = owner(t, map[string]int{NapItem: 1})
	s.Camp, s.Aptitudes, s.Vitals[content.Sante] = &Pos{Island: s.Pos.Island, Row: s.Pos.Row, Col: s.Pos.Col}, map[string]int{"premiers_soins": 10}, 40
	var nap string
	for id, a := range c.Actions {
		if a.Kind == "nap" {
			nap = id
		}
	}
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: nap}, noon); err != nil || s.Vitals[content.Sante] != 40+napHealth+10 {
		t.Errorf("nap: %v, health %d", err, s.Vitals[content.Sante])
	}
}
