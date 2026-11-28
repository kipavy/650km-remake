package extract

// Plan 4c owns this file.

import (
	"fmt"
	"regexp"
	"strings"

	"km650/internal/content"
	"km650/internal/wikitext"
)

const (
	nowelID       = "nowel"
	topicNowel    = "Nowel (plan 4c)"
	nowelEnergy   = 0 // wiki: the flight costs no energy
	snowActionMin = 1
	snowActionMax = 3
)

// nowelTerrains are the snowy terrains of Nowel, absent from Terrains.wiki (no sheet): names and icons from Nowel.wiki,
// colours, actions and animals guessed (the animals follow the lieu2 field of Animaux évènement.wiki).
var nowelTerrains = []content.Terrain{
	{ID: "banquise", Name: "Banquise", Color: "#f4fdfe", Image: "Banquise.png",
		Actions: []string{"chasser", "manger_de_la_neige", "faire_des_boules_de_neige"}, Animals: []string{"pingouin_de_nowel"}},
	{ID: "plaine_enneigee", Name: "Plaine enneigée", Color: "#d3ffff", Image: "Plaine_enneigée.png",
		Actions: []string{"chasser", "manger_de_la_neige", "faire_des_boules_de_neige"},
		Animals: []string{"cerf_de_nowel", "lapin_de_nowel", "moustique_de_nowel", "pingouin_de_nowel", "renard_de_nowel"}},
	{ID: "colline_enneigee", Name: "Colline enneigée", Color: "#cdffcd", Image: "Colline_enneigée.png",
		Actions: []string{"chasser", "manger_de_la_neige", "faire_des_boules_de_neige"},
		Animals: []string{"cerf_de_nowel", "lapin_de_nowel", "moustique_de_nowel", "python_de_nowel", "renard_de_nowel"}},
	{ID: "montagne_enneigee", Name: "Montagne enneigée", Color: "#b19c86", Image: "Montagne_enneigée.png",
		Actions: []string{"chasser", "manger_de_la_neige"}, Animals: []string{"aigle_de_nowel", "ours_de_nowel", "panthere_de_nowel"}},
	{ID: "arbre_de_nowel", Name: "Arbre de Nowel", Color: "#28a37e", Image: "ArbreNowel.png", Actions: []string{}, Animals: []string{}},
}

// nowelActions are the data actions of the snowy terrains; retro ids guessed in the range of plan 4c.
var nowelDataActions = []content.Action{
	// Actions.wiki lists « Manger de la neige » under Soif without a quantity: guessed like the other drinks.
	{ID: "manger_de_la_neige", Name: "Manger de la neige", RetroID: 5001, RetroIDSource: "guess", Image: "Manger_de_la_neige.gif",
		Kind: "drink", Energy: actionEnergy, Vital: content.Soif, Min: guessMin, Max: guessMax, Source: "guess"},
	// No source tells how the snowballs were made (the moufles « nécessaires pour fabriquer des boules de neige » are
	// out of reach): an action of the snowy terrains, guessed.
	{ID: "faire_des_boules_de_neige", Name: "Faire des boules de neige", RetroID: 5002, RetroIDSource: "guess", Image: "Boule_de_neige.gif",
		Kind: "nowel_boules", Energy: 2, Items: []string{"boule_de_neige"}, Min: snowActionMin, Max: snowActionMax, Source: "guess"},
}

var (
	nowelGiftRe   = regexp.MustCompile(`''Prendre un cadeau (\w+)''`)
	nowelCostRe   = regexp.MustCompile(`^\|\s*(\d+)\s`)
	nowelSlotRe   = regexp.MustCompile(`de (\d\d)h00 à (\d\d)h00, (?:en ([A-I])-([1-9])|il dispara)`)
	nowelModRe    = regexp.MustCompile(`^\*\s*([^:]+?)\s*:\s*([A-I][1-9])\s*$`)
	nowelQtyRe    = regexp.MustCompile(`^\*\s*(\d+)\s*(\[\[.*)$`)
	nowelLinkRe   = regexp.MustCompile(`\[\[(?:Image|Fichier|File):[^\]]*\]\]`)
	nowelCountRow = map[string]string{"Banquises": "banquise", "Plaines enneigées": "plaine_enneigee", "Collines enneigées": "colline_enneigee", "Montagnes enneigées": "montagne_enneigee"}
)

