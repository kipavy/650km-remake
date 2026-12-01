package extract

import (
	"fmt"
	"regexp"
	"strings"

	"km650/internal/content"
	"km650/internal/wikitext"
)

// Values observed in play on the retro (2026-11-28, docs/research/2026-11-28-capture-ecarts.md, « Relevés en jeu »)
// override the wiki (2009). They are applied here so that regenerating data/ reproduces them.

// retroRanges are the quantities seen per gathering action: [min, max] of the amount found.
var retroRanges = map[string][2]int{
	"ceuillir_des_fruits":   {1, 10},
	"ramasser_des_feuilles": {1, 10},
	"ramasser_du_bois":      {1, 10},
	"ramasser_des_toles":    {2, 10},
	"ramasser_du_tissu":     {1, 6},
	// 27 catches out of 40 at the source F-7 (joueur autonome, 2026-12-01): 11 × 1, 9 × 2, 7 × 3 poissons.
	"attraper_des_poissons": {1, 3},
}

// fishCatchFail is « Attraper des poissons » without a tool: 13 misses out of 40 at the source F-7 (joueur autonome,
// 2026-12-01, a#75), each « Les poissons vous ont esquivé et vous vous plantez la main sur un oursin. <b>Vous perdez 1%
// de santé.</b> ». The rate is the observed one; whether an aptitude lowers it is not known.
const (
	fishCatchFail        = 0.325
	fishCatchFailMessage = "Les poissons vous ont esquivé et vous vous plantez la main sur un oursin."
	fishCatchFailHealth  = 1
)

// retroRenames are the wiki actions the retro names differently (the crash-site searches). The id changes with the
// name; the retro id (26, 27) stays.
var retroRenames = map[string]struct{ ID, Name string }{
	"ramasser_des_toles": {"rechercher_de_la_tole", "Rechercher de la tôle"},
	"ramasser_du_tissu":  {"rechercher_du_tissu", "Rechercher du tissu"},
}

// retroCrashSearches are crash-site actions that exist only on the retro. The messages are observed; what they can
// find is not (guess): they find nothing for now.
var retroCrashSearches = []content.Action{
	{ID: "chercher_des_survivants", Name: "Chercher des survivants", Image: "Chercher_des_survivants.gif",
		Kind: "search", Energy: actionEnergy, Message: "Vous n'avez trouvé aucun survivant", Source: "guess"},
	{ID: "rechercher_un_objet_civilise", Name: "Rechercher un objet civilisé", Image: "Chercher_des_objets_civilisés.gif",
		Kind: "search", Energy: actionEnergy, Message: "Vous n'avez rien trouvé", Source: "guess"},
}

func applyRetro(out []content.Action, log *Log) []content.Action {
	for i, a := range out {
		old := a.ID
		if r, ok := retroRanges[old]; ok {
			a.Min, a.Max, a.Source = r[0], r[1], "retro"
			log.Add("Valeurs observées (retro)", "%s : quantité %d à %d", old, r[0], r[1])
			if old == "ceuillir_des_fruits" {
				log.Add("Valeurs devinées", "ceuillir_des_fruits : minimum 1 deviné (guess), le minimum observé est 4 ; maximum 10 observé")
			}
		}
		if r, ok := retroRenames[old]; ok {
			a.ID, a.Name = r.ID, r.Name
			log.Add("Valeurs observées (retro)", "%s renommée %s (« %s »)", old, r.ID, r.Name)
		}
		switch a.ID {
		case "ceuillir_des_fruits":
			a.Name = "Cueillir des fruits" // the wiki misspells it; the id stays
		case "se_deplacer":
			a.Source = "retro" // 2 % (jungle); the other terrains are a guess at 2 %
			log.Add("Valeurs observées (retro)", "se_deplacer : 2 %% d'énergie observé en jungle")
			log.Add("Valeurs devinées", "se_deplacer : 2 %% d'énergie hors jungle (guess)")
		case "se_laver", "ramasser_des_oeufs":
			wiki := a.Name
			a.Name = retroActionNames[a.ID] // the id stays: players' daily marks and logs keep it
			log.Add("Valeurs observées (retro)", "%s : affichée « %s » (wiki : « %s »)", a.ID, a.Name, wiki)
		case "attraper_des_poissons":
			a.Fail, a.FailMessage, a.FailHealth = fishCatchFail, fishCatchFailMessage, fishCatchFailHealth
			log.Add("Valeurs observées (retro)", "attraper_des_poissons : %d échecs sur 40 (%v), « %s » et %d %% de santé perdu",
				13, fishCatchFail, fishCatchFailMessage, fishCatchFailHealth)
		case "installer_son_campement":
			a.Energy, a.Source = actionEnergy, "retro"
			log.Add("Valeurs observées (retro)", "installer_son_campement : 5 %% d'énergie (le wiki disait 0)")
		}
		out[i] = a
	}
	for _, a := range retroCrashSearches {
		log.Add("Valeurs observées (retro)", "%s : message observé, gains devinés (guess, aucun pour l'instant)", a.ID)
		out = append(out, a)
	}
	for _, a := range retroTerrainExtras {
		log.Add("Valeurs observées (retro)", "%s : « %s » ajoutée, vue sur le rétro (%s)", a.ID, a.Name, retroExtraNotes[a.ID])
		out = append(out, a)
	}
	return out
}

