package content

// Plan 4b owns this file.

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// Ruin cell kinds that are not a room category.
const (
	RuinShortcut = "raccourci" // crossed without counting a move, its single exit is C
	RuinEntrance = "A1"
)

// RuinExits are the three exits of a ruin cell, in display order (gauche, centre, droite).
var RuinExits = []string{"G", "C", "D"}

// Ruins are the ruin plans and rooms, read from data/ruins/*.yaml (one file per island, plus the rooms).
type Ruins struct {
	Plans      map[string]RuinPlan // by island id
	Categories []RuinCategory
	Rooms      map[string]RuinRoom
	// Fixed maps an invariable cell kind and an island to its room ("" island: any island).
	Fixed map[string]map[string]string
	// Actions indexes the room actions by id; ByRetroID by retro id.
	Actions   map[string]RuinAction
	ByRetroID map[int]string
}

// RuinPlan is the plan of the ruins of an island: 81 cells.
type RuinPlan struct {
	Island string     `yaml:"island"`
	Cells  []RuinCell `yaml:"cells"`
	Source string     `yaml:"source"`
	index  map[string]int
}

// RuinCell is one cell of a plan: a room category, an invariable room or a shortcut, and its exits.
type RuinCell struct {
	Cell string `yaml:"cell"`
	Kind string `yaml:"kind"`
	G    string `yaml:"g,omitempty"`
	C    string `yaml:"c,omitempty"`
	D    string `yaml:"d,omitempty"`
	// Or maps an exit to the other cell it may lead to (the shared arrows of the plan of the temple).
	Or map[string]string `yaml:"or,omitempty"`
}

// Exit returns the cell behind exit dir (G, C or D), "" when there is none.
func (c RuinCell) Exit(dir string) string {
	switch dir {
	case "G":
		return c.G
	case "C":
		return c.C
	case "D":
		return c.D
	}
	return ""
}

// Cell returns the cell label of the plan.
func (p RuinPlan) Cell(label string) (RuinCell, bool) {
	if p.index == nil {
		for _, c := range p.Cells {
			if c.Cell == label {
				return c, true
			}
		}
		return RuinCell{}, false
	}
	i, ok := p.index[label]
	if !ok {
		return RuinCell{}, false
	}
	return p.Cells[i], true
}

// Ocarina is the instrument of the élu.
const Ocarina = "ocarina_de_l_elu"

// RuinCategory is a room category (Bisounours ... Ken le survivant).
type RuinCategory struct {
	ID     string `yaml:"id"`
	Name   string `yaml:"name"`
	Source string `yaml:"source"`
}

// RuinRoom is a room: drawn in its category for each session, or invariable (Fixed).
type RuinRoom struct {
	ID       string   `yaml:"id"`
	Name     string   `yaml:"name"`
	Category string   `yaml:"category,omitempty"` // "" for an invariable room
	Islands  []string `yaml:"islands,omitempty"`  // only in the ruins of these islands
	// Gate: the exits of the cell open only once one of its actions succeeded (porte bleue).
	Gate    bool         `yaml:"gate,omitempty"`
	Actions []RuinAction `yaml:"actions,omitempty"`
	Source  string       `yaml:"source"`
}

