package extract

// Plan 4c owns this file.

import (
	"fmt"
	"regexp"
	"strings"

	"km650/internal/content"
	"km650/internal/wikitext"
)

const topicAncients = "Réveil des Anciens (plan 4c)"

// ancientGuess holds what the wiki does not give in a form the extractor can read.
//   - allies: the circle of devotions (Cercle_des_Devotions.gif, image of the game): each row shows two allies (+1)
//     and two enemies (-2); the allies are the neighbours on the outer ring, the enemies the points of the star.
//   - gather and combat: the resources and the hunt named by the bonus of each aptitude (wiki table).
//   - offering: the resources an Ancient asks for (guess: those of its monument; Karaho, without a monument recipe,
//     asks for shells, the resource of its aptitude).
var ancientGuess = map[string]struct {
	allies, enemies, gather, offering []string
	combat                            bool
}{
	"shaolan": {allies: []string{"mokona", "karaho"}, enemies: []string{"inaho", "melanah"},
		gather: []string{"bois", "feuille", "pierre", "argile", "algues_gluantes"}, offering: []string{"bois", "feuille", "fruits_et_legumes"}},
	"mokona": {allies: []string{"shaolan", "melanah"}, enemies: []string{"karaho", "inaho"},
		gather: []string{"poisson"}, offering: []string{"viande", "poisson"}, combat: true},
	"inaho": {allies: []string{"karaho", "melanah"}, enemies: []string{"mokona", "shaolan"},
		gather: []string{}, offering: []string{"tole"}},
	"karaho": {allies: []string{"inaho", "shaolan"}, enemies: []string{"mokona", "melanah"},
		gather: []string{"coquillage"}, offering: []string{"coquillage"}},
	"melanah": {allies: []string{"mokona", "inaho"}, enemies: []string{"karaho", "shaolan"},
		gather: []string{"silex", "pierre", "fruits_et_legumes", "os"}, offering: []string{"pierre", "silex"}},
}

// ancientOrder is the order of the Ancients on the circle of devotions (top, then clockwise).
var ancientOrder = []string{"shaolan", "karaho", "inaho", "melanah", "mokona"}

var ancientSpecialityRe = regexp.MustCompile(`L'Ancien d(?:e |')\[\[(\w+)\]\] représente (?:l'|la |le )(\pL+)`)

// extractAncients extracts the Réveil des Anciens -> ancients.yaml.
func extractAncients(dir string, b *Bundle, log *Log) error {
	page, err := readPage(dir, "Réveil des Anciens")
	if err != nil {
		return err
	}
	speciality := map[string]string{}
	for _, m := range ancientSpecialityRe.FindAllStringSubmatch(page, -1) {
		speciality[ID(m[1])] = m[2]
	}
	aptitude := map[string]string{}
	for _, s := range sections(page) {
		if s.Title != "Les Aptitudes des Anciens" {
			continue
		}
		for _, row := range wikitext.Table(s.Body) {
			if len(row) >= 2 {
				if island := ID(wikitext.PlainText(row[0])); island != "" {
					aptitude[island] = ID(wikitext.PlainText(row[1]))
				}
			}
		}
	}
	apts := map[string]bool{}
	for _, a := range b.Aptitudes {
		if a.Ancient {
			apts[a.ID] = true
		}
	}
	items := map[string]bool{}
	for _, it := range b.Items {
		items[it.ID] = true
	}
	var out content.Ancients
	for i, id := range ancientOrder {
		g := ancientGuess[id]
		name := strings.ToUpper(id[:1]) + id[1:]
		of := "de " + name
		if strings.ContainsRune("aeiouy", rune(id[0])) {
			of = "d'" + name
		}
		a := content.Ancient{
			ID: id, Name: name, Island: id, Speciality: speciality[id], Aptitude: aptitude[id],
			Idol: ID("Idole " + of), Monument: ID("Monument " + of), Image: fileName("Statue de l'ancien " + of + ".gif"),
			Allies: g.allies, Enemies: g.enemies, RelationsSource: "retro",
			Gather: g.gather, Combat: g.combat, Offering: g.offering, OfferingSource: "guess",
			Help: content.Action{ID: "proposer_son_aide_" + id, Name: "Proposer son aide", RetroID: 5100 + i, RetroIDSource: "guess",
				Image: fileName("Statue de l'ancien " + of + ".gif"), Kind: "ancien_aide", Source: "wiki"},
			Offer: content.Action{ID: "faire_une_offrande_" + id, Name: "Faire une offrande", RetroID: 5110 + i, RetroIDSource: "guess",
				Image: "Donner_les_offrandes.gif", Kind: "ancien_offrande", Source: "wiki"},
			Prayer: content.Action{ID: "faire_une_priere_" + id, Name: "Faire une prière à l'Ancien " + of, RetroID: 5120 + i, RetroIDSource: "guess",
				Image: fileName("Idole " + of + ".gif"), Kind: "ancien_priere", CampOnly: true, Source: "wiki"},
			Source: "wiki",
		}
		if a.Speciality == "" || !apts[a.Aptitude] || !items[a.Idol] || !items[a.Monument] {
			return fmt.Errorf("Réveil des Anciens.wiki: %s: speciality %q, aptitude %q, idol %q, monument %q", id, a.Speciality, a.Aptitude, a.Idol, a.Monument)
		}
		out.List = append(out.List, a)
	}
	log.Add(topicAncients, "alliés et ennemis lus sur Cercle_des_Devotions.gif (retro) ; l'image donne « médecin » à Mokona et « chasseur » à Karaho, le wiki l'inverse : le wiki (aptitudes, idoles) est gardé")
	log.Add(topicAncients, "contenu des offrandes guess (ressources du monument de l'Ancien) ; bonus chiffrés des aptitudes dans config.yaml (ancients.bonus_per_point)")
	if b.Files == nil {
		b.Files = map[string]any{}
	}
	b.Files["ancients.yaml"] = out
	return nil
}