// mineralMessage is the answer of a mineral search without the right livre de minéralogie: « Vous n'avez rien trouvé. Vos
// connaissances ne sont peut être pas suffisantes » (forum:51716 #0, 2009, Marais ; forum:67954 #3, 2010, at the
// Source, without the book; forum:51765 #0 for the sable à vert, « un message me disant que je n'ai sûrement pas assez
// de connaissances »). The energy is spent (forum:51765 #3: « ça fait 250 d'énergie que je dépense sans rien trouver »).
const mineralMessage = "Vous n'avez rien trouvé. Vos connaissances ne sont peut être pas suffisantes"

// retroTerrainExtras are the actions the retro shows that the wiki extraction does not give (Actions.wiki puts them in
// its tables of minerals and artefacts, which are not modelled, or does not have them). Joueur autonome, Shaolan,
// 2026-11-28 to 2026-12-01, levels 1 to 3, without pioche, tamis, livre de minéralogie nor loupe:
//   - Chercher des minéraux: a#1250 Montagne (A-7, A-8, B-8), a#1251 Colline (B-6, C-6, C-7, C-8), a#1252 Source (C-5,
//     F-7): one action per terrain, as on the retro. Ramasser du sable à vert: a#1256, Source. The wiki asks for a
//     pioche de mineur and a tamis (Actions.wiki « Nécessite », Ressources minérales.wiki) and a livre de minéralogie;
//     the retro lists them without. Their answer without the book is mineralMessage; the minerals found with the
//     pioche, the tamis and the books are not modelled (Actions.wiki: « Pour obtenir », per terrain), they find nothing;
//   - Plonger dans le lac souterrain: a#35, Grotte B-7. « Recherche : permet de trouver un artefact » (forum:42408,
//     Le Vieux Sage, 2008, same icon actions/35). The artefacts it finds are not modelled (forum:65108: scalpels,
//     barres de céréales, bouteille d'alcool, poste à soudure in 2 days, « particulièrement radin »): it finds nothing,
//     with the message of the crash-site artefact search (guess);
//   - Allumer une torche (-1 bois, -5 tissu): a#65, Site de crash B-3 and H-6 (4 captures with bois and tissu; absent on
//     the new account of sources/retro/2026-11-28-jeu, 12 tissu and no bois). « Fabrique une torche ► Utilise 1 unité
//     de bois et 5 unités de tissu » (forum:42408). The Torche (Artefacts spéciaux.wiki: feu de camp without bois for
//     5 hours, « Trouvable : Crash ») is given; its use is not modelled;
//   - Rechercher du tissu corsair: a#76, Vieille épave A-2, where the remake had put Rechercher du tissu (guess).
//     « Rechercher du tissu corsaire ► permet de récupérer du tissu (sur la Vieille Epave) » (forum:42408; the retro
//     writes « corsair »). Quantity « Normale », as Rechercher du vieux tissu pirate (Actions.wiki), amount guessed.
//   - Fouiller les lieux: a#21, Ruine (Marae huna D-8, 2026-11-29 and 2026-12-01, without icon file in the archive).
//     « Recherche : permet de trouver un artefact » (forum:42408, same id actions/21). Players of 2006 found « Vous
//     n'avez rien trouvé » or, rarely, arrows (forum:3490 #985-986), sometimes a beast (forum:8173 #293). Artefacts
//     and encounters are not modelled: it finds nothing, with that message. Energy: 5 % (guess, as the other searches
//     of the retro; forum:3490 says 10 % in 2006, before the V2).
var retroTerrainExtras = []content.Action{
	{ID: "chercher_des_mineraux", Name: "Chercher des minéraux", Image: "Chercher_des_mineraux.gif", Kind: "search",
		Energy: actionEnergy, Message: mineralMessage, Source: "forum"},
	{ID: "chercher_des_mineraux_colline", Name: "Chercher des minéraux", Image: "Chercher_des_mineraux.gif", Kind: "search",
		Energy: actionEnergy, Message: mineralMessage, Source: "forum"},
	{ID: "chercher_des_mineraux_source", Name: "Chercher des minéraux", Image: "Chercher_des_mineraux.gif", Kind: "search",
		Energy: actionEnergy, Message: mineralMessage, Source: "forum"},
	{ID: "ramasser_du_sable_a_vert", Name: "Ramasser du sable à vert", Image: "Chercher_du_sable_vert.gif", Kind: "search",
		Energy: actionEnergy, Message: mineralMessage, Source: "forum"},
	{ID: "plonger_dans_le_lac_souterrain", Name: "Plonger dans le lac souterrain", Image: "Plonger_dans_le_lac_souterrain.gif",
		Kind: "search", Energy: actionEnergy, Message: "Vous n'avez rien trouvé", Source: "guess"},
	{ID: "allumer_une_torche", Name: "Allumer une torche (-1 bois, -5 tissu)", Image: "Allumer_une_torche.gif", Kind: "make",
		Energy: actionEnergy, Costs: map[string]int{"bois": 1, "tissu": 5}, Gives: torchItem, Source: "forum"},
	{ID: "rechercher_du_tissu_corsair", Name: "Rechercher du tissu corsair", Kind: "gather", Energy: actionEnergy,
		Yields: "tissu", Quantity: "normal", Source: "guess"},
	{ID: "fouiller_les_lieux", Name: "Fouiller les lieux", Kind: "search", Energy: actionEnergy,
		Message: "Vous n'avez rien trouvé", Source: "forum"},
}

