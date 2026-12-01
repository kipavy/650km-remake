package content

import (
	"fmt"
	"strings"
	"time"
)

// Brothers is the add-on « Les six frères » (2010): one brother per island, on one cell at set hours, who trades
// clothes, weapons or artefacts. Read from data/brothers.yaml when it exists (generated from Les six frères.wiki).
type Brothers struct {
	List []Brother `yaml:"brothers"`
}

// Brother is one of the six brothers.
type Brother struct {
	ID     string `yaml:"id"`
	Name   string `yaml:"name"`
	Island string `yaml:"island"`
	Cell   string `yaml:"cell"`
	// Hours are the windows of the wiki, « HH:MM-HH:MM » (local time of the game). AnyHour: the retro shows him outside
	// them, he is there at every hour (HoursSource retro).
	Hours       []string       `yaml:"hours"`
	AnyHour     bool           `yaml:"any_hour,omitempty"`
	HoursSource string         `yaml:"hours_source"`
	Category    string         `yaml:"category"`
	Dialogue    string         `yaml:"dialogue"`
	Action      Action         `yaml:"action"` // « Négocier avec <Nom> »
	Trades      []BrotherTrade `yaml:"trades"`
	Source      string         `yaml:"source"`
}

// BrotherTrade is one trade of a brother: the player gives Give and gets Get (« 2 Ensembles en tissu > 1 Ensemble en
// toile »: each piece of the set).
type BrotherTrade struct {
	Label  string         `yaml:"label"`
	Give   map[string]int `yaml:"give"`
	Get    map[string]int `yaml:"get"`
	Source string         `yaml:"source"`
}

// Present reports whether the brother is on his cell at the local time t.
func (b Brother) Present(t time.Time) bool {
	if b.AnyHour {
		return true
	}
	m := t.Hour()*60 + t.Minute()
	for _, h := range b.Hours {
		from, until, err := parseWindow(h)
		if err != nil {
			continue
		}
		if from <= until && m >= from && m < until || from > until && (m >= from || m < until) {
			return true
		}
	}
	return false
}

// parseWindow reads « HH:MM-HH:MM » in minutes of the day.
func parseWindow(s string) (from, until int, err error) {
	a, b, ok := strings.Cut(s, "-")
	if !ok {
		return 0, 0, fmt.Errorf("window %q", s)
	}
	ta, err := time.Parse("15:04", a)
	if err != nil {
		return 0, 0, err
	}
	tb, err := time.Parse("15:04", b)
	if err != nil {
		return 0, 0, err
	}
	return ta.Hour()*60 + ta.Minute(), tb.Hour()*60 + tb.Minute(), nil
}

// At returns the brother of the cell (island, label), if any.
func (b Brothers) At(island, label string) (Brother, bool) {
	for _, x := range b.List {
		if x.Island == island && x.Cell == label {
			return x, true
		}
	}
	return Brother{}, false
}

// OfAction returns the brother whose action is id.
func (b Brothers) OfAction(id string) (Brother, bool) {
	for _, x := range b.List {
		if x.Action.ID == id {
			return x, true
		}
	}
	return Brother{}, false
}

func loadBrothers(dir string, c *Content) error {
	return readOptional(dir, "brothers.yaml", &c.Brothers)
}

func (v *validator) validateBrothers() {
	const file = "brothers.yaml"
	taken := map[int]string{}
	for _, a := range v.c.Actions {
		taken[a.RetroID] = a.ID
	}
	for _, a := range v.c.Ancients.List {
		for _, act := range []Action{a.Help, a.Offer, a.Prayer} {
			taken[act.RetroID] = act.ID
		}
	}
	for _, b := range v.c.Brothers.List {
		v.source(file, b.ID, b.Source)
		v.source(file, b.ID, b.HoursSource)
		if _, ok := v.c.Islands[b.Island]; !ok {
			v.add(file, b.ID, "unknown island %q", b.Island)
		}
		if _, _, err := ParseCell(b.Cell); err != nil {
			v.add(file, b.ID, "cell: %v", err)
		}
		for _, h := range b.Hours {
			if _, _, err := parseWindow(h); err != nil {
				v.add(file, b.ID, "hours: %v", err)
			}
		}
		act := b.Action
		if !IsWorldKind(act.Kind) || act.ID == "" || act.Name == "" || act.RetroID <= 0 {
			v.add(file, b.ID, "bad action %q kind %q retro_id %d", act.ID, act.Kind, act.RetroID)
		}
		v.source(file, act.ID, act.Source)
		if prev, dup := taken[act.RetroID]; dup {
			v.add(file, act.ID, "retro_id %d already used by %s", act.RetroID, prev)
		}
		taken[act.RetroID] = act.ID
		for _, t := range b.Trades {
			v.source(file, b.ID, t.Source)
			if len(t.Give) == 0 || len(t.Get) == 0 {
				v.add(file, b.ID, "trade %q without give or get", t.Label)
			}
			for _, m := range []map[string]int{t.Give, t.Get} {
				for id, n := range m {
					if !v.isItem(id) || n <= 0 {
						v.add(file, b.ID, "trade %q: bad item %q x%d", t.Label, id, n)
					}
				}
			}
		}
	}
}
