package game

// Plan 4b owns this file: quests as step machines described in data.

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// QuestProgress is a player's progress in one quest (State.Quests, by quest id).
type QuestProgress struct {
	Step  string `json:",omitempty"` // current step id, "" before the first
	Done  bool   `json:",omitempty"`
	Count int    `json:",omitempty"` // times the current step was done (Repeat)
	// Wounds is the life left of the animals of the pack and of the boss already fought, 0 once dead (never changed in
	// place: the copies of a state share it).
	Wounds map[string]int `json:",omitempty"`
	Day    string         `json:",omitempty"` // day (cfg.Location) the current step was last done (Daily)
}

// cloneQuests deep-copies the quest progress; clone() of the state calls it.
func cloneQuests(m map[string]QuestProgress) map[string]QuestProgress { return cloneMap(m) }

// QuestAt reports the current step of quest id (for the Haka offers of 4a); false while the quest is not under way.
// A quest is under way as soon as it is open to the player (advanceQuests puts it on its first step: the avis de
// recherche of « Au voleur ! » is offered at step « traces »), until it is finished.
func QuestAt(s *State, id string) (step string, ok bool) {
	p, started := s.Quests[id]
	if !started || p.Done {
		return "", false
	}
	return p.Step, true
}

// questWants reports whether quest id is under way at a step that needs or consumes item, which the player lacks: the
// quest offers of Haka (4a) are shown at that step only (avis de recherche at « traces », gant vert and parchemin
// tacheté de rouge at « amanites »).
func questWants(s *State, c *content.Content, cfg config.Config, id, item string) bool {
	q, ok := c.Quests.ByID[id]
	if !ok {
		return false
	}
	if _, ok := QuestAt(s, id); !ok {
		return false
	}
	i, ok := questStep(s, cfg, q)
	if !ok {
		return false
	}
	st := q.Steps[i]
	need := st.Needs[item] + st.Consumes[item] + st.ConsumesPerLevel[item]*max(s.Level, 1)
	return need > 0 && s.Inventory[item] < need
}

// advanceQuests, in Advance (through advanceRuin): every quest open to the player and not started is put on its first
// step; a repeatable quest done starts over.
func advanceQuests(s *State, c *content.Content, cfg config.Config, now time.Time) {
	for _, q := range c.Quests.List {
		if q.From != "" {
			seasonQuest(s, q, cfg, now)
			continue
		}
		if p, started := s.Quests[q.ID]; started && (p.Step != "" || p.Done) {
			continue
		}
		if _, ok := questStep(s, cfg, q); ok {
			setQuest(s, q.ID, QuestProgress{Step: q.Steps[0].ID})
		}
	}
}

// QuestDone reports whether the player finished quest id.
func QuestDone(s *State, id string) bool { return s.Quests[id].Done }

// questUnlocked reports whether a finished quest unlocks effect ("namoha").
func questUnlocked(s *State, c *content.Content, effect string) bool {
	for _, q := range c.Quests.List {
		if q.Unlocks == effect && s.Quests[q.ID].Done {
			return true
		}
	}
	return false
}

// questStep is the current step of q for the player, false when none is open (locked, finished once-quest, closed
// by quests.closed while not begun).
func questStep(s *State, cfg config.Config, q content.Quest) (int, bool) {
	if q.Window || len(q.Steps) == 0 {
		return 0, false // temporary quests wait for an admin window (none in this plan)
	}
	p, started := s.Quests[q.ID]
	if q.From != "" && !started {
		return 0, false // opened by advanceQuests at its season
	}
	if cfg.World.Quests.QuestClosed(q.ID) && questNotBegun(q, p) {
		return 0, false
	}
	if !started || p.Done || p.Step == "" {
		if p.Done && q.Once {
			return 0, false
		}
		if s.Level < q.MinLevel {
			return 0, false
		}
		for _, r := range q.Requires {
			if !s.Quests[r].Done {
				return 0, false
			}
		}
		return 0, true
	}
	for i, st := range q.Steps {
		if st.ID == p.Step {
			return i, true
		}
	}
	return 0, false // a step removed from the data: the quest waits (Repair could reset it)
}

