package extract

// Plan 4a owns this file.

import (
	"fmt"
	"regexp"
	"strings"

	"km650/internal/content"
	"km650/internal/wikitext"
)

const eventsPage = "Mini-évènements"

// eventSpec transcribes one event of Mini-évènements.wiki: the effects are written by hand from the text of the wiki (as
// the grids of the islands), the extraction checks that the title is on the page and reads the description from it.
type eventSpec struct {
	id, title, date string
	effects         []content.EventEffect
	ignored         []string
}

func gatherMult(mult float64, actions []string, resources ...string) content.EventEffect {
	return content.EventEffect{Type: content.EffectGatherMult, Actions: actions, Resources: resources, Mult: mult}
}

func loot(animal string, items ...any) content.EventEffect {
	l := map[string]int{}
	for i := 0; i+1 < len(items); i += 2 {
		l[items[i].(string)] = items[i+1].(int)
	}
	return content.EventEffect{Type: content.EffectExtraLoot, Animal: animal, Loot: l}
}

func findable(items ...string) content.EventEffect {
	return content.EventEffect{Type: content.EffectFind, Items: items}
}

func craftMult(mult float64, items ...string) content.EventEffect {
	return content.EventEffect{Type: content.EffectCraftMult, Mult: mult, Items: items}
}

// fishing are the actions « de pêche (sauf le ramassage à la source) ».
var fishing = acts("pecher", "relever_un_filet", "verifier_le_contenu_de_votre_panier_de_crabes")

func acts(ids ...string) []string { return ids }

