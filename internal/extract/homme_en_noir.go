package extract

import "km650/internal/content"

// The man in black behind the porte bleue (Salles des ruines.wiki « Il échange » / « Il parle », forum:45978). He trades
// objects in four categories; on Mokona only, « Demain je parle, mais ce jour j'échange... »: a sac à papillons makes him
// speak, and he asks the riddle of the Quête des papillons.

const (
	manInBlackRoom   = "Salle derrière la porte bleue : l'homme en noir"
	manInBlackSpeaks = "parle"
)

type trade struct {
	name, image string
	give        string // what he takes
	n           int
	gets        []map[string]int // one of them; an empty one is « ou rien »
}

type goods = map[string]int

var manInBlackTrades = []struct {
	id, name, image string
	trades          []trade
}{
	{"air", "Choisir la catégorie Air", "Choisir_la_catégorie_Air.gif", []trade{
		{"Troquer 10 fusées de détresse", "Troquer_10_fusées_de_détresse.gif", "fusee_de_detresse", 10, []goods{{"hamecon": 2}, {"lapis_lazuli": 100}}},
		{"Troquer 10 machettes épaisses", "Troquer_10_machettes_épaisses.gif", "machette_epaisse", 10, []goods{{"quartz": 100}}},
		{"Troquer 10 petits appeaux", "Troquer_10_petits_appeaux.gif", "petit_appeau", 10, []goods{{"hamecon": 3}, {"hamecon_grappin": 2}, {"sable_a_vert": 100}}},
		{"Troquer 10 sachets de riz", "Troquer_10_sachets_de_riz.gif", "sachet_de_riz", 10, []goods{{"hamecon_grappin": 2}, {"obsidienne": 100}}},
		{"Troquer 20 boîtes d'asticots", "Troquer_20_boites_d'asticot.gif", "boite_d_asticots", 20, []goods{{"bois": 300}, {"coquillage": 35}, {"poisson": 30}, {"poisson": 50}, {"tissu": 33}}},
		{"Troquer 20 ciseaux à tôle", "Troquer_20_ciseaux_à_tôle.gif", "ciseaux_a_tole", 20, []goods{{"bois": 20}, {"pierre": 300}, {"tissu": 40}}},
		{"Troquer 20 lingettes parfumées", "Troquer_20_lingettes_parfumées.gif", "lingette_parfumee", 20, []goods{{"fruits_et_legumes": 300}}},
		{"Troquer 20 longues-vues", "Troquer_20_longues-vues.gif", "longue_vue", 20, []goods{{"tole": 300}}},
	}},
	{"eau", "Choisir la catégorie Eau", "Choisir_la_catégorie_Eau.gif", []trade{
		{"Troquer 10 cannes à pêche", "10_cannes_à_pêche.gif", "canne_a_peche", 10, []goods{{"lance_de_peche": 1}, {"tole": 42}}},
		{"Troquer 10 collets", "10_collets.gif", "collet", 10, []goods{{"piege_a_loup": 1}}},
		{"Troquer 10 collets tranchants", "10_collets_tranchants.gif", "collet_tranchant", 10, []goods{{"piege_a_loup_acere": 1}}},
		{"Troquer 10 lances de pêche", "10_lancés_de_pêche.gif", "lance_de_peche", 10, []goods{{"lance_de_peche_etrange": 1}}},
		{"Troquer 100 opales", "100_opales.gif", "opale", 100, []goods{{"boomerang_en_os": 1}, {"pierre": 28}}},
		{"Troquer 100 tissus", "100_tissus.gif", "tissu", 100, []goods{{"cordelette": 1}}},
		{"Troquer 5 coutelas en os", "5_coutelas_en_os.gif", "coutelas_en_os", 5, []goods{{"balai_brosse": 2}, {"marteau": 1}, {"rasoir_jetable": 1}, {}}},
		{"Troquer 50 amidons", "50_amidons.gif", "amidon", 50, []goods{{"hamecon": 2}, {"hamecon": 3}, {"hamecon": 4}, {"pierre_d_affutage": 1}}},
	}},
	{"feu", "Choisir la catégorie Feu", "Choisir_la_catégorie_Feu.gif", []trade{
		{"Troquer 10 arcs de chasse", "60035290.gif", "arc_de_chasse", 10, []goods{{"arc_des_anciens": 1}, {}}},
		{"Troquer 5 arcs rudimentaires", "28993834.gif", "arc_rudimentaire", 5, []goods{{"arc_de_chasse": 1}}},
		{"Troquer 5 frondes", "33037938.gif", "fronde", 5, []goods{{"fronde_de_chasse": 1}, {"os": 31}, {"silex": 32}, {"fruits_et_legumes": 20}}},
		{"Troquer 5 haches doubles rudimentaires", "61338825.gif", "hache_double_rudimentaire", 5, []goods{{"boite_d_asticots": 2}, {"ciseaux_a_tole": 1}, {"hallebarde": 1}}},
		{"Troquer 5 haches rudimentaires", "53169194.gif", "hache_rudimentaire", 5, []goods{{"balai_brosse": 1}, {"hache_double_rudimentaire": 1}, {"hallebarde": 1}}},
		{"Troquer 5 hallebardes", "8472692.gif", "hallebarde", 5, []goods{{"hache_de_ceremonie": 1}, {}}},
		{"Troquer 5 sabres pirates", "39189312.gif", "sabre_pirate", 5, []goods{{"epee_de_ceremonie": 1}}},
		{"Troquer 500 flèches doum-doum", "350484.gif", "fleches_doum_doum", 500, []goods{{"boomerang_en_os": 1}, {"fleches_des_anciens": 100}}},
	}},
	{"terre", "Choisir la catégorie Terre", "Choisir_la_catégorie_Terre.gif", []trade{
		{"Troquer 10 barres de céréales", "10_barres_de_céréales.gif", "barre_de_cereales", 10, []goods{{"hamecon": 3}, {"hamecon_grappin": 1}, {"hamecon_grappin": 2}, {"pomme_bleue": 1}}},
		{"Troquer 10 boîtes d'allumettes", "10_boîtes_d'allumettes.gif", "boite_d_allumettes", 10, []goods{{"bidon_d_essence": 1}}},
		{"Troquer 10 bouteilles d'alcool", "10_bouteilles_d'alcool.gif", "alcool", 10, []goods{{"baril_de_vin": 1}, {"boite_d_allumettes": 1}, {"boite_d_asticots": 1}, {"casse_noisette": 2}}},
		{"Troquer 5 balais-brosses", "5_balais-brosses.gif", "balai_brosse", 5, []goods{{"balai_a_pelouse": 1}}},
		{"Troquer 5 casse-noisettes", "5_casse-noisettes.gif", "casse_noisette", 5, []goods{{"scalpel": 1}, {}}},
		{"Troquer 5 machettes à bois", "5_machettes_à_bois.gif", "machette_a_bois", 5, []goods{{"petite_scie_a_bois": 1}}},
		{"Troquer 5 marteaux", "5_marteaux.gif", "marteau", 5, []goods{{"marteau": 2}}},
		{"Troquer 5 masses", "5_masses.gif", "masse", 5, []goods{{"maillet_en_fonte": 1}}},
		{"Troquer 5 aspirines", "5_aspirines.gif", "tube_d_aspirine", 5, []goods{{"fiole_d_anti_poison_leger": 1}}},
	}},
}

