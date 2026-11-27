package extract

import (
	"regexp"
	"sort"
	"strings"

	"km650/internal/content"
	"km650/internal/wikitext"
)

const (
	actionEnergy = 5 // Actions.wiki: "Une action coûte au joueur 5% d'Énergie"
	moveEnergy   = 2
	guessMin     = 5
	guessMax     = 20
)

var (
	fileLinkRe   = regexp.MustCompile(`\[\[(?:Image|Fichier|File):[^\]]*\]\]`)
	templateRe   = regexp.MustCompile(`\{\{[^{}]*\}\}`)
	vitalRangeRe = regexp.MustCompile(`\+(\d+)%\s*à\s*\+(\d+)%`)
	quantities   = map[string]string{"normale": "normal", "haute": "high", "petite": "small", "change": "normal"}
	// actions not modelled yet (fish farm, artefacts, Nowel)
	skippedActions = map[string]string{
		"pecher_des_poissons_d_elevage":   "pêche en bassin de pisciculture non modélisée",
		"ramasser_du_bois_avec_un_castor": "nécessite un artefact (Castor aux longues dents), artefacts non modélisés",
		"manger_de_la_neige":              "action de l'île Nowel, non générée",
	}
)

// Actions extracts the gathering and vital-care actions of Actions.wiki plus
// moving, installing the camp, napping (Campement.wiki) and hunting (Chasse.wiki).
func Actions(dir string) ([]content.Action, error) {
	return actions(dir, nil)
}