var (
	weekendEvents = []eventSpec{
		{"operation_tempete_de_feuilles", "Opération tempête de feuilles", "07/09/2007 - 10/09/2007",
			[]content.EventEffect{gatherMult(2, nil, "feuille")}, nil},
		{"des_artefacts_comme_a_la_brocante", "Des artefacts comme à la brocante", "14/09/2007 - 17/09/2007",
			[]content.EventEffect{{Type: content.EffectEnergyMult, Actions: acts("rechercher_un_objet_civilise"), Mult: 0.5}}, nil},
		{"week_end_bidouille", "Week-end bidouille", "28/09/2007 - 01/10/2007",
			[]content.EventEffect{loot("grizzly", "bottes_de_conquistador", 1), loot("panthere_noire", "kit_de_couture", 1),
				loot("ours_brun", "boite_de_pansements", 1), loot("tigre", "sachet_de_the", 5), loot("calamar_geant", "poste_a_soudure", 1),
				findable("fer_de_hache", "fer_de_pioche", "gros_fer_de_masse", "lame_en_fer", "petit_fer_de_masse", "pointe_en_tole")}, nil},
		{"rahan", "Rahan", "19/10/2007 - 22/10/2007",
			[]content.EventEffect{loot("lynx", "squelette_d_animal", 1),
				craftMult(0.5, "douche", "douche_fermee", "douche_en_pierre", "douche_en_pierre_fermee", "douche_en_brique", "douche_en_tole", "douche_en_tole_renforcee")}, nil},
		{"tabernacle", "Tabernacle !", "09/11/2007 - 12/11/2007",
			[]content.EventEffect{gatherMult(2, acts("ramasser_du_bois", "couper_du_bois"))}, nil},
		{"intolerable_vie_de_poisson", "Intolérable vie de poisson", "23/11/2007 - 26/11/2007",
			[]content.EventEffect{gatherMult(3, nil, "tole"), gatherMult(2, acts("pecher"))}, nil},
		{"scout_toujours_prets", "SCOUT TOUJOURS PRÊTS !!", "30/11/2007 - 03/12/2007",
			[]content.EventEffect{{Type: content.EffectAptitudeMult, Aptitude: "scout", Mult: 5}}, nil},
		{"de_l_huile_de_coude_dans_les_semelles", "De l'huile de coude dans les semelles !", "19/12/2007 - 02/01/2008",
			[]content.EventEffect{{Type: content.EffectEnergyMult, Mult: 0.5}}, nil},
		{"vive_2008", "2007 se termine... VIVE 2008 !", "27/12/2007 - 02/01/2008",
			[]content.EventEffect{gatherMult(5, nil), loot("lapin", "pet_de_lapin", 1), findable("epee_de_ceremonie")},
			[]string{"armure de conquistador avalée par un animal marin (animal non précisé)",
				"baisse définitive de coûts de fabrication"}},
		{"mon_doux_logis", "Mon doux logis !", "25/01/2008 - 28/01/2008",
			[]content.EventEffect{{Type: content.EffectCampMult, Mult: 10}}, nil},
		{"quand_on_veut_tisser_faut_pas_s_priver", "Quand on veut tisser faut pas s'priver !", "08/02/2008 - 11/02/2008",
			[]content.EventEffect{gatherMult(5, nil, "tissu", "feuille")}, nil},
		{"alors_bonne_prise", "Alors? bonne prise?", "15/02/2008 - 18/02/2008",
			[]content.EventEffect{gatherMult(5, acts("ramasser_des_ossements")),
				gatherMult(10, acts("relever_un_piege", "relever_un_piege_a_loup", "verifier_le_contenu_de_votre_fosse_a_ours"))}, nil},
		{"des_trucs_et_des_bidules", "Des trucs et des bidules...", "22/02/2008 - 26/02/2008",
			[]content.EventEffect{gatherMult(5, acts("ramasser_des_pierres", "excaver_des_pierres"))}, nil},
		{"c_est_bien_de_les_avoir", "C'est bien de les avoir !", "29/02/2008 - 03/03/2008",
			[]content.EventEffect{gatherMult(5, acts("ramasser_du_bois", "couper_du_bois"))}, nil},
		{"tous_a_la_plage", "Tous à la plage", "05/02/2010 - 08/02/2010",
			[]content.EventEffect{gatherMult(2, acts("ramasser_des_galets", "ramasser_des_coquillages", "pecher"))},
			[]string{"limité aux plages (appliqué partout)"}},
		{"week_end_de_folie", "Week-end de folie", "19/09/2007 - 24/09/2007",
			[]content.EventEffect{findable("arc_des_anciens", "fleches_des_anciens", "scie_a_metaux", "protection_en_bois")}, nil},
		{"week_end_pour_les_petits_niveaux", "Week-end pour les petits niveaux", "05/10/2007 - 08/10/2007",
			[]content.EventEffect{craftMult(0.5, "calot_en_tissu", "veste_en_tissu", "pantalon_en_tissu", "chaussettes_en_tissu", "gant_droit_en_tissu", "gant_gauche_en_tissu"),
				craftMult(0.001, "fronde", "sagaie", "collet")}, nil}, // « ne coûtent qu'une unité de chaque ressource »
		{"a_la_recherche_du_fruit_autorise", "A la recherche du fruit autorisé", "16/11/2007 - 19/11/2007",
			[]content.EventEffect{findable("pomme_bleue", "escabeau")}, nil},
		{"l_aventure_c_est_encore_l_aventure", "L'AVENTURE C'EST ENCORE L'AVENTURE !", "07/12/2007 - 12/12/2007",
			[]content.EventEffect{{Type: content.EffectAnimalAP, Mult: 2}}, nil},
		{"week_end_criage", "Week-end criage", "01/02/2008 - 04/02/2008",
			[]content.EventEffect{findable("fusee_de_detresse"), {Type: content.EffectSurvivorMult, Mult: 2}}, nil},
		{"un_service_pas_comme_les_autres", "Un service pas comme les autres !", "07/03/2008 - 12/03/2008",
			[]content.EventEffect{gatherMult(3, fishing)}, nil},
	}
	microEvents = []eventSpec{
		{"aie_ouille_ouille", "Aïe ouille ouille, ça pique...", "29/01/2008, 11 h 15 - 13 h 15",
			[]content.EventEffect{loot("fugu", "fil_et_aiguille", 2)}, nil},
		{"ou_sont_donc_passes_tous_ces_drapeaux", "Où sont donc passés tous ces drapeaux ?", "02/03/2008, 17 h 00 - 19 h 35",
			[]content.EventEffect{gatherMult(3, acts("rechercher_du_vieux_tissu_pirate"))}, nil},
		{"miel_carre_et_blanc", "Le jour où les abeilles produiront du miel carré et blanc... Je ferai bien attention à ne pas tomber dans le coma...",
			"28/01/2008, 00 h 01 - 08 h 00", []content.EventEffect{loot("ours_brun", "sucre", 2), loot("moustique_tigre", "touillette_a_cafe", 1)}, nil},
		{"plante_precieuse", "Sous une pierre taillée, j'ai trouvé une plante précieuse...", "28/01/2008, 23 h 00 - 23 h 15",
			[]content.EventEffect{{Type: content.EffectGatherReplace, Actions: acts("recuperer_des_pierres_des_fondations"), Replace: "houx"}}, nil},
		{"petit_dejeuner", "C'est l'heure du petit déjeuner...", "27/01/2008, 08 h 30 - 10 h 30",
			[]content.EventEffect{gatherMult(6, acts("ramasser_des_oeufs"))}, nil},
		{"ciel_argente", "J'ai vu le ciel briller d'un puissant éclat argenté...", "27/01/2008, 01 h 35 - 03 h 50",
			[]content.EventEffect{loot("cerf", "tole", 40)}, nil},
		{"passes_dans_le_pre", "Pourquoi sont-ils passés dans le pré manger tout le...", "26/01/2008, 02 h 35 - 04 h 00",
			[]content.EventEffect{loot("loup", "sucre", 1), loot("renard", "piege_a_loup", 1), loot("belette", "calot_en_toile", 1)}, nil},
		{"par_milliers", "Et c'est par milliers qu'ils dévorèrent le bois de la forêt...", "26/01/2008, 13 h 05 - 13 h 55",
			[]content.EventEffect{loot("termites_carnivores", "bois", 40)}, nil},
		{"soleil_de_plomb", "Le frère de Denver sèche sous ce soleil de plomb...", "26/01/2008, 15 h 15 - 16 h 15",
			[]content.EventEffect{gatherMult(3, acts("ramasser_des_ossements"))}, nil},
		{"toile_en_ficelle", "J'ai vu un moustique pris dans une toile en ficelle, pas vous ?", "25/01/2008, 10 h 00 - 11 h 00",
			[]content.EventEffect{loot("moustique_tigre", "ficelle", 2)}, nil},
		{"slip_qui_sent_la_rose", "C'est marrant un singe avec un slip qui sent la rose, même quand c'est pas un singe...", "25/01/2008, 12 h 00 - 14 h 00",
			[]content.EventEffect{loot("nasique", "slip_d_angelstar", 1, "lingette_parfumee", 1)}, nil},
		{"pauvre_capitaine", "Décidément ce grizzly est hargneux et méchant. Pauvre capitaine...", "25/01/2008, 14 h 30 - 15 h 30",
			[]content.EventEffect{loot("grizzly", "tricorne_de_pirate", 1, "veste_de_pirate", 1, "pantalon_de_pirate", 1, "bottes_de_pirate", 1, "sabre_pirate", 1)}, nil},
		{"caniche", "J'ai vu un caniche courir très vite en traînant une hache dans sa gueule...", "25/01/2008, 16 h 05 - 16 h 15",
			[]content.EventEffect{loot("chien_sauvage", "hache_de_ceremonie", 1)}, nil},
		{"crocs_de_loulou", "Ca pique les crocs de Loulou depuis qu'ils sont affutés", "25/01/2008, 17 h 20 - 18 h 10",
			[]content.EventEffect{loot("loup", "pierre_d_affutage", 1)}, nil},
		{"petit_lapin", "Etrange ce petit lapin...", "24/01/2008, 17 h 15 - 18 h 15",
			[]content.EventEffect{loot("lapin", "slip_d_angelstar", 1)}, nil},
		{"crustace", "Hé hé, j'ai cru voir un crustacé tenant une peau entre ses pinces", "24/01/2008, 20 h 55 - 21 h 55",
			[]content.EventEffect{loot("crabe", "piece_de_cuir", 2)}, nil},
		{"homme_en_armure", "Il paraît qu'un ursidé géant aurait mangé un homme en armure...", "24/01/2008, 22 h 45 - 23 h 30",
			[]content.EventEffect{loot("grizzly", "casque_de_conquistador", 1, "armure_de_conquistador", 1, "bottes_de_conquistador", 1)}, nil},
		{"le_souci_de_mieux_faire", "Le souci de mieux faire...", "15/01/2008, 13 h 00 - 19 h 00",
			[]content.EventEffect{gatherMult(5, nil, "bois")}, nil},
		{"la_maree_est_drolement_haute", "La marée est drôlement haute...", "05/03/2008",
			[]content.EventEffect{gatherMult(5, acts("ramasser_des_coquillages"))}, nil}, // « jusqu'à 50 coquillages »: 5 x 10
		{"la_peche_miraculeuse", "La pêche miraculeuse !", "2008",
			[]content.EventEffect{gatherMult(10, acts("relever_un_filet"))}, nil},
		{"l_or_est_present_sur_l_ile", "L'or est présent sur l'île...", "28/01/2008, 14 h 05 - 15 h 25",
			[]content.EventEffect{gatherMult(3, acts("se_baigner_en_eau_vive")), gatherMult(6, acts("se_laver"))}, nil},
	}
	// skippedEvents are on the page but have no effect the remake models.
	skippedEvents = map[string]string{
		"Un week-end qui s'annonce important !":        "offre de la Pirogue de Haka (sac de plantes, déjà au catalogue)",
		"J'ai vu le père K complètement rond derrière": "bouteille d'alcool non modélisée",
		"Challenge communautaire":                      "récompenses communautaires hors jeu",
		"Challenges communautaire":                     "récompenses communautaires hors jeu",
		"Ouverture annuelle de l'île de Nowel":         "Nowel (plan 4c)",
		"Ouverture des ruines sur 650km!":              "ruines (plan 4b)",
	}
	// eventItems are the objects an event gives that the other data files do not define (artefacts whose use is not
	// modelled): name and wiki page.
	eventItems = [][2]string{
		{"Kit de couture", "Artefacts d'amélioration"},
		{"Pierre d'affûtage", "Artefacts d'amélioration"},
		{"Fil et aiguille", "Artefacts d'amélioration"},
		{"Boîte de pansements", "Artefacts de caractéristiques"},
		{"Squelette d'animal", "Artefacts de ressource"},
	}
)

