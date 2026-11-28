package content

// Plan 4c owns this file.

// Ancients is the Réveil des Anciens (offerings, allies and enemies), read from data/ancients.yaml when it exists
// (generated from Réveil des Anciens.wiki by the extractor, with the guesses marked).
type Ancients struct {
	List []Ancient `yaml:"ancients"`
}

// Ancient is one of the five Ancients, with its statue on its island and its monument at the camp.
type Ancient struct {
	ID         string `yaml:"id"`
	Name       string `yaml:"name"`
	Island     string `yaml:"island"`
	Speciality string `yaml:"speciality"`
	Aptitude   string `yaml:"aptitude"` // aptitude raised by its idol
	Idol       string `yaml:"idol"`
	Monument   string `yaml:"monument"`
	Image      string `yaml:"image"`
	// Allies and Enemies: two of each (wiki); which ones comes from the circle of devotions (Cercle_des_Devotions.gif).
	Allies          []string `yaml:"allies"`
	Enemies         []string `yaml:"enemies"`
	RelationsSource string   `yaml:"relations_source"`
	// Gather lists the resources its aptitude gathers more of (wiki); Combat: its aptitude helps hunting (wiki).
	Gather []string `yaml:"gather"`
	Combat bool     `yaml:"combat,omitempty"`
	// Offering lists the resources it asks for (guess).
	Offering       []string `yaml:"offering"`
	OfferingSource string   `yaml:"offering_source"`
	Help           Action   `yaml:"help"`   // « Proposer son aide », on its statue
	Offer          Action   `yaml:"offer"`  // « Faire une offrande », on its statue
	Prayer         Action   `yaml:"prayer"` // « Faire une prière », at the camp with its monument
	Source         string   `yaml:"source"`
}

// Ancient returns the Ancient id.
func (a Ancients) Ancient(id string) (Ancient, bool) {
	for _, x := range a.List {
		if x.ID == id {
			return x, true
		}
	}
	return Ancient{}, false
}

// OfIsland returns the Ancient of island.
func (a Ancients) OfIsland(island string) (Ancient, bool) {
	for _, x := range a.List {
		if x.Island == island {
			return x, true
		}
	}
	return Ancient{}, false
}

func loadAncients(dir string, c *Content) error {
	return readOptional(dir, "ancients.yaml", &c.Ancients)
}

func (v *validator) validateAncients() {
	const file = "ancients.yaml"
	ids := map[string]bool{}
	for _, a := range v.c.Ancients.List {
		ids[a.ID] = true
	}
	taken := map[int]string{}
	for _, a := range v.c.Actions {
		taken[a.RetroID] = a.ID
	}
	for _, a := range v.c.Ancients.List {
		v.source(file, a.ID, a.Source)
		v.source(file, a.ID, a.RelationsSource)
		v.source(file, a.ID, a.OfferingSource)
		if _, ok := v.c.Islands[a.Island]; !ok {
			v.add(file, a.ID, "unknown island %q", a.Island)
		}
		if apt, ok := v.c.Aptitudes[a.Aptitude]; !ok || !apt.Ancient {
			v.add(file, a.ID, "aptitude %q is not an aptitude of the Ancients", a.Aptitude)
		}
		if !v.isItem(a.Idol) {
			v.add(file, a.ID, "unknown idol %q", a.Idol)
		}
		if it, ok := v.c.Items[a.Monument]; !ok || it.Category != "camp" {
			v.add(file, a.ID, "monument %q is not a camp element", a.Monument)
		}
		for _, list := range [][]string{a.Allies, a.Enemies} {
			for _, o := range list {
				if !ids[o] || o == a.ID {
					v.add(file, a.ID, "bad ally or enemy %q", o)
				}
			}
		}
		for _, r := range append(append([]string(nil), a.Gather...), a.Offering...) {
			if !v.isResource(r) {
				v.add(file, a.ID, "unknown resource %q", r)
			}
		}
		for _, act := range []Action{a.Help, a.Offer, a.Prayer} {
			if !IsWorldKind(act.Kind) || act.ID == "" {
				v.add(file, a.ID, "bad action %q kind %q", act.ID, act.Kind)
			}
			v.source(file, act.ID, act.Source)
			if act.RetroID < 5000 || act.RetroID > 5999 {
				v.add(file, act.ID, "retro_id %d outside 5000-5999 (plan 4c)", act.RetroID)
			}
			if prev, dup := taken[act.RetroID]; dup {
				v.add(file, act.ID, "retro_id %d already used by %s", act.RetroID, prev)
			}
			taken[act.RetroID] = act.ID
		}
	}
}
