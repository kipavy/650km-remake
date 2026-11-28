package content

import "fmt"

// Plan 4c owns this file.

// Nowel is the Nowel season (tree, gifts, Grinch), read from data/nowel.yaml when it exists (generated from Nowel.wiki
// by the extractor, with the guesses marked).
type Nowel struct {
	Island     string          `yaml:"island"`      // island id of Nowel
	ReturnCell string          `yaml:"return_cell"` // the crique sauvage where the flight back starts (wiki: I9)
	Tree       string          `yaml:"tree"`        // cell of the Arbre de Nowel (wiki: E5)
	Flight     Action          `yaml:"flight"`      // « S'envoler pour l'île de Nowel », on every crique sauvage
	Return     Action          `yaml:"return"`      // the flight back, on ReturnCell
	Gear       map[string]int  `yaml:"gear"`        // given on arrival when missing (fronde à neige, guess)
	Gifts      []NowelGift     `yaml:"gifts"`
	Grinch     NowelGrinch     `yaml:"grinch"`
	Moderators NowelModerators `yaml:"moderators"`
	Source     string          `yaml:"source"`
}

// NowelGift is a gift of the tree: it costs Cost and gives one of Prizes, drawn uniformly (guess).
type NowelGift struct {
	Action Action           `yaml:"action"`
	Cost   map[string]int   `yaml:"cost"`
	Prizes []map[string]int `yaml:"prizes"`
	Source string           `yaml:"source"`
}

// NowelSlot places the Grinch on Cell from hour From to hour Until (local time, Until excluded); "" = off the island.
type NowelSlot struct {
	From  int    `yaml:"from"`
	Until int    `yaml:"until"`
	Cell  string `yaml:"cell"`
}

// NowelGrinch is the Grinch hunt: on the cell of the hour, with Needs, it consumes Consumes and gives Gives.
type NowelGrinch struct {
	Action   Action         `yaml:"action"`
	Schedule []NowelSlot    `yaml:"schedule"`
	Needs    map[string]int `yaml:"needs"`
	Consumes map[string]int `yaml:"consumes"`
	Gives    map[string]int `yaml:"gives"`
	Source   string         `yaml:"source"`
}

// NowelModerator is one member of the 2008 team hidden on the island.
type NowelModerator struct {
	Name    string `yaml:"name"`
	Cell    string `yaml:"cell"`
	RetroID int    `yaml:"retro_id"`
}

// NowelModerators: hitting each of them once (Consumes each time) gives Reward.
type NowelModerators struct {
	Action   Action           `yaml:"action"` // template: Name gets the moderator's name with %s
	List     []NowelModerator `yaml:"list"`
	Consumes map[string]int   `yaml:"consumes"`
	Reward   map[string]int   `yaml:"reward"`
	Source   string           `yaml:"source"`
}

// GrinchCell is the cell of the Grinch at hour h (0..23), "" when he is away.
func (g NowelGrinch) GrinchCell(h int) string {
	for _, s := range g.Schedule {
		if h >= s.From && h < s.Until {
			return s.Cell
		}
	}
	return ""
}

// Actions lists every dynamic action of Nowel with its retro id.
func (n Nowel) Actions() []Action {
	if n.Island == "" {
		return nil
	}
	out := []Action{n.Flight, n.Return, n.Grinch.Action}
	for _, g := range n.Gifts {
		out = append(out, g.Action)
	}
	for _, m := range n.Moderators.List {
		out = append(out, n.ModeratorAction(m))
	}
	return out
}

// ModeratorAction is the action of hitting moderator m.
func (n Nowel) ModeratorAction(m NowelModerator) Action {
	a := n.Moderators.Action
	a.ID = a.ID + "_" + cellID(m.Cell)
	a.Name = fmt.Sprintf(a.Name, m.Name)
	a.RetroID = m.RetroID
	return a
}

// cellID lower-cases a cell label for an action id ("B2" -> "b2").
func cellID(cell string) string {
	b := []byte(cell)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}

func loadNowel(dir string, c *Content) error { return readOptional(dir, "nowel.yaml", &c.Nowel) }

func (v *validator) validateNowel() {
	const file = "nowel.yaml"
	n := v.c.Nowel
	if n.Island == "" {
		return
	}
	v.source(file, "nowel", n.Source)
	if _, ok := v.c.Islands[n.Island]; !ok {
		v.add(file, "island", "unknown island %q", n.Island)
	}
	for _, cell := range []string{n.ReturnCell, n.Tree} {
		if _, _, err := ParseCell(cell); err != nil {
			v.add(file, "cell", "%v", err)
		}
	}
	known := func(id string) bool { return v.isItem(id) || v.isResource(id) }
	checkMap := func(what string, m map[string]int) {
		for id, q := range m {
			if !known(id) || q < 1 {
				v.add(file, what, "bad item %s x %d", id, q)
			}
		}
	}
	checkMap("gear", n.Gear)
	for _, g := range n.Gifts {
		checkMap(g.Action.ID, g.Cost)
		if len(g.Prizes) == 0 {
			v.add(file, g.Action.ID, "no prize")
		}
		for _, p := range g.Prizes {
			checkMap(g.Action.ID, p)
		}
		v.source(file, g.Action.ID, g.Source)
	}
	checkMap("grinch", n.Grinch.Needs)
	checkMap("grinch", n.Grinch.Consumes)
	checkMap("grinch", n.Grinch.Gives)
	v.source(file, "grinch", n.Grinch.Source)
	for _, s := range n.Grinch.Schedule {
		if s.From < 0 || s.Until > 24 || s.From >= s.Until {
			v.add(file, "grinch", "bad hours %d-%d", s.From, s.Until)
		}
		if s.Cell != "" {
			if _, _, err := ParseCell(s.Cell); err != nil {
				v.add(file, "grinch", "%v", err)
			}
		}
	}
	checkMap("moderators", n.Moderators.Consumes)
	checkMap("moderators", n.Moderators.Reward)
	v.source(file, "moderators", n.Moderators.Source)
	for _, m := range n.Moderators.List {
		if _, _, err := ParseCell(m.Cell); err != nil {
			v.add(file, "moderators", "%v", err)
		}
	}
	taken := map[int]string{}
	for _, a := range v.c.Actions {
		taken[a.RetroID] = a.ID
	}
	for _, a := range n.Actions() {
		if !IsWorldKind(a.Kind) || a.ID == "" {
			v.add(file, a.ID, "bad action kind %q", a.Kind)
		}
		v.source(file, a.ID, a.Source)
		if a.RetroID < 5000 || a.RetroID > 5999 {
			v.add(file, a.ID, "retro_id %d outside 5000-5999 (plan 4c)", a.RetroID)
		}
		if prev, dup := taken[a.RetroID]; dup {
			v.add(file, a.ID, "retro_id %d already used by %s", a.RetroID, prev)
		}
		taken[a.RetroID] = a.ID
	}
}
