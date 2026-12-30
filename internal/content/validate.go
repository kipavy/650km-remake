package content

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

var (
	validSources    = map[string]bool{"retro": true, "wiki": true, "forum": true, "guess": true}
	validVitals     = map[Vital]bool{Faim: true, Soif: true, Hygiene: true, Sante: true, Energie: true}
	validActionKind = map[string]bool{"move": true, "gather": true, "drink": true, "wash": true, "nap": true, "camp_install": true, "hunt": true, "hunt_marine": true, "trap_place": true, "trap_collect": true, "fish": true, "search": true, "make": true, "fire": true, "fire_feed": true, "camp_harvest": true, "cart_load": true, "cart_unload": true, "chest": true}
	validCategory   = map[string]bool{"book": true, "camp": true, "bidouille": true, "clothing": true, "weapon": true, "shield": true, "tool": true, "artefact": true, "quete": true}
	// validSubcategory lists the sub-menus of the retro inventory pages (artefacts.html, bidouilles.html, equipement.html)
	// by item category; the other categories have none. Resources have a category of their own (validResourceCategory).
	validSubcategory = map[string]map[string]bool{
		"artefact": {"amelioration": true, "caracteristique": true, "chasse": true, "ressource": true, "recherche": true, "sante": true, "speciaux": true},
		"bidouille": {"outillage": true, "chasse": true, "cuisine": true, "fixation": true, "fonderie": true, "matiere_premiere": true,
			"mecanique": true, "peche": true, "poterie": true, "sante": true},
		"weapon": {"armes": true}, "shield": {"armes": true}, "clothing": {"vetements": true},
	}
	validResourceCategory = map[string]bool{"base": true, "chimique": true, "minerale": true, "vegetale": true}
	validQuantity         = map[string]bool{"": true, "normal": true, "high": true, "small": true}
	validWeaponType       = map[string]bool{"": true, "hast": true, "distance": true, "corps_a_corps": true}
	validObjective        = map[string]bool{"own_camp": true, "own_item": true, "own_resource": true, "equipped": true, "kill": true, "ap": true, "vital": true, "friends": true}
)

type validator struct {
	c    *Content
	errs []error
}

func (v *validator) add(file, id, format string, args ...any) {
	v.errs = append(v.errs, fmt.Errorf("%s: %s: %s", file, id, fmt.Sprintf(format, args...)))
}

func (v *validator) source(file, id, src string) {
	if !validSources[src] {
		v.add(file, id, "invalid source %q (want retro, wiki, forum or guess)", src)
	}
}

// retroID checks the retro id of an action: positive, unique, outside the move ids, with a known provenance.
func (v *validator) retroID(id string, a Action, seen map[int]string) {
	const file = "actions.yaml"
	switch {
	case a.RetroID <= 0:
		v.add(file, id, "retro_id %d must be positive", a.RetroID)
	case a.RetroID >= 36 && a.RetroID <= 43:
		v.add(file, id, "retro_id %d is reserved for the move arrows", a.RetroID)
	case a.RetroID >= BuiltinRetroIDMin && a.RetroID <= BuiltinRetroIDMax:
		v.add(file, id, "retro_id %d is reserved for the built-in actions", a.RetroID)
	case seen[a.RetroID] != "":
		v.add(file, id, "retro_id %d already used by %s", a.RetroID, seen[a.RetroID])
	default:
		seen[a.RetroID] = id
	}
	switch a.RetroIDSource {
	case "retro":
	case "guess":
		if a.RetroID < 1000 {
			v.add(file, id, "guessed retro_id %d must be >= 1000", a.RetroID)
		}
	default:
		v.add(file, id, "invalid retro_id_source %q (want retro or guess)", a.RetroIDSource)
	}
}

func (v *validator) isResource(id string) bool { _, ok := v.c.Resources[id]; return ok }
func (v *validator) isItem(id string) bool     { _, ok := v.c.Items[id]; return ok }
func (v *validator) isAnimal(id string) bool   { _, ok := v.c.Animals[id]; return ok }