// questNotBegun reports whether p has not done anything in q yet: absent, finished, or put on the first step by
// advanceQuests without a single action (a closed quest is then hidden again).
func questNotBegun(q content.Quest, p QuestProgress) bool {
	return p.Done || p.Step == "" || (p.Step == q.Steps[0].ID && p.Count == 0 && p.Day == "")
}

// questProgress is the progress the current step starts from (a finished repeatable quest starts over).
func questProgress(s *State, q content.Quest) QuestProgress {
	p := s.Quests[q.ID]
	if p.Done || p.Step == "" {
		return QuestProgress{Step: q.Steps[0].ID}
	}
	return p
}

// questWhere reports whether the player stands where the step happens.
func questWhere(s *State, c *content.Content, w content.QuestWhere) bool {
	if s.Ruin != nil {
		if w.Ruin == "" || w.Island != s.Ruin.Island || w.Choice != s.Ruin.Choice || s.Ruin.Done[s.Ruin.Cell] {
			return false
		}
		cell, _ := c.Ruins.Plans[s.Ruin.Island].Cell(s.Ruin.Cell)
		return cell.Kind == w.Ruin
	}
	switch {
	case w.Ruin != "":
		return false
	case w.Treasure:
		p, ok := TreasureCell(s, c)
		return ok && s.Pos == p
	case w.Camp && !atCamp(s):
		return false
	case w.Island != "" && s.Pos.Island != w.Island:
		return false
	case w.Cell != "" && content.CellLabel(s.Pos.Row, s.Pos.Col) != w.Cell:
		return false
	}
	if len(w.Terrains) > 0 {
		t, ok := playerTerrain(s, c, s.Pos)
		return ok && slices.Contains(w.Terrains, t.ID)
	}
	if w.Terrain != "" {
		t, ok := playerTerrain(s, c, s.Pos)
		return ok && t.ID == w.Terrain
	}
	return true
}

// questReopened reports whether a step already passed offers its action again (QuestStep.Reopen).
func questReopened(s *State, q content.Quest, i int, st content.QuestStep) bool {
	if len(st.Again) > 0 {
		last := slices.IndexFunc(q.Steps, func(o content.QuestStep) bool { return o.ID == st.AgainUntil })
		return st.Reopen && i <= last && !ownsAll(s, st.Again)
	}
	return st.Reopen && !ownsAll(s, st.RepeatUntil)
}

// questActions are the actions of the current quest steps on the player's cell (or in the ruin room).
func questActions(s *State, c *content.Content, cfg config.Config, now time.Time) []content.Action {
	today := gameDay(cfg, now)
	var out []content.Action
	for _, q := range c.Quests.List {
		i, ok := questStep(s, cfg, q)
		if !ok {
			continue
		}
		for j, st := range q.Steps[:i+1] {
			if j != i && !questReopened(s, q, i, st) {
				continue
			}
			if st.Find || !questWhere(s, c, st.Where) {
				continue
			}
			if st.Daily && questProgress(s, q).Day == today {
				continue
			}
			if st.Bless != "" && buffActive(s, st.Bless) {
				continue
			}
			out = append(out, content.Action{ID: content.QuestActionID(q.ID, st.ID), Name: st.Action.Name, Kind: "quest_step",
				Image: st.Action.Image, Energy: st.Energy, RetroID: st.Action.RetroID, RetroIDSource: st.Action.RetroIDSource,
				CampOnly: st.Where.Camp, Source: st.Source}) // the camp steps are on campement.html (wiki: « dans l'onglet campement »)
		}
	}
	return out
}

// questActionID maps a retro id to a quest action.
func questActionID(c *content.Content, retroID int) (string, bool) {
	id, ok := c.Quests.ByRetroID[retroID]
	return id, ok
}