// artefactSubcategories is the sub-menu of artefacts.html of the artefacts of a wiki page.
var artefactSubcategories = map[string]string{
	"Artefacts d'amélioration": "amelioration", "Artefacts de caractéristiques": "caracteristique", "Artefacts de ressource": "ressource",
}

var (
	wikiRefRe    = regexp.MustCompile(`(?s)<ref>.*?</ref>`)
	microStartRe = regexp.MustCompile(`^de \d`)
)

// wikiPlain is wikitext.PlainText without templates ({{objet|...}} precedes the name it stands for) and references.
func wikiPlain(s string) string {
	return wikitext.PlainText(templateRe.ReplaceAllString(wikiRefRe.ReplaceAllString(s, ""), ""))
}

// eventText finds title on the page and returns the description that follows it (the lines up to the next table row,
// section or micro-event).
func eventText(lines []string, title string) (string, bool) {
	for i, l := range lines {
		if !strings.Contains(wikiPlain(l), title) {
			continue
		}
		var out []string
		for _, n := range lines[i+1:] {
			t := strings.TrimSpace(n)
			if strings.HasPrefix(t, "|") || strings.HasPrefix(t, "==") || (microStartRe.MatchString(t) && strings.Contains(t, "'''")) {
				break
			}
			if p := strings.TrimSpace(strings.TrimLeft(wikiPlain(t), "* ")); p != "" {
				out = append(out, p)
			}
		}
		return strings.Join(out, " "), true
	}
	return "", false
}