// extractNowel extracts the island of Nowel (grids/nowel.txt, snowy terrains) and its season -> islands/nowel.yaml, nowel.yaml.
func extractNowel(dir string, b *Bundle, log *Log) error {
	page, err := readPage(dir, "Nowel")
	if err != nil {
		return err
	}
	known := map[string]bool{}
	for _, t := range b.Terrains {
		known[t.ID] = true
	}
	for _, t := range nowelTerrains {
		if known[t.ID] {
			return fmt.Errorf("nowel: terrain %s already extracted", t.ID)
		}
		t.Source = "guess"
		b.Terrains = append(b.Terrains, t)
		known[t.ID] = true
	}
	log.Add(topicNowel, "terrains enneigés (sans fiche dans Terrains.wiki) : nom et icône wiki ; couleur, actions et animaux guess")
	for _, a := range nowelDataActions {
		b.Actions = append(b.Actions, a)
	}
	log.Add(topicNowel, "manger_de_la_neige (Actions.wiki) et faire_des_boules_de_neige (guess) ajoutées par l'étape Nowel")

	animals, err := nowelAnimals(dir, log)
	if err != nil {
		return err
	}
	b.Animals = append(b.Animals, animals...)

	is := content.Island{ID: nowelID, Name: "Nowel", Special: map[string]string{}, MapImage: "Carte_nowel.jpg",
		MapGrid: content.MapGrid{X: 50, Y: 47, Cell: 69.9, Width: 700, Height: 700}, Source: "wiki"}
	if is.Grid, err = nowelGrid(known); err != nil {
		return err
	}
	counts := map[string]int{}
	for r, row := range is.Grid {
		for c, id := range row {
			counts[id]++
			if id == "arbre_de_nowel" || id == "crique_sauvage" {
				is.Special[content.CellLabel(r, c)] = id
			}
		}
	}
	for _, s := range sections(page) {
		if s.Title != "Terrains" {
			continue
		}
		for _, row := range wikitext.Table(s.Body) {
			if len(row) >= 3 {
				if id, ok := nowelCountRow[strings.TrimSpace(row[1])]; ok && atoi(row[2]) != counts[id] {
					log.Add(topicNowel, "%s : %d cases sur Nowel.wiki, %d sur la transcription", id, atoi(row[2]), counts[id])
				}
			}
		}
	}
	b.Islands = append(b.Islands, is)
	log.Add(topicNowel, "île générée depuis grids/nowel.txt (transcription de Carte_nowel.jpg, cases de bord guess)")

	n, err := nowelData(page, b, log)
	if err != nil {
		return err
	}
	if b.Files == nil {
		b.Files = map[string]any{}
	}
	b.Files["nowel.yaml"] = n
	return nil
}

// nowelGrid reads grids/nowel.txt: 9 rows of 9 terrain ids.
func nowelGrid(known map[string]bool) ([9][9]string, error) {
	var g [9][9]string
	raw, err := gridFiles.ReadFile("grids/nowel.txt")
	if err != nil {
		return g, err
	}
	r := 0
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Fields(line)
		if r >= 9 || len(f) != 9 {
			return g, fmt.Errorf("grids/nowel.txt: line %d: want 9 rows of 9 terrain ids", r+1)
		}
		for c, id := range f {
			if !known[id] {
				return g, fmt.Errorf("grids/nowel.txt: %s: unknown terrain %q", content.CellLabel(r, c), id)
			}
			g[r][c] = id
		}
		r++
	}
	if r != 9 {
		return g, fmt.Errorf("grids/nowel.txt: %d rows, want 9", r)
	}
	return g, nil
}

