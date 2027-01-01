package game

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

const (
	BoatItem = "barque"
	NapItem  = "hamac"

	// ActionComaExit and ActionEat are built-in actions that are not part of the data files.
	ActionComaExit = "sortir_du_coma"
	ActionEat      = "manger"

	napHealth = 20
)

var ErrRefused = errors.New("refused")

type Input struct {
	Action string
	Dir    string // n, ne, e, se, s, so, o, no
	Eat    map[string]int
	Island string // destination of ActionDolphin
	Item   string // trap to place (trap_place); empty takes the first owned
}

type Result struct {
	Messages []string
	Found    map[string]int
	Combat   *Combat // fight sheet, nil without a fight
	Reload   bool    // the page changes mode (into or out of the ruins): the AJAX answer reloads jouer.html
}

var dirDelta = map[string][2]int{
	"n": {-1, 0}, "ne": {-1, 1}, "e": {0, 1}, "se": {1, 1},
	"s": {1, 0}, "so": {1, -1}, "o": {0, -1}, "no": {-1, -1},
}

// builtinMove is used when the content defines no se_deplacer action.
var builtinMove = content.Action{ID: "se_deplacer", Name: "Se déplacer", Kind: "move", Energy: 2, RetroID: content.BuiltinRetroIDMin + 2, RetroIDSource: "guess"}

// comaExit is a built-in action: Kind is "" because content validation does not allow a coma kind.
var comaExit = content.Action{ID: ActionComaExit, Name: "Sortir du coma", RetroID: content.BuiltinRetroIDMin + 1, RetroIDSource: "guess"}

func refuse(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrRefused, fmt.Sprintf(format, args...))
}

func clone(s State) State {
	out := s
	out.Vitals = cloneMap(s.Vitals)
	out.Inventory = cloneMap(s.Inventory)
	out.Equipped = cloneMap(s.Equipped)
	out.Aptitudes = cloneMap(s.Aptitudes)
	out.DailyDone = cloneMap(s.DailyDone)
	out.Disease = cloneDisease(s.Disease)
	out.Kills = cloneMap(s.Kills)
	out.Wear = cloneMap(s.Wear)
	out.CampSolidity = maps.Clone(s.CampSolidity)
	out.Tools = maps.Clone(s.Tools)
	out.BookCells = cloneMap(s.BookCells)
	out.Islands = slices.Clone(s.Islands)
	out.Objectives = slices.Clone(s.Objectives)
	out.Traps = slices.Clone(s.Traps)
	out.Ruin = s.Ruin.clone()
	out.Quests = cloneQuests(s.Quests)
	out.Devotion = cloneMap(s.Devotion)
	out.HakaTaken = cloneMap(s.HakaTaken)
	out.Offering = s.Offering.clone()
	if s.NowelFrom != nil {
		p := *s.NowelFrom
		out.NowelFrom = &p
	}
	if s.Presence != nil {
		p := *s.Presence
		out.Presence = &p
	}
	if s.Camp != nil {
		p := *s.Camp
		out.Camp = &p
	}
	if s.Buffs != nil {
		out.Buffs = make([]Buff, len(s.Buffs))
		for i, b := range s.Buffs {
			b.Gather = cloneMap(b.Gather)
			out.Buffs[i] = b
		}
	}
	if s.Log != nil {
		out.Log = append([]string{}, s.Log...)
	}
	if s.Visited != nil {
		out.Visited = make(map[string][]string, len(s.Visited))
		for k, v := range s.Visited {
			out.Visited[k] = slices.Clone(v)
		}
	}
	return out
}

