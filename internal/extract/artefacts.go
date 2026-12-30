package extract

import (
	"maps"

	"km650/internal/content"
)

// helpArtefact is one sheet of « [Aide] Les Artefacts » (Le Vieux Sage, 28/10/2008, forum:45440): text, effect and rarity.
// The wiki rows of these artefacts have effects the parser does not read (points of an aptitude, contents, repairs).
type helpArtefact struct {
	name, image, sub, desc string
	use                    content.ItemUse
}

const (
	hours3 = 3
	days2  = 2 * hoursPerDay
	days3  = 3 * hoursPerDay
	days5  = 5 * hoursPerDay
)

func boost(hours int, apt string, points int) content.ItemUse {
	return content.ItemUse{Boost: map[string]int{apt: points}, DurationHours: hours}
}

func box(give map[string]int) content.ItemUse { return content.ItemUse{Give: give} }

func gatherBonus(hours int, bonus float64, resources ...string) content.ItemUse {
	g := map[string]float64{}
	for _, r := range resources {
		g[r] = bonus
	}
	return content.ItemUse{Gather: g, DurationHours: hours}
}

// commonPlants are the plants of the sac de plantes (wiki: +5 of each).
var commonPlants = []string{"agripaume", "bourrache", "cynorrhodon", "eucalyptus", "euphraise", "houx", "joubarbe", "laiteron",
	"lierre_terrestre", "millepertuis", "myrte", "quintefeuille", "serpolet"}

