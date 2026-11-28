package game

import (
	"strings"
	"testing"

	"km650/internal/content"
)

// A move in a ruin reloads the page, so that the arrows are those of the new cell.
func TestRuinMoveReloads(t *testing.T) {
	c, cfg := loadReal(t), quietCfg()
	sun := paris(2026, 12, 6, 15, 0)
	s := enterShaolan(t, c, cfg, sun)
	res, err := Do(&s, c, cfg, NewRNG(1), Input{Action: "se_deplacer", Dir: "n"}, sun)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Reload || s.Ruin == nil || s.Ruin.Cell == content.RuinEntrance {
		t.Errorf("move: reload %v, run %+v", res.Reload, s.Ruin)
	}
}

// An input sent at Monday 00:05 for a game of Sunday 23:50 is not played: the ruins closed during Advance, the advanced
// state is kept and the page reloads with the reason.
func TestRuinMidnightInputNotPlayed(t *testing.T) {
	c, cfg := loadReal(t), quietCfg()
	s := enterShaolan(t, c, cfg, paris(2026, 12, 6, 23, 50))
	mon := paris(2026, 12, 7, 0, 5)
	res, err := Do(&s, c, cfg, NewRNG(1), Input{Action: "se_deplacer", Dir: "n"}, mon)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Reload || len(res.Messages) != 1 || !strings.Contains(res.Messages[0], "refermées") {
		t.Errorf("result %+v", res)
	}
	if s.Ruin != nil || s.Pos != shaolanRuine {
		t.Errorf("after midnight: run %+v at %v (the move must not be played outside)", s.Ruin, s.Pos)
	}
	if strings.Count(strings.Join(s.Log, "\n"), "refermées") != 1 {
		t.Errorf("advanced state not kept: log %q", s.Log)
	}
}

// A quest step of a ruin room that makes the player fall into a coma takes him out of the ruins.
func TestRuinQuestStepComa(t *testing.T) {
	c, cfg := loadReal(t), quietCfg()
	sun := paris(2026, 12, 6, 15, 0)
	s := enterShaolan(t, c, cfg, sun)
	cell, _ := c.Ruins.Plans["shaolan"].Cell(s.Ruin.Cell)
	q := content.Quest{ID: "piege_mortel", Name: "Piège mortel", Source: "guess", Steps: []content.QuestStep{{
		ID: "chute", Where: content.QuestWhere{Island: "shaolan", Ruin: cell.Kind}, Action: content.QuestAction{Name: "Tomber"},
		Vitals: map[content.Vital]int{content.Sante: -1000}, Source: "guess"}}}
	id := content.QuestActionID(q.ID, "chute")
	c.Quests.List = append(c.Quests.List, q)
	c.Quests.ByID[q.ID] = q
	c.Quests.Steps[id] = content.QuestStepRef{Quest: q.ID}
	s.Quests = map[string]QuestProgress{q.ID: {Step: "chute"}}
	res, err := Do(&s, c, cfg, NewRNG(1), Input{Action: id}, sun)
	if err != nil {
		t.Fatal(err)
	}
	if !s.InComa || s.Ruin != nil || !res.Reload {
		t.Errorf("coma %v, run %+v, reload %v", s.InComa, s.Ruin, res.Reload)
	}
}

// « Au voleur ! » consumes the avis de recherche at the step « traces » (guess): it must be bought again.
func TestAuVoleurConsumesAvis(t *testing.T) {
	c := loadReal(t)
	st := c.Quests.ByID["au_voleur"].Steps[0]
	if st.ID != "traces" || st.Consumes["avis_de_recherche"] != 1 || st.Needs["avis_de_recherche"] != 0 {
		t.Fatalf("step traces: %+v", st)
	}
}

// The entry and the quest steps in a ruin go through actionEnergy: an energy event halves the entry.
func TestRuinEntryEventEnergy(t *testing.T) {
	c, cfg := loadReal(t), quietCfg()
	sun := paris(2026, 12, 6, 15, 0)
	forceEvent(&cfg, "de_l_huile_de_coude_dans_les_semelles", sun.Add(-1e12), sun.Add(1e12))
	s := ruinPlayer(t, c, cfg, sun, 100)
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: ActionRuinEnter}, sun); err != nil {
		t.Fatal(err)
	}
	if e, want := s.Vitals[content.Energie], 100-cfg.World.Ruins.EntryEnergy/2; e != want {
		t.Errorf("energy %d after the entry under the event, want %d", e, want)
	}
}