// nowelAnimals reads the Nowel sheets of Animaux évènement.wiki (Modèle:Ficheanimal evenement); the Grinch is the
// hunt of nowel.yaml, not an animal met by chance.
func nowelAnimals(dir string, log *Log) ([]content.Animal, error) {
	src, err := readPage(dir, "Animaux évènement")
	if err != nil {
		return nil, err
	}
	var out []content.Animal
	for _, t := range wikitext.Templates(src, "Ficheanimal evenement") {
		p := t.Params
		name := strings.TrimSpace(p["nom"])
		if !strings.Contains(p["lieu1"], "Nowel") || name == "Le Grinch" {
			continue
		}
		a := content.Animal{ID: ID(name), Name: name, Image: fileName(name + ".gif"),
			AttackMin: atoi(p["minattaque"]), AttackMax: atoi(p["maxattaque"]),
			LifeMin: atoi(p["minvie"]), LifeMax: atoi(p["maxvie"]), Loot: map[string]int{}, Source: "wiki"}
		for _, m := range lootRe.FindAllStringSubmatch(p["donne"], -1) {
			id := ID(refNames(m[2])[0])
			if id == adventurePoints {
				a.AP += atoi(m[1])
				continue
			}
			a.Loot[id] += atoi(m[1])
		}
		out = append(out, a)
	}
	log.Add(topicNowel, "%d animaux de Nowel (Animaux évènement.wiki), niveau 0", len(out))
	return out, nil
}

// nowelData builds nowel.yaml from Nowel.wiki; the names of the gifts are matched against the extracted items.
func nowelData(page string, b *Bundle, log *Log) (content.Nowel, error) {
	have := map[string]bool{}
	for _, it := range b.Items {
		have[it.ID] = true
	}
	for _, r := range b.Resources {
		have[r.ID] = true
	}
	for _, name := range sortedKeys(b.Files) { // items of plan 4a (events.yaml, haka.yaml): savon, kit de couture...
		for _, it := range worldFileItems(b.Files[name]) {
			have[it.ID] = true
		}
	}
	act := func(id, name, image, kind string, retro, energy int, src string) content.Action {
		return content.Action{ID: id, Name: name, RetroID: retro, RetroIDSource: "guess", Image: image, Kind: kind, Energy: energy, Source: src}
	}
	n := content.Nowel{
		Island: nowelID, ReturnCell: "I9", Tree: "E5", Source: "wiki",
		Flight: act("s_envoler_pour_l_ile_de_nowel", "S'envoler pour l'île de Nowel", "S'envoler_pour_l'île_de_Nowel.png", "nowel_vol", 5010, nowelEnergy, "wiki"),
		// guess: the wiki only says that one flies to Nowel; the way back from the crique I9 is not described
		Return: act("rentrer_de_l_ile_de_nowel", "Rentrer de l'île de Nowel", "Ile_Nowel.png", "nowel_retour", 5011, nowelEnergy, "guess"),
		// guess: no source tells where the fronde à neige came from; it is given on arrival
		Gear: map[string]int{"fronde_a_neige": 1},
	}
	for _, s := range sections(page) {
		switch s.Title {
		case "Arbre de Nowel":
			n.Gifts = nowelGifts(s.Body, have, log)
		case "Les modérateurs":
			for _, line := range strings.Split(s.Body, "\n") {
				if m := nowelModRe.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
					n.Moderators.List = append(n.Moderators.List, content.NowelModerator{Name: m[1], Cell: m[2], RetroID: 5040 + len(n.Moderators.List)})
				}
			}
		case "La chasse au Grinch":
			for _, m := range nowelSlotRe.FindAllStringSubmatch(s.Body, -1) {
				slot := content.NowelSlot{From: atoi(m[1]), Until: atoi(m[2])}
				if slot.Until == 0 {
					slot.Until = 24
				}
				if m[3] != "" {
					slot.Cell = m[3] + m[4]
				}
				n.Grinch.Schedule = append(n.Grinch.Schedule, slot)
			}
		}
	}
	// wiki: « 1 Bonnet de Nowel » after the five; Vêtements.wiki: « touché tous les membres du staff avec des boules de
	// neige »; one snowball per throw is a guess
	n.Moderators.Action = act("lancer_une_boule_de_neige", "Lancer une boule de neige à %s", "Boule_de_neige.gif", "nowel_moderateur", 0, 0, "guess")
	n.Moderators.Consumes = map[string]int{"boule_de_neige": 1}
	n.Moderators.Reward = map[string]int{"bonnet_de_nowel": 1}
	n.Moderators.Source = "wiki"
	// wiki: a fronde à neige and at least 5 snowballs, the Grinch gives 1 tête de Grinch; spending the 5 snowballs and
	// the energy are guesses
	n.Grinch.Action = act("chasser_le_grinch", "Chasser le Grinch", "Chasser_le_grinch.gif", "nowel_grinch", 5030, actionEnergy, "wiki")
	n.Grinch.Needs = map[string]int{"fronde_a_neige": 1, "boule_de_neige": 5}
	n.Grinch.Consumes = map[string]int{"boule_de_neige": 5}
	n.Grinch.Gives = map[string]int{"tete_de_grinch": 1}
	n.Grinch.Source = "wiki"
	if len(n.Grinch.Schedule) != 5 || len(n.Moderators.List) != 5 || len(n.Gifts) != 4 {
		return n, fmt.Errorf("Nowel.wiki: %d Grinch slots, %d moderators, %d gifts (want 5, 5, 4)", len(n.Grinch.Schedule), len(n.Moderators.List), len(n.Gifts))
	}
	return n, nil
}