func helpArtefacts() map[string]helpArtefact {
	plants := map[string]int{}
	for _, p := range commonPlants {
		plants[p] = 5
	}
	soap := content.ItemUse{VitalAction: map[content.Vital]int{content.Hygiene: 30}, DurationHours: days3} // the wiki says 4 days
	stick := content.ItemUse{VitalAction: map[content.Vital]int{content.Soif: 10}, DurationHours: days3}
	pharmacy := content.ItemUse{Night: map[content.Vital]int{content.Sante: 30}, DurationHours: days5}
	return map[string]helpArtefact{
		"kit_de_couture":    {"Kit de couture", "Kit_de_couture.gif", "amelioration", "Un kit de couture complet.", content.ItemUse{RepairClothes: 30}},
		"fil_et_aiguille":   {"Fil et aiguille", "Fil_et_aiguille.gif", "amelioration", "Une simple bobine de fil avec une belle aiguille en métal.", content.ItemUse{RepairClothes: 10}},
		"pierre_d_affutage": {"Pierre d'affûtage", "Pierre_d'affûtage.gif", "amelioration", "Une pierre d’affûtage qui redonne de la solidité aux armes.", content.ItemUse{RepairWeapon: 10}},

		"boite_de_pansements":   {"Boîte de pansements", "Boîte_de_pansements.gif", "caracteristique", "Une petite boîte contenant 5 pansements.", box(map[string]int{"pansement": 5})},
		"boite_de_the":          {"Boîte de thé", "Boîte_de_thé.gif", "caracteristique", "Une jolie boîte contenant 20 sachets de thé.", box(map[string]int{"sachet_de_the": 20})},
		"boite_a_pharmacie":     {"Boîte à pharmacie", "Boîte_à_pharmacie.gif", "caracteristique", "Une boîte renfermant des éléments de soins.", pharmacy},
		"savon_de_marseille":    {"Savon de Marseille", "36364245.gif", "caracteristique", "Un savon jaune et carré sentant très bon.", soap},
		"baton_de_sourcier":     {"Bâton de sourcier", "Baton_de_sourcier.gif", "caracteristique", "Une brindille qui trouve les bons points d'eau.", stick},
		"boite_d_asticots":      {"Boîte d'asticots", "Boîte_d'asticots.gif", "caracteristique", "Une boîte en métal contenant des asticots assez frais.", boost(days3, "peche", 10)},
		"longue_vue":            {"Longue vue", "Longue_vue.gif", "caracteristique", "Une longue vue dont les lentilles sont intactes.", boost(days5, "appel_a_l_aide", 50)},
		"fusee_de_detresse":     {"Fusée de détresse", "Troquer_10_fusées_de_détresse.gif", "caracteristique", "Une fusée de détresse parfaitement conservée.", boost(hours3, "appel_a_l_aide", 20)}, // own icon not archived
		"bidon_d_essence":       {"Bidon d'essence", "Bidon_d'essence.gif", "caracteristique", "Un bidon rempli d’essence.", boost(days3, "maitrise_du_feu", 10)},
		"boite_d_allumettes":    {"Boîte d'allumettes", "Boîte_d'allumettes.gif", "caracteristique", "Une simple boîte d’allumettes.", boost(hours3, "maitrise_du_feu", 5)},
		"crecelle_en_bois":      {"Crécelle en bois", "Crécelle_en_bois.gif", "chasse", "Une crécelle en bois, bien bruyante qui va forcément attirer l'attention.", boost(days3, "chasse", 100)},
		"boussole_electronique": {"Boussole électronique", "Boussole_électronique.gif", "chasse", "Un petit appareil pouvant aider à se repérer.", boost(days3, "chasse", 30)},
		"croquettes_pour_chien": {"Croquettes pour chien", "Croquettes_pour_chien.gif", "chasse", "Des croquettes pour attirer les animaux.", boost(days5, "chasse", 10)},
		"petit_appeau":          {"Petit appeau", "Petit_appeau.gif", "chasse", "Un petit sifflet qui imite les cris d'animaux.", boost(days2, "chasse", 5)}, // the wiki says 3 days
		"loupe":                 {"Loupe", "Loupe.gif", "recherche", "L'ustensile utile du parfait détective.", boost(days5, "recherche", 30)},

		"grosse_branche":      {"Grosse branche", "Grosse_branche.gif", "ressource", "Une grosse branche d'arbre.", box(map[string]int{"bois": 50})},
		"armoire_normande":    {"Armoire normande", "Armoire_normande.gif", "ressource", "Une armoire massive en bois.", box(map[string]int{"bois": 500})},
		"feuille_de_bananier": {"Feuille de bananier", "Feuille_de_bananier.gif", "ressource", "Une grande feuille de bananier.", box(map[string]int{"feuille": 50})},
		"ramette_de_papier":   {"Ramette de papier", "Ramette_de_papier.gif", "ressource", "Un stock important de feuilles blanches.", box(map[string]int{"feuille": 500})},
		"fruits_exotiques":    {"Fruits exotiques", "Fruits_exotiques.gif", "ressource", "De gros fruits exotiques.", box(map[string]int{"fruits_et_legumes": 50})},
		"squelette_d_animal":  {"Squelette d'animal", "Squelette_d'animal.gif", "ressource", "Le squelette plus ou moins entier d'un animal.", box(map[string]int{"os": 250})},
		"statue_grecque":      {"Statue grecque", "Statue_grecque.gif", "ressource", "Une statue en pierre de taille humaine.", box(map[string]int{"pierre": 500})},
		"vieille_couverture":  {"Vieille couverture", "Vieille_couverture.gif", "ressource", "Une vieille couverture qui gratte.", box(map[string]int{"tissu": 200})}, // wiki, later than the 100 of the help
		"sac_de_plantes":      {"Sac de plantes", "Sac_de_plantes.gif", "ressource", "Un sac rempli de plantes différentes.", box(plants)},
		// Artefacts spéciaux.wiki
		"chariot_vide":                   {"Chariot vide", "Chariot_vide.gif", "speciaux", "Un chariot vide, bien solide, profilé pour le charger à mort !", content.ItemUse{}},
		"cle_magique":                    {"Clé magique", "Clé_magique.gif", "speciaux", "Une clé étrange... Elle doit servir à ouvrir quelque chose, quelque chose de précieux...", content.ItemUse{}},
		"cube_philosophal":               {"Cube philosophal", "Cube_philosophal.gif", "speciaux", "Ce cube étrange vous permet de transformer 5 unités d'opale, quartz et lapis-lazuli en 5 cristaux luminescents !", content.ItemUse{}},
		"trefle_a_quatre_feuilles":       {"Trèfle à quatre feuilles", "Trèfle_à_quatre_feuilles.gif", "speciaux", "Réduit la quantité d'objets nécessaires pour votre objectif en cours de 15% !", content.ItemUse{Clover: true}},
		"compteur_kilometrique_portatif": {"Compteur kilométrique portatif", "Compteur_kilométrique_portatif.gif", "speciaux", "Ce compteur kilométrique portatif optimise vos déplacements ! Ils ne coûtent qu'1% d'énergie.", content.ItemUse{MoveEnergy: 1, DurationHours: days3}},
		// season gifts (Artefacts de caractéristiques.wiki, Artefacts de ressource.wiki)
		"cadeau_de_la_saint_valentin": {"Cadeau de la Saint Valentin", "Cadeau_de_la_saint_vcalentin.gif", "caracteristique", "Ce cadeau de la St Valentin donne 10 points d'énergie, 1 point de faim et soif et 2 points d'hygiène par heure durant 4 heures !",
			content.ItemUse{Hourly: map[content.Vital]int{content.Energie: 10, content.Faim: 1, content.Soif: 1, content.Hygiene: 2}, DurationHours: 4}},
		"castor_aux_longues_dents": {"Castor aux longues dents", "Castor_aux_longues_dents.gif", "ressource", "Ce castor vous permet de récupérer entre 25 et 50 unités de bois, grâce à une action spéciale qui ne coûte que 2% d'énergie.",
			content.ItemUse{Action: "ramassage_de_bois", DurationHours: hoursPerDay}},
		"souvenir_du_printemps": {"Souvenir du printemps", "Souvenir_du_printemps.gif", "ressource", "A utiliser pour se souvenir du bon vieux printemps.",
			content.ItemUse{GatherAll: 2, DurationHours: 2}}, // « multipliées par 3 pendant 2 heures » (forum:47981) ; the wiki says +300 %
		"hirondelle_blessee": {"Hirondelle blessée", "93159142.gif", questCategory, "Une hirondelle trouvée dans la grotte, il semblerait qu'il y ait un mot attaché à sa patte.", content.ItemUse{}},
		"nid_douillet":       {"Nid douillet", "34907167.gif", questCategory, "Un joli nid pour accueillir et protéger votre hirondelle.", content.ItemUse{}},
		"nid_d_hirondelle":   {"Nid d'hirondelle", "34907167.gif", questCategory, "Un nid vide laissé par l'hirondelle que vous avez protégé lors de l'évènement du printemps.", content.ItemUse{}},
		"poisson_d_avril": {"Poisson d'avril", "Poisson_d'avril.gif", "ressource", "Une grosse roche brillante en forme de poisson, elle semble contenir quelque chose...",
			content.ItemUse{GiveOne: map[string]int{"citrine": 100, "corindon": 100, "cuivre": 100, "fer": 100, "gres": 100, "houille": 100, "lapis_lazuli": 100, "magnetite": 100,
				"obsidienne": 100, "opale": 100, "plomb": 100, "quartz": 100, "zinc": 100, "argile": 100, "sable_a_vert": 100}}},
		"haka_menu_1": {"Haka menu 1", "74240676.gif", "caracteristique", "Un menu très nutritionnel échangé avec Haka contre quelques boîtes d'asticots.",
			content.ItemUse{Give: map[string]int{"haka_burger": 1, "haka_soda": 1, "haka_frites": 1}, // « avec surprise […] ou bien encore des PA » (100: guess)
				GiveOne: map[string]int{"bonnet_de_l_elu": 1, "slip_d_angelstar": 1, "sarbacane_etrange": 1}, GiveOneAP: 100}},
		"haka_burger": {"Haka burger", "Haka_burger.gif", "caracteristique", "Les sandwichs préparés par Haka sont toujours un succès.", content.ItemUse{Vital: map[content.Vital]int{content.Energie: 50}}},
		"haka_soda":   {"Haka soda", "Haka_soda.gif", "caracteristique", "Une boisson préparée par Haka.", content.ItemUse{Vital: map[content.Vital]int{content.Soif: 50}}},
		"haka_frites": {"Haka frites", "Haka_frites.gif", "caracteristique", "Des frites préparées par Haka.", content.ItemUse{Vital: map[content.Vital]int{content.Faim: 50}}},
		"secateur":    {"Sécateur", "Sécateur.gif", "ressource", "Ce sécateur vous permet de récupérer plus de plantes.", content.ItemUse{}}, // gather filled with every plant
	}
}