func cloneMap[K comparable, V any](m map[K]V) map[K]V {
	if m == nil {
		return nil
	}
	out := make(map[K]V, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func owns(s *State, id string) bool { return id == "" || s.Inventory[id] > 0 }

func atCamp(s *State) bool { return s.Camp != nil && *s.Camp == s.Pos }

// TerrainAt resolves a cell's terrain, honouring the island's per-cell overrides (terrain, name, water).
func TerrainAt(c *content.Content, p Pos) (content.Terrain, bool) { return terrainAt(c, p) }

func terrainAt(c *content.Content, p Pos) (content.Terrain, bool) {
	return c.CellView(p.Island, p.Row, p.Col)
}

// PlayerTerrainAt is the terrain of p as the player s sees it: on the statue of an Ancient that s does not see
// (SeesStatue), the terrain under it (Island.Under: « Jungle (C-2) » on Shaolan for the retro player).
func PlayerTerrainAt(s *State, c *content.Content, p Pos) (content.Terrain, bool) {
	return playerTerrain(s, c, p)
}

func playerTerrain(s *State, c *content.Content, p Pos) (content.Terrain, bool) {
	if id, ok := c.CellTerrain(p.Island, p.Row, p.Col); ok && id == statueTerrain && !SeesStatue(s) {
		if t, ok := c.UnderView(p.Island, p.Row, p.Col); ok {
			return t, true
		}
	}
	return terrainAt(c, p)
}

func moveAction(c *content.Content) content.Action {
	if a, ok := c.Actions["se_deplacer"]; ok {
		return a
	}
	return builtinMove
}

// cellActions lists the actions that belong to the current cell, before any state-dependent filtering.
func cellActions(s *State, c *content.Content) []content.Action {
	var out []content.Action
	seen := map[string]bool{}
	add := func(a content.Action) {
		if !seen[a.ID] {
			seen[a.ID] = true
			out = append(out, a)
		}
	}
	camp := atCamp(s)
	if t, ok := playerTerrain(s, c, s.Pos); ok {
		for _, id := range t.Actions {
			if a, ok := c.Actions[id]; ok && (camp || !a.CampOnly) {
				add(a)
			}
		}
	}
	for _, b := range s.Buffs { // castor aux longues dents
		if u := c.Items[b.Item].Use; u != nil && u.Action != "" {
			add(c.Actions[u.Action])
		}
	}
	if a, ok := c.Actions[unloadCartID]; ok && s.CartLoaded {
		add(a)
	}
	if camp {
		var ids []string
		for id, a := range c.Actions {
			if a.CampOnly {
				ids = append(ids, id)
			}
		}
		sort.Strings(ids)
		for _, id := range ids {
			add(c.Actions[id])
		}
	}
	add(moveAction(c))
	return out
}

// Available lists the actions possible on the player's cell at now (cfg.Location day for the nap, coma end).
// The built-in coma exit is a content.Action with an empty Kind. An action that needs an item or a state the player
// lacks is not listed (shown): see shown. Do still refuses such an action when it is called by its id.
func Available(s *State, c *content.Content, cfg config.Config, now time.Time) []content.Action {
	if s.InComa {
		if !now.Before(s.ComaUntil) {
			return []content.Action{comaExit}
		}
		return nil
	}
	if acts, ok := ruinAvailable(s, c, cfg, now); ok {
		return acts
	}
	today := gameDay(cfg, now)
	camp := atCamp(s)
	var out []content.Action
	for _, a := range cellActions(s, c) {
		switch a.Kind {
		case "camp_install":
			t, _ := playerTerrain(s, c, s.Pos)
			if s.Camp != nil || s.CartLoaded || !t.CampAllowed {
				continue
			}
		case "cart_unload":
			if t, _ := playerTerrain(s, c, s.Pos); !t.CampAllowed {
				continue
			}
		case "nap":
			if !camp || s.Inventory[NapItem] <= 0 || s.NapDay == today {
				continue
			}
		}
		if !shown(s, c, a) || (strings.HasPrefix(a.Kind, "fire") && !fireShown(s, c, a, now)) {
			continue
		}
		if a.OncePerDay && s.DailyDone[a.ID] == today {
			continue
		}
		out = append(out, a)
	}
	return append(out, worldActions(s, c, cfg, now)...) // the dolphin trips are listed apart: DolphinTrips
}

// shown reports whether a cell action appears in #actions-environnement (or on campement.html) for the player.
// The retro (joueur autonome, 2026-11-28 to 2026-12-01, levels 1 to 3, without hache, pioche, canne, filet, panier
// ni piège posé) never lists an action whose item is missing: 24 Plage cells show only Boire de l'eau salée, Ramasser
// des coquillages, Ramasser des galets and Se baigner (no Pêcher, Relever un filet, Vérifier le contenu de votre
// panier de crabes); Jungle, Colline and Plaine no Couper des feuilles or Couper du bois, Montagne B-8 no Excaver des
// pierres or des silex, Source no Pêcher, the épaves no Pêcher nor Chasser un animal marin, and no cell a « Relever ».
// The forum FAQ says the same (forum:18034 #7): the marine hunt « n'apparait que si vous êtes équipé d'une arme
// d'hast ou de jet », the trap icons do not appear when « vous n'en possédez pas ».
//   - required item (Requires, or camp equipment granting the action): hidden without it (wiki:Actions « Nécessite »);
//   - fish (Pêcher): hidden without one of its tools (wiki:Actions: canne, lancé, harpon, lance étrange);
//   - trap_collect: hidden without a trap of its family placed on the cell (guess for the fosse à ours, piège à loup
//     and panier à huîtres, never placed on the retro: same rule as the collet and the filet);
//   - hunt_marine: hidden without a hast or throwing weapon equipped (forum:18034);
//   - make (Allumer une torche, a#65): hidden without its costs. The retro shows it on the crash site to a player with
//     bois and tissu (4 captures), not to the new account of sources/retro/2026-11-28-jeu (12 tissu, no bois); the
//     threshold (the costs themselves, 1 bois and 5 tissu) is a guess.
func shown(s *State, c *content.Content, a content.Action) bool {
	switch a.Kind {
	case "make":
		return ownsAll(s, a.Costs)
	case "fish":
		return fishTool(s, c, a) != ""
	case "trap_collect":
		return trapIndex(s, a) >= 0
	case "hunt_marine":
		return marineWeapon(s, c)
	case "search":
		if len(a.Items) > 0 {
			return slices.ContainsFunc(a.Items, func(id string) bool { return s.Inventory[id] > 0 })
		}
	}
	return hasRequired(s, c, a)
}

// Do advances the clocks and executes one action. A refusal leaves s untouched.
func Do(s *State, c *content.Content, cfg config.Config, r RNG, in Input, now time.Time) (Result, error) {
	inRuin := s.Ruin != nil
	w := clone(*s)
	Advance(&w, c, cfg, now)
	if Paused(&w) {
		return Result{}, refuse(PausedMessage)
	}
	if inRuin && w.Ruin == nil {
		// The ruins closed (midnight), or the session changed, during Advance: the input was meant for the ruin, it is
		// not played outside. The advanced state is kept and the page reloads with the reason.
		msg := "Vous êtes sorti des ruines."
		if n := len(w.Log); n > 0 {
			msg = w.Log[n-1]
		}
		pruneWear(&w)
		*s = w
		return Result{Reload: true, Messages: []string{msg}}, nil
	}
	res := Result{}
	handled, err := ruinDo(&w, c, cfg, r, in, now, &res) // inside a ruin, 4b takes every input
	switch {
	case handled:
	case in.Action == ActionComaExit:
		err = leaveComa(&w, c, cfg, now, &res)
	case in.Action == ActionEat:
		err = eat(&w, c, in.Eat, &res)
	case in.Action == ActionDolphin:
		err = travel(&w, c, cfg, in.Island, &res)
	default:
		err = doCellAction(&w, c, cfg, r, in, now, &res)
	}
	if err != nil {
		return Result{}, err
	}
	pruneWear(&w)
	*s = w
	return res, nil
}

func leaveComa(s *State, c *content.Content, cfg config.Config, now time.Time, res *Result) error {
	if !s.InComa || now.Before(s.ComaUntil) {
		return refuse("Vous n'êtes pas en mesure de sortir du coma.")
	}
	wakeFromComa(s, c, cfg, res)
	return nil
}

// wakeFromComa ends the coma at the wake position: every gauge at the wake level. The energy is that of before the coma
// plus what Advance recovered during it, at least ComaWakeEnergy (retro, news of 2026-12-19); the disease goes on.
func wakeFromComa(s *State, c *content.Content, cfg config.Config, res *Result) {
	s.InComa = false
	wake := max(cfg.ComaWakeVitals, 1)
	for _, v := range []content.Vital{content.Sante, content.Faim, content.Soif, content.Hygiene} {
		s.Vitals[v] = wake
	}
	s.Vitals[content.Energie] = max(s.Vitals[content.Energie], cfg.ComaWakeEnergy)
	s.Pos = wakePos(s, c)
	visit(s, s.Pos)
	res.Messages = append(res.Messages, "Vous sortez du coma.")
}

// CrashSiteTerrain is the terrain id of an island's crash site.
const CrashSiteTerrain = "site_de_crash"

// wakePos is where a player wakes from a coma: the camp when it is on the current island;
// else, off the start island, its crique sauvage; else the crash site of the current island
// (first in reading order), else the start (forum:46409).
func wakePos(s *State, c *content.Content) Pos {
	if s.Camp != nil && s.Camp.Island == s.Pos.Island {
		return *s.Camp
	}
	if s.Pos.Island != s.Start.Island {
		if p, ok := criquePos(c, s.Pos.Island); ok {
			return p
		}
	}
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			if id, ok := c.CellTerrain(s.Pos.Island, row, col); ok && id == CrashSiteTerrain {
				return Pos{Island: s.Pos.Island, Row: row, Col: col}
			}
		}
	}
	return s.Start
}