// extractEvents extracts the daily events of Mini-évènements.wiki -> events.yaml.
func extractEvents(dir string, b *Bundle, log *Log) error {
	src, err := readPage(dir, eventsPage)
	if err != nil {
		return err
	}
	lines := strings.Split(src, "\n")
	known := knownIDs(b)
	var ev content.Events
	items, err := worldArtefacts(dir, eventItems, known)
	if err != nil {
		return err
	}
	ev.Items = items
	for _, it := range items {
		known[it.ID] = true
	}
	for _, group := range []struct {
		kind  string
		specs []eventSpec
	}{{content.EventWeekend, weekendEvents}, {content.EventMicro, microEvents}} {
		for _, sp := range group.specs {
			text, ok := eventText(lines, sp.title)
			if !ok {
				return fmt.Errorf("extract: event %q not found in %s", sp.title, eventsPage)
			}
			for _, e := range sp.effects {
				for _, id := range e.Items {
					if !known[id] {
						return fmt.Errorf("extract: event %s: unknown item %q", sp.id, id)
					}
				}
				for id := range e.Loot {
					if !known[id] {
						return fmt.Errorf("extract: event %s: unknown loot %q", sp.id, id)
					}
				}
			}
			ev.Events = append(ev.Events, content.Event{ID: sp.id, Name: sp.title, Kind: group.kind, Text: text, Date: sp.date,
				Effects: sp.effects, Ignored: sp.ignored, Source: "wiki"})
			for _, ig := range sp.ignored {
				log.Add("Événements", "%s : effet non modélisé : %s", sp.title, ig)
			}
		}
	}
	for _, title := range sortedKeys(skippedEvents) {
		if _, ok := eventText(lines, title); !ok {
			return fmt.Errorf("extract: skipped event %q not found in %s", title, eventsPage)
		}
		log.Add("Événements", "%s : non repris (%s)", title, skippedEvents[title])
	}
	log.Add("Valeurs devinées", "événements : calendrier (week-end tiré avec events.weekend_chance, 0 à events.micro_per_day micro-événements par jour), "+
		"%d mini-événements et %d micro-événements au catalogue", len(weekendEvents), len(microEvents))
	if b.Files == nil {
		b.Files = map[string]any{}
	}
	b.Files["events.yaml"] = ev
	return nil
}

