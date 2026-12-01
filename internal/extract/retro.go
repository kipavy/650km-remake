package extract

import (
	"regexp"

	"km650/internal/content"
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
}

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
			log.Add("Valeurs devinées", "%s : le renommage s'applique aussi à la vieille épave (guess), observé sur le site de crash seulement", r.ID)
		}
		switch a.ID {
		case "ceuillir_des_fruits":
			a.Name = "Cueillir des fruits" // the wiki misspells it; the id stays
		case "se_deplacer":
			a.Source = "retro" // 2 % (jungle); the other terrains are a guess at 2 %
			log.Add("Valeurs observées (retro)", "se_deplacer : 2 %% d'énergie observé en jungle")
			log.Add("Valeurs devinées", "se_deplacer : 2 %% d'énergie hors jungle (guess)")
		case "se_laver":
			a.Name = retroActionNames[a.ID] // the id stays: players' daily marks and logs keep it
			log.Add("Valeurs observées (retro)", "se_laver : affichée « %s » (wiki : « Se laver »)", a.Name)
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
	return out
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
			if r, ok := retroRenames[a]; ok {
				a = r.ID
			}
			if t.ID != "site_de_crash" && isCrashSearch(a) {
				continue // seen on the crash site only; the wiki's other terrains stay without it, as before
			}
			kept = append(kept, a)
		}
		if acts, ok := retroTerrainActions[t.ID]; ok {
			kept = append(kept, acts...)
			log.Add("Valeurs observées (retro)", "%s : actions %v vues sur le rétro (Terrains.wiki n'en liste aucune)", t.ID, acts)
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
var retroActionNames = map[string]string{"se_laver": "Se baigner"}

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