func eat(s *State, c *content.Content, eatMap map[string]int, res *Result) error {
	if s.InComa {
		return refuse("Vous êtes dans le coma.")
	}
	if len(eatMap) == 0 {
		return refuse("Vous n'avez rien choisi à manger.")
	}
	ids := make([]string, 0, len(eatMap))
	for id, q := range eatMap {
		rs, ok := c.Resources[id]
		switch {
		case !ok || !rs.Consumable:
			return refuse("Vous ne pouvez pas manger cela.")
		case q < 1:
			return refuse("Quantité invalide.")
		case q > s.Inventory[id]:
			return refuse("Vous n'avez pas assez de %s!", eatWord(id, rs.Name)) // retro: « Vous n'avez pas assez de fruits! »
		}
		ids = append(ids, id)
	}
	sort.Strings(ids)
	total := map[content.Vital]int{}
	for _, id := range ids {
		q := eatMap[id]
		rs := c.Resources[id]
		for i := 0; i < q; i++ {
			for _, v := range allVitals {
				if d, ok := rs.Eat[v]; ok {
					addVital(s, v, d)
					total[v] += d
				}
			}
		}
		if s.Inventory[id] -= q; s.Inventory[id] <= 0 {
			delete(s.Inventory, id)
		}
	}
	// retro (se_nourrir.html, 10 fruits): « Vos caractéristiques ont été modifiées : Faim : 10 Soif : 10 »; the order and the
	// negative values (coquillages: Hygiène) are a guess.
	msg := "Vos caractéristiques ont été modifiées :"
	for _, v := range allVitals {
		if d, ok := total[v]; ok {
			msg += fmt.Sprintf(" %s : %d", vitalName(v), d)
		}
	}
	res.Messages = append(res.Messages, msg)
	return nil
}

