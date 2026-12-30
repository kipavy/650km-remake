package content

// Plan 4b owns this file.

import (
	"fmt"
	"path/filepath"
	"slices"
	"sort"
)

// Quests are the quests described as step machines, read from data/quests/*.yaml (one file per quest).
type Quests struct {
	List []Quest // sorted by id
	ByID map[string]Quest
	// Steps indexes the step actions: action id -> (quest, step); ByRetroID maps their retro ids to action ids.
	Steps     map[string]QuestStepRef
	ByRetroID map[int]string
}

// QuestStepRef locates a step action.
type QuestStepRef struct {
	Quest string
	Step  int
}

// Quest is a quest: its steps are done in order; Once quests cannot be done again.
type Quest struct {
	ID       string   `yaml:"id"`
	Name     string   `yaml:"name"`
	Page     string   `yaml:"page"` // wiki page of the quest
	Once     bool     `yaml:"once,omitempty"`
	Requires []string `yaml:"requires,omitempty"` // quests to finish first
	MinLevel int      `yaml:"min_level,omitempty"`
	// Window, when set, limits a temporary quest to an admin override of kind "quest:<id>" (none in this plan).
	Window bool `yaml:"window,omitempty"`
	// From and Until (« 03-20 », month and day, both included) open the quest each year at its season. When it ends the
	// progress is lost and Leaves turns what the player still holds into something else ("": gone).
	From   string            `yaml:"from,omitempty"`
	Until  string            `yaml:"until,omitempty"`
	Leaves map[string]string `yaml:"leaves,omitempty"`
	// Keep lets a quest begun in its season be finished after it.
	Keep bool `yaml:"keep,omitempty"`
	// Unlocks names an effect of the end of the quest: "namoha" opens Namoha to the dolphin.
	Unlocks string      `yaml:"unlocks,omitempty"`
	Steps   []QuestStep `yaml:"steps"`
	Source  string      `yaml:"source"`
}

// QuestStep is one step: an action offered at Where while it is the current step.
type QuestStep struct {
	ID     string      `yaml:"id"`
	Where  QuestWhere  `yaml:"where"`
	Action QuestAction `yaml:"action"`
	// Needs are owned and kept, Equipped worn; Consumes are paid. PerLevel quantities are multiplied by the level.
	Needs            map[string]int `yaml:"needs,omitempty"`
	Equipped         []string       `yaml:"equipped,omitempty"`
	Consumes         map[string]int `yaml:"consumes,omitempty"`
	ConsumesPerLevel map[string]int `yaml:"consumes_per_level,omitempty"`
	Energy           int            `yaml:"energy,omitempty"`
	Gives            map[string]int `yaml:"gives,omitempty"`
	AP               int            `yaml:"ap,omitempty"`
	APPerLevel       int            `yaml:"ap_per_level,omitempty"`
	// APCost is paid (refused without it); APLoss is taken down to 0, never below.
	APCost int `yaml:"ap_cost,omitempty"`
	APLoss int `yaml:"ap_loss,omitempty"`
	// Vitals are added after the step (« Vous regagnez 100 % de santé »).
	Vitals map[Vital]int `yaml:"vitals,omitempty"`
	// Repeat: the step stays current until the player owns RepeatUntil (« couper des branches dix fois »).
	RepeatUntil map[string]int `yaml:"repeat_until,omitempty"`
	// Repeat: the step must be done Repeat times (« dix fois ») ; Daily: at most once a day (cfg.Location).
	Repeat int  `yaml:"repeat,omitempty"`
	Daily  bool `yaml:"daily,omitempty"`
	// Find: the step has no action; its items are found at random while moving (carte au trésor).
	Find bool `yaml:"find,omitempty"`
	// Pack is hunted one animal per action, each keeping its wounds from one fight to the next, then Boss, who ends the
	// step: Consumes is paid and the gifts given at his death only (la chasse aux animaux dangereux, retro 2026-12-22).
	Pack []string `yaml:"pack,omitempty"`
	Boss string   `yaml:"boss,omitempty"`
	// Reopen: the action comes back at a later step while RepeatUntil is not owned any more (the amanites of a new spear).
	Reopen bool `yaml:"reopen,omitempty"`
	// Outcomes: one of them is drawn as well. Gather: the gifts grow with the gathering bonuses (algues gluantes).
	Outcomes []RuinOutcome `yaml:"outcomes,omitempty"`
	Gather   bool          `yaml:"gather,omitempty"`
	// Beasts (with Find, no action) maps a terrain to an animal met there while hunting, as long as the player misses one of
	// the RepeatUntil objects it carries.
	Beasts map[string]string `yaml:"beasts,omitempty"`
	// Bare names equipment slots that must be empty. ByHour: the hour picks the outcome, in turn, instead of the draw.
	Bare   []string `yaml:"bare,omitempty"`
	ByHour bool     `yaml:"by_hour,omitempty"`
	// MinVitals must be reached; Refusal is said instead of what is missing (Equipped, MinVitals). SetVitals lowers a vital
	// to a value. Vanish: the character leaves the room until the next game in the ruins.
	MinVitals map[Vital]int `yaml:"min_vitals,omitempty"`
	Refusal   string        `yaml:"refusal,omitempty"`
	SetVitals map[Vital]int `yaml:"set_vitals,omitempty"`
	Vanish    bool          `yaml:"vanish,omitempty"`
	// Again (with Reopen) is given back, alone, up to the step AgainUntil included, when the player lost it.
	Again      map[string]int `yaml:"again,omitempty"`
	AgainUntil string         `yaml:"again_until,omitempty"`
	AgainText  string         `yaml:"again_text,omitempty"`
	// Duel is the chance to win the step, played on the player's health and weapon; DuelLost is said otherwise.
	Duel     float64 `yaml:"duel,omitempty"`
	DuelLost string  `yaml:"duel_lost,omitempty"`
	// Forever: the step stays current to the end of the season. Bless is an item whose lasting effect the step gives; the
	// action comes back once it is over.
	Forever bool   `yaml:"forever,omitempty"`
	Bless   string `yaml:"bless,omitempty"`
	// Fire: the camp fire must burn. Turns maps an item to the one it becomes at the last repetition; Fail is the chance
	// that it is lost instead, with FailText, and the quest starts over (the giant egg, forum:41324).
	Fire     bool              `yaml:"fire,omitempty"`
	Turns    map[string]string `yaml:"turns,omitempty"`
	Fail     float64           `yaml:"fail,omitempty"`
	FailText string            `yaml:"fail_text,omitempty"`
	Text     string            `yaml:"text,omitempty"` // dialogue shown in #resultat
	Source   string            `yaml:"source"`
}

