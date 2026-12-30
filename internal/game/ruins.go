package game

// Plan 4b owns this file: ruins and their labyrinths.

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// RuinRun is a player's game in the ruins (State.Ruin, nil outside).
type RuinRun struct {
	Island  string
	Cell    string          // A1..I9 of the ruin plan
	Session string          // World.RuinSession when the player entered
	Done    map[string]bool `json:",omitempty"` // cells whose room action was done in this game
	Notes   string          `json:",omitempty"` // the melody played so far on the ocarina (elu.go)
	Seed    int64           `json:",omitempty"` // of this game (the riddle of the temple)
	Choice  string          `json:",omitempty"` // the choice made in the current room (RuinAction.Opens)
}

// clone deep-copies r (nil stays nil); clone() of the state calls it.
func (r *RuinRun) clone() *RuinRun {
	if r == nil {
		return nil
	}
	out := *r
	out.Done = cloneMap(r.Done)
	return &out
}

// Ruin actions that are not room actions. The entry is a#176 on the retro (joueur autonome, Marae huna D-8, Sunday
// 2026-11-29 00:21, absent on Tuesday 2026-12-01; same icon actions/176 on forum:42408). The exit is a guess in the
// range of plan 4b (3000-4999); the moves keep the arrows 36 (G), 37 (C) and 38 (D).
const (
	RuinTerrain      = "ruine"
	ActionRuinEnter  = "entrer_dans_les_ruines"
	ActionRuinExit   = "sortir_des_ruines"
	ruinEnterRetroID = 176
	ruinExitRetroID  = 3999
	ruinLionsKind    = "armoire_aux_lions"
)

// RuinDirs maps the arrows of the ruins to the exits: NO -> gauche, N -> centre, NE -> droite (guess).
var RuinDirs = map[string]string{"no": "G", "n": "C", "ne": "D"}

func ruinEnterAction(cfg config.Config) content.Action {
	return content.Action{ID: ActionRuinEnter, Name: "Entrer dans les ruines", Kind: "ruin_enter", Image: "Entrer_dans_les_ruines.gif",
		Energy: cfg.World.Ruins.EntryEnergy, RetroID: ruinEnterRetroID, RetroIDSource: "retro", Source: "wiki"}
}

var ruinExitAction = content.Action{ID: ActionRuinExit, Name: "Sortir des ruines", Kind: "ruin_exit", Image: "Sortir_des_ruines.gif",
	RetroID: ruinExitRetroID, RetroIDSource: "guess", Source: "wiki"}

// ruinsCalendar opens the ruins every cfg.World.Ruins.Weekday (Sunday), 00:00 to 24:00 (cfg.Location): the day is
// retro ([J]accueil.html:299), the hours a guess. from is the start of the window.
func ruinsCalendar(cfg config.Config, now time.Time) (open bool, from time.Time) {
	loc := location(cfg)
	if now.In(loc).Weekday() != cfg.World.Ruins.Weekday {
		return false, time.Time{}
	}
	return true, localMidnight(now, loc)
}

// RuinRoom is the room of a cell of the player's game: drawn in its category with a seed of (island, session, cell),
// the same for every player during a session (guess), or the invariable room of the cell. "" for a shortcut.
func RuinRoom(c *content.Content, cfg config.Config, run *RuinRun, label string) string {
	if run == nil {
		return ""
	}
	cell, ok := c.Ruins.Plans[run.Island].Cell(label)
	if !ok || cell.Kind == content.RuinShortcut {
		return ""
	}
	if !c.Ruins.RoomCategory(cell.Kind) {
		return c.Ruins.FixedRoom(cell.Kind, run.Island)
	}
	rooms := c.Ruins.CategoryRooms(cell.Kind, run.Island)
	if len(rooms) == 0 {
		return ""
	}
	r := NewRNG(WorldSeed(cfg, "ruins:"+run.Island+":"+run.Session+":"+label))
	return rooms[r.Intn(len(rooms))]
}