// rarities of the « Trouvable [commun] » … of the help; the artefacts « dans les ruines », of the quests, of Haka and of the
// events have none.
var rarities = map[string][]string{
	content.Commun: {"lingette_parfumee", "boite_d_asticots", "ciseaux_a_tole", "casse_noisette"},
	content.PeuCommun: {"pansement", "barre_de_cereales", "bouteille_de_the_glace", "bidon_d_essence", "petit_appeau", "balai_brosse",
		"machette_epaisse", "machette_a_bois", "marteau", "masse", "poste_a_soudure", "scalpel"},
	content.Rare: {"baril_de_vin", "boite_de_pansements", "boite_a_pharmacie", "fusee_de_detresse", "boite_d_allumettes", "croquettes_pour_chien",
		"hache_de_bucheron", "balai_a_pelouse", "petite_scie_a_bois", "pioche_de_mineur", "marteau_pointe", "maillet_en_fonte", "rateau_de_plage", "sachet_de_riz"},
	content.Precieux: {"fil_et_aiguille", "pierre_d_affutage", "boussole_electronique", "ramette_de_papier", "armoire_normande", "statue_grecque",
		"squelette_d_animal", "tube_d_aspirine", "sirop", "vaccin"},
}

// resourceArtefacts are listed by the retro under « Artefacts de ressources » (captures of 2026-12-30: marteau, machette
// épaisse, hache de bûcheron, râteau de plage) and by the help, not among the bidouilles as on the wiki.
var resourceArtefacts = []string{"marteau", "machette_epaisse", "machette_a_bois", "hache_de_bucheron", "pioche_de_mineur",
	"petite_scie_a_bois", "masse", "rateau_de_plage"}