// QuestWhere is the place of a step: a terrain, a cell of an island, an invariable room of a ruin, the camp, or
// anywhere when empty.
type QuestWhere struct {
	Island   string   `yaml:"island,omitempty"`
	Cell     string   `yaml:"cell,omitempty"`
	Terrain  string   `yaml:"terrain,omitempty"`
	Terrains []string `yaml:"terrains,omitempty"` // any of them
	Ruin     string   `yaml:"ruin,omitempty"`     // a cell kind of the ruin plan (inside the ruins of Island)
	Choice   string   `yaml:"choice,omitempty"`   // the choice made in that room (RuinAction.Opens)
	Camp     bool     `yaml:"camp,omitempty"`
	// Treasure: the cell shown by the treasure map, drawn per player on his start island (guess).
	Treasure bool `yaml:"treasure,omitempty"`
}

// QuestAction is the action of a step, shown like the actions of the cell.
type QuestAction struct {
	Name          string `yaml:"name"`
	Image         string `yaml:"image,omitempty"`
	RetroID       int    `yaml:"retro_id"`
	RetroIDSource string `yaml:"retro_id_source"`
}

// QuestActionID is the action id of a step.
func QuestActionID(quest, step string) string { return "quete__" + quest + "__" + step }

func loadQuests(dir string, c *Content) error {
	files, err := filepath.Glob(filepath.Join(dir, "quests", "*.yaml"))
	if err != nil {
		return err
	}
	sort.Strings(files)
	q := Quests{ByID: map[string]Quest{}, Steps: map[string]QuestStepRef{}, ByRetroID: map[int]string{}}
	for _, f := range files {
		var x Quest
		if err := readYAML(dir, "quests/"+filepath.Base(f), &x); err != nil {
			return err
		}
		if _, dup := q.ByID[x.ID]; dup || x.ID == "" {
			return fmt.Errorf("quests/%s: empty or duplicate id %q", filepath.Base(f), x.ID)
		}
		q.ByID[x.ID] = x
		q.List = append(q.List, x)
		for i, st := range x.Steps {
			id := QuestActionID(x.ID, st.ID)
			if _, dup := q.Steps[id]; dup {
				return fmt.Errorf("quests/%s: duplicate step %q", filepath.Base(f), st.ID)
			}
			q.Steps[id] = QuestStepRef{Quest: x.ID, Step: i}
			if !st.Find {
				q.ByRetroID[st.Action.RetroID] = id
			}
		}
	}
	sort.Slice(q.List, func(i, j int) bool { return q.List[i].ID < q.List[j].ID })
	c.Quests = q
	return nil
}