// RuinExitsOpen lists the exits (G, C, D) the player can take from the current cell: none while a gated room (porte
// bleue) is closed.
func RuinExitsOpen(c *content.Content, cfg config.Config, run *RuinRun) []string {
	if run == nil {
		return nil
	}
	cell, ok := c.Ruins.Plans[run.Island].Cell(run.Cell)
	if !ok {
		return nil
	}
	if room := c.Ruins.Rooms[RuinRoom(c, cfg, run, run.Cell)]; room.Gate && !run.Done[run.Cell] {
		return nil
	}
	var out []string
	for _, d := range content.RuinExits {
		if cell.Exit(d) != "" {
			out = append(out, d)
		}
	}
	return out
}

// ruinRoomActions are the actions of the current room, until one of them is done (once per cell and per game).
func ruinRoomActions(s *State, c *content.Content, cfg config.Config) []content.Action {
	run := s.Ruin
	if run.Done[run.Cell] {
		return nil
	}
	room := c.Ruins.Rooms[RuinRoom(c, cfg, run, run.Cell)]
	var out []content.Action
	for _, a := range room.Actions {
		if (a.Note != "" && s.Inventory[content.Ocarina] <= 0) || (a.Offered && !ownsAll(s, a.Requires)) {
			continue
		}
		if !inChoice(room, a, run.Choice) || (len(a.Islands) > 0 && !containsString(a.Islands, run.Island)) {
			continue
		}
		energy := a.Energy
		if cell, _ := c.Ruins.Plans[run.Island].Cell(run.Cell); cell.Kind == ruinLionsKind {
			energy = cfg.World.Ruins.LionsEnergy
		}
		out = append(out, content.Action{ID: a.ID, Name: a.Name, Kind: "ruin_room", Image: a.Image, Energy: energy,
			RetroID: a.RetroID, RetroIDSource: a.RetroIDSource, Source: a.Source})
	}
	return out
}

// inChoice reports whether a is offered after choice: the actions in it, and the other free choices when it was free too
// (one category of trades after another; the riddle, paid with a bag, stands alone).
func inChoice(room content.RuinRoom, a content.RuinAction, choice string) bool {
	if a.In == choice || choice == "" {
		return a.In == choice
	}
	return a.Opens != "" && a.Opens != choice && len(a.Consumes) == 0 &&
		slices.ContainsFunc(room.Actions, func(o content.RuinAction) bool { return o.Opens == choice && len(o.Consumes) == 0 })
}

// ruinAvailable replaces Available while the player is in a ruin (ok true): room actions, quest steps of the room,
// exit. The moves (arrows G/C/D) and « Manger » are shown apart (#deplacement-fleche-ruine, #manger-ruine).
func ruinAvailable(s *State, c *content.Content, cfg config.Config, now time.Time) ([]content.Action, bool) {
	if s.Ruin == nil {
		return nil, false
	}
	out := ruinRoomActions(s, c, cfg)
	out = append(out, questActions(s, c, cfg, now)...)
	return append(out, ruinExitAction), true
}