// addHelpArtefacts adds the artefacts of the help to items, except those that are already there.
func addHelpArtefacts(items map[string]content.Item, res []content.Resource) {
	for id, a := range helpArtefacts() {
		if _, dup := items[id]; dup {
			continue
		}
		u := a.use
		if id == "secateur" {
			var plants []string
			for _, r := range res {
				if r.Category == "vegetale" {
					plants = append(plants, r.ID)
				}
			}
			u = gatherBonus(days3, 0.25, plants...)
		}
		it := content.Item{ID: id, Name: a.name, Image: a.image, Category: artefact, Subcategory: a.sub, Description: a.desc, Use: &u, Source: "forum"}
		if id == "chariot_vide" || id == "cle_magique" || id == "cube_philosophal" { // owned, not used by themselves
			it.Use = nil
		}
		if a.sub == questCategory {
			it.Category, it.Subcategory, it.Use = questCategory, "", nil
		}
		items[id] = it
	}
}

// finishArtefacts sets the rarities, the retro section of the resource artefacts and the descriptions seen on the retro.
func finishArtefacts(items map[string]content.Item) {
	set := func(id string, f func(*content.Item)) {
		if it, ok := items[id]; ok {
			f(&it)
			items[id] = it
		}
	}
	for r, ids := range rarities {
		for _, id := range ids {
			set(id, func(it *content.Item) { it.Rarity = r })
		}
	}
	for _, id := range resourceArtefacts {
		set(id, func(it *content.Item) { it.Category, it.Subcategory = artefact, "ressource" })
	}
	for _, id := range []string{"hache_de_bucheron", "pioche_de_mineur"} { // wiki: « Durée: 10 jours »
		set(id, func(it *content.Item) { it.ToolDays = 10 })
	}
	// « plaque en tôle » and its own icon: retro (news of 2026-12, fabrication.html of 2026-12-30)
	set("plaque_de_tole", func(it *content.Item) { it.Name, it.Image = "Plaque en tôle", "Plaque_en_tôle.gif" })
	for id, u := range map[string]content.ItemUse{ // forum:22701 and 45440; the wiki says +500 % for the second, its text « 5 fois plus »
		"gratte_algues":         gatherBonus(days3, 1, "algues_gluantes"),
		"gratte_algues_parfait": gatherBonus(30*24, 4, "algues_gluantes"),
		"filet_a_papillons":     gatherBonus(12, 4, "papillons_blancs"), // « jusqu'à 500 papillons par action pendant 12 heures »
	} {
		set(id, func(it *content.Item) { it.Category, it.Subcategory, it.Use = artefact, "ressource", &u })
	}
	for id := range maps.Keys(artefactTexts) {
		set(id, func(it *content.Item) { it.Description = artefactTexts[id] })
	}
}

