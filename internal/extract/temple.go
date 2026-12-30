package extract

import (
	"fmt"
	"regexp"
	"strings"

	"km650/internal/content"
)

// The Temple des devs of Namoha: rooms of « Salle du Temple des devs.wiki », where each action is a heading followed by its
// price and its lists of rewards and penalties. The plan is ruins/namoha.txt.

const (
	templeIsland = "namoha"
	templePage   = "Salle du Temple des devs"
	devPoint     = "point_de_developpement"
)

// templeItems are named in the pages of the temple, without a sheet of their own.
var templeItems = []content.Item{
	{ID: devPoint, Name: "Point de développement", Image: "Point_de_développement.gif", Category: questCategory, Source: "wiki"},
	{ID: "maxi_oeuf_au_plat", Name: "Maxi œuf au plat", Image: "Oeuf_géant.gif", Category: questCategory, Source: "guess"}, // the image is a guess
	{ID: "dentier_humide", Name: "Dentier humide", Image: "Dentier.png", Category: questCategory, Source: "guess"},         // Les chicots à Toutou.wiki, idem
}

var templeCategories = []content.RuinCategory{
	{ID: "osiris", Name: "Osiris", Source: "wiki"},
	{ID: "shang_di", Name: "Shang Di", Source: "wiki"},
	{ID: "tezcatlipoca", Name: "Tezcatlipoca", Source: "wiki"},
	{ID: "aphrodite", Name: "Aphrodite", Source: "wiki"},
	{ID: "thor", Name: "Thor", Source: "wiki"},
}

// templeAct is an action: the heading of the page that describes it ("" when it is written here), its name and its icon.
type templeAct struct{ heading, name, image string }

type templeRoom struct {
	id, name, category string // category "": a fixed room, whose id is its cell kind
	acts               []templeAct
}

func same(name, image string) templeAct { return templeAct{name, name, image} }

