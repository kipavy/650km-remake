package content

import "fmt"

// Presence is « La montagne de la fidélité » (/jeu/presence.html), the daily presence reward the retro added on
// 2026-11-28: one cell climbed per day of presence along a path of 30 cells. Read from data/presence.yaml when it
// exists (written by hand from the retro capture of 2026-12-13, joueur/raw/presence-2026-12-13.html).
type Presence struct {
	Name  string `yaml:"name"`  // « La montagne de la fidélité » (E.nom)
	Image string `yaml:"image"` // background of the map (E.image), a retro asset under assets/media/7/data/presence/
	// ResetHour is the hour (game time zone) a new presence day starts: « Nouvelle journée chaque nuit à 1 h » (6 h before 2026-12-19).
	ResetHour int `yaml:"reset_hour"`
	// FlameDays is the streak that lights the flame (E.serieFlamme): the resources of the cells are doubled.
	FlameDays int `yaml:"flame_days"`
	// BuybackAP is the price in adventure points of one missed day (E.prixRachat), BuybackMaxDays the most missed days
	// a streak can be bought back for (« jusqu'à 3 jours »).
	BuybackAP      int            `yaml:"buyback_ap"`
	BuybackMaxDays int            `yaml:"buyback_max_days"`
	Cells          []PresenceCell `yaml:"cells"`
	// Items are the rewards no other data file defines; they join Content.Items.
	Items  []Item `yaml:"items,omitempty"`
	Source string `yaml:"source"`
	Note   string `yaml:"note,omitempty"`
}

// Kinds of presence cells (E.parcours[].type).
const (
	PresenceResource  = "ressource"
	PresenceAP        = "pa"
	PresenceArtefact  = "artefact"
	PresenceEquipment = "equipement"
	PresenceTea       = "the"
)

// PresenceCell is one cell of the path (E.parcours[n] and E.cases[n]).
type PresenceCell struct {
	Num  int    `yaml:"num"` // 1-based, in path order
	Type string `yaml:"type"`
	ID   string `yaml:"id,omitempty"` // resource or item id; empty for "pa"
	Q    int    `yaml:"q"`
	// Name is the retro label of the reward, lower case (« fruits et légumes », « cynorrhodons », « point d'aventure »).
	Name string `yaml:"name"`
	// Step is the label of a milestone (E.parcours[].etape): « artefact rare », « 150 PA », « mi-parcours », « sommet ».
	Step string `yaml:"step,omitempty"`
	// X and Y place the cell on the map, in % of its width and height (E.cases).
	X      float64 `yaml:"x"`
	Y      float64 `yaml:"y"`
	Source string  `yaml:"source"`
}

func loadPresence(dir string, c *Content) error {
	if err := readOptional(dir, "presence.yaml", &c.Presence); err != nil {
		return err
	}
	return addWorldItems("presence.yaml", c, c.Presence.Items)
}

func (v *validator) validatePresence() {
	const file = "presence.yaml"
	p := v.c.Presence
	if len(p.Cells) == 0 {
		return
	}
	v.source(file, "presence", p.Source)
	if p.Name == "" || p.Image == "" {
		v.add(file, "presence", "no name or image")
	}
	if p.ResetHour < 0 || p.ResetHour > 23 || p.FlameDays < 1 || p.BuybackAP < 0 || p.BuybackMaxDays < 0 {
		v.add(file, "presence", "bad reset_hour, flame_days or buyback")
	}
	for _, it := range p.Items {
		v.source(file, it.ID, it.Source)
	}
	for i, cell := range p.Cells {
		id := fmt.Sprintf("case %d", i+1)
		v.source(file, id, cell.Source)
		if cell.Num != i+1 || cell.Q < 1 || cell.Name == "" {
			v.add(file, id, "bad num, bad quantity or no name")
		}
		switch cell.Type {
		case PresenceResource:
			if !v.isResource(cell.ID) {
				v.add(file, id, "%q is not a resource", cell.ID)
			}
		case PresenceAP:
			if cell.ID != "" {
				v.add(file, id, "a pa cell has no id")
			}
		case PresenceArtefact, PresenceEquipment, PresenceTea:
			if !v.isItem(cell.ID) {
				v.add(file, id, "%q is not an item", cell.ID)
			}
		default:
			v.add(file, id, "invalid type %q", cell.Type)
		}
		if cell.X < 0 || cell.X > 100 || cell.Y < 0 || cell.Y > 100 {
			v.add(file, id, "position out of the map")
		}
	}
}