// doQuest performs an action of kind quest_*: it checks everything, then pays, gives and advances the step, all on the
// working copy of Do (a refusal leaves the state untouched).
func doQuest(s *State, c *content.Content, cfg config.Config, r RNG, act content.Action, in Input, now time.Time, res *Result) error {
	ref, ok := c.Quests.Steps[act.ID]
	if !ok {
		return refuse("Action inconnue.")
	}
	q := c.Quests.ByID[ref.Quest]
	i, open := questStep(s, cfg, q)
	if !open || ref.Step > i {
		return refuse("Cette action n'est pas possible ici.")
	}
	st := q.Steps[ref.Step]
	reopened := ref.Step < i
	if (reopened && !questReopened(s, q, i, st)) || !questWhere(s, c, st.Where) || st.Find {
		return refuse("Cette action n'est pas possible ici.")
	}
	if reopened && len(st.Again) > 0 {
		res.Messages = append(res.Messages, st.AgainText)
		for _, id := range sortedIDs(st.Again) {
			giveFound(s, c, res, id, st.Again[id])
		}
		return nil
	}
	p := questProgress(s, q)
	today := gameDay(cfg, now)
	if st.Daily && p.Day == today {
		return refuse("Vous avez déjà fait cela aujourd'hui.")
	}
	level := max(s.Level, 1)
	cost := map[string]int{}
	for id, n := range st.Consumes {
		cost[id] += n
	}
	for id, n := range st.ConsumesPerLevel {
		cost[id] += n * level
	}
	switch {
	case s.Vitals[content.Energie] < act.Energy:
		return refuse("Vous n'avez pas assez d'énergie.")
	case s.AP < st.APCost:
		return refuse("Il vous faut %d points d'aventure.", st.APCost)
	}
	if st.Bless != "" && buffActive(s, st.Bless) {
		return refuse("La bénédiction du printemps est encore sur vous.")
	}
	if st.Fire && !FireLit(s, now) {
		return refuse("Il faut d'abord allumer un feu dans votre campement.")
	}
	for _, slot := range st.Bare {
		if id := s.Equipped[slot]; id != "" && s.Inventory[id] > 0 {
			return refuse("Vous devez vous présenter sans arme ni chaussures.")
		}
	}
	for _, id := range st.Equipped {
		if !questEquipped(s, id) {
			if st.Refusal != "" {
				return refuse("%s", st.Refusal)
			}
			return refuse("Vous devez être équipé : %s.", Name(c, id))
		}
	}
	for v, n := range st.MinVitals {
		if s.Vitals[v] < n {
			return refuse("%s", st.Refusal)
		}
	}
	for _, id := range sortedIDs(st.Needs) {
		if s.Inventory[id] < st.Needs[id] {
			return refuse("Il vous manque %d %s.", st.Needs[id]-s.Inventory[id], Name(c, id))
		}
	}
	for _, id := range sortedIDs(cost) {
		if s.Inventory[id] < cost[id] {
			return refuse("Il vous manque %d %s.", cost[id]-s.Inventory[id], Name(c, id))
		}
	}
	// Everything is there: pay, then give.
	s.Vitals[content.Energie] -= act.Energy // st.Energy after the event multipliers (4a)
	if st.Boss != "" && !questFight(s, c, cfg, r, st, &p, now, res) {
		setQuest(s, q.ID, p)
		return nil
	}
	if st.Duel > 0 && !duel(s, c, r, st, res) {
		return nil
	}
	for _, id := range sortedIDs(cost) {
		if s.Inventory[id] -= cost[id]; s.Inventory[id] <= 0 {
			delete(s.Inventory, id)
		}
	}
	s.AP -= st.APCost
	if st.APLoss > 0 {
		lost := min(st.APLoss, s.AP) // never below 0
		s.AP -= lost
		res.Messages = append(res.Messages, fmt.Sprintf("Vous perdez %d points d'aventure.", lost))
	}
	res.Messages = append(res.Messages, st.Action.Name+".")
	if st.Text != "" {
		res.Messages = append(res.Messages, st.Text)
	}
	for _, id := range sortedIDs(st.Gives) {
		n := st.Gives[id]
		if st.Gather {
			open := cfg
			open.GatherBonusCap = math.MaxFloat64 // the gratte-algues parfait alone is above the cap
			n = int(math.Round(float64(n) * (1 + gatherBonusAt(s, c, open, id, now))))
		}
		giveFound(s, c, res, id, n)
	}
	if len(st.Outcomes) > 0 {
		o := pickOutcome(st.Outcomes, r)
		if st.ByHour {
			o = st.Outcomes[now.In(location(cfg)).Hour()%len(st.Outcomes)]
		}
		applyRuinOutcome(s, c, cfg, r, o, now, res)
	}
	if s.Ruin != nil && (s.Ruin.Island != templeIsland || st.Vanish) { // the room is done, and its gate opens (salle du lâcher de papillons)
		if s.Ruin.Done == nil {
			s.Ruin.Done = map[string]bool{}
		}
		s.Ruin.Done[s.Ruin.Cell], res.Reload = true, true
	}
	if ap := st.AP + st.APPerLevel*level; ap > 0 {
		s.AP += ap
		res.Messages = append(res.Messages, fmt.Sprintf("Vous gagnez %d points d'aventure.", ap))
	}
	for v, d := range st.Vitals {
		addVital(s, v, d)
	}
	for v, n := range st.SetVitals {
		s.Vitals[v] = min(s.Vitals[v], n)
	}
	if s.Ruin != nil {
		res.Reload = true // the next step may be in the same room
	}
	if s.Vitals[content.Sante] == 0 && !s.InComa {
		enterComa(s, cfg, now)
	}
	if st.Bless != "" {
		addBuff(s, cfg, st.Bless, c.Items[st.Bless].Use, now)
	}
	if reopened { // the current step goes on
		return nil
	}
	p.Count++
	p.Day = today
	if st.Forever {
		setQuest(s, q.ID, p)
		return nil
	}
	if (st.Repeat == 0 || p.Count >= st.Repeat) && ownsAll(s, st.RepeatUntil) {
		if !questTurn(s, c, r, st, res) {
			delete(s.Quests, q.ID) // back to the first step
			return nil
		}
		advanceQuest(s, c, q, i, &p, res)
	} else if st.Repeat > 0 {
		res.Messages = append(res.Messages, fmt.Sprintf("(%d / %d)", p.Count, st.Repeat))
	}
	setQuest(s, q.ID, p)
	if p.Done && !q.Once {
		delete(s.Quests, q.ID) // a repeatable quest starts over (QuestAt: "")
	}
	return nil
}