// artefactTexts are the descriptions of the artefacts of the wiki pages (forum:45440, the same as the retro's captures).
var artefactTexts = map[string]string{
	"filet_a_papillons":     "Un filet aux mailles très serrées très utile pour attraper ces petites bêtes avec des ailes.",
	"grand_sac_a_papillons": "Un sac en toile amélioré pour attraper des papillons pour le mariage d'Hina, la fille d'Haka.",
	"papillons_blancs":      "De beaux papillons, Haka sera content.",
	"gratte_algues":         "Cet objet étrange vous permet de récupérer 2 fois plus d'algues gluantes.",
	"gratte_algues_parfait": "Une fois équipé de cet objet, vous ramassez 5 fois plus d'algues à chaque action !",
	"sac_a_papillons":       "Un petit sac pouvant contenir 1000 papillons.",
	"sac_a_papillons_plein": "Le sac est à présent rempli de nombreux papillons blancs.",
	"pansement":             "Le remède idéal pour les petits bobos.", "barre_de_cereales": "Une simple barre de céréales.",
	"bouteille_de_the_glace": "Une boisson désaltérante.", "lingette_parfumee": "Des lingettes aux senteurs des îles.",
	"sachet_de_riz": "Des féculents pour un effet rapide.", "sirop": "Un flacon qui apaise la gorge et les bronches.",
	"vaccin": "Une seringue dans un emballage stérile.", "baril_de_vin": "Un vieux baril en bois rempli de bon vin.",
	"rasoir_jetable": "Un rasoir jetable Kic en plastique orange.", "graines_de_guarana": "Des petites graines bourrées d'énergie.",
	"marteau": "Un marteau abandonné sur l'île.", "ciseaux_a_tole": "Des ciseaux capables de couper le métal.",
	"scalpel": "Un scalpel en inox extrêmement tranchant.", "machette_epaisse": "Une machette avec une lame très large.",
	"machette_a_bois": "Une machette digne d'un aventurier.", "rateau_de_plage": "Un râteau pour les grands enfants.",
	"hache_de_bucheron": "L'outil indispensable d'un bon bûcheron. (à utiliser uniquement une fois la compétence Bûcheronnage débloquée).",
	"pioche_de_mineur":  "L'outil indispensable d'un bon mineur. (à utiliser uniquement une fois la compétence Excavation débloquée).",
	"casse_noisette":    "Un outil permettant de broyer de petits objets.", "balai_brosse": "Une brosse en parfait état accrochée au bout d'un manche en bois.",
	"balai_a_pelouse": "Un balai dont le manche est en bon état.", "petite_scie_a_bois": "Une petite scie à bois à peine rouillée.",
	"marteau_pointe": "Un marteau et une pointe en acier.", "masse": "Un outil pratique pour récupérer du silex.",
	"maillet_en_fonte": "Un maillet assez lourd pour briser les silex.",
	"poste_a_soudure":  "Très utile pour débarrasser un avion de son fuselage en un rien de temps.",
	"scie_a_metaux":    "Excellent outil pour découper des métaux en tout genre.", "panier_en_osier": "Un petit panier en osier tressé.",
	"escabeau": "Pour atteindre les branches hautes.", "couteau_belge": "Un couteau au design pop-art.", "godet_de_fortune": "Un gros godet rudimentaire.",
}

// handRecipes are read by hand, without a book: the bag of the Quête des papillons (its page) and the gratte-algues
// (Objets de quête.wiki, forum:45440).
var handRecipes = []content.Recipe{
	{Item: "sac_a_papillons", Needs: map[string]int{"ficelle": 10, "tissu": 200}, Count: 1, Source: "wiki"},
	{Item: "gratte_algues", Needs: map[string]int{"bois": 50, "ficelle": 40, "fil_barbele": 1, "petit_filet_de_peche": 1}, Count: 1, Source: "wiki"},
}