func actions(dir string, log *Log) ([]content.Action, error) {
	src, err := readPage(dir, "Actions")
	if err != nil {
		return nil, err
	}
	res, err := resources(dir, nil)
	if err != nil {
		return nil, err
	}
	isResource := map[string]bool{}
	for _, r := range res {
		isResource[r.ID] = true
	}
	out := []content.Action{
		{ID: "se_deplacer", Name: "Se déplacer", Image: "SeDeplacer.jpg", Kind: "move", Energy: moveEnergy, Source: "wiki"},
		{ID: "installer_son_campement", Name: "Installer son campement", Image: "Installer_son_campement.gif", Kind: "camp_install", Energy: 0, Source: "wiki"},
		{ID: "faire_une_sieste", Name: "Faire une sieste", Image: "Faire_une_sieste.gif", Kind: "nap", Energy: 0, CampOnly: true, Requires: "hamac", Source: "wiki"},
		// Chasse.wiki; the marine hunt needs a hast or throwing weapon (checked by the game).
		{ID: "chasser", Name: "Chasser", Image: "Chasser.gif", Kind: "hunt", Energy: actionEnergy, Source: "wiki"},
		{ID: "chasser_un_animal_marin", Name: "Chasser un animal marin", Image: "Chasser_un_animal_marin.gif", Kind: "hunt_marine", Energy: actionEnergy, Source: "wiki"},
	}
	for _, s := range sections(src) {
		switch s.Title {
		case "Ramassage", "Caractéristiques vitales":
		case "Pièges":
			for _, table := range wikitext.Tables(s.Body) {
				out = append(out, trapTable(table, isResource, log)...)
			}
			continue
		default:
			continue
		}
		for _, table := range wikitext.Tables(s.Body) {
			out = append(out, actionTable(table, isResource, log)...)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func actionTable(table [][]string, isResource map[string]bool, log *Log) []content.Action {
	if len(table) == 0 || len(table[0]) < 3 {
		return nil
	}
	subject := ID(stem(firstFile(table[0][0])))
	rows := map[string][]string{}
	for _, row := range table {
		if len(row) >= 2 {
			rows[ID(wikitext.PlainText(row[1]))] = row
		}
	}
	head := rows["action"]
	var out []content.Action
	for col := 2; col < len(head); col++ {
		name := wikitext.PlainText(templateRe.ReplaceAllString(head[col], ""))
		if name == "" {
			continue
		}
		a := content.Action{ID: ID(name), Name: name, Image: firstFile(head[col]), Energy: actionEnergy, Source: "wiki"}
		qty := cellAt(rows["quantite"], col)
		req := cellAt(rows["necessite"], col)
		notes := wikitext.PlainText(cellAt(rows["notes"], col))
		if why, skip := skippedActions[a.ID]; skip {
			log.Add("Non modélisé", "action %s ignorée : %s", a.ID, why)
			continue
		}
		switch {
		case subject == "hygiene" || subject == "soif":
			a.Kind, a.Vital = "wash", content.Hygiene
			if subject == "soif" {
				a.Kind, a.Vital = "drink", content.Soif
			}
			if m := vitalRangeRe.FindStringSubmatch(qty); m != nil {
				a.Min, a.Max = atoi(m[1]), atoi(m[2])
			} else if g, ok := drinkGuess[a.ID]; ok {
				a.Min, a.Max, a.Source = g[0], g[1], "guess"
				log.Add("Valeurs devinées", "%s : gain %s %d à %d (guess, recherche « Écarts »), absent du wiki", a.ID, a.Vital, g[0], g[1])
			} else {
				a.Min, a.Max, a.Source = guessMin, guessMax, "guess"
				log.Add("Valeurs devinées", "%s : gain %s %d à %d (guess), absent du wiki", a.ID, a.Vital, guessMin, guessMax)
			}
		case a.ID == fishAction:
			// Rod fishing: success and amount are drawn by the game (research §3, guess).
			a.Kind, a.Yields, a.Source = "fish", subject, "guess"
			log.Add("Valeurs devinées", "%s : réussite et quantité de pêche tirées par le jeu (guess, recherche §3)", a.ID)
			for _, ref := range fileLinkRe.FindAllString(req, -1) {
				a.Items = append(a.Items, ID(refNames(ref)[0]))
			}
			out = append(out, a)
			continue
		case isResource[subject]:
			a.Kind, a.Yields = "gather", subject
			q := ID(wikitext.PlainText(qty))
			a.Quantity = quantities[q]
			switch q {
			case "change":
				a.Source = "guess"
				log.Add("Valeurs devinées", "%s : quantité « Change » notée normal (guess)", a.ID)
			}
		default:
			log.Add("Non modélisé", "action %s ignorée : produit %s (artefacts, plantes et minéraux aléatoires non modélisés)", a.ID, subject)
			continue
		}
		if alts := fileLinkRe.FindAllString(req, -1); len(alts) > 0 {
			a.Requires = ID(refNames(alts[0])[0])
			if len(alts) > 1 {
				log.Add("Actions", "%s : %d objets requis au choix sur le wiki, seul %s est gardé", a.ID, len(alts), a.Requires)
			}
		}
		if strings.Contains(notes, "Campement uniquement") {
			a.CampOnly = true
		}
		if a.ID == "recolter_son_champ" {
			a.CampOnly, a.Source = true, "guess"
			log.Add("Valeurs devinées", "recolter_son_champ : camp_only déduit du jardin requis (guess)")
		}
		if why, ok := noDisease[a.ID]; ok {
			log.Add("Corrections", "%s : pas de risque de maladie malgré la note du wiki — %s", a.ID, why)
		} else if strings.Contains(notes, "Risque de maladie") || extraDisease[a.ID] != "" {
			a.Disease, a.Source = diseaseChance, "guess"
			log.Add("Valeurs devinées", "%s : risque de maladie de base %v (guess, recherche §4)", a.ID, diseaseChance)
		}
		if campDaily[a.ID] {
			// Camp actions are free (Actions.wiki, Campement.wiki, forum:46409).
			a.OncePerDay, a.Energy = true, 0
			if a.Vital != "" {
				a.GainPerLevel = campGainPerLevel
			}
		}
		out = append(out, a)
	}
	return out
}

// drinkGuess differentiates the terrain drinks the wiki gives no amount for:
// the spring quenches "beaucoup plus que partout ailleurs" (forum:10888) and sea
// water less (forum:46409). Amounts are a guess.
var drinkGuess = map[string][2]int{
	"boire_de_l_eau_salee":     {2, 8},
	"boire_de_l_eau_fraiche":   {5, 15},
	"boire_de_l_eau_de_source": {10, 30},
}

// diseaseChance is the base chance of catching a disease on a risky action
// (guess, docs/research/2026-11-27-mecaniques.md §4).
const diseaseChance = 0.05

// fishAction is the rod fishing action (canne, lancé, harpon, lance étrange).
const fishAction = "pecher"

// campGainPerLevel: each level of a camp shower or water collector gives +5 %
// (Équipement du campement.wiki, forum:41602).
const campGainPerLevel = 5

// extraDisease lists risky actions that Actions.wiki does not flag.
var extraDisease = map[string]string{
	"recolter_des_champignons": "Maladies.wiki : « Ramasser des champignons » est une des principales causes",
}

// noDisease lists actions flagged risky by Actions.wiki that the research keeps safe.
var noDisease = map[string]string{
	"boire_de_l_eau_salee": "le Grimoire (forum:46409) n'en signale pas, recherche §4 : eau salée 0",
}

// campDaily lists the camp actions usable once per day (forum:41602).
var campDaily = map[string]bool{"boire_de_l_eau": true, "prendre_une_douche": true, "recolter_son_champ": true}

func cellAt(row []string, i int) string {
	if i < len(row) {
		return row[i]
	}
	return ""
}