// questFight is one fight of a step with a pack: an animal still standing, drawn at random (guess), then the boss. It
// records the wounds in p and reports whether the boss fell.
func questFight(s *State, c *content.Content, cfg config.Config, r RNG, st content.QuestStep, p *QuestProgress, now time.Time, res *Result) bool {
	standing := func(id string) bool { left, hurt := p.Wounds[id]; return !hurt || left > 0 }
	var pack []string
	for _, id := range st.Pack {
		if standing(id) {
			pack = append(pack, id)
		}
	}
	id := st.Boss
	if len(pack) > 0 {
		id = pack[r.Intn(len(pack))]
	}
	if !woundedFight(s, c, cfg, r, id, p, now, res) {
		return false
	}
	if n := len(pack); n > 1 { // texts of the remake
		res.Messages = append(res.Messages, fmt.Sprintf("Il reste %d bête(s) dans la meute.", n-1))
	} else if n == 1 {
		res.Messages = append(res.Messages, "La meute est tombée : le "+strings.ToLower(c.Animals[st.Boss].Name)+" est à découvert.")
	}
	return id == st.Boss
}

func ownsAll(s *State, m map[string]int) bool {
	for id, n := range m {
		if s.Inventory[id] < n {
			return false
		}
	}
	return true
}

func questEquipped(s *State, id string) bool {
	for _, e := range s.Equipped {
		if e == id && s.Inventory[id] > 0 {
			return true
		}
	}
	return false
}

func giveFound(s *State, c *content.Content, res *Result, id string, q int) {
	if q <= 0 {
		return
	}
	if s.Inventory == nil {
		s.Inventory = map[string]int{}
	}
	s.Inventory[id] += q
	if res.Found == nil {
		res.Found = map[string]int{}
	}
	res.Found[id] += q
	res.Messages = append(res.Messages, fmt.Sprintf("Vous trouvez %d x %s.", q, Name(c, id)))
}

// advanceQuest moves p to the step after i, or finishes the quest.
func advanceQuest(s *State, c *content.Content, q content.Quest, i int, p *QuestProgress, res *Result) {
	p.Count, p.Day, p.Wounds = 0, "", nil
	if i+1 < len(q.Steps) {
		p.Step = q.Steps[i+1].ID
		return
	}
	p.Step, p.Done = "", true
	res.Messages = append(res.Messages, "Quête terminée : "+q.Name+".")
	if q.Unlocks == "namoha" {
		discoverIsland(s, namohaIsland)
	}
}

