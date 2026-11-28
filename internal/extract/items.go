package extract

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"km650/internal/content"
	"km650/internal/wikitext"
)

const (
	refPattern  = `(\{\{[Oo]bjet\|[^}]*\}\}|\[\[(?:Image|Fichier|File):[^\]]*\]\])`
	hoursPerDay = 24
)

var (
	statRe         = regexp.MustCompile(`(Attaque|Défense|Chasse)\s*:\s*([+-])\s*(\d+)`)
	fishRe         = regexp.MustCompile(`([+-])\s*(\d+)\s*Pêche`)
	usesRe         = regexp.MustCompile(`Durée\s*:\s*(\d+)\s*Actions?`)
	durationRe     = regexp.MustCompile(`Durée\s*:\s*(\d+)\s*(jours?|heures?)`)
	diseaseLinkRe  = regexp.MustCompile(`\[\[Maladies#([^|\]]+)[^\]]*\]\](\s*:\s*-\s*(\d+)\s*heures?)?`)
	diseaseLessRe  = regexp.MustCompile(`moins\s+(\d+)\s+heures?\s+(?:de\s+|d['’]\s*)([^\n|<\[]+)`)
	gatherAfterRe  = regexp.MustCompile(`Ramassage\s*(?:de\s*)?\[?` + refPattern + `\s*:\s*\+\s*(\d+)\s*%`)
	gatherBeforeRe = regexp.MustCompile(`\+\s*(\d+)\s*%\s*Ramassage\s*:\s*` + refPattern)
	gatherTimesRe  = regexp.MustCompile(`x(\d+(?:[.,]\d+)?)\s*Ramassage\s*:\s*((?:` + refPattern + `\s*)+)`)
	refRe          = regexp.MustCompile(refPattern)
)

// itemStats reads "Attaque: +7", "Défense : -2", "Chasse: +1" and "+5 Pêche"
// (with "Durée: 15 Actions Pêche" as durability) from an item's effect text.
func itemStats(it *content.Item, text string) {
	for _, m := range statRe.FindAllStringSubmatch(text, -1) {
		n := atoi(m[3])
		if m[2] == "-" {
			n = -n
		}
		switch m[1] {
		case "Attaque":
			it.Attack = n
		case "Défense":
			it.Defense = n
		case "Chasse":
			it.Hunt = n
		}
	}
	if m := fishRe.FindStringSubmatch(text); m != nil {
		it.Fish = atoi(m[2])
		if m[1] == "-" {
			it.Fish = -it.Fish
		}
		if u := usesRe.FindStringSubmatch(text); u != nil && it.Durability == 0 {
			it.Durability = atoi(u[1])
		}
	}
}

// gatherRef is one gathering bonus as written on the wiki, before the
// resource name is resolved to an id.
type gatherRef struct {
	Names []string
	Bonus float64
}

// rawUse is an item's use effect with unresolved resource references.
type rawUse struct {
	content.ItemUse
	GatherRefs []gatherRef
}

// itemUse reads the effect of using an item: vitals ("Énergie : +30%"), cured
// diseases ("Soigne la [[Maladies#Fièvre|...]]", "moins 10 heures de Fièvre"),
// leaving the coma, and timed gathering bonuses. It returns nil when the text
// has none of them.
func itemUse(text string) *rawUse {
	u := &rawUse{}
	for _, m := range eatRe.FindAllStringSubmatch(text, -1) {
		if u.Vital == nil {
			u.Vital = map[content.Vital]int{}
		}
		u.Vital[vitals[ID(m[1])]] = atoi(strings.TrimPrefix(m[2], "+"))
	}
	for _, m := range diseaseLinkRe.FindAllStringSubmatch(text, -1) {
		u.Cures = appendUnique(u.Cures, ID(cleanName(m[1])))
		if m[3] != "" {
			u.ReduceDiseaseHours = atoi(m[3])
		}
	}
	for _, m := range diseaseLessRe.FindAllStringSubmatch(text, -1) {
		u.Cures = appendUnique(u.Cures, ID(m[2]))
		u.ReduceDiseaseHours = atoi(m[1])
	}
	if strings.Contains(text, "sortir du coma") {
		u.LeaveComa = true
	}
	for _, m := range gatherAfterRe.FindAllStringSubmatch(text, -1) {
		u.GatherRefs = append(u.GatherRefs, gatherRef{refNames(m[1]), float64(atoi(m[2])) / 100})
	}
	for _, m := range gatherBeforeRe.FindAllStringSubmatch(text, -1) {
		u.GatherRefs = append(u.GatherRefs, gatherRef{refNames(m[2]), float64(atoi(m[1])) / 100})
	}
	for _, m := range gatherTimesRe.FindAllStringSubmatch(text, -1) {
		times, _ := strconv.ParseFloat(strings.ReplaceAll(m[1], ",", "."), 64)
		for _, ref := range refRe.FindAllString(m[2], -1) {
			u.GatherRefs = append(u.GatherRefs, gatherRef{refNames(ref), times - 1})
		}
	}
	if len(u.GatherRefs) > 0 {
		if m := durationRe.FindStringSubmatch(text); m != nil {
			u.DurationHours = atoi(m[1])
			if strings.HasPrefix(m[2], "jour") {
				u.DurationHours *= hoursPerDay
			}
		}
	}
	if u.Vital == nil && u.Cures == nil && !u.LeaveComa && u.GatherRefs == nil {
		return nil
	}
	return u
}