// eatWord is the word of the refusal, the field of form#seNourrir: « fruits » is read on the retro, the others guessed.
func eatWord(id, name string) string {
	if w, ok := map[string]string{"coquillage": "coquillages", "fruits_et_legumes": "fruits", "poisson": "poissons", "viande": "viandes"}[id]; ok {
		return w
	}
	return strings.ToLower(name)
}

func doCellAction(s *State, c *content.Content, cfg config.Config, r RNG, in Input, now time.Time, res *Result) error {
	if s.InComa {
		return refuse("Vous êtes dans le coma.")
	}
	var act content.Action
	found := false
	for _, a := range append(cellActions(s, c), worldActions(s, c, cfg, now)...) {
		if a.ID == in.Action {
			act, found = a, true
			break
		}
	}
	if !found {
		return refuse("Cette action n'est pas possible ici.")
	}
	act.Energy = actionEnergy(s, c, cfg, act, now) // events (4a); the branches below all read act.Energy
	if !hasRequired(s, c, act) {
		return refuse("Il vous manque un objet nécessaire.")
	}
	if s.Vitals[content.Energie] < act.Energy {
		return refuse("Vous n'avez pas assez d'énergie.")
	}
	if act.OncePerDay {
		today := gameDay(cfg, now)
		if s.DailyDone[act.ID] == today {
			return refuse("Vous avez déjà fait cela aujourd'hui.")
		}
		if s.DailyDone == nil {
			s.DailyDone = map[string]string{}
		}
		s.DailyDone[act.ID] = today // s is a working copy: dropped if the action is refused below
	}
	risk := DiseaseRisk(s, cfg, act) // on the vitals before the action
	if err := performCellAction(s, c, cfg, r, act, in, now, res); err != nil {
		return err
	}
	useTool(s, c, cfg, act.Requires, now)
	if act.Tool != "" && act.Tool != act.Requires {
		useTool(s, c, cfg, act.Tool, now)
	}
	rollDisease(s, c, cfg, r, act, risk, now, res)
	return nil
}