func setQuest(s *State, id string, p QuestProgress) {
	if s.Quests == nil {
		s.Quests = map[string]QuestProgress{}
	}
	s.Quests[id] = p
}

// questOnMove: the « find » steps (pieces of the treasure map) give a missing item at random after a move, with a
// generator derived from the player and the instant (the request RNG is untouched).
func questOnMove(s *State, c *content.Content, cfg config.Config, now time.Time, res *Result) {
	chance := cfg.World.Ruins.TreasureFindChance
	if chance <= 0 {
		return
	}
	for _, q := range c.Quests.List {
		i, ok := questStep(s, cfg, q)
		if !ok || !q.Steps[i].Find || len(q.Steps[i].Beasts) > 0 {
			continue
		}
		st := q.Steps[i]
		r := NewRNG(WorldSeed(cfg, fmt.Sprintf("find:%s:%d:%d", q.ID, s.Seed, now.UnixNano())))
		if r.Float64() >= chance {
			continue
		}
		var missing []string
		for _, id := range sortedIDs(st.Gives) {
			if s.Inventory[id] < st.Gives[id] {
				missing = append(missing, id)
			}
		}
		p := questProgress(s, q)
		if len(missing) > 0 {
			id := missing[r.Intn(len(missing))]
			giveFound(s, c, res, id, st.Gives[id]-s.Inventory[id])
		}
		if ownsAll(s, st.Gives) {
			advanceQuest(s, c, q, i, &p, res)
		}
		setQuest(s, q.ID, p)
	}
}

// TreasureCell is the cell shown by the treasure map: a land cell of the start island, drawn from the player's seed
// (guess: the wiki only says « l'endroit indiqué par la carte »).
func TreasureCell(s *State, c *content.Content) (Pos, bool) {
	var cells []Pos
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			p := Pos{Island: s.Start.Island, Row: row, Col: col}
			if t, ok := terrainAt(c, p); ok && !t.Marine && t.ID != CrashSiteTerrain {
				cells = append(cells, p)
			}
		}
	}
	if len(cells) == 0 {
		return Pos{}, false
	}
	return cells[NewRNG(s.Seed^0x7e5041).Intn(len(cells))], true
}

// woundedFight fights the animal id, whose wounds are kept in p from one fight to the next, and reports its death.
func woundedFight(s *State, c *content.Content, cfg config.Config, r RNG, id string, p *QuestProgress, now time.Time, res *Result) bool {
	a := c.Animals[id]
	if left, hurt := p.Wounds[id]; hurt {
		a.LifeMin, a.LifeMax = left, left
	}
	res.Messages = append(res.Messages, "Un animal vous attaque : "+a.Name+" !")
	fight(s, c, cfg, r, a, now, res)
	left := res.Combat.Life
	for _, rd := range res.Combat.Rounds {
		left -= rd.PlayerHit
	}
	wounds := map[string]int{id: max(left, 0)}
	for k, v := range p.Wounds {
		if k != id {
			wounds[k] = v
		}
	}
	p.Wounds = wounds
	return left <= 0
}

// beastChance is the chance that a hunt meets the beast of a quest (« en étant chanceux », guess).
const beastChance = 0.25

// questBeast plays the hunt of a beast of a current quest step on the player's terrain; false: an ordinary hunt.
func questBeast(s *State, c *content.Content, cfg config.Config, r RNG, terrain string, now time.Time, res *Result) bool {
	for _, q := range c.Quests.List {
		i, ok := questStep(s, cfg, q)
		if !ok {
			continue
		}
		id := q.Steps[i].Beasts[terrain]
		if id == "" || !slices.ContainsFunc(sortedIDs(c.Animals[id].Loot), func(x string) bool {
			return q.Steps[i].RepeatUntil[x] > s.Inventory[x]
		}) {
			continue
		}
		if r.Float64() >= beastChance {
			continue
		}
		p := questProgress(s, q)
		if woundedFight(s, c, cfg, r, id, &p, now, res) && ownsAll(s, q.Steps[i].RepeatUntil) {
			advanceQuest(s, c, q, i, &p, res)
			res.Messages = append(res.Messages, "Vous avez tous les morceaux de la chimère.")
		}
		setQuest(s, q.ID, p)
		return true
	}
	return false
}