// knownIDs are the ids of the resources and items of the bundle, and the objects already added by a world step.
func knownIDs(b *Bundle) map[string]bool {
	known := map[string]bool{}
	for _, r := range b.Resources {
		known[r.ID] = true
	}
	for _, it := range b.Items {
		known[it.ID] = true
	}
	if ev, ok := b.Files["events.yaml"].(content.Events); ok {
		for _, it := range ev.Items {
			known[it.ID] = true
		}
	}
	return known
}

// worldArtefacts extracts the artefacts named in list (name, wiki page) that known lacks, from the row of their page
// whose cell is <h3>name</h3>: name and image only, their use is not modelled.
func worldArtefacts(dir string, list [][2]string, known map[string]bool) ([]content.Item, error) {
	have := archivedImages(dir)
	var out []content.Item
	for _, e := range list {
		name, page := e[0], e[1]
		id := ID(name)
		if known[id] {
			continue
		}
		src, err := readPage(dir, page)
		if err != nil {
			return nil, err
		}
		found := false
		for _, t := range wikitext.Tables(src) {
			for _, r := range t {
				if len(r) < 2 || !strings.Contains(r[1], "<h3>"+name+"</h3>") {
					continue
				}
				img := stripFormat(firstFile(r[0]))
				if have != nil {
					img, _ = resolveImage(have, img, name)
				}
				out = append(out, content.Item{ID: id, Name: name, Image: img, Category: artefact, Subcategory: artefactSubcategories[page], Source: "wiki"})
				found = true
				break
			}
			if found {
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("extract: %q not found in %s", name, page)
		}
	}
	return out, nil
}