func performCellAction(s *State, c *content.Content, cfg config.Config, r RNG, act content.Action, in Input, now time.Time, res *Result) error {
	switch act.Kind {
	case "move":
		if err := move(s, c, act, in.Dir, res); err != nil {
			return err
		}
		findBookOnCell(s, c, cfg, r, res)
		questOnMove(s, c, cfg, now, res) // 4b: pieces of the treasure map (own RNG, the request one is untouched)
		moveEncounter(s, c, cfg, r, now, res)
		if res.Combat == nil {
			moveFind(s, c, cfg, r, res)
		}
		return nil
	case "hunt", "hunt_marine":
		return huntAction(s, c, cfg, r, act, now, res)
	case "gather":
		return gather(s, c, cfg, r, act, now, res)
	case "search":
		s.Vitals[content.Energie] -= act.Energy
		if len(act.Finds) > 0 {
			return searchResource(s, c, cfg, r, act, now, res)
		}
		if act.ID == "rechercher_un_objet_civilise" && eventFind(s, c, cfg, r, now, res) {
			return nil
		}
		if artefactSearches[act.ID] && civilFind(s, c, cfg, r, res) {
			return nil
		}
		res.Messages = append(res.Messages, act.Message)
	case "cart_load":
		return loadCart(s, act, res)
	case "cart_unload":
		return unloadCart(s, c, act, res)
	case "chest":
		return openChest(s, c, cfg, r, act, res)
	case "fire", "fire_feed":
		return doFire(s, c, cfg, act, now, res)
	case "camp_harvest":
		return campHarvest(s, c, r, act, res)
	case "make":
		return makeItem(s, c, act, res)
	case "trap_place":
		return placeTrap(s, c, cfg, act, in.Item, now, res)
	case "trap_collect":
		return collectTrap(s, c, cfg, r, act, now, res)
	case "fish":
		return fish(s, c, cfg, r, act, now, res)
	case "drink", "wash":
		if act.Vital == "" || (act.GainPerLevel <= 0 && act.Max < act.Min) {
			return refuse("Action indisponible.")
		}
		gain := act.GainPerLevel * EquipmentLevel(s, c, act)
		if act.GainPerLevel <= 0 {
			gain = act.Min + r.Intn(act.Max-act.Min+1)
		}
		s.Vitals[content.Energie] -= act.Energy
		for _, b := range s.Buffs { // savon de Marseille, bâton de sourcier
			gain += b.VitalAction[act.Vital]
		}
		gain = int(float64(gain) * eventNamedMult(c, cfg, now, act))
		addVital(s, act.Vital, gain)
		res.Messages = append(res.Messages, act.Name+".")
	case "camp_install":
		t, _ := playerTerrain(s, c, s.Pos)
		if s.Camp != nil {
			return refuse("Vous avez déjà un campement.")
		}
		if s.CartLoaded {
			return refuse("Votre campement est dans le chariot : videz-le ici.")
		}
		if !t.CampAllowed {
			return refuse("Impossible d'installer un campement ici.")
		}
		p := s.Pos
		s.Vitals[content.Energie] -= act.Energy
		s.Camp = &p
		visit(s, p)
		// Retro: « Vous récupérez 1 campement ». The camp itself is s.Camp, not an inventory item.
		res.Found = map[string]int{"campement": 1}
		res.Messages = append(res.Messages, "Vous trouvez 1 x campement.")
		// The hamac is no longer given here: the retro builds it for free from campement.html (Build).
	case "nap":
		today := gameDay(cfg, now)
		switch {
		case !atCamp(s):
			return refuse("Vous devez être à votre campement.")
		case s.Inventory[NapItem] <= 0:
			return refuse("Il vous faut un hamac.")
		case s.NapDay == today:
			return refuse("Vous ne pouvez pas effectuer cette action plus d'une fois par jour") // retro text (joueur, 2026-12-01, actionner.html?id=6644)
		}
		s.NapDay = today
		s.Vitals[content.Energie] = 100
		health := napHealth + s.Aptitudes["premiers_soins"] // « +1 point de santé avec l'action Faire une sieste »
		addVital(s, content.Sante, health)
		res.Messages = append(res.Messages, fmt.Sprintf("Une bonne sieste enfin ! Vous récupérez 100%% d'énergie et %d%% de santé.", health)) // retro text (joueur/pages, actionner.html)
	default:
		if k, ok := worldHandler(act.Kind); ok {
			return k.do(s, c, cfg, r, act, in, now, res)
		}
		return refuse("Action inconnue.")
	}
	return nil
}