const riddle = "L'homme sombre vous regarde d'un regard froid et vous dit ceci : « De mon temps je fus le salut de l'humanité. Mon créateur écouta son parleur. De la vie il devint le sauveur, et de ma mort naquit l'espoir d'un monde meilleur. Qui suis-je ? »"

// manInBlackActions are the actions of his room.
func manInBlackActions() []content.RuinAction {
	var out []content.RuinAction
	say := func(text string) []content.RuinOutcome { return []content.RuinOutcome{{Text: text, Source: "wiki"}} }
	for _, k := range manInBlackTrades {
		out = append(out, content.RuinAction{Name: k.name, Image: k.image, Opens: k.id, Source: "wiki",
			Outcomes: say("« Demain je parle, mais ce jour j'échange... »")})
	}
	for _, k := range manInBlackTrades {
		for _, t := range k.trades {
			a := content.RuinAction{Name: t.name, Image: t.image, In: k.id, Consumes: map[string]int{t.give: t.n}, Source: "wiki"}
			for _, g := range t.gets {
				o := content.RuinOutcome{Give: g, Text: "L'homme en noir prend vos objets et vous tend un paquet.", Source: "wiki"}
				if len(g) == 0 {
					o = content.RuinOutcome{Text: "L'homme en noir prend vos objets et ne vous donne rien.", Source: "wiki"}
				}
				a.Outcomes = append(a.Outcomes, o)
			}
			out = append(out, a)
		}
	}
	mokona := []string{"mokona"}
	out = append(out, content.RuinAction{Name: "Écouter l'homme sombre", Image: "Ecouter_l'homme_sombre.gif", Opens: manInBlackSpeaks, Islands: mokona,
		Consumes: map[string]int{"sac_a_papillons": 1}, Outcomes: say(riddle), Source: "forum"})
	wrong := func(name, image string, losses ...goods) {
		a := content.RuinAction{Name: name, Image: image, In: manInBlackSpeaks, Islands: mokona, Source: "wiki"}
		for _, l := range losses {
			a.Outcomes = append(a.Outcomes, content.RuinOutcome{Lose: l, Text: "Mauvaise réponse : l'homme sombre se sert dans vos affaires.", Source: "wiki"})
		}
		out = append(out, a)
	}
	wrong("Dire avec aplomb : « L'œuf ! »", "20793923.gif", goods{"gres": 94}, goods{"sable_a_vert": 75}, goods{"zinc": 26}, goods{"citrine": 66})
	wrong("Dire avec conviction : « Le placenta ! »", "Placenta.gif", goods{"tole": 76}, goods{"viande": 10})
	wrong("Dire avec un doute : « Le téléphone portable ? »", "Telephonne.gif", goods{"fruits_et_legumes": 37}, goods{"poisson": 16}, goods{"tissu": 97})
	return out
}
