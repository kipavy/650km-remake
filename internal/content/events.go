package content

// Plan 4a owns this file.

import "fmt"

// Events are the daily events (mini-événements, micro-événements), read from data/events.yaml when it exists.
type Events struct {
	Events []Event `yaml:"events"`
	// Items are the objects an event gives that no other data file defines (artefacts without a modelled use); they
	// join Content.Items.
	Items []Item `yaml:"items,omitempty"`
}

// Kinds of event: the week-end mini-événements (Friday noon to Monday noon) and the short micro-événements of the devs.
const (
	EventWeekend = "weekend"
	EventMicro   = "micro"
)

// Event is one event of the catalogue (Mini-évènements.wiki).
type Event struct {
	ID   string `yaml:"id"`
	Name string `yaml:"name"` // title of the wiki: the sentence of the banner
	Kind string `yaml:"kind"` // weekend or micro
	// Text describes the effects (wiki); the banner shows it for the week-end events only (a micro-event is a riddle).
	Text    string        `yaml:"text,omitempty"`
	Date    string        `yaml:"date"` // date(s) of the wiki, provenance only
	Effects []EventEffect `yaml:"effects"`
	// Ignored lists the effects of the wiki that the remake does not model.
	Ignored []string `yaml:"ignored,omitempty"`
	Source  string   `yaml:"source"`
}

// Types of event effect.
const (
	EffectGatherMult    = "gather_mult"    // gathering quantity x Mult (Actions or Resources; all gathering when both are empty)
	EffectEnergyMult    = "energy_mult"    // energy cost x Mult (Actions; every action when empty)
	EffectAptitudeMult  = "aptitude_mult"  // gathering bonus of Aptitude x Mult
	EffectExtraLoot     = "extra_loot"     // Animal, once defeated, also gives Loot
	EffectGatherReplace = "gather_replace" // Actions give Replace instead of their resource
	EffectCampMult      = "camp_mult"      // gathering of the camp x Mult
	EffectCraftMult     = "craft_mult"     // ingredients of the recipes of Items x Mult, one unit at least
	EffectFind          = "find"           // Items can be found by searching a crash site
	EffectSurvivorMult  = "survivor_mult"  // chance to find a player passing by x Mult
	EffectAnimalAP      = "animal_ap"      // the animals that give no adventure point give Mult
)

// EventEffect is one effect of an event.
type EventEffect struct {
	Type      string         `yaml:"type"`
	Actions   []string       `yaml:"actions,omitempty"`
	Resources []string       `yaml:"resources,omitempty"`
	Items     []string       `yaml:"items,omitempty"`
	Aptitude  string         `yaml:"aptitude,omitempty"`
	Animal    string         `yaml:"animal,omitempty"`
	Loot      map[string]int `yaml:"loot,omitempty"`
	Replace   string         `yaml:"replace,omitempty"`
	Mult      float64        `yaml:"mult,omitempty"`
}

// Event returns the catalogue event id.
func (e Events) Event(id string) (Event, bool) {
	for _, ev := range e.Events {
		if ev.ID == id {
			return ev, true
		}
	}
	return Event{}, false
}

func loadEvents(dir string, c *Content) error {
	if err := readOptional(dir, "events.yaml", &c.Events); err != nil {
		return err
	}
	return addWorldItems("events.yaml", c, c.Events.Items)
}

// addWorldItems adds the objects defined by a file of the living world to c.Items; an id already defined is an error.
func addWorldItems(file string, c *Content, items []Item) error {
	for _, it := range items {
		if _, dup := c.Items[it.ID]; dup || it.ID == "" {
			return fmt.Errorf("%s: item %q: empty or already defined", file, it.ID)
		}
		if c.Items == nil {
			c.Items = map[string]Item{}
		}
		c.Items[it.ID] = it
	}
	return nil
}

func (v *validator) validateEvents() {
	const file = "events.yaml"
	seen := map[string]bool{}
	for _, ev := range v.c.Events.Events {
		id := ev.ID
		v.source(file, id, ev.Source)
		switch {
		case id == "" || seen[id]:
			v.add(file, id, "empty or duplicate id")
		case ev.Name == "":
			v.add(file, id, "no name")
		case ev.Kind != EventWeekend && ev.Kind != EventMicro:
			v.add(file, id, "invalid kind %q (want weekend or micro)", ev.Kind)
		case len(ev.Effects) == 0:
			v.add(file, id, "no effect")
		}
		seen[id] = true
		for i, e := range ev.Effects {
			v.validateEffect(file, fmt.Sprintf("%s effect #%d", id, i), e)
		}
	}
}

func (v *validator) validateEffect(file, id string, e EventEffect) {
	for _, a := range e.Actions {
		if _, ok := v.c.Actions[a]; !ok {
			v.add(file, id, "unknown action %q", a)
		}
	}
	for _, r := range e.Resources {
		if !v.isResource(r) {
			v.add(file, id, "unknown resource %q", r)
		}
	}
	needMult := true
	switch e.Type {
	case EffectGatherMult, EffectEnergyMult, EffectCampMult, EffectAnimalAP, EffectSurvivorMult:
	case EffectCraftMult, EffectFind:
		needMult = e.Type == EffectCraftMult
		if len(e.Items) == 0 {
			v.add(file, id, "%s without items", e.Type)
		}
		for _, it := range e.Items {
			if !v.isItem(it) {
				v.add(file, id, "unknown item %q", it)
			}
		}
	case EffectAptitudeMult:
		if _, ok := v.c.Aptitudes[e.Aptitude]; !ok {
			v.add(file, id, "unknown aptitude %q", e.Aptitude)
		}
	case EffectExtraLoot:
		needMult = false
		if !v.isAnimal(e.Animal) {
			v.add(file, id, "unknown animal %q", e.Animal)
		}
		if len(e.Loot) == 0 {
			v.add(file, id, "extra_loot without loot")
		}
		for _, k := range sortedKeys(e.Loot) {
			if (!v.isItem(k) && !v.isResource(k)) || e.Loot[k] < 1 {
				v.add(file, id, "loot %q: unknown or quantity %d < 1", k, e.Loot[k])
			}
		}
	case EffectGatherReplace:
		needMult = false
		if !v.isResource(e.Replace) || len(e.Actions) == 0 {
			v.add(file, id, "gather_replace: unknown resource %q or no action", e.Replace)
		}
	default:
		v.add(file, id, "invalid effect type %q", e.Type)
	}
	if needMult && e.Mult <= 0 {
		v.add(file, id, "mult %v must be > 0", e.Mult)
	}
}