var templeRooms = []templeRoom{
	{"temple_entree", "Entrée", "", []templeAct{{"", "Lire la pancarte", "Lirepancarte.gif"}}},
	{"temple_cafards", "Salle des cafards", "osiris", []templeAct{{"", "Écraser les cafards", "Ecrasercafards.png"}}},
	{"temple_pierre", "Salle de la pierre", "osiris", []templeAct{same("Tirer sur la pierre", "Tirerpierre.gif")}},
	{"temple_statue", "Salle de la statue", "osiris", []templeAct{{"", "Se prosterner devant la statue", "Prosterner.jpg"}}},
	{"temple_felin", "Salle du félin", "osiris", []templeAct{same("S'approcher du félin", "S'approcher_du_félin.gif")}},
	{"temple_vache", "Salle de la vache", "osiris", []templeAct{same("Traire la vache", "Vache.gif")}},
	{"temple_flaque", "Salle de la flaque", "shang_di", []templeAct{{"", "Mettre son bras dans la flaque", "Flaque.png"}}},
	{"temple_kebabs", "Les kebabs", "shang_di", []templeAct{same("Se faire un kebab", "Dinokebab.jpg"), same("Se faire un maxi kebab", "Maxidinokebab.jpg"),
		same("Se faire un suprême Dino-kebab", "Supremedinokebab.jpg")}},
	{"temple_feuilles", "Salle du tas de feuilles", "shang_di", []templeAct{same("Shooter dans le tas de feuilles", "Shooter_dans_un_tas_de_feuilles.gif")}},
	{"temple_vetements", "Salle des vêtements", "shang_di", []templeAct{{"", "Prendre un vêtement en tissu", "Prendre_un_vêtement_en_tissus.gif"},
		{"", "Prendre un vêtement en peau argentée", "Prendre_un_vêtement_en_peau_argentée.gif"}, {"", "Prendre un vêtement en cuir tanné", "Prendre_un_vêtement_en_cuir_tanné.gif"}}},
	{"temple_boutons", "Salle des boutons vert et rouge", "tezcatlipoca", []templeAct{{"Appuyer le bouton rouge", "Appuyer sur le bouton rouge", "Boutonrouge.jpg"},
		same("Appuyer sur le bouton vert", "Boutonvert.jpg")}},
	{"temple_sport", "Salle de sport", "tezcatlipoca", []templeAct{same("Tenter de retirer l'objet", "Engrenage.gif"), same("Ramer", "Sallesport.png")}},
	{"temple_devs", "Salle des Devs", "tezcatlipoca", []templeAct{same("Leur masser les pieds", "Masserpieds.gif"), same("Leur offrir 1 bouquet", "Bouquet.gif"),
		same("Préparer un barbecue", "Barbecue.gif")}},
	{"temple_tubes", "Salle des tubes", "tezcatlipoca", []templeAct{same("Tenter de retirer un tube", "Tenter_de_retirer_un_tube.jpg")}},
	{"temple_baiser", "Salle de la statue de marbre", "aphrodite", []templeAct{{"", "Embrasser la statue", "Kissstatue.gif"}}},
	{"temple_eau", "Salle de l'eau", "aphrodite", []templeAct{{"", "Boucher la porte et se laisser porter par l'eau", "Boucherporte.png"}}},
	{"temple_ours", "Salle de l'ours blanc", "aphrodite", []templeAct{{"", "Faire confiance à son instinct", "Oursblanc.jpg"}}},
	{"temple_chapeau", "Salle du chapeau", "aphrodite", []templeAct{same("Mettre le chapeau sur sa tête", "Chapeau.gif")}},
	{"temple_cafe", "Salle du café chaud", "", []templeAct{{"", "Préparer un café chaud", "Cafe.png"}}},
	{"temple_oeuf", "Salle de l'œuf géant", "", []templeAct{{"", "Ramasser l'œuf géant", "Ramasser_un_oeuf_géant.gif"}}},
	{"temple_automates", "Salle des automates", "", []templeAct{same("Fouiller les automates", "Automates.png")}},
	{"temple_enigme", "Inscription de l'énigme", "", []templeAct{{"", "Lire l'inscription", "Inscription.png"}, {"", "Tenter la résolution de l'énigme", "Enigme.png"}}},
	{"temple_os", "Salle des os", "", []templeAct{same("Tenter d'arracher un os", "Tenter_d'arracher_un_aos.gif")}},
	{"temple_tomates", "Salle des tomates tueuses", "thor", []templeAct{same("Combattre les tomates tueuses", "Les_Tomates_Furieuses.gif")}},
	{"temple_legionnaire", "Salle de garde de légionnaire", "thor", []templeAct{{"", "Insérer quelque chose dans le trou", "Insérer_quelque_chose_dans_le_trou.gif"},
		same("Tirer sur une chaînette au hasard (casque)", "Tirer_sur_une_chainette_au_hasard_casque.gif"),
		same("Tirer sur une chaînette au hasard (armure)", "Tirer_sur_une_chainette_au_hasard_armure.gif"),
		same("Tirer sur une chaînette au hasard (pantalon)", "Tirer_sur_une_chainette_au_hasard_pentallon.gif"),
		same("Tirer sur une chaînette au hasard (chaussures)", "Tirer_sur_une_chainette_au_hasard_chausure.gif"),
		same("Tirer sur une chaînette au hasard (main gauche)", "Tirer_sur_une_chainette_au_hasard_gauche.gif"),
		same("Tirer sur une chaînette au hasard (main droite)", "Tirer_sur_une_chainette_au_hasard_droite.gif"),
		same("Tirer sur une chaînette au hasard (dague)", "Tirer_sur_une_chainette_au_hasard_arme.gif"),
		same("Tirer sur une chaînette au hasard (bouclier)", "Tirer_sur_une_chainette_au_hasard_bouclier.gif")}},
	{"temple_fontaine", "Fontaine des devs", "", []templeAct{{"", "Jeter mes points de dev dans la fontaine", "Jeter_mes_points_de_dev_dans_la_fontaine.gif"}}},
	{"temple_survivant", "Le Survivant", "", nil},
	{"temple_starlette", "La Starlette", "", nil},
	{"temple_vieux", "Le Petit Vieux", "", nil},
	{"temple_marine", "Le Marine", "", nil},
	{"temple_loup_garou", "Le Loup-garou", "", nil},
	{"temple_sataniste", "Le Sataniste", "", []templeAct{{"", "Signer le pacte", "Signer_le_pacte_(énergie_infinie,_coffre_de_l'armure_de_l'élu...).gif"}}},
	{"temple_botaniste", "Le Botaniste", "", nil},
}