const (
	guaranaItem      = "graines_de_guarana"
	guaranaMaxEnergy = 50
)

// resolveItemRefs sets the ammunition and use of it from the raw wiki references.
func resolveItemRefs(r rawItem, it content.Item, resolve func(ingredient) string, isResource map[string]bool, log *Log) content.Item {
	for _, names := range r.AmmoRefs {
		if id := resolve(ingredient{Names: names}); id != "" {
			it.Ammo = appendUnique(it.Ammo, id)
		} else {
			log.Add(topicItems, "%s : munition %q inconnue, ignorée", it.ID, strings.Join(names, " / "))
		}
	}
	if r.RawUse == nil {
		return it
	}
	u := r.RawUse.ItemUse
	for _, g := range r.RawUse.GatherRefs {
		id := resolve(ingredient{Names: g.Names})
		if !isResource[id] {
			log.Add("Non modélisé", "%s : bonus de ramassage sur %q ignoré (pas une ressource)", it.ID, strings.Join(g.Names, " / "))
			continue
		}
		if u.Gather == nil {
			u.Gather = map[string]float64{}
		}
		u.Gather[id] = g.Bonus
	}
	if u.Gather != nil && u.DurationHours == 0 {
		log.Add(topicItems, "%s : bonus de ramassage sans durée lisible, ignoré", it.ID)
		u.Gather = nil
	}
	if it.ID == guaranaItem && u.Vital[content.Energie] > 0 {
		// boutique.html:300 (retro): « +50 % énergie si énergie ≤ 50 % ».
		u.MaxEnergy, it.Source = guaranaMaxEnergy, "retro"
		log.Add("Corrections", "%s : effet seulement si énergie ≤ %d %% (retro, boutique.html:300), le wiki n'en parle pas", it.ID, guaranaMaxEnergy)
	}
	if u.Vital == nil && u.Cures == nil && !u.LeaveComa && u.Gather == nil {
		return it
	}
	if u.Gather == nil {
		u.DurationHours = 0
	}
	it.Use = &u
	return it
}

var weaponTypeRe = regexp.MustCompile(`Type\s*:\s*arme\s+(?:de\s+|d['’]\s*|à\s+)([^'\n<]+)`)

// weaponTypes maps the wiki "Type: arme …" text to WeaponType. A thrown
// weapon ("arme de jet", boomerang) counts as distance.
var weaponTypes = map[string]string{
	"hast": "hast", "distance": "distance", "jet": "distance", "corps_a_corps": "corps_a_corps",
}

func weaponType(text string) string {
	if m := weaponTypeRe.FindStringSubmatch(text); m != nil {
		return weaponTypes[ID(m[1])]
	}
	return ""
}

const (
	idolPage    = "Artefacts spéciaux"
	idolSection = "Idoles des Anciens"
	ancients    = 5 // Réveil des Anciens: one Ancient, idol and aptitude per starting island
)

// idolGainRe reads the « Effet » cell of an idol: "+1 [[Aptitudes#Génie_logistique|Génie logistique]]".
var idolGainRe = regexp.MustCompile(`\+\s*(\d+)\s*\[\[Aptitudes#[^|\]]*\|([^\]]+)\]\]`)

// idolItems extracts the idols of the Ancients (Artefacts spéciaux, « Idoles des Anciens »): single-use artefacts that
// raise an aptitude of the Ancients for good. Their use is modelled (ItemUse.Aptitude); how they are obtained (the
// prayer at a monument) is plan 4c.
func idolItems(dir string, log *Log) ([]content.Item, error) {
	src, err := readPage(dir, idolPage)
	if err != nil {
		return nil, err
	}
	var out []content.Item
	for _, s := range sections(src) {
		if s.Title != idolSection {
			continue
		}
		for _, r := range wikitext.Table(s.Body) {
			if len(r) < 3 {
				continue
			}
			m := itemNameRe.FindStringSubmatch(r[1])
			g := idolGainRe.FindStringSubmatch(r[2])
			if m == nil || g == nil {
				continue
			}
			name := strings.TrimSpace(wikitext.PlainText(m[1]))
			out = append(out, content.Item{ID: ID(name), Name: name, Image: firstFile(r[0]), Category: artefact, Subcategory: "speciaux",
				Use: &content.ItemUse{Aptitude: map[string]int{ID(g[2]): atoi(g[1])}}, Source: "wiki"})
		}
	}
	if len(out) != ancients {
		return nil, fmt.Errorf("extract: %d idols in %s, want %d", len(out), idolPage, ancients)
	}
	log.Add("Valeurs devinées", "idoles des Anciens : retro_id d'objet 3061 à 3065 (guess) ; elles s'obtiennent par la prière (plan 4c), rien ne les donne encore")
	return out, nil
}