// ruinDo takes over Do while the player is in a ruin (handled true): moves G/C/D (ids 36-38), rooms, exit. Outside, it
// only answers the entry when the ruins are closed. « Manger » goes on to Do.
func ruinDo(s *State, c *content.Content, cfg config.Config, r RNG, in Input, now time.Time, res *Result) (bool, error) {
	if s.Ruin == nil {
		if in.Action == ActionRuinEnter && !s.InComa {
			return true, enterRuin(s, c, cfg, now, res)
		}
		return false, nil
	}
	if s.InComa {
		return false, nil
	}
	switch in.Action {
	case ActionEat:
		return false, nil
	case "se_deplacer":
		return true, moveInRuin(s, c, cfg, in.Dir, now, res)
	case ActionRuinExit:
		leaveRuin(s, res, "Vous sortez "+ruinPlace(s)+".")
		return true, nil
	}
	for _, a := range ruinRoomActions(s, c, cfg) {
		if a.ID == in.Action {
			a.Energy = actionEnergy(s, c, cfg, a, now) // events (4a)
			return true, doRuinRoom(s, c, cfg, r, a, now, res)
		}
	}
	for _, a := range questActions(s, c, cfg, now) {
		if a.ID == in.Action {
			a.Energy = actionEnergy(s, c, cfg, a, now) // events (4a)
			if s.Vitals[content.Energie] < a.Energy {
				return true, refuse("Vous n'avez pas assez d'énergie.")
			}
			if err := doQuest(s, c, cfg, r, a, in, now, res); err != nil {
				return true, err
			}
			if s.InComa { // a quest step can make the player fall: the coma takes him out of the ruins
				s.Ruin = nil
				res.Reload = true
			}
			return true, nil
		}
	}
	if _, ok := c.Ruins.Actions[in.Action]; ok {
		return true, refuse("Vous avez déjà fouillé cette salle.")
	}
	return true, refuse("Cette action n'est pas possible ici.")
}

// ruinActions are the dynamic ruin actions of the cell: « Entrer dans les ruines » on the ruine terrain of an island
// that has a plan, while the ruins are open.
func ruinActions(s *State, c *content.Content, cfg config.Config, now time.Time) []content.Action {
	if s.Ruin != nil || !onRuinCell(s, c) || !WorldAt(c, cfg, now).RuinsOpen {
		return nil
	}
	return []content.Action{ruinEnterAction(cfg)}
}

func onRuinCell(s *State, c *content.Content) bool {
	t, ok := terrainAt(c, s.Pos)
	if !ok || t.ID != RuinTerrain {
		return false
	}
	_, ok = c.Ruins.Plans[s.Pos.Island]
	return ok
}

// ruinActionID maps a retro id to a ruin action: entry, exit, room actions.
func ruinActionID(c *content.Content, retroID int) (string, bool) {
	switch retroID {
	case ruinEnterRetroID:
		return ActionRuinEnter, true
	case ruinExitRetroID:
		return ActionRuinExit, true
	}
	id, ok := c.Ruins.ByRetroID[retroID]
	return id, ok
}

// doRuin performs an action of kind ruin_* reached through doCellAction: only the entry is listed outside a ruin.
func doRuin(s *State, c *content.Content, cfg config.Config, r RNG, act content.Action, in Input, now time.Time, res *Result) error {
	if act.ID == ActionRuinEnter {
		return enterRuin(s, c, cfg, now, res)
	}
	return refuse("Action inconnue.")
}

func enterRuin(s *State, c *content.Content, cfg config.Config, now time.Time, res *Result) error {
	if !onRuinCell(s, c) {
		return refuse("Cette action n'est pas possible ici.")
	}
	w := WorldAt(c, cfg, now)
	if !w.RuinsOpen {
		return refuse("Les ruines sont fermées.")
	}
	cost := actionEnergy(s, c, cfg, ruinEnterAction(cfg), now) // events (4a)
	if s.Vitals[content.Energie] < cost {
		return refuse("Vous n'avez pas assez d'énergie.")
	}
	s.Vitals[content.Energie] -= cost
	s.Ruin = &RuinRun{Island: s.Pos.Island, Cell: content.RuinEntrance, Session: w.RuinSession}
	res.Messages = append(res.Messages, "Vous entrez dans les ruines.")
	res.Reload = true
	return nil
}

// leaveRuin puts the player back on the ruine terrain of the island (his position never left it).
func leaveRuin(s *State, res *Result, msg string) {
	s.Ruin = nil
	if res != nil {
		res.Messages = append(res.Messages, msg)
		res.Reload = true
	} else {
		appendLog(s, msg)
	}
}

