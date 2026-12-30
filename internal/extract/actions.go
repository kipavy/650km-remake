package extract

import (
	"fmt"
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
	out = append(out, searchActions...)
	out = applyRetro(out, log)
	for i, act := range out {
		if act.Kind == "search" {
			out[i].Finds, out[i].Tool = finds(act.ID, res)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	if err := setRetroIDs(out); err != nil {
		return nil, err
	}
	return out, nil
}

// searchActions are the plant, clay and crystal searches of Actions.wiki (« Quantité : Normale », « Nécessite »); Cueillir
// des plantes is listed to the owner of a livre d'herbologie only (guess: the retro never showed it to a player of level
// 12 without one). Their message without a find is a guess, the one of the crash site.
var searchActions = []content.Action{
	{ID: "ramassage_de_bois", Name: "Ramassage de bois", Image: "Castor_aux_longues_dents.gif", Kind: "gather", Energy: 2, Yields: "bois", Quantity: "normal", Min: 25, Max: 50, Source: "wiki"},
	// forum:45440, chariot vide: « -60 énergie » each.
	{ID: "charger_le_chariot", Name: "Charger le chariot de TOUT votre campement", Image: "Chariot_vide.gif", Kind: "cart_load", Energy: 60, CampOnly: true,
		Requires: "chariot_vide", Source: "forum"},
	{ID: "vider_le_chariot", Name: "Vider le chariot et installer TOUT votre campement", Image: "Installer_son_campement.gif", Kind: "cart_unload", Energy: 60, Source: "forum"},
	// forum:47769: both wrecks; Items are the « plus exceptionnel » treasures.
	{ID: "ouvrir_le_coffre", Name: "Ouvrir le coffre", Image: "Coffre.gif", Kind: "chest", Energy: actionEnergy, Requires: "cle_magique",
		Items: []string{"casque_de_legionnaire", "plastron_de_legionnaire", "ceinturon_de_legionnaire", "poignet_de_force_droit_de_legionnaire",
			"poignet_de_force_gauche_de_legionnaire", "sandales_de_legionnaire", "glaive_de_legionnaire", "bouclier_de_legionnaire",
			"capuche_en_peau_d_ours_blanc", "veste_en_peau_d_ours_blanc", "pantalon_en_peau_d_ours_blanc", "bottes_en_peau_d_ours_blanc",
			"griffe_gauche_d_ours_blanc", "griffe_droite_d_ours_blanc", "hache_de_ceremonie", "epee_magnetique"}, Source: "forum"},
	// The camp fire (Campement.wiki, forum:41550), without energy (guess: neither gives one).
	{ID: "allumer_un_feu_de_camp", Name: "Allumer un feu de camp (-30 bois)", Image: "Allumer_un_feu_de_camp.gif", Kind: "fire", CampOnly: true,
		Costs: map[string]int{"bois": 30}, Source: "wiki"},
	{ID: "entretenir_le_feu_de_camp", Name: "Entretenir le feu de camp (-10 bois)", Image: "Feu_allumer.gif", Kind: "fire_feed", CampOnly: true,
		Costs: map[string]int{"bois": 10}, Source: "wiki"},
	// The daily gifts of the camp elements (Équipement du campement.wiki); the bassin needs an épuisette (forum:41550).
	{ID: "pecher_des_poissons_d_elevage", Name: "Pêcher des poissons d'élevage", Image: "Attraper_des_poissons.gif", Kind: "gather", CampOnly: true, OncePerDay: true,
		Yields: "poisson", Quantity: "normal", Requires: "bassin_de_pisciculture", Tool: "epuisette", Source: "wiki"},
	{ID: "recolter_des_graines_de_guarana", Name: "Récolter des graines de guarana", Image: "Graines_de_guarana.gif", Kind: "camp_harvest", CampOnly: true, OncePerDay: true,
		Yields: "graines_de_guarana", Min: 2, Max: 2, Requires: "arbuste_a_guarana", Source: "wiki"},
	{ID: "chasse_avec_le_petit_dino", Name: "Chasse avec le petit dino", Image: "Chasse_avec_le_petit_dino.gif", Kind: "camp_harvest", CampOnly: true, OncePerDay: true,
		Yields: "viande", Min: 20, Max: 150, Requires: "petit_dino", Fail: 0.05, FailMessage: "Votre petit dino s'est enfui : il ne reviendra plus.", Source: "wiki"},
	{ID: "cueillir_des_plantes", Name: "Cueillir des plantes", Image: "Cueillir_des_plantes.gif", Kind: "search", Energy: actionEnergy,
		Items: []string{"livre_d_herbologie_1", "livre_d_herbologie_2", "livre_d_herbologie_3", "livre_d_herbologie_4"}, Message: "Vous n'avez rien trouvé", Source: "wiki"},
	{ID: "chercher_de_l_argile", Name: "Chercher de l'argile", Image: "Chercher_de_l'argile.gif", Kind: "search", Energy: actionEnergy,
		Requires: "tamis", Message: "Vous n'avez rien trouvé", Source: "wiki"},
	{ID: "plonger_admirer_les_coraux", Name: "Plonger admirer les coraux", Image: "Plonger_admirer_les_coraux.gif", Kind: "search", Energy: actionEnergy,
		Message: "Vous n'avez rien trouvé", Source: "wiki"},
	{ID: "claquer_du_talon", Name: "Claquer du talon", Image: "Claquer_du_talon.gif", Kind: "search", Energy: actionEnergy,
		Requires: "bottes_a_talons_creux", Message: "Vous n'avez rien trouvé", Source: "wiki"},
}

// finds gives the resources of a search action, by the tool of Ressources minérales.wiki.
func finds(action string, res []content.Resource) (ids []string, tool string) {
	sieved := map[string]string{"argile": "chercher_de_l_argile", "sable_a_vert": "ramasser_du_sable_a_vert", "cristaux_luminescents": "claquer_du_talon"}
	minerals := strings.HasPrefix(action, "chercher_des_mineraux")
	for _, r := range res {
		if len(r.Found) == 0 {
			continue
		}
		own := sieved[r.ID]
		if own == action || (own == "" && (minerals && r.Category == "minerale" || action == "cueillir_des_plantes" && r.Category == "vegetale")) {
			ids = append(ids, r.ID)
		}
	}
	switch {
	case minerals:
		tool = "pioche_de_mineur"
	case action == "ramasser_du_sable_a_vert":
		tool = "tamis"
	}
	return ids, tool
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

// retroID is the id of an action on the retro game and where it comes from. "retro" ids are read in a capture
// (the a#<id> links of #actions-environnement in jouer.html, the icons data/actions/<id>/ of the pages of the
// autonomous player); "guess" ids are ours, stable and >= 1000 (content.Validate checks they are unique).
// New actions take the next free number: never renumber, the ids are part of the URLs (action.html?id=).
type retroID struct {
	ID     int
	Source string
}

var retroIDs = map[string]retroID{
	"attraper_des_poissons":                         {75, "retro"}, // a#75, Source C-5 et F-7 (joueur/pages 2026-11-28 et 29)
	"boire_de_l_eau":                                {1001, "guess"},
	"boire_de_l_eau_d_un_cactus":                    {1002, "guess"},
	"boire_de_l_eau_de_source":                      {34, "retro"}, // a#34, Source
	"boire_de_l_eau_fraiche":                        {33, "retro"}, // a#33, Grotte B-7
	"boire_de_l_eau_salee":                          {63, "retro"}, // a#63 "Boire de l'eau salée", plage et repère des dauphins (joueur/pages 2026-12-01)
	"ceuillir_des_fruits":                           {8, "retro"},  // a#8 "Cueillir des fruits"
	"chasser":                                       {18, "retro"}, // [J]jouer.html a#18 / joueur/pages apres-0ac088b87d
	"chasser_un_animal_marin":                       {1006, "guess"},
	"couper_des_feuilles":                           {1007, "guess"},
	"couper_du_bois":                                {1008, "guess"},
	"creuser_votre_fosse_a_ours":                    {1009, "guess"},
	"excaver_des_pierres":                           {1010, "guess"},
	"excaver_des_silex":                             {1011, "guess"},
	"faire_une_sieste":                              {169, "retro"}, // actions/169 "Faire une sieste dans le hamac", joueur/pages goto-jeu_fabriquer_campement
	"installer_son_campement":                       {1012, "guess"},
	"pecher":                                        {7, "retro"}, // action.html?id=7 « Pêcher », source F-7 (joueur/raw 2026-12-01)
	"poser_un_filet":                                {1014, "guess"},
	"poser_un_piege":                                {1015, "guess"},
	"poser_un_piege_a_loup":                         {1016, "guess"},
	"poser_votre_panier_de_crabes":                  {1017, "guess"},
	"prendre_une_douche":                            {1018, "guess"},
	"ramasser_des_coquillages":                      {5, "retro"}, // a#5, plage et repère des dauphins (joueur/pages 2026-12-01)
	"ramasser_des_crustaces":                        {1020, "guess"},
	"ramasser_des_feuilles":                         {3, "retro"},  // a#3
	"ramasser_des_galets":                           {9, "retro"},  // a#9, plage et repère des dauphins (joueur/pages 2026-12-01)
	"ramasser_des_oeufs":                            {44, "retro"}, // a#44 "Chercher des oeufs dans le nid", Montagne (retroActionNames)
	"ramasser_des_ossements":                        {25, "retro"}, // a#25
	"ramasser_des_pierres":                          {31, "retro"}, // a#31, Colline et Montagne
	"ramasser_des_silex":                            {24, "retro"}, // a#24, Montagne
	"ramasser_du_bois":                              {6, "retro"},  // a#6
	"rechercher_de_la_tole":                         {26, "retro"}, // [J]jouer.html:841 a#26 "Rechercher de la tôle" (ex ramasser_des_toles)
	"rechercher_du_tissu":                           {27, "retro"}, // [J]jouer.html:841 a#27 "Rechercher du tissu" (ex ramasser_du_tissu)
	"chercher_des_survivants":                       {19, "retro"}, // [J]jouer.html:841 a#19 "Chercher des survivants", site de crash
	"rechercher_un_objet_civilise":                  {28, "retro"}, // [J]jouer.html:847 a#28 "Rechercher un objet civilisé", site de crash
	"rechercher_du_vieux_tissu_pirate":              {15, "retro"}, // a#15, Epave pirate I-3
	"recolter_des_champignons":                      {32, "retro"}, // a#32, Colline
	"recolter_son_champ":                            {1027, "guess"},
	"recueillir_des_racines":                        {17, "retro"}, // a#17, Colline, Lisière, Plaine
	"recuperer_des_bouts_de_bateau":                 {16, "retro"}, // a#16, Vieille épave A-2 et Epave pirate I-3
	"recuperer_des_pierres_des_fondations":          {20, "retro"}, // a#20, Marae huna D-8
	"relever_un_filet":                              {1031, "guess"},
	"relever_un_piege":                              {1032, "guess"},
	"relever_un_piege_a_loup":                       {1033, "guess"},
	"se_baigner_en_eau_vive":                        {72, "retro"}, // a#72, Grotte et Source
	"se_deplacer":                                   {1035, "guess"},
	"se_laver":                                      {12, "retro"}, // a#12 "Se baigner" (retroActionNames), plage et repère des dauphins (joueur/pages 2026-12-01)
	"verifier_le_contenu_de_votre_fosse_a_ours":     {1037, "guess"},
	"verifier_le_contenu_de_votre_panier_de_crabes": {1038, "guess"},
	// retroTerrainExtras (retro.go), joueur/pages 2026-11-28 to 2026-12-01
	"allumer_une_torche":              {65, "retro"},   // a#65, site de crash B-3 et H-6
	"chercher_des_mineraux":           {1250, "retro"}, // a#1250, Montagne A-7, A-8, B-8
	"chercher_des_mineraux_colline":   {1251, "retro"}, // a#1251, Colline B-6, C-6, C-7, C-8
	"chercher_des_mineraux_source":    {1252, "retro"}, // a#1252, Source C-5, F-7
	"plonger_dans_le_lac_souterrain":  {35, "retro"},   // a#35, Grotte B-7
	"ramasser_du_sable_a_vert":        {1256, "retro"}, // a#1256, Source C-5, F-7
	"rechercher_du_tissu_corsair":     {76, "retro"},   // a#76, Vieille épave A-2
	"fouiller_les_lieux":              {21, "retro"},   // a#21, Ruine (Marae huna D-8)
	"cueillir_des_plantes":            {1039, "guess"},
	"chercher_de_l_argile":            {1040, "guess"},
	"charger_le_chariot":              {1047, "guess"},
	"vider_le_chariot":                {1048, "guess"},
	"ouvrir_le_coffre":                {1049, "guess"},
	"ramassage_de_bois":               {1050, "guess"},
	"allumer_un_feu_de_camp":          {1042, "guess"},
	"entretenir_le_feu_de_camp":       {1043, "guess"},
	"pecher_des_poissons_d_elevage":   {1044, "guess"},
	"recolter_des_graines_de_guarana": {1045, "guess"},
	"chasse_avec_le_petit_dino":       {1046, "guess"},
	"plonger_admirer_les_coraux":      {1051, "guess"},
	"claquer_du_talon":                {1041, "guess"},
}

// setRetroIDs gives each action its id from retroIDs. There is no automatic numbering: an action missing from the
// table fails the extraction, so that its id is chosen (and written there) on purpose.
func setRetroIDs(out []content.Action) error {
	for i, a := range out {
		r, ok := retroIDs[a.ID]
		if !ok {
			return fmt.Errorf("extract: action %q has no retro id: add it to retroIDs in internal/extract/actions.go (read in a capture, or a guess >= 1000 not used yet)", a.ID)
		}
		out[i].RetroID, out[i].RetroIDSource = r.ID, r.Source
	}
	return nil
}