var (
	templeHeadRe  = regexp.MustCompile(`^(={2,5})\s*(.*?)\s*={2,5}\s*$`)
	templeParenRe = regexp.MustCompile(`\([^)]*\)`)
	templeListRe  = regexp.MustCompile(`(\d+)(?:,\s*\d+)*\s+ou\s+(\d+)\s`)
	templeVitalRe = regexp.MustCompile(`^((?:-\s*\d+%\s*(?:,|ou)\s*)+-\s*\d+%)\s*(de .*)$`)
	plusCountRe   = regexp.MustCompile(`^\+\s*(\d+) `) // « + 5 points de développement »
	percentRe     = regexp.MustCompile(`\d+`)
)

func out(text string, o content.RuinOutcome) content.RuinOutcome {
	o.Text, o.Source = text, "wiki"
	return o
}

func give(id string, n int, more ...any) map[string]int {
	m := map[string]int{id: n}
	for i := 0; i+1 < len(more); i += 2 {
		m[more[i].(string)] = more[i+1].(int)
	}
	return m
}

func lose(v map[content.Vital]int) content.RuinOutcome { return content.RuinOutcome{Vitals: v} }

// templeWritten are the actions whose text needs more than the general reading.
func templeWritten(name string, res *ruinResolver, log *Log) content.RuinAction {
	h, f, e := content.Hygiene, content.Sante, content.Energie
	switch name {
	case "Lire la pancarte":
		return content.RuinAction{Outcomes: []content.RuinOutcome{out("Vous sortez du Temple des devs.", content.RuinOutcome{Vitals: map[content.Vital]int{e: 20}, Exit: true})}}
	case "Écraser les cafards":
		a := content.RuinAction{Energy: 10}
		for _, l := range strings.Split(`10, 20, 30 ou 40 argiles
3 boîtes d'allumettes
2 ou 3 boîtes d'asticots
2 ou 3 casse-noisettes
2 ou 3 ciseaux à tôle
20, 30 ou 40 citrines
10, 20, 30 ou 40 corindons
30 ou 40 cuivres
20 ou 40 fers
30 ou 40 grès
10, 20, 30 ou 40 houilles
2 à 5 insectes gluants
20, 30 ou 40 lapis-lazuli
2 ou 3 lingettes parfumées
10, 20 ou 40 magnétites
2 ou 3 marteaux
10, 20, 30 ou 40 obsidiennes
20 opales
10, 20, 30 ou 40 pierres
40 plombs
20, 30 ou 40 quartz
10 ou 40 sables à vert
30 ou 40 zinc`, "\n") {
			for _, o := range res.outcomes(templeListRe.ReplaceAllString(l, "$1 à $2 "), "Salle des cafards", log) { // one share per kind
				o.Give[devPoint] = 2
				o.Vitals = map[content.Vital]int{h: -25}
				a.Outcomes = append(a.Outcomes, o)
			}
		}
		a.Outcomes = append(a.Outcomes, out("-50% de santé, -100% d'hygiène, -2 à -5 points de solidité à tout l'équipement",
			content.RuinOutcome{Vitals: map[content.Vital]int{f: -50, h: -100}, WearAll: 3, Give: give(devPoint, 1)}))
		return a
	case "Se prosterner devant la statue": // 50 prostrations: 5 points (internal/game/temple.go)
		air := func(t string) content.RuinOutcome { return out(t, content.RuinOutcome{Weight: 3}) }
		return content.RuinAction{Repeat: true, Outcomes: []content.RuinOutcome{air("Vous gagnez l'air con."), air("Vous gagnez le droit de réessayer."),
			air("Vous perdez votre fierté."), air("Vous perdez votre patience."), air("Vous perdez votre temps."),
			out("La statue n'a pas apprécié.", lose(map[content.Vital]int{h: -50, f: -10}))}}
	case "Mettre son bras dans la flaque":
		a := content.RuinAction{Outcomes: []content.RuinOutcome{
			out("10 à 50 poissons, des hameçons et un petit filet de pêche", content.RuinOutcome{Give: give("poisson", 10, "hamecon", 1, devPoint, 2, "petit_filet_de_peche", 1), GiveMax: give("poisson", 50, "hamecon", 3)}),
			out("10 à 50 poissons, des hameçons-grappins et un petit filet de pêche", content.RuinOutcome{Give: give("poisson", 10, "hamecon_grappin", 1, devPoint, 2, "petit_filet_de_peche", 1), GiveMax: give("poisson", 50, "hamecon_grappin", 3)}),
			out("-50% de santé", lose(map[content.Vital]int{f: -50}))}}
		for _, d := range []string{"abces", "fievre", "poison_leger", "rhume"} {
			o := out("-50% de santé et une maladie", lose(map[content.Vital]int{f: -50}))
			o.Disease = d
			a.Outcomes = append(a.Outcomes, o)
		}
		return a
	case "Prendre un vêtement en tissu", "Prendre un vêtement en peau argentée", "Prendre un vêtement en cuir tanné":
		ids := []string{"calot_en_tissu", "veste_en_tissu", "pantalon_en_tissu", "gant_droit_en_tissu", "gant_gauche_en_tissu", "chaussettes_en_tissu"}
		if strings.HasSuffix(name, "argentée") {
			ids = silverClothes
		} else if strings.HasSuffix(name, "tanné") {
			ids = []string{"calot_en_cuir_tanne", "veste_en_cuir_tanne", "pantalon_en_cuir_tanne", "gant_droit_en_cuir_tanne", "gant_gauche_en_cuir_tanne", "chaussettes_en_cuir_tanne"}
		}
		var a content.RuinAction
		for _, id := range ids {
			a.Outcomes = append(a.Outcomes, out("1 point de développement et 1 vêtement", content.RuinOutcome{Give: give(devPoint, 1, id, 1)}))
		}
		a.Outcomes = append(a.Outcomes, out("-30% d'hygiène", lose(map[content.Vital]int{h: -30})))
		return a
	case "Embrasser la statue":
		o := out("La statue vous gifle : vous n'avez aucun bisou à lui donner.", lose(map[content.Vital]int{f: -10}))
		return content.RuinAction{Consumes: give("bisou_de_yapadesouci", 1), Lacking: &o, Outcomes: []content.RuinOutcome{
			out("1 lingette parfumée", content.RuinOutcome{Give: give("lingette_parfumee", 1)}), out("1 rasoir jetable kic", content.RuinOutcome{Give: give("rasoir_jetable", 1)}),
			out("1 savon de Marseille", content.RuinOutcome{Give: give("savon_de_marseille", 1)}), out("1 point de développement", content.RuinOutcome{Give: give(devPoint, 1)})}}
	case "Boucher la porte et se laisser porter par l'eau":
		return content.RuinAction{Outcomes: []content.RuinOutcome{
			out("Une tenue de pirate", content.RuinOutcome{Give: give("tricorne_de_pirate", 1, "veste_de_pirate", 1, "pantalon_de_pirate", 1, "bottes_de_pirate", 1, devPoint, 5)}),
			out("-60% de santé, -15 points de solidité à tout votre équipement", content.RuinOutcome{Vitals: map[content.Vital]int{f: -60}, WearAll: 15})}}
	case "Faire confiance à son instinct":
		return content.RuinAction{Outcomes: []content.RuinOutcome{
			out("10, 20 ou 30 viandes, -20% d'hygiène", content.RuinOutcome{Give: give("viande", 10), GiveMax: give("viande", 30), Vitals: map[content.Vital]int{h: -20}}),
			out("Combat contre un ours blanc en colère", content.RuinOutcome{Fight: "ours_blanc_en_colere"})}}
	case "Préparer un café chaud":
		return content.RuinAction{Consumes: give("touillette_a_cafe", 1, "gobelet_a_cafe", 1, "graines_de_guarana", 1, "sucre", 5),
			Outcomes: []content.RuinOutcome{out("1 café chaud et 5 points de développement", content.RuinOutcome{Give: give("cafe_chaud", 1, devPoint, 5)})}}
	case "Ramasser l'œuf géant":
		return content.RuinAction{Outcomes: []content.RuinOutcome{
			out("1 maxi œuf sur le plat et 2 points de développement", content.RuinOutcome{Give: give("maxi_oeuf_au_plat", 1, devPoint, 2)}),
			out("1 œuf géant et 5 points de développement", content.RuinOutcome{Give: give("oeuf_geant", 1, devPoint, 5)}),
			out("-25% de santé", lose(map[content.Vital]int{f: -25})),
			out("-25% de santé ainsi que vos bottes", content.RuinOutcome{Vitals: map[content.Vital]int{f: -25}, LoseSlot: "pieds"})}}
	case "Lire l'inscription":
		return content.RuinAction{Opens: "enigme", Outcomes: []content.RuinOutcome{
			out("Vous soufflez sur la poussière qui recouvre à moitié les caractères et pouvez lire : « Pour un survivant, l'accoutrement se passe de codes, pour vous en convaincre, rendez-vous à la source. »", content.RuinOutcome{})}}
	case "Tenter la résolution de l'énigme":
		return content.RuinAction{In: "enigme", Riddle: []string{"capuche_en_peau_d_ours_blanc", "veste_en_peau_d_ours_blanc", "pantalon_en_peau_d_ours_blanc", "bottes_en_peau_d_ours_blanc",
			"griffe_gauche_d_ours_blanc", "griffe_droite_d_ours_blanc"}, Outcomes: []content.RuinOutcome{out("1 bisou de YaPaDeSouci", content.RuinOutcome{Give: give("bisou_de_yapadesouci", 1)})}}
	case "Insérer quelque chose dans le trou":
		var a content.RuinAction
		for _, id := range []string{"feuille", "tissu", "tole"} {
			for _, n := range []int{10, 50, 100, 150, 200} {
				a.Outcomes = append(a.Outcomes, out("Le trou avale vos ressources.", content.RuinOutcome{Lose: map[string]int{id: n}}))
			}
		}
		return a
	case "Jeter mes points de dev dans la fontaine":
		return content.RuinAction{Fountain: true, Repeat: true, Outcomes: []content.RuinOutcome{out("Vous jetez vos points de développement.", content.RuinOutcome{})}}
	case "Signer le pacte":
		return content.RuinAction{Outcomes: []content.RuinOutcome{
			out("Sans prendre le temps de lire, vous écrivez votre nom avec une encre d'un rouge sang. Tout devient soudainement flou, la pièce tourne et la dernière chose dont vous vous souviendrez sera le rire machiavélique de l'homme.",
				content.RuinOutcome{Vitals: map[content.Vital]int{f: -85}, Exit: true})}}
	}
	return content.RuinAction{}
}