// moveInRuin follows exit dir. The page reloads (res.Reload) so that the arrows of #deplacement-fleche-ruine are those
// of the new cell. A move in a ruin is a move: the pieces of the treasure map can be found there too (questOnMove).
func moveInRuin(s *State, c *content.Content, cfg config.Config, dir string, now time.Time, res *Result) error {
	exit, ok := RuinDirs[dir]
	if !ok {
		return refuse("Direction invalide.")
	}
	run := s.Ruin
	if !containsString(RuinExitsOpen(c, cfg, run), exit) {
		return refuse("Vous ne pouvez pas aller dans cette direction.")
	}
	plan := c.Ruins.Plans[run.Island]
	cell, _ := plan.Cell(run.Cell)
	next := exitTo(s, cfg, cell, exit, now)
	for i := 0; i < 81; i++ { // shortcuts are crossed without counting a move
		nc, ok := plan.Cell(next)
		if !ok || nc.Kind != content.RuinShortcut {
			break
		}
		next = nc.C
	}
	if _, ok := plan.Cell(next); !ok {
		return refuse("Vous ne pouvez pas aller dans cette direction.")
	}
	run.Cell, run.Choice, run.Notes = next, "", ""
	res.Messages = append(res.Messages, "Vous avancez dans les ruines.")
	res.Reload = true
	questOnMove(s, c, cfg, now, res)
	return nil
}