func (v *validator) validateQuests() {
	seen := map[int]string{}
	for _, q := range v.c.Quests.List {
		file := "quests/" + q.ID + ".yaml"
		v.source(file, q.ID, q.Source)
		for _, r := range q.Requires {
			if _, ok := v.c.Quests.ByID[r]; !ok {
				v.add(file, q.ID, "requires unknown quest %q", r)
			}
		}
		if q.Unlocks != "" && q.Unlocks != "namoha" {
			v.add(file, q.ID, "unknown unlock %q", q.Unlocks)
		}
		if len(q.Steps) == 0 {
			v.add(file, q.ID, "no step")
		}
		if q.From != "" || q.Until != "" {
			v.season(file, q.ID, q.From, q.Until)
		}
		for from, to := range q.Leaves {
			v.thing(file, q.ID, from)
			if to != "" {
				v.thing(file, q.ID, to)
			}
		}
		for _, st := range q.Steps {
			id := q.ID + "/" + st.ID
			v.source(file, id, st.Source)
			if !st.Find {
				a := st.Action
				switch {
				case a.Name == "":
					v.add(file, id, "no action name")
				case a.RetroIDSource != "retro" && (a.RetroID < 4000 || a.RetroID > 4999):
					v.add(file, id, "retro_id %d outside 4000-4999", a.RetroID)
				case a.RetroIDSource == "retro" && a.RetroID <= 0:
					v.add(file, id, "retro_id %d", a.RetroID)
				case seen[a.RetroID] != "":
					v.add(file, id, "retro_id %d already used by %s", a.RetroID, seen[a.RetroID])
				default:
					seen[a.RetroID] = id
				}
				if a.RetroIDSource != "guess" && a.RetroIDSource != "retro" {
					v.add(file, id, "invalid retro_id_source %q", a.RetroIDSource)
				}
			}
			w := st.Where
			if w.Island != "" {
				if _, ok := v.c.Islands[w.Island]; !ok {
					v.add(file, id, "unknown island %q", w.Island)
				}
			}
			if w.Cell != "" {
				if _, _, err := ParseCell(w.Cell); err != nil || w.Island == "" {
					v.add(file, id, "bad cell %q (an island is needed)", w.Cell)
				}
			}
			v.outcomes(file, id, st.Outcomes)
			for t, a := range st.Beasts {
				if _, ok := v.c.Terrains[t]; !ok || !v.isAnimal(a) {
					v.add(file, id, "beast %q on terrain %q: unknown", a, t)
				}
			}
			for _, t := range w.Terrains {
				if _, ok := v.c.Terrains[t]; !ok {
					v.add(file, id, "unknown terrain %q", t)
				}
			}
			if it, ok := v.c.Items[st.Bless]; st.Bless != "" && (!ok || it.Use == nil || !it.Use.Timed()) {
				v.add(file, id, "bless %q: not an item with a lasting effect", st.Bless)
			}
			if st.Forever && q.From == "" {
				v.add(file, id, "a step without end needs a season")
			}
			if w.Terrain != "" {
				if _, ok := v.c.Terrains[w.Terrain]; !ok {
					v.add(file, id, "unknown terrain %q", w.Terrain)
				}
			}
			if w.Ruin != "" && (w.Island == "" || v.c.Ruins.FixedRoom(w.Ruin, w.Island) == "") {
				v.add(file, id, "unknown ruin room %q on %q", w.Ruin, w.Island)
			}
			for _, m := range []map[string]int{st.Needs, st.Consumes, st.ConsumesPerLevel, st.Gives, st.RepeatUntil} {
				for ref := range m {
					v.thing(file, id, ref)
				}
			}
			for _, ref := range st.Equipped {
				v.thing(file, id, ref)
			}
			for vt := range st.Vitals {
				if !validVitals[vt] {
					v.add(file, id, "unknown vital %q", vt)
				}
			}
			for from, to := range st.Turns {
				v.thing(file, id, from)
				if to != "" { // "": the object is gone
					v.thing(file, id, to)
				}
				if st.Needs[from] < 1 {
					v.add(file, id, "turns %q, which the step does not need", from)
				}
			}
			if st.Fail < 0 || st.Fail > 1 || (st.Fail > 0) != (st.FailText != "") || (st.Fail > 0 && len(st.Turns) == 0) {
				v.add(file, id, "fail needs a chance, a fail_text and turns")
			}
			if st.Fire && !w.Camp {
				v.add(file, id, "a fire step happens at the camp")
			}
			for id := range st.Again {
				v.thing(file, q.ID, id)
			}
			if len(st.Again) > 0 && !slices.ContainsFunc(q.Steps, func(o QuestStep) bool { return o.ID == st.AgainUntil }) {
				v.add(file, id, "again_until %q: unknown step", st.AgainUntil)
			}
			if st.Duel < 0 || st.Duel > 1 || (st.Duel > 0) != (st.DuelLost != "") {
				v.add(file, id, "duel %v without a text, or out of 0-1", st.Duel)
			}
			if st.ByHour && len(st.Outcomes) == 0 {
				v.add(file, id, "by_hour without outcomes")
			}
			if st.Find && len(st.Gives) == 0 && len(st.Beasts) == 0 {
				v.add(file, id, "a find step gives nothing")
			}
		}
	}
}