// retroExtraNotes say where each extra action comes from, for the extraction log.
var retroExtraNotes = map[string]string{
	"chercher_des_mineraux":          "a#1250, Montagne ; message forum:51716 ; ailleurs sur Terrains.wiki (cratère, marais, pic du volcan, volcan) a#1250 guess ; minéraux trouvés non modélisés",
	"chercher_des_mineraux_colline":  "a#1251, Colline ; message forum:51716 ; minéraux trouvés non modélisés",
	"chercher_des_mineraux_source":   "a#1252, Source ; message forum:67954 ; minéraux trouvés non modélisés",
	"ramasser_du_sable_a_vert":       "a#1256, Source, « Chercher du sable vert » de Terrains.wiki ; message forum:51765 (paraphrase, texte de forum:51716 guess) ; sable trouvé non modélisé",
	"plonger_dans_le_lac_souterrain": "a#35, Grotte ; recherche d'artefact (forum:42408), artefacts non modélisés, message guess (celui du site de crash) ; grotte humide guess",
	"allumer_une_torche":             "a#65, site de crash ; -1 bois -5 tissu (forum:42408) ; affichée seulement avec 1 bois et 5 tissu (seuil guess) ; message guess ; volcan et pic du volcan (Terrains.wiki) guess",
	"rechercher_du_tissu_corsair":    "a#76, Vieille épave ; tissu (forum:42408), quantité normale guess",
	"fouiller_les_lieux":             "a#21, Ruine (Marae huna D-8) ; recherche d'artefact (forum:42408), « vous n'avez rien trouvé » (forum:3490 #986, 2006) ; artefacts (flèches, forum:3490 #985) et rencontres (forum:8173) non modélisés ; énergie guess (10 % en 2006, forum:3490)",
}

// torchItem is the item made by Allumer une torche: the « Torche » of Artefacts spéciaux.wiki (section « Bonus »).
const torchItem = "torche"