var silverClothes = []string{"calot_argente", "veste_argentee", "pantalon_argente", "gant_droit_argente", "gant_gauche_argente", "chaussettes_argentees"}

// templeIssue reads one bullet: « 1 gant droit en tissu, 10, 40 ou 60 feuilles » is a range from 10 to 60.
func templeIssue(line, room string, res *ruinResolver, log *Log) []content.RuinOutcome {
	line = strings.TrimSpace(templeParenRe.ReplaceAllString(stripWiki(line), ""))
	line = strings.ReplaceAll(strings.Join(strings.Fields(line), " "), ", mais ", ", ")
	line = plusCountRe.ReplaceAllString(line, "$1 ")
	if m := templeVitalRe.FindStringSubmatch(line); m != nil { // « -20%, -30% ou -40% de santé »
		var out []content.RuinOutcome
		for _, n := range percentRe.FindAllString(m[1], -1) {
			out = append(out, res.outcomes("-"+n+"% "+m[2], room, log)...)
		}
		return out
	}
	if m := issueListRe.FindStringSubmatch(line); m == nil || strings.ContainsAny(m[3], ",+") {
		line = templeListRe.ReplaceAllString(line, "$1 à $2 ")
	}
	return res.outcomes(line, room, log)
}

// parseTempleAction reads the text under a heading: the price « (-1 marteau) », the bullets, and the line « + 5 points de
// développement » that goes with every reward.
func parseTempleAction(body []string, room string, res *ruinResolver, log *Log) content.RuinAction {
	var a content.RuinAction
	var good, bad []content.RuinOutcome
	penalty := false
	for _, l := range body {
		l = strings.TrimSpace(l)
		switch plain := stripWiki(l); {
		case strings.Contains(plain, "Sanctions possibles"):
			penalty = true
		case strings.Contains(plain, "Récompense"):
			penalty = false
		case strings.HasPrefix(l, "''(-"):
			res.cost(&a, strings.ReplaceAll(strings.TrimSuffix(strings.TrimPrefix(plain, "("), ")"), ", et ", ", "), room, log)
		case strings.HasPrefix(l, "+"):
			more := templeIssue(strings.TrimPrefix(l, "+ "), room, res, log)
			if len(more) != 1 {
				log.Add("Temple des devs", "%s : ligne commune illisible %q", room, l)
				continue
			}
			for i := range good {
				mergeOutcome(&good[i], more[0])
			}
		case strings.HasPrefix(l, "*") && penalty:
			bad = append(bad, templeIssue(strings.TrimPrefix(l, "*"), room, res, log)...)
		case strings.HasPrefix(l, "*"):
			good = append(good, templeIssue(strings.TrimPrefix(l, "*"), room, res, log)...)
		}
	}
	a.Outcomes = append(good, bad...)
	return a
}