// nowelGifts reads the table of the Arbre de Nowel: action, price, prizes (one per « * » line).
func nowelGifts(body string, have map[string]bool, log *Log) []content.NowelGift {
	var out []content.NowelGift
	var cur *content.NowelGift
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if m := nowelGiftRe.FindStringSubmatch(line); m != nil {
			color := strings.ToLower(m[1])
			image := "Cadeau_" + strings.ToUpper(color[:1]) + color[1:] + ".gif"
			out = append(out, content.NowelGift{Action: content.Action{ID: "prendre_un_cadeau_" + color, Name: "Prendre un cadeau " + color,
				RetroID: 5020 + len(out), RetroIDSource: "guess", Image: image, Kind: "nowel_cadeau", Source: "wiki"}, Source: "wiki"})
			cur = &out[len(out)-1]
			continue
		}
		if cur == nil {
			continue
		}
		if cur.Cost == nil {
			if m := nowelCostRe.FindStringSubmatch(line); m != nil {
				if strings.Contains(line, "Grinch") {
					cur.Cost = map[string]int{"tete_de_grinch": atoi(m[1])}
				} else {
					cur.Cost = map[string]int{"sucre_d_orge": atoi(m[1])}
				}
			}
			continue
		}
		if !strings.HasPrefix(line, "*") {
			continue
		}
		qty, name := 1, strings.TrimSpace(strings.TrimPrefix(line, "*"))
		if m := nowelQtyRe.FindStringSubmatch(line); m != nil {
			links := nowelLinkRe.FindAllString(m[2], -1)
			qty, name = atoi(m[1]), refNames(links[0])[len(refNames(links[0]))-1]
		}
		id := ID(name)
		if !have[id] {
			log.Add(topicNowel, "%s : lot %q ignoré (objet non extrait)", cur.Action.ID, name)
			continue
		}
		cur.Prizes = append(cur.Prizes, map[string]int{id: qty})
	}
	return out
}