// torchItems reads the Torche of Artefacts spéciaux.wiki (« Bonus »: « Un morceau de bois dont le tissu est enflammé »,
// feu de camp without bois for 5 hours, « Trouvable : Crash »). It is made by Allumer une torche; its use (the feu de
// camp) is not modelled.
func torchItems(dir string, log *Log) ([]content.Item, error) {
	src, err := readPage(dir, idolPage)
	if err != nil {
		return nil, err
	}
	for _, s := range sections(src) {
		if s.Title != "Bonus" {
			continue
		}
		for _, r := range wikitext.Table(s.Body) {
			if len(r) < 2 {
				continue
			}
			m := itemNameRe.FindStringSubmatch(r[1])
			if m == nil || ID(strings.TrimSpace(wikitext.PlainText(m[1]))) != torchItem {
				continue
			}
			name := strings.TrimSpace(wikitext.PlainText(m[1]))
			log.Add("Non modélisé", "%s : objet donné par Allumer une torche ; son effet (feu de camp sans bois, 5 heures) n'est pas modélisé", torchItem)
			return []content.Item{{ID: torchItem, Name: name, Image: firstFile(r[0]), Category: artefact, Subcategory: "speciaux", Source: "wiki"}}, nil
		}
	}
	return nil, fmt.Errorf("extract: no %s in the « Bonus » section of %s", torchItem, idolPage)
}

// retroTerrainRenames replace a Terrains.wiki action id by the retro action, per terrain. The retro gives Chercher des
// minéraux a different a#id per terrain (Colline 1251, Source 1252), shows « Ramasser du sable à vert » where the wiki
// puts « Chercher du sable vert », and Rechercher du tissu corsair on the Vieille épave instead of the crash site's
// Rechercher du tissu. The terrains not listed keep the wiki id (chercher_des_mineraux, a#1250 of the Montagne: guess
// for the cratère, the marais, the pic du volcan and the volcan, never seen).
var retroTerrainRenames = map[string]map[string]string{
	"colline":       {"chercher_des_mineraux": "chercher_des_mineraux_colline"},
	"source":        {"chercher_des_mineraux": "chercher_des_mineraux_source", "chercher_du_sable_vert": "ramasser_du_sable_a_vert"},
	"vieille_epave": {"ramasser_du_tissu": "rechercher_du_tissu_corsair"},
}

// applyRetroTerrains follows the action renames, adds the crash-site searches and gives the retro terrain names.
func applyRetroTerrains(ts []content.Terrain, log *Log) {
	for i, t := range ts {
		if n, ok := retroTerrainNames[t.ID]; ok {
			ts[i].Name, ts[i].Source = n, "retro"
			log.Add("Valeurs observées (retro)", "%s : affiché « %s » (Terrains.wiki : « %s »)", t.ID, n, t.Name)
		}
		var kept []string
		for _, a := range t.Actions {
			if r, ok := retroTerrainRenames[t.ID][a]; ok {
				log.Add("Valeurs observées (retro)", "%s : %s remplacée par %s", t.ID, a, r)
				a = r
			} else if r, ok := retroRenames[a]; ok {
				a = r.ID
			}
			if t.ID != "site_de_crash" && isCrashSearch(a) && !(a == survivorSearch && survivorTerrains[t.ID]) {
				continue // seen on the crash site only; the wiki's other terrains stay without it, as before
			}
			kept = append(kept, a)
		}
		if acts, ok := retroTerrainActions[t.ID]; ok {
			kept = append(kept, acts...)
			log.Add("Valeurs observées (retro)", "%s : actions %v vues sur le rétro (Terrains.wiki n'en liste aucune)", t.ID, acts)
		}
		for _, a := range retroPlaceActions[t.ID] {
			kept = appendUnique(kept, a)
			log.Add("Valeurs observées (retro)", "%s : %s ajoutée (%s)", t.ID, a, retroPlaceNotes[t.ID])
		}
		ts[i].Actions = kept
		if kept == nil {
			ts[i].Actions = []string{}
		}
		if t.ID == "site_de_crash" {
			for _, a := range retroCrashSearches {
				ts[i].Actions = appendUnique(ts[i].Actions, a.ID)
			}
		}
	}
}

// survivorSearch is « Chercher des survivants » (a#19). Besides the crash site, the retro shows it on the ruins
// (joueur autonome, Marae huna D-8, 2026-11-29 and 2026-12-01), as Terrains.wiki does, and Terrains.wiki and the forum
// put it on the statue of the Ancient (forum:70606, 2010: « chercher des survivants, fouiller les lieux et tenter de
// récupérer des pierres de statues »). It finds nobody there either (guess, as on the crash site).
const survivorSearch = "chercher_des_survivants"

var survivorTerrains = map[string]bool{ruinTerrain: true, "statue_de_l_ancien": true}