// RuinAction is a room action: it pays what it costs, then draws one outcome.
type RuinAction struct {
	ID            string `yaml:"id"`
	Name          string `yaml:"name"`
	Image         string `yaml:"image,omitempty"`
	RetroID       int    `yaml:"retro_id"`
	RetroIDSource string `yaml:"retro_id_source"`
	Energy        int    `yaml:"energy,omitempty"`
	// Consumes are paid before the draw; the action is refused without them.
	Consumes map[string]int `yaml:"consumes,omitempty"`
	// Requires must be owned, not consumed (porte bleue: the two rubies).
	Requires map[string]int `yaml:"requires,omitempty"`
	// Offered: the action is shown only to the owner of Requires (« Action proposée si on possède l'opinel »).
	Offered bool `yaml:"offered,omitempty"`
	// CostVitals are paid before the draw (« Donner de son sang » : -25 % de santé).
	CostVitals map[Vital]int `yaml:"cost_vitals,omitempty"`
	Outcomes   []RuinOutcome `yaml:"outcomes"`
	// Opens is a choice inside the room: the actions In it replace the others, and the room is not done yet. Islands limits
	// the action to the ruins of these islands (the man in black).
	Opens string `yaml:"opens,omitempty"`
	In    string `yaml:"in,omitempty"`
	// Note is a note of the ocarina (J, V, R, B): offered to its owner; the outcomes are those of a wrong note.
	Note string `yaml:"note,omitempty"`
	// Repeat: the action can be done again in the same game. Lacking replaces the refusal when Consumes cannot be paid.
	Repeat  bool         `yaml:"repeat,omitempty"`
	Lacking *RuinOutcome `yaml:"lacking,omitempty"`
	// Riddle: one of these items, another at each game, must be worn. Fountain takes the development points.
	Riddle   []string `yaml:"riddle,omitempty"`
	Fountain bool     `yaml:"fountain,omitempty"`
	Islands  []string `yaml:"islands,omitempty"`
	Source   string   `yaml:"source"`
	Room     string   `yaml:"-"`
}

// RuinOutcome is one possible issue of a room action. Give and GiveMax are a quantity range (GiveMax absent: exact).
type RuinOutcome struct {
	Give    map[string]int `yaml:"give,omitempty"`
	GiveMax map[string]int `yaml:"give_max,omitempty"`
	// Lose is taken from the player, down to nothing left.
	Lose map[string]int `yaml:"lose,omitempty"`
	// Worn: this outcome, and no other, for the player who wears all of it. WearAll is the solidity all the equipment loses.
	Worn    []string `yaml:"worn,omitempty"`
	WearAll int      `yaml:"wear_all,omitempty"`
	// LoseSlot takes the item worn there; Strip takes off all the clothes, kept in the bag.
	LoseSlot string `yaml:"lose_slot,omitempty"`
	// LastBreath leaves one point of health; HalfDisease halves what is left of the disease.
	LastBreath  bool `yaml:"last_breath,omitempty"`
	HalfDisease bool `yaml:"half_disease,omitempty"`
	// WearSlots is the solidity lost by the items worn there. Any gives AnyQty units (AnyMax at most), each drawn among these items.
	WearSlots map[string]int `yaml:"wear_slots,omitempty"`
	Any       []string       `yaml:"any,omitempty"`
	AnyQty    int            `yaml:"any_qty,omitempty"`
	AnyMax    int            `yaml:"any_max,omitempty"`
	// Also is a second draw, after Any.
	Also    []string      `yaml:"also,omitempty"`
	AlsoQty int           `yaml:"also_qty,omitempty"`
	Strip   bool          `yaml:"strip,omitempty"`
	Vitals  map[Vital]int `yaml:"vitals,omitempty"`
	Disease string        `yaml:"disease,omitempty"`
	// Fight is an animal id, or "*" for an animal of the ruine terrain.
	Fight  string `yaml:"fight,omitempty"`
	AP     int    `yaml:"ap,omitempty"`
	APMax  int    `yaml:"ap_max,omitempty"`
	Exit   bool   `yaml:"exit,omitempty"` // forced exit
	Weight int    `yaml:"weight,omitempty"`
	Text   string `yaml:"text"` // the wiki line
	Source string `yaml:"source"`
}

// ruinRooms is data/ruins/salles.yaml.
type ruinRooms struct {
	Categories []RuinCategory               `yaml:"categories"`
	Fixed      map[string]map[string]string `yaml:"fixed"`
	Rooms      []RuinRoom                   `yaml:"rooms"`
}