func containsString(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// doRuinRoom pays the action, draws one outcome and marks the cell done: a room pays once per game (anti-farm, guess).
func doRuinRoom(s *State, c *content.Content, cfg config.Config, r RNG, act content.Action, now time.Time, res *Result) error {
	ra := c.Ruins.Actions[act.ID]
	if s.Vitals[content.Energie] < act.Energy {
		return refuse("Vous n'avez pas assez d'énergie.")
	}
	for _, id := range sortedIDs(ra.Requires) {
		if s.Inventory[id] < ra.Requires[id] {
			return refuse("Il vous manque %d %s.", ra.Requires[id]-s.Inventory[id], Name(c, id))
		}
	}
	if len(ra.Riddle) > 0 && !questEquipped(s, riddlePiece(s.Ruin, ra.Riddle)) {
		return refuse("Rien ne se passe. L'accoutrement n'est sans doute pas le bon...")
	}
	if ra.Lacking != nil && !ownsAll(s, ra.Consumes) {
		lacking := *ra.Lacking
		ra.Consumes, ra.Outcomes = nil, []content.RuinOutcome{lacking}
	}
	for _, id := range sortedIDs(ra.Consumes) {
		if s.Inventory[id] < ra.Consumes[id] {
			return refuse("Il vous manque %d %s.", ra.Consumes[id]-s.Inventory[id], Name(c, id))
		}
	}
	s.Vitals[content.Energie] -= act.Energy
	for _, id := range sortedIDs(ra.Consumes) {
		if s.Inventory[id] -= ra.Consumes[id]; s.Inventory[id] <= 0 {
			delete(s.Inventory, id)
		}
	}
	for v, d := range ra.CostVitals {
		addVital(s, v, d)
	}
	run := s.Ruin
	res.Messages = append(res.Messages, act.Name+".")
	if ra.Note != "" && !playNote(s, c, ra.Note, res) {
		res.Reload = run.Done[run.Cell]
		return nil
	}
	if ra.Opens != "" {
		run.Choice, res.Reload = ra.Opens, true
		for _, o := range ra.Outcomes {
			res.Messages = append(res.Messages, o.Text)
		}
		return nil
	}
	if ra.Fountain {
		throwDevPoints(s, res)
		return nil
	}
	if ra.Repeat {
		bow(s, c, res)
	} else {
		ruinDone(run)
	}
	if len(ra.Outcomes) > 0 {
		applyRuinOutcome(s, c, cfg, r, pickOutcome(possibleOutcomes(s, ra.Outcomes), r), now, res)
	}
	if s.Vitals[content.Sante] == 0 && !s.InComa {
		enterComa(s, cfg, now)
	}
	switch {
	case s.InComa:
		s.Ruin = nil // the coma takes the player out of the ruins, where he fell asleep (forum)
		res.Reload = true
	case s.Ruin == nil:
		res.Reload = true
	}
	return nil
}

// pickOutcome draws an outcome by weight (0 counts 1: uniform, guess).
func pickOutcome(outs []content.RuinOutcome, r RNG) content.RuinOutcome {
	total := 0
	for _, o := range outs {
		total += max(o.Weight, 1)
	}
	x := r.Intn(total)
	for _, o := range outs {
		if x -= max(o.Weight, 1); x < 0 {
			return o
		}
	}
	return outs[len(outs)-1]
}

func applyRuinOutcome(s *State, c *content.Content, cfg config.Config, r RNG, o content.RuinOutcome, now time.Time, res *Result) {
	gave := false
	for _, id := range sortedIDs(o.Give) {
		q := drawRange(r, o.Give[id], o.GiveMax[id])
		if q <= 0 {
			continue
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
		gave = true
	}
	if o.LastBreath {
		s.Vitals[content.Sante] = min(s.Vitals[content.Sante], 1)
		res.Messages = append(res.Messages, "Il ne vous reste qu'un souffle de vie.")
	}
	if o.HalfDisease && s.Disease != nil {
		s.Disease.Until = now.Add(s.Disease.Until.Sub(now) / 2)
		res.Messages = append(res.Messages, "Votre maladie passera deux fois plus vite.")
	}
	drawLot := func(ids []string, qty, most int) {
		if len(ids) == 0 {
			return
		}
		drawn := map[string]int{}
		if qty > 5 { // a heap of one resource
			drawn[ids[r.Intn(len(ids))]] = drawRange(r, qty, most)
		} else {
			for range drawRange(r, qty, most) {
				drawn[ids[r.Intn(len(ids))]]++
			}
		}
		for _, id := range sortedIDs(drawn) {
			giveFound(s, c, res, id, drawn[id])
			gave = true
		}
	}
	drawLot(o.Any, o.AnyQty, o.AnyMax)
	drawLot(o.Also, o.AlsoQty, o.AlsoQty)

	for _, id := range sortedIDs(o.Lose) {
		n := min(o.Lose[id], s.Inventory[id])
		if s.Inventory[id] -= n; s.Inventory[id] <= 0 {
			delete(s.Inventory, id)
		}
		res.Messages = append(res.Messages, fmt.Sprintf("%s Vous perdez %d x %s.", o.Text, n, Name(c, id)))
	}
	vitals := make([]string, 0, len(o.Vitals))
	for v := range o.Vitals {
		vitals = append(vitals, string(v))
	}
	sort.Strings(vitals)
	for _, v := range vitals {
		d := o.Vitals[content.Vital(v)]
		addVital(s, content.Vital(v), d)
		res.Messages = append(res.Messages, fmt.Sprintf("%s : %+d%%.", vitalName(content.Vital(v)), d))
	}
	if id := s.Equipped[o.LoseSlot]; o.LoseSlot != "" && id != "" {
		removeOne(s, id)
		delete(s.Equipped, o.LoseSlot)
		gave = true
		res.Messages = append(res.Messages, "Vous perdez : "+strings.ToLower(Name(c, id))+".")
	}
	if o.Strip {
		strip(s, c)
		res.Messages = append(res.Messages, o.Text)
	}
	for _, slot := range sortedIDs(o.WearSlots) {
		if id := s.Equipped[slot]; id != "" && o.WearSlots[slot] < 0 {
			mend(s, c, id, -o.WearSlots[slot])
			res.Messages = append(res.Messages, "Se renforce : "+strings.ToLower(Name(c, id))+".")
		} else if id != "" {
			var rd CombatRound
			wearSlot(s, c, slot, o.WearSlots[slot], &rd)
			if len(rd.Broken) > 0 {
				res.Messages = append(res.Messages, "Détruit : "+strings.ToLower(Name(c, id))+".")
			} else {
				res.Messages = append(res.Messages, "S'abîme : "+strings.ToLower(Name(c, id))+".")
			}
		}
	}
	if o.WearAll < 0 {
		for _, slot := range sortedSlots(s.Equipped) {
			mend(s, c, s.Equipped[slot], -o.WearAll)
		}
		res.Messages = append(res.Messages, "Tout votre équipement est renforcé.")
	}
	if o.WearAll > 0 {
		wearAll(s, c, o.WearAll, res)
	}
	if o.AP > 0 {
		ap := drawRange(r, o.AP, o.APMax)
		s.AP += ap
		res.Messages = append(res.Messages, fmt.Sprintf("Vous gagnez %d points d'aventure.", ap))
	}
	if o.Disease != "" {
		if msg := CatchDisease(s, c, cfg, o.Disease, now); msg != "" {
			res.Messages = append(res.Messages, msg)
		}
	}
	if o.Fight != "" {
		if a, ok := ruinAnimal(c, o.Fight, r); ok {
			res.Messages = append(res.Messages, "Un animal vous attaque : "+a.Name+" !")
			fight(s, c, cfg, r, a, now, res)
		}
	}
	if !gave && len(o.Lose) == 0 && len(o.Vitals) == 0 && o.AP == 0 && o.Disease == "" && o.Fight == "" && !o.Exit {
		msg := "Rien ne se passe."
		if s.Ruin != nil && s.Ruin.Island == templeIsland && o.Text != "" { // the statue has its own answers
			msg = o.Text
		}
		res.Messages = append(res.Messages, msg)
	}
	if o.Exit && s.Ruin != nil {
		if s.Ruin.Island == templeIsland && !o.Strip && !gave {
			res.Messages = append(res.Messages, o.Text)
		}
		leaveRuin(s, res, "Vous êtes rejeté hors "+ruinPlace(s)+".")
	}
}

// ruinAnimal is the animal of a fight issue: a given one, or one of the ruine terrain ("*").
func ruinAnimal(c *content.Content, id string, r RNG) (content.Animal, bool) {
	if id != "*" {
		a, ok := c.Animals[id]
		return a, ok
	}
	var cands []content.Animal
	for _, aid := range c.Terrains[RuinTerrain].Animals {
		if a, ok := c.Animals[aid]; ok {
			cands = append(cands, a)
		}
	}
	return pickAnimal(cands, r)
}

func vitalName(v content.Vital) string {
	switch v {
	case content.Sante:
		return "Santé"
	case content.Hygiene:
		return "Hygiène"
	case content.Energie:
		return "Énergie"
	}
	return strings.ToUpper(string(v[:1])) + string(v[1:])
}

func sortedIDs(m map[string]int) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// advanceRuin, in Advance: opens the quests (advanceQuests), then ruins closed, session changed or coma -> out of the ruin, once, with a line in the journal.
// The player's position never left the ruine terrain of the island: he is back on it.
func advanceRuin(s *State, c *content.Content, cfg config.Config, w World, now time.Time) {
	advanceQuests(s, c, cfg, now) // the quests have no hook of their own in advanceWorld
	if s.Ruin == nil {
		return
	}
	switch {
	case s.InComa:
		leaveRuin(s, nil, "Vous vous réveillerez hors des ruines.")
	case s.Ruin.Island == templeIsland && c.Ruins.Plans[templeIsland].Island != "": // open all week
	case !w.RuinsOpen || w.RuinSession != s.Ruin.Session:
		leaveRuin(s, nil, "Les ruines se sont refermées : vous voici dehors.")
	case c.Ruins.Plans[s.Ruin.Island].Island == "":
		leaveRuin(s, nil, "Vous sortez des ruines.")
	}
}