// retroPlaceActions are actions added to a terrain whose wiki sheet writes them as text (« Autres: »), which the
// extraction does not read: « Fouiller les lieux » (a#21) on the ruins, seen on the retro, and on the statue (Terrains.wiki,
// forum:70606).
var retroPlaceActions = map[string][]string{
	ruinTerrain:          {"fouiller_les_lieux"},
	"statue_de_l_ancien": {"fouiller_les_lieux"},
}

var retroPlaceNotes = map[string]string{
	ruinTerrain:          "a#21, vue sur le rétro, Marae huna D-8",
	"statue_de_l_ancien": "« Autres: » de Terrains.wiki, forum:70606 ; a#21 comme sur les ruines",
}

func isCrashSearch(id string) bool {
	for _, a := range retroCrashSearches {
		if a.ID == id {
			return true
		}
	}
	return false
}

// retroActionNames are the actions the retro names otherwise than the wiki, without changing their id: « Se baigner »
// (a#12) where Terrains.wiki puts « Se laver » on the plage (joueur autonome, 2026-12-01, every plage cell).
// « Chercher des oeufs dans le nid » (a#44) where Actions.wiki and Terrains.wiki put « Ramasser des oeufs » (joueur
// autonome, Montagne A-7, A-8 and B-8, 2026-11-28 to 2026-12-01 ; forum:42408 writes « Chercher des œufs dans le nid »
// with the same icon actions/44 ; the cratère, never seen, is taken to follow).
var retroActionNames = map[string]string{"se_laver": "Se baigner", "ramasser_des_oeufs": "Chercher des oeufs dans le nid"}

// retroTerrainActions are the actions the retro shows on a terrain whose wiki sheet lists none (joueur autonome,
// Shaolan I-9 « Repère des dauphins », 2026-12-01: a#63, a#5, a#9, a#12, then the trips, which are built in). The
// wiki sheet of the crique sauvage only has the trip icons. Other islands' coves are taken to follow Shaolan.
var retroTerrainActions = map[string][]string{
	"crique_sauvage": {"boire_de_l_eau_salee", "ramasser_des_coquillages", "ramasser_des_galets", "se_laver"},
}

// retroTerrainNames are the terrain names the retro shows otherwise than Terrains.wiki (joueur autonome, Shaolan,
// 2026-12-01): « Epave pirate » (I-3) without accent, « Repère des dauphins » (I-9) for the crique sauvage, whose
// id stays (dolphin trips). The forum already calls the cove so (forum:47127 and 46815, « le repère des dauphins sur
// l'ile de Melanah en I5 » ; forum:47213, 2013, the case « Repère des dauphins » on Namoha), while the 2008 capture
// of forum:47127 still reads « Crique sauvage » ; the other islands are taken to follow Shaolan.
var retroTerrainNames = map[string]string{
	"epave_pirate":   "Epave pirate",
	"crique_sauvage": "Repère des dauphins",
}

const ruinTerrain = "ruine"

// retroQuestActions are quest step actions seen on the retro, by quest/step: their name and a#id replace the wiki's and
// the guessed id. « Ramasser ce qui traîne », a#135, on the ruins (joueur autonome, Marae huna D-8, 2026-11-29 and
// 2026-12-01; forum:47320 #0 writes it with the accent and shows the icon actions/135).
var retroQuestActions = map[string]struct {
	RetroID    int
	Name, Note string
}{
	"la_chasse_aux_animaux_dangereux/ramasser": {135, "Ramasser ce qui traîne", "Marae huna D-8, forum:47320"},
}

// ruinNameRe reads the name of the ruins in the cn<Island> field of the Ruine sheet: « D8 (Maraé Huna) ».
var ruinNameRe = regexp.MustCompile(`\(([^)]+)\)`)

// retroRuinNames are the names of the ruins cell as the retro shows them: « Marae huna (D-8) » (joueur autonome,
// 2026-12-01). The other islands show the name of Terrains.wiki as written there (guess: casing and accents unseen).
var retroRuinNames = map[string]string{"shaolan": "Marae huna"}

// retroWater are the cells that the retro refuses to enter on foot (« Vous ne pouvez pas vous déplacer sur l'eau sans
// barque. ») although the wiki puts a land terrain there. Shaolan D4, the Pirogue de Haka: refused from E5 (joueur
// autonome, 2026-12-01). Forum:32875 (2008) says Haka moored on a cell « auparavant accessible uniquement en barque
// [...] depuis accessible à pieds » and the map captions count the pirogue as land: the retro has gone back to water.
// What the cell is on the retro is unseen; it stays the pirogue (guess), reached by barque. The pirogues of the other
// islands stay land (unseen).
var retroWater = map[string][]string{"shaolan": {"D4"}}