func sortedKeys[K ~string, T any](m map[K]T) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	return keys
}

// Validate checks every cross-reference and value range, returning all
// problems joined, each formatted as "file: id: problem".
func (c *Content) Validate() error {
	v := &validator{c: c}

	for _, id := range sortedKeys(c.Resources) {
		r := c.Resources[id]
		v.source("resources.yaml", id, r.Source)
		if !validResourceCategory[r.Category] {
			v.add("resources.yaml", id, "invalid category %q (want base, chimique, minerale or vegetale)", r.Category)
		}
		for vital := range r.Eat {
			if !validVitals[vital] {
				v.add("resources.yaml", id, "unknown vital %q", vital)
			}
		}
	}

	for _, id := range sortedKeys(c.Terrains) {
		t := c.Terrains[id]
		v.source("terrains.yaml", id, t.Source)
		for _, a := range t.Actions {
			if _, ok := c.Actions[a]; !ok {
				v.add("terrains.yaml", id, "unknown action %q", a)
			}
		}
		for _, a := range t.Animals {
			if _, ok := c.Animals[a]; !ok {
				v.add("terrains.yaml", id, "unknown animal %q", a)
			}
		}
	}

	starts := 0
	for _, id := range sortedKeys(c.Islands) {
		is := c.Islands[id]
		file := "islands/" + id + ".yaml"
		v.source(file, id, is.Source)
		if is.Start {
			starts++
		}
		for r := range is.Grid {
			for col, t := range is.Grid[r] {
				if _, ok := c.Terrains[t]; !ok {
					v.add(file, id+" "+CellLabel(r, col), "unknown terrain %q", t)
				}
			}
		}
		g := is.MapGrid
		switch {
		case is.MapImage == "" && g != MapGrid{}:
			v.add(file, id, "map_grid without map_image")
		case is.MapImage != "" && (g.Cell <= 0 || g.Width <= 0 || g.Height <= 0):
			v.add(file, id, "map_image %q needs a map_grid with cell, width and height", is.MapImage)
		case is.MapImage != "" && (g.X < 0 || g.Y < 0 || g.X+9*g.Cell > float64(g.Width)+0.5 || g.Y+9*g.Cell > float64(g.Height)+0.5):
			v.add(file, id, "map_grid %+v outside the %dx%d image", g, g.Width, g.Height)
		}
		for _, label := range sortedKeys(is.Special) {
			if _, _, err := ParseCell(label); err != nil {
				v.add(file, id, "special: %v", err)
			}
			if _, ok := c.Terrains[is.Special[label]]; !ok {
				v.add(file, id+" "+label, "unknown terrain %q", is.Special[label])
			}
		}
		for _, label := range sortedKeys(is.Names) {
			if _, _, err := ParseCell(label); err != nil {
				v.add(file, id, "names: %v", err)
			}
			if is.Names[label].Name == "" {
				v.add(file, id+" "+label, "empty cell name")
			}
			v.source(file, id+" "+label, is.Names[label].Source)
		}
		for _, label := range is.Water {
			if _, _, err := ParseCell(label); err != nil {
				v.add(file, id, "water: %v", err)
			}
		}
		for _, label := range sortedKeys(is.Under) {
			u := is.Under[label]
			if _, _, err := ParseCell(label); err != nil {
				v.add(file, id, "under: %v", err)
			}
			if _, ok := c.Terrains[u.Terrain]; !ok {
				v.add(file, id+" "+label, "under: unknown terrain %q", u.Terrain)
			}
			v.source(file, id+" "+label, u.Source)
		}
	}
	if starts == 0 {
		v.add("islands/*.yaml", "-", "no island has start: true")
	} else if _, _, _, err := c.StartPos(); err != nil {
		v.add("islands/*.yaml", "start", "%v", err)
	}

	retroIDs := map[int]string{}
	for _, id := range sortedKeys(c.Actions) {
		a := c.Actions[id]
		v.source("actions.yaml", id, a.Source)
		v.retroID(id, a, retroIDs)
		if !validActionKind[a.Kind] && !IsWorldKind(a.Kind) {
			v.add("actions.yaml", id, "invalid kind %q", a.Kind)
		}
		if a.Energy < 0 || a.Energy > 100 {
			v.add("actions.yaml", id, "energy %d out of range 0..100", a.Energy)
		}
		if a.Min > a.Max {
			v.add("actions.yaml", id, "min %d greater than max %d", a.Min, a.Max)
		}
		if a.Yields != "" && !v.isResource(a.Yields) && !(a.Kind == "camp_harvest" && v.isItem(a.Yields)) {
			v.add("actions.yaml", id, "yields unknown resource %q", a.Yields)
		}
		if a.Requires != "" && !v.isResource(a.Requires) && !v.isItem(a.Requires) {
			v.add("actions.yaml", id, "requires unknown item or resource %q", a.Requires)
		}
		if a.Vital != "" && !validVitals[a.Vital] {
			v.add("actions.yaml", id, "unknown vital %q", a.Vital)
		}
		if !validQuantity[a.Quantity] {
			v.add("actions.yaml", id, "invalid quantity %q (want normal, high or small)", a.Quantity)
		}
		if a.Disease < 0 || a.Disease > 1 {
			v.add("actions.yaml", id, "disease chance %v out of range 0..1", a.Disease)
		}
		if a.GainPerLevel < 0 {
			v.add("actions.yaml", id, "negative gain_per_level %d", a.GainPerLevel)
		}
		for _, it := range a.Items {
			switch item, ok := c.Items[it]; {
			case !ok:
				v.add("actions.yaml", id, "items: unknown item %q", it)
			case (a.Kind == "trap_place" || a.Kind == "trap_collect") && item.TrapUses <= 0:
				v.add("actions.yaml", id, "items: %q is not a trap (no trap_uses)", it)
			}
		}
		switch {
		case a.Fail < 0 || a.Fail > 1:
			v.add("actions.yaml", id, "fail chance %v out of range 0..1", a.Fail)
		case a.Fail > 0 && ((a.Kind != "gather" && a.Kind != "camp_harvest") || a.FailMessage == ""):
			v.add("actions.yaml", id, "fail belongs to gather and camp_harvest actions and needs a fail_message")
		case a.FailHealth < 0:
			v.add("actions.yaml", id, "negative fail_health %d", a.FailHealth)
		}
		if a.Kind == "search" && a.Message == "" {
			v.add("actions.yaml", id, "search action needs a message")
		}
		if a.Tool != "" && !v.isItem(a.Tool) {
			v.add("actions.yaml", id, "unknown tool %q", a.Tool)
		}
		for _, r := range a.Finds {
			rs, ok := c.Resources[r]
			if !ok || a.Kind != "search" {
				v.add("actions.yaml", id, "finds %q: unknown resource, or not a search", r)
				continue
			}
			if rs.Book != "" && !v.isItem(rs.Book) {
				v.add("resources.yaml", r, "unknown book %q", rs.Book)
			}
			for _, t := range rs.Found {
				if _, ok := c.Terrains[t]; !ok {
					v.add("resources.yaml", r, "found on unknown terrain %q", t)
				}
			}
		}
		paid := a.Kind == "make" || a.Kind == "fire" || a.Kind == "fire_feed"
		if a.Kind == "camp_harvest" && (!a.CampOnly || a.Requires == "" || a.Yields == "" || a.Min < 1 || a.Max < a.Min) {
			v.add("actions.yaml", id, "camp_harvest needs camp_only, requires, yields and a range")
		}
		if paid != (a.Gives != "" || len(a.Costs) > 0) {
			v.add("actions.yaml", id, "costs and gives belong to make actions, which need both")
		}
		if paid {
			if a.Gives != "" && !v.isItem(a.Gives) {
				v.add("actions.yaml", id, "gives unknown item %q", a.Gives)
			}
			if len(a.Costs) == 0 {
				v.add("actions.yaml", id, "%s action needs costs", a.Kind)
			}
			for _, k := range sortedKeys(a.Costs) {
				switch {
				case !v.isResource(k) && !v.isItem(k):
					v.add("actions.yaml", id, "costs unknown item or resource %q", k)
				case a.Costs[k] <= 0:
					v.add("actions.yaml", id, "cost of %s must be positive", k)
				}
			}
		}
		switch a.Kind {
		case "trap_place", "trap_collect", "fish":
			if len(a.Items) == 0 || a.Yields == "" {
				v.add("actions.yaml", id, "%s action needs items and yields", a.Kind)
			}
		}
		if a.Kind == "trap_place" && len(a.Items) > 10 {
			v.add("actions.yaml", id, "trap_place action has %d items, at most 10 (one a#id each: game.TrapRetroID)", len(a.Items))
		}
	}

	usedRetro := map[int]string{}
	for _, id := range sortedKeys(c.Items) {
		i := c.Items[id]
		v.source("items.yaml", id, i.Source)
		switch {
		case i.RetroID == 0 && i.Use == nil && i.RetroIDSource == "":
		case i.Use == nil && i.Category != "quete":
			v.add("items.yaml", id, "retro_id on an item that cannot be used")
		case i.RetroID <= 0:
			v.add("items.yaml", id, "usable item needs a positive retro_id, got %d", i.RetroID)
		case usedRetro[i.RetroID] != "":
			v.add("items.yaml", id, "retro_id %d already used by %s", i.RetroID, usedRetro[i.RetroID])
		case i.RetroIDSource != "retro" && !(i.RetroIDSource == "guess" && i.RetroID >= 1000):
			v.add("items.yaml", id, "invalid retro_id_source %q (want retro, or guess with an id >= 1000)", i.RetroIDSource)
		default:
			usedRetro[i.RetroID] = id
		}
		if !validCategory[i.Category] {
			v.add("items.yaml", id, "invalid category %q", i.Category)
		}
		if subs := validSubcategory[i.Category]; subs != nil {
			if !subs[i.Subcategory] {
				v.add("items.yaml", id, "invalid subcategory %q for category %s", i.Subcategory, i.Category)
			}
		} else if i.Subcategory != "" {
			v.add("items.yaml", id, "subcategory %q on category %s, which has no sub-menu", i.Subcategory, i.Category)
		}
		for _, a := range i.Ammo {
			if !v.isResource(a) && !v.isItem(a) {
				v.add("items.yaml", id, "ammo unknown item or resource %q", a)
			}
		}
		if i.TrapUses < 0 {
			v.add("items.yaml", id, "negative trap_uses %d", i.TrapUses)
		}
		if i.Level < 0 {
			v.add("items.yaml", id, "negative level %d", i.Level)
		}
		if _, ok := c.Actions[i.Grants]; i.Grants != "" && !ok {
			v.add("items.yaml", id, "grants unknown action %q", i.Grants)
		}
		if i.EvolvesTo != "" {
			if n, ok := c.Items[i.EvolvesTo]; !ok || n.EvolvesFrom != id || i.Category != "camp" || n.Category != "camp" {
				v.add("items.yaml", id, "evolves_to %q: not a camp element evolving from %s", i.EvolvesTo, id)
			}
			if i.EvolvesSource != "wiki" && i.EvolvesSource != "retro" {
				v.add("items.yaml", id, "invalid evolves_source %q (want wiki or retro)", i.EvolvesSource)
			}
		} else if i.EvolvesSource != "" {
			v.add("items.yaml", id, "evolves_source without evolves_to")
		}
		if p, ok := c.Items[i.EvolvesFrom]; i.EvolvesFrom != "" && (!ok || p.EvolvesTo != id) {
			v.add("items.yaml", id, "evolves_from %q does not evolve into %s", i.EvolvesFrom, id)
		}
		for _, a := range sortedKeys(i.RequiresAptitudes) {
			if _, ok := c.Aptitudes[a]; !ok || i.RequiresAptitudes[a] < 1 {
				v.add("items.yaml", id, "requires_aptitudes %q: unknown aptitude or points %d < 1", a, i.RequiresAptitudes[a])
			}
		}
		if !validWeaponType[i.WeaponType] {
			v.add("items.yaml", id, "invalid weapon_type %q (want hast, distance or corps_a_corps)", i.WeaponType)
		}
		if u := i.Use; u != nil {
			for _, vital := range sortedKeys(u.Vital) {
				if !validVitals[vital] {
					v.add("items.yaml", id, "unknown vital %q", vital)
				}
			}
			for _, d := range u.Cures {
				if _, ok := c.Diseases[d]; !ok {
					v.add("items.yaml", id, "cures unknown disease %q", d)
				}
			}
			for _, r := range sortedKeys(u.Gather) {
				if !v.isResource(r) && !v.isItem(r) { // the net and the papillons blancs
					v.add("items.yaml", id, "gather unknown resource %q", r)
				}
			}
			if u.ReduceDiseaseHours < 0 || u.DurationHours < 0 {
				v.add("items.yaml", id, "negative duration")
			}
			if len(u.Gather)+len(u.Boost)+len(u.VitalAction)+len(u.Night) > 0 && u.DurationHours == 0 {
				v.add("items.yaml", id, "timed bonus without duration_hours")
			}
			for _, a := range sortedKeys(u.Boost) {
				if _, ok := c.Aptitudes[a]; !ok || u.Boost[a] < 1 {
					v.add("items.yaml", id, "boost %q: unknown aptitude or points %d < 1", a, u.Boost[a])
				}
			}
			if _, ok := c.Actions[u.Action]; u.Action != "" && !ok {
				v.add("items.yaml", id, "offers unknown action %q", u.Action)
			}
			for _, g := range sortedKeys(u.GiveOne) {
				if (!v.isItem(g) && !v.isResource(g)) || u.GiveOne[g] < 1 {
					v.add("items.yaml", id, "gives unknown %q or quantity %d < 1", g, u.GiveOne[g])
				}
			}
			for _, g := range sortedKeys(u.Give) {
				if _, ok := c.Items[g]; (!ok && !v.isResource(g)) || u.Give[g] < 1 {
					v.add("items.yaml", id, "gives unknown %q or quantity %d < 1", g, u.Give[g])
				}
			}
			for _, a := range sortedKeys(u.Aptitude) {
				if _, ok := c.Aptitudes[a]; !ok || u.Aptitude[a] < 1 {
					v.add("items.yaml", id, "aptitude %q: unknown aptitude or gain %d < 1", a, u.Aptitude[a])
				}
			}
		}
	}

	usedBuild := map[int]string{}
	hasRecipe := map[string]bool{}
	for _, r := range c.Recipes {
		hasRecipe[r.Item] = true
	}
	for _, id := range sortedKeys(c.Items) {
		i := c.Items[id]
		buildable := i.Category == "camp" && (hasRecipe[id] || id == "hamac")
		switch {
		case !buildable && (i.BuildID != 0 || i.BuildIDSource != ""):
			v.add("items.yaml", id, "build_id on an item that cannot be built from the camp page")
		case !buildable:
		case i.BuildID <= 0:
			v.add("items.yaml", id, "camp element without a positive build_id, got %d", i.BuildID)
		case usedBuild[i.BuildID] != "":
			v.add("items.yaml", id, "build_id %d already used by %s", i.BuildID, usedBuild[i.BuildID])
		case i.BuildIDSource != "retro" && !(i.BuildIDSource == "guess" && i.BuildID >= BuildIDGuessMin):
			v.add("items.yaml", id, "invalid build_id_source %q (want retro, or guess with an id >= %d)", i.BuildIDSource, BuildIDGuessMin)
		default:
			usedBuild[i.BuildID] = id
		}
	}

	usedRecipe := map[int]string{}
	for _, r := range c.Recipes {
		v.source("recipes.yaml", r.Item, r.Source)
		switch {
		case c.Items[r.Item].Category == "camp":
			if r.RetroID != 0 {
				v.add("recipes.yaml", r.Item, "camp element with a retro_id (it is built from campement.html)")
			}
		case r.RetroID <= 0:
			v.add("recipes.yaml", r.Item, "recipe without a positive retro_id (fabricable=), got %d", r.RetroID)
		case usedRecipe[r.RetroID] != "":
			v.add("recipes.yaml", r.Item, "retro_id %d already used by %s", r.RetroID, usedRecipe[r.RetroID])
		case usedRetro[r.RetroID] != "" && usedRetro[r.RetroID] != r.Item:
			v.add("recipes.yaml", r.Item, "retro_id %d already used by the object %s", r.RetroID, usedRetro[r.RetroID])
		case r.RetroIDSource != "retro" && !(r.RetroIDSource == "guess" && r.RetroID >= 1000):
			v.add("recipes.yaml", r.Item, "invalid retro_id_source %q (want retro, or guess with an id >= 1000)", r.RetroIDSource)
		default:
			usedRecipe[r.RetroID] = r.Item
		}
		if !v.isItem(r.Item) && !v.isResource(r.Item) { // cristaux luminescents: a resource made since 2026-12
			v.add("recipes.yaml", r.Item, "unknown item %q", r.Item)
		}
		if r.Book != "" {
			if b, ok := c.Items[r.Book]; !ok {
				v.add("recipes.yaml", r.Item, "unknown book %q", r.Book)
			} else if b.Category != "book" {
				v.add("recipes.yaml", r.Item, "%q is not a book", r.Book)
			}
		}
		if r.Plan != "" && !v.isItem(r.Plan) {
			v.add("recipes.yaml", r.Item, "unknown plan %q", r.Plan)
		}
		if r.Instead != "" && !v.isItem(r.Instead) {
			v.add("recipes.yaml", r.Item, "unknown item %q", r.Instead)
		}
		for _, k := range sortedKeys(r.Needs) {
			if !v.isResource(k) && !v.isItem(k) {
				v.add("recipes.yaml", r.Item, "needs unknown item or resource %q", k)
			}
		}
	}

	for _, l := range c.Levels {
		id := fmt.Sprintf("level %d", l.N)
		v.source("levels.yaml", id, l.Source)
		for _, o := range l.Objectives {
			switch {
			case !validObjective[o.Kind]:
				v.add("levels.yaml", id, "invalid objective kind %q", o.Kind)
			case o.Kind == "own_resource" && !v.isResource(o.Target):
				v.add("levels.yaml", id, "objective targets unknown resource %q", o.Target)
			case (o.Kind == "own_item" || o.Kind == "equipped") && !v.isItem(o.Target):
				v.add("levels.yaml", id, "objective targets unknown item %q", o.Target)
			case o.Kind == "kill" && !v.isAnimal(o.Target):
				v.add("levels.yaml", id, "objective targets unknown animal %q", o.Target)
			case o.Kind == "own_camp" && o.Target != "":
				v.add("levels.yaml", id, "own_camp objective must have no target, got %q", o.Target)
			case (o.Kind == "ap" || o.Kind == "friends") && o.Target != "":
				v.add("levels.yaml", id, "ap or friends objective must have no target, got %q", o.Target)
			case o.Kind == "vital" && !validVitals[Vital(o.Target)]:
				v.add("levels.yaml", id, "objective targets unknown vital %q", o.Target)
			case o.Kind == "vital" && (o.Count < 1 || o.Count > 100):
				v.add("levels.yaml", id, "vital objective count %d outside 1..100", o.Count)
			}
		}
	}

	for _, id := range sortedKeys(c.Aptitudes) {
		a := c.Aptitudes[id]
		v.source("aptitudes.yaml", id, a.Source)
		for _, r := range sortedKeys(a.Requires) {
			if _, ok := c.Aptitudes[r]; !ok {
				v.add("aptitudes.yaml", id, "requires unknown aptitude %q", r)
			}
			if a.Requires[r] < 1 {
				v.add("aptitudes.yaml", id, "requires %d points in %q", a.Requires[r], r)
			}
		}
	}

	for _, id := range sortedKeys(c.Animals) {
		a := c.Animals[id]
		if a.Bait != "" && !v.isItem(a.Bait) {
			v.add("animals.yaml", id, "unknown bait %q", a.Bait)
		}
		v.source("animals.yaml", id, a.Source)
		if a.AttackMin < 0 || a.AttackMin > a.AttackMax {
			v.add("animals.yaml", id, "attack_min %d out of range 0..attack_max %d", a.AttackMin, a.AttackMax)
		}
		if a.LifeMin < 1 || a.LifeMin > a.LifeMax {
			v.add("animals.yaml", id, "life_min %d out of range 1..life_max %d", a.LifeMin, a.LifeMax)
		}
		if a.Level < 0 || a.AP < 0 {
			v.add("animals.yaml", id, "negative level or ap")
		}
		for _, k := range sortedKeys(a.Loot) {
			if !v.isResource(k) && !v.isItem(k) {
				v.add("animals.yaml", id, "loot unknown item or resource %q", k)
			}
		}
	}

	for _, id := range sortedKeys(c.Diseases) {
		d := c.Diseases[id]
		v.source("diseases.yaml", id, d.Source)
		if d.Severity < 1 || d.Severity > 4 {
			v.add("diseases.yaml", id, "severity %d out of range 1..4", d.Severity)
		}
		if d.DurationHours < 1 {
			v.add("diseases.yaml", id, "duration_hours %d must be positive", d.DurationHours)
		}
		for _, vital := range sortedKeys(d.PerHour) {
			if !validVitals[vital] {
				v.add("diseases.yaml", id, "unknown vital %q", vital)
			}
		}
		for _, r := range d.Remedies {
			if !v.isItem(r) {
				v.add("diseases.yaml", id, "remedy unknown item %q", r)
			}
		}
	}

	seen := map[string]bool{}
	for i, e := range c.Shop {
		id := e.ID
		if id == "" {
			v.add("shop.yaml", fmt.Sprintf("#%d", i), "empty id")
			continue
		} else if seen[id] {
			v.add("shop.yaml", id, "duplicate id")
		}
		seen[id] = true
		v.source("shop.yaml", id, e.Source)
		if e.Price < 1 {
			v.add("shop.yaml", id, "price %d must be at least 1", e.Price)
		}
		if e.From != "" || e.Until != "" {
			v.season("shop.yaml", id, e.From, e.Until)
		}
		if len(e.Items) == 0 {
			v.add("shop.yaml", id, "items must not be empty")
		}
		for _, k := range sortedKeys(e.Items) {
			if !v.isResource(k) && !v.isItem(k) {
				v.add("shop.yaml", id, "unknown item or resource %q", k)
			}
			if e.Items[k] < 1 {
				v.add("shop.yaml", id, "quantity %d of %q must be at least 1", e.Items[k], k)
			}
		}
	}

	v.validateWorld()
	return errors.Join(v.errs...)
}

// season checks a yearly period « 03-20 » to « 03-31 ».
func (v *validator) season(file, id, from, until string) {
	_, err1 := time.Parse("01-02", from)
	_, err2 := time.Parse("01-02", until)
	if err1 != nil || err2 != nil || from > until {
		v.add(file, id, "season %q to %q, want month-day", from, until)
	}
}