func loadRuins(dir string, c *Content) error {
	var rr ruinRooms
	if err := readOptional(dir, "ruins/salles.yaml", &rr); err != nil {
		return err
	}
	r := Ruins{Plans: map[string]RuinPlan{}, Categories: rr.Categories, Rooms: map[string]RuinRoom{}, Fixed: rr.Fixed,
		Actions: map[string]RuinAction{}, ByRetroID: map[int]string{}}
	var errs []string
	for _, room := range rr.Rooms {
		if _, dup := r.Rooms[room.ID]; dup || room.ID == "" {
			errs = append(errs, fmt.Sprintf("ruins/salles.yaml: %q: empty or duplicate room id", room.ID))
			continue
		}
		for i := range room.Actions {
			room.Actions[i].Room = room.ID
			a := room.Actions[i]
			if _, dup := r.Actions[a.ID]; dup || a.ID == "" {
				errs = append(errs, fmt.Sprintf("ruins/salles.yaml: %s: empty or duplicate action id %q", room.ID, a.ID))
				continue
			}
			r.Actions[a.ID] = a
			if a.RetroID > 0 {
				r.ByRetroID[a.RetroID] = a.ID
			}
		}
		r.Rooms[room.ID] = room
	}
	files, err := filepath.Glob(filepath.Join(dir, "ruins", "*.yaml"))
	if err != nil {
		return err
	}
	sort.Strings(files)
	for _, f := range files {
		base := filepath.Base(f)
		if base == "salles.yaml" {
			continue
		}
		var p RuinPlan
		if err := readYAML(dir, "ruins/"+base, &p); err != nil {
			return err
		}
		p.index = make(map[string]int, len(p.Cells))
		for i, cell := range p.Cells {
			p.index[cell.Cell] = i
		}
		if _, dup := r.Plans[p.Island]; dup || p.Island == "" {
			errs = append(errs, fmt.Sprintf("ruins/%s: empty or duplicate island %q", base, p.Island))
			continue
		}
		r.Plans[p.Island] = p
	}
	c.Ruins = r
	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "; "))
	}
	return nil
}

// RoomCategory reports whether kind is a room category.
func (r Ruins) RoomCategory(kind string) bool {
	for _, k := range r.Categories {
		if k.ID == kind {
			return true
		}
	}
	return false
}