// statueTerrain is the terrain of the statues of the Ancients (Réveil des Anciens).
const statueTerrain = "statue_de_l_ancien"

// retroUnder is the terrain the retro shows on the cell of a statue of the Ancients to a player who does not see it
// (without the Journal des Anciens): « Jungle (C-2) » with the jungle actions on Shaolan (joueur autonome, levels 1 to
// 3, 2026-11-28 22:15 and 2026-12-01 11:36; « elle est cachée dans les arbres », forum:57969 #17). The other islands
// are unseen: the most common land terrain around the statue (guess).
var retroUnder = map[string]map[string]string{"shaolan": {"C2": "jungle"}}

// applyUnder fills Island.Under for the statue cells of the island.
func applyUnder(is *content.Island, byID map[string]terrainSheet, log *Log) {
	for r := 0; r < 9; r++ {
		for col := 0; col < 9; col++ {
			label := content.CellLabel(r, col)
			id, ok := is.Special[label]
			if !ok {
				id = is.Grid[r][col]
			}
			if id != statueTerrain {
				continue
			}
			if is.Under == nil {
				is.Under = map[string]content.CellUnder{}
			}
			if t, ok := retroUnder[is.ID][label]; ok {
				is.Under[label] = content.CellUnder{Terrain: t, Source: "retro"}
				log.Add("Valeurs observées (retro)", "%s %s : sans le journal des anciens, la statue est cachée : la case s'affiche %s", is.Name, label, t)
				continue
			}
			t := landAround(is, byID, r, col)
			is.Under[label] = content.CellUnder{Terrain: t, Source: "guess"}
			log.Add("Valeurs devinées", "%s %s : sans le journal des anciens, la case de la statue s'affiche %s (terrain classique le plus présent autour, guess)", is.Name, label, t)
		}
	}
}

// landAround is the classic land terrain most present on the 8 cells around (row, col), the first met on a tie (from
// the north-west, row by row); jungle when there is none.
func landAround(is *content.Island, byID map[string]terrainSheet, row, col int) string {
	count := map[string]int{}
	best := ""
	for r := row - 1; r <= row+1; r++ {
		for c := col - 1; c <= col+1; c++ {
			if r < 0 || r > 8 || c < 0 || c > 8 || (r == row && c == col) {
				continue
			}
			id := is.Grid[r][c]
			if sh, ok := byID[id]; !ok || sh.Kind != classic || sh.Marine {
				continue
			}
			count[id]++
			if best == "" || count[id] > count[best] {
				best = id
			}
		}
	}
	if best == "" {
		return "jungle"
	}
	return best
}

// applyRetroIsland names the ruins cells of the island and marks its water cells. ruinCells is the raw cn<Island>
// value of the Ruine sheet.
func applyRetroIsland(is *content.Island, ruinCells string, log *Log) {
	name, src := "", "guess"
	if m := ruinNameRe.FindStringSubmatch(ruinCells); m != nil {
		name = m[1]
	}
	if n, ok := retroRuinNames[is.ID]; ok {
		name, src = n, "retro"
	}
	if name != "" {
		for r := 0; r < 9; r++ {
			for col := 0; col < 9; col++ {
				label := content.CellLabel(r, col)
				id, ok := is.Special[label]
				if !ok {
					id = is.Grid[r][col]
				}
				if id != ruinTerrain {
					continue
				}
				if is.Names == nil {
					is.Names = map[string]content.CellName{}
				}
				is.Names[label] = content.CellName{Name: name, Source: src}
				if src == "retro" {
					log.Add("Valeurs observées (retro)", "%s %s : la case des ruines s'affiche « %s »", is.Name, label, name)
				} else {
					log.Add("Valeurs devinées", "%s %s : la case des ruines s'affiche « %s », nom de Terrains.wiki (guess : casse et accents du rétro non vus)", is.Name, label, name)
				}
			}
		}
	}
	for _, label := range retroWater[is.ID] {
		is.Water = append(is.Water, label)
		r, col, _ := content.ParseCell(label)
		log.Add("Valeurs observées (retro)", "%s %s : pas d'accès à pied (« Vous ne pouvez pas vous déplacer sur l'eau sans barque. »)", is.Name, label)
		log.Add("Valeurs devinées", "%s %s : la case reste %s, accessible en barque (guess : type de case du rétro non vu)", is.Name, label, is.Grid[r][col])
	}
}
