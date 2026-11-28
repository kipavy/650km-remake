package store

import (
	"sort"
	"strings"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
	"km650/internal/game"
)

func loadData(t *testing.T) *content.Content {
	t.Helper()
	c, err := content.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// TestCheckStatesFullState: a state that refers to content through every field of game.ReferencedIDs (plans 1 to 4)
// passes against the real data, and each kind of id dropped from the next content is reported.
func TestCheckStatesFullState(t *testing.T) {
	c := loadData(t)
	cfg := config.Default()
	s := openTest(t)
	uid := registerUser(t, s, "Robinson", "vendredi")
	island, row, col, err := c.StartPos()
	if err != nil {
		t.Fatal(err)
	}
	st := game.NewState(c, cfg, game.Pos{Island: island, Row: row, Col: col}, time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC))

	if len(c.Quests.List) == 0 || len(c.Quests.List[0].Steps) == 0 || len(c.Ancients.List) == 0 || len(c.Ruins.Plans) == 0 {
		t.Fatal("data lacks quests, Ancients or ruin plans")
	}
	quest := c.Quests.List[0]
	ancient := c.Ancients.List[0].ID
	var ruinIsland string
	for is := range c.Ruins.Plans {
		ruinIsland = is
		break
	}
	ruinCell := c.Ruins.Plans[ruinIsland].Cells[0].Cell
	st.Inventory["bois"] = 3
	st.Ruin = &game.RuinRun{Island: ruinIsland, Cell: ruinCell}
	st.Quests = map[string]game.QuestProgress{quest.ID: {Step: quest.Steps[0].ID}}
	st.Devotion = map[string]int{ancient: 2}
	st.Offering = &game.Offering{Ancient: ancient, Needs: map[string]int{"os": 4}}
	nowel := st.Pos
	st.NowelFrom = &nowel
	st.PausedUntil = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	if err := s.CreatePlayer(uid, st); err != nil {
		t.Fatal(err)
	}
	if err := s.CheckStates(c, c); err != nil {
		t.Fatalf("complete state against its own content: %v", err)
	}

	for name, drop := range map[string]struct {
		edit func(*content.Content)
		want string
	}{
		"resource": {func(n *content.Content) { delete(n.Resources, "os") }, `objet "os"`},
		"quest":    {func(n *content.Content) { delete(n.Quests.ByID, quest.ID) }, `quête "` + quest.ID + `"`},
		"step": {func(n *content.Content) {
			q := n.Quests.ByID[quest.ID]
			q.Steps = q.Steps[1:]
			n.Quests.ByID[quest.ID] = q
		}, `étape "` + quest.ID + "/" + quest.Steps[0].ID + `"`},
		"ancient": {func(n *content.Content) { n.Ancients.List = n.Ancients.List[1:] }, `Ancien "` + ancient + `"`},
		"ruin":    {func(n *content.Content) { delete(n.Ruins.Plans, ruinIsland) }, `case de ruine "` + ruinIsland + " " + ruinCell + `"`},
	} {
		next := loadData(t)
		drop.edit(next)
		err := s.CheckStates(next, c)
		if err == nil || !strings.Contains(err.Error(), drop.want) {
			t.Errorf("%s dropped: %v, want %s", name, err, drop.want)
		}
	}
	// every kind of game.ReferencedIDs is covered by the state above
	kinds := map[string]bool{}
	for _, r := range game.ReferencedIDs(&st) {
		kinds[r.Kind] = true
	}
	var got []string
	for k := range kinds {
		got = append(got, k)
	}
	sort.Strings(got)
	for _, k := range []string{game.RefObject, game.RefIsland, game.RefRuinCell, game.RefQuest, game.RefStep, game.RefAncient} {
		if !kinds[k] {
			t.Errorf("kind %s not referenced by the complete state (%v)", k, got)
		}
	}
}