func mergeOutcome(o *content.RuinOutcome, more content.RuinOutcome) {
	add := func(dst *map[string]int, src map[string]int) {
		for id, n := range src {
			if *dst == nil {
				*dst = map[string]int{}
			}
			(*dst)[id] += n
		}
	}
	add(&o.Give, more.Give)
	add(&o.GiveMax, more.GiveMax)
	for v, d := range more.Vitals {
		if o.Vitals == nil {
			o.Vitals = map[content.Vital]int{}
		}
		o.Vitals[v] += d
	}
}

func extractTemple(dir string, res *ruinResolver, log *Log) ([]ruinRoom, error) {
	src, err := readPage(dir, templePage)
	if err != nil {
		return nil, err
	}
	res.things[nameKey("bisou de YaPaDeSouci")] = "bisou_de_yapadesouci"
	res.things[nameKey("maxi œuf au plat")] = "maxi_oeuf_au_plat"
	res.things[nameKey("maxi oeuf au plat")] = "maxi_oeuf_au_plat"
	res.things[nameKey("fruits")] = "fruits_et_legumes"
	bodies := map[string][]string{}
	head := ""
	for _, l := range strings.Split(src, "\n") {
		if m := templeHeadRe.FindStringSubmatch(strings.TrimSpace(l)); m != nil {
			head = stripWiki(m[2])
			continue
		}
		bodies[head] = append(bodies[head], l)
	}
	var rooms []ruinRoom
	for _, tr := range templeRooms {
		r := ruinRoom{RuinRoom: content.RuinRoom{ID: tr.id, Name: tr.name, Category: tr.category, Source: "wiki"}, heading: "temple:" + tr.id}
		for _, ta := range tr.acts {
			a := content.RuinAction{}
			if ta.heading == "" {
				a = templeWritten(ta.name, res, log)
			} else {
				body, ok := bodies[ta.heading]
				if !ok {
					return nil, fmt.Errorf("temple: heading %q not found in %s", ta.heading, templePage)
				}
				a = parseTempleAction(body, tr.name, res, log)
			}
			a.Name, a.Image, a.Source = ta.name, ta.image, "wiki"
			if ta.name == "Shooter dans le tas de feuilles" { // « il vous a retiré tous vos vêtements en une fraction de seconde »
				a.Outcomes = append(a.Outcomes, out("Vous sentez soudain comme un courant d'air froid : tous vos vêtements vous ont été retirés en une fraction de seconde. Pris de panique, vous ramassez vos affaires au sol et vous vous enfuyez en courant.",
					content.RuinOutcome{Strip: true, Exit: true}))
			}
			r.Actions = append(r.Actions, a)
		}
		rooms = append(rooms, r)
	}
	return rooms, nil
}
