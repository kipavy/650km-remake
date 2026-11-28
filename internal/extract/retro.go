package extract

import "km650/internal/content"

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

// applyRetroTerrains follows the action renames and adds the crash-site searches.
func applyRetroTerrains(ts []content.Terrain) {
	for i, t := range ts {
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