// CategoryRooms lists the rooms of a category that can be drawn on island, sorted by id.
func (r Ruins) CategoryRooms(category, island string) []string {
	var out []string
	for id, room := range r.Rooms {
		if room.Category != category {
			continue
		}
		if len(room.Islands) > 0 && !containsStr(room.Islands, island) {
			continue
		}
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// FixedRoom is the room of an invariable cell kind on island, "" when the kind has none.
func (r Ruins) FixedRoom(kind, island string) string {
	m := r.Fixed[kind]
	if id, ok := m[island]; ok {
		return id
	}
	return m[""]
}

func containsStr(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func (v *validator) validateRuins() {
	r := v.c.Ruins
	const file = "ruins/salles.yaml"
	for _, k := range r.Categories {
		v.source(file, k.ID, k.Source)
	}
	ids := sortedRuinKeys(r.Rooms)
	for _, id := range ids {
		room := r.Rooms[id]
		v.source(file, id, room.Source)
		if room.Category != "" && !r.RoomCategory(room.Category) {
			v.add(file, id, "unknown category %q", room.Category)
		}
		for _, is := range room.Islands {
			if _, ok := v.c.Islands[is]; !ok {
				v.add(file, id, "unknown island %q", is)
			}
		}
		for _, a := range room.Actions {
			v.ruinAction(file, a)
		}
	}
	for kind, m := range r.Fixed {
		for is, room := range m {
			if _, ok := r.Rooms[room]; !ok {
				v.add(file, kind, "fixed room %q (%s) does not exist", room, is)
			}
		}
	}
	for _, is := range sortedRuinKeys(r.Plans) {
		p := r.Plans[is]
		f := "ruins/" + is + ".yaml"
		v.source(f, is, p.Source)
		if _, ok := v.c.Islands[is]; !ok {
			v.add(f, is, "unknown island")
		}
		if _, ok := p.Cell(RuinEntrance); !ok {
			v.add(f, is, "no entrance %s", RuinEntrance)
		}
		for _, cell := range p.Cells {
			if _, _, err := ParseCell(cell.Cell); err != nil {
				v.add(f, cell.Cell, "%v", err)
			}
			switch {
			case cell.Kind == RuinShortcut:
				if cell.C == "" || cell.G != "" || cell.D != "" {
					v.add(f, cell.Cell, "a shortcut has a single exit C")
				}
			case r.RoomCategory(cell.Kind):
			case r.FixedRoom(cell.Kind, is) != "":
			default:
				v.add(f, cell.Cell, "unknown kind %q", cell.Kind)
			}
			for _, d := range RuinExits {
				if to := cell.Or[d]; to != "" {
					if _, ok := p.Cell(to); !ok || cell.Exit(d) == "" {
						v.add(f, cell.Cell, "other exit %s to %s", d, to)
					}
				}
				if to := cell.Exit(d); to != "" {
					if _, ok := p.Cell(to); !ok {
						v.add(f, cell.Cell, "exit %s to unknown cell %s", d, to)
					}
				}
			}
		}
	}
}

func (v *validator) ruinAction(file string, a RuinAction) {
	v.source(file, a.ID, a.Source)
	if a.RetroID < 3000 || a.RetroID > 3999 {
		v.add(file, a.ID, "retro_id %d outside 3000-3999", a.RetroID)
	}
	if a.RetroIDSource != "guess" && a.RetroIDSource != "retro" {
		v.add(file, a.ID, "invalid retro_id_source %q", a.RetroIDSource)
	}
	for id := range a.Consumes {
		v.thing(file, a.ID, id)
	}
	for id := range a.Requires {
		v.thing(file, a.ID, id)
	}
	for vt := range a.CostVitals {
		if !validVitals[vt] {
			v.add(file, a.ID, "unknown vital %q", vt)
		}
	}
	if len(a.Outcomes) == 0 {
		v.add(file, a.ID, "no outcome")
	}
	for _, is := range a.Islands {
		if _, ok := v.c.Islands[is]; !ok {
			v.add(file, a.ID, "unknown island %q", is)
		}
	}
	for _, id := range a.Riddle {
		v.thing(file, a.ID, id)
	}
	if a.Lacking != nil {
		v.outcomes(file, a.ID, []RuinOutcome{*a.Lacking})
	}
	v.outcomes(file, a.ID, a.Outcomes)
}

func (v *validator) outcomes(file, id string, outs []RuinOutcome) {
	for _, o := range outs {
		v.source(file, id, o.Source)
		for _, ref := range o.Worn {
			v.thing(file, id, ref)
		}
		for ref := range o.Lose {
			v.thing(file, id, ref)
		}
		for ref := range o.Give {
			v.thing(file, id, ref)
		}
		for ref, hi := range o.GiveMax {
			if lo, ok := o.Give[ref]; !ok || hi < lo {
				v.add(file, id, "give_max %s without give or below it", ref)
			}
		}
		for vt := range o.Vitals {
			if !validVitals[vt] {
				v.add(file, id, "unknown vital %q", vt)
			}
		}
		if o.Disease != "" {
			if _, ok := v.c.Diseases[o.Disease]; !ok {
				v.add(file, id, "unknown disease %q", o.Disease)
			}
		}
		if o.Fight != "" && o.Fight != "*" {
			if _, ok := v.c.Animals[o.Fight]; !ok {
				v.add(file, id, "unknown animal %q", o.Fight)
			}
		}
	}
}

// thing checks an item or resource id.
func (v *validator) thing(file, id, ref string) {
	if _, ok := v.c.Resources[ref]; ok {
		return
	}
	if _, ok := v.c.Items[ref]; ok {
		return
	}
	v.add(file, id, "unknown item or resource %q", ref)
}

func sortedRuinKeys[T any](m map[string]T) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
