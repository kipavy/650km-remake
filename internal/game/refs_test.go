package game

import (
	"reflect"
	"testing"
	"time"
)

func TestReferencedIDs(t *testing.T) {
	camp := Pos{Island: "camp_ile", Row: 1, Col: 1}
	s := State{
		Pos:         Pos{Island: "ile_pos"},
		Start:       Pos{Island: "ile_start"},
		Camp:        &camp,
		Inventory:   map[string]int{"bois": 2},
		Equipped:    map[string]string{"arme": "fronde"},
		Aptitudes:   map[string]int{"chasse": 3},
		Disease:     &ActiveDisease{ID: "rhume", Until: time.Now()},
		Wear:        map[string]int{"pagne": 2},
		Kills:       map[string]int{"crabe": 1},
		Traps:       []Trap{{Item: "collet", Island: "ile_piege"}},
		Buffs:       []Buff{{Item: "the"}},
		Ruin:        &RuinRun{Island: "ile_ruine", Cell: "E5"},
		Quests:      map[string]QuestProgress{"au_voleur": {Step: "traces"}, "finie": {Done: true}},
		Devotion:    map[string]int{"ancien_a": 3},
		Offering:    &Offering{Ancient: "ancien_b", Needs: map[string]int{"os": 5}},
		NowelFrom:   &Pos{Island: "ile_nowel"},
		PausedUntil: time.Now(),
	}
	got := map[string][]string{}
	for _, r := range ReferencedIDs(&s) {
		got[r.Kind] = append(got[r.Kind], r.ID)
	}
	want := map[string][]string{
		RefObject:   {"bois", "collet", "fronde", "os", "pagne", "the"},
		RefIsland:   {"camp_ile", "ile_nowel", "ile_piege", "ile_pos", "ile_ruine", "ile_start"},
		RefRuinCell: {"ile_ruine E5"},
		RefQuest:    {"au_voleur", "finie"},
		RefStep:     {"au_voleur/traces"},
		RefAncient:  {"ancien_a", "ancien_b"},
		RefAptitude: {"chasse"},
		RefDisease:  {"rhume"},
		RefAnimal:   {"crabe"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("refs %v\nwant %v", got, want)
	}
}