// makeItem pays the costs of a make action and gives its item (Allumer une torche: -1 bois, -5 tissu, forum:42408).
// The refusal and the message are a guess (never seen on the retro).
func makeItem(s *State, c *content.Content, act content.Action, res *Result) error {
	for _, id := range sortedIDs(act.Costs) {
		if s.Inventory[id] < act.Costs[id] {
			return refuse("Il vous manque %d %s.", act.Costs[id]-s.Inventory[id], Name(c, id))
		}
	}
	s.Vitals[content.Energie] -= act.Energy
	for _, id := range sortedIDs(act.Costs) {
		if s.Inventory[id] -= act.Costs[id]; s.Inventory[id] <= 0 {
			delete(s.Inventory, id)
		}
	}
	giveFound(s, c, res, act.Gives, 1)
	return nil
}

func move(s *State, c *content.Content, act content.Action, dir string, res *Result) error {
	d, ok := dirDelta[dir]
	if !ok {
		return refuse("Direction invalide.")
	}
	dest := Pos{Island: s.Pos.Island, Row: s.Pos.Row + d[0], Col: s.Pos.Col + d[1]}
	t, ok := terrainAt(c, dest)
	if !ok {
		return refuse("Impossible de se déplacer dans cette direction.") // retro text (joueur, 2026-11-29)
	}
	if t.Marine && s.Inventory[BoatItem] <= 0 {
		return refuse("Vous ne pouvez pas vous déplacer sur l'eau sans barque.") // retro text (joueur, 2026-11-29)
	}
	s.Vitals[content.Energie] -= act.Energy
	s.Pos = dest
	visit(s, dest)
	res.Messages = append(res.Messages, "Vous vous déplacez : "+t.Name+".")
	return nil
}

// Name returns the display name of a resource or item, or id when it has none.
func Name(c *content.Content, id string) string {
	if rs, ok := c.Resources[id]; ok && rs.Name != "" {
		return rs.Name
	}
	if it, ok := c.Items[id]; ok && it.Name != "" {
		return it.Name
	}
	if a, ok := c.Animals[id]; ok && a.Name != "" {
		return a.Name
	}
	return id
}

// commit runs fn on an advanced copy of s, refusing during a coma, and keeps the copy only on success.
func commit(s *State, c *content.Content, cfg config.Config, now time.Time, fn func(w *State) error) error {
	w := clone(*s)
	Advance(&w, c, cfg, now)
	if Paused(&w) {
		return refuse(PausedMessage)
	}
	if w.InComa {
		return refuse("Vous êtes dans le coma.")
	}
	if err := fn(&w); err != nil {
		return err
	}
	pruneWear(&w)
	*s = w
	return nil
}
