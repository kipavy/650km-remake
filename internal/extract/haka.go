package extract

// Plan 4a owns this file.

import (
	"fmt"
	"regexp"
	"strings"

	"km650/internal/content"
	"km650/internal/wikitext"
)

const (
	hakaPage          = "Pirogue de Haka"
	hakaCommonSection = "Objets communs"
	hakaCommonOffers  = 24 // rows of the table « Objets communs »
)

// hakaQuestOffers transcribes the quest offers of the list at the end of the page (« 100 points pour un gant vert »):
// the object as written there, its id, and the quest that unlocks it (« Au voleur ! », « La chasse aux animaux
// dangereux »). The avis de recherche costs 10 points per level (its icon « (niveau_*_10)_PA... » and Au voleur !.wiki).
var hakaQuestOffers = []struct {
	name, item, quest string
	perLevel          bool
}{
	{"avis de recherche", "avis_de_recherche", "au_voleur", true},
	{"gant vert", "gant_vert", "la_chasse_aux_animaux_dangereux", false},
	{"parchemin taché de rouge", "parchemin_tachete_de_rouge", "la_chasse_aux_animaux_dangereux", false},
}

// hakaItems are the objects Haka trades that the other data files do not define: name and wiki page.
var hakaItems = [][2]string{
	{"Sac de plantes", "Artefacts de ressource"},
	{"Savon de Marseille", "Artefacts de caractéristiques"},
	{"Loupe", "Artefacts de ressource"},
	{"Boîte de thé", "Artefacts de caractéristiques"},
	{"Kit de couture", "Artefacts d'amélioration"},
}

var (
	hakaQtyRe   = regexp.MustCompile(`^(\d[\d  ]*?)\s+(\S.*)$`)
	hakaPriceRe = regexp.MustCompile(`^(\d{1,3}(?:[  ]\d{3})*)\s*Points d'aventure\s*(.*)$`)
	hakaQuestRe = regexp.MustCompile(`^\*\s*(\d+) points?(?: d'aventure)? (?:contre|pour) (?:un|une|1) (.+?)\s*$`)
)

func hakaNumber(s string) int { return atoi(strings.NewReplacer(" ", "", " ", "").Replace(s)) }

// extractHaka extracts the Pirogue de Haka catalogue -> haka.yaml.
func extractHaka(dir string, b *Bundle, log *Log) error {
	src, err := readPage(dir, hakaPage)
	if err != nil {
		return err
	}
	known := knownIDs(b)
	var h content.Haka
	if h.Items, err = worldArtefacts(dir, hakaItems, known); err != nil {
		return err
	}
	images := objectImages(b)
	for _, it := range h.Items {
		known[it.ID], images[it.ID] = true, it.Image
	}
	have := archivedImages(dir)
	icon := func(file, item string) string {
		file = stripFormat(file)
		if have != nil && !have[file] && have[strings.ReplaceAll(file, "*", "_")] {
			file = strings.ReplaceAll(file, "*", "_") // the archive cannot name a file with a star
		}
		if file == "" {
			return images[item] // guess: no action icon on the wiki
		}
		return file
	}
	retroID := content.HakaRetroIDMin
	add := func(o content.HakaOffer) error {
		if !known[o.Item] {
			return fmt.Errorf("extract: Haka offer of unknown object %q", o.Item)
		}
		o.ID, o.RetroID, o.RetroIDSource, o.Source = "haka_"+o.Item, retroID, "guess", "wiki"
		retroID++
		h.Offers = append(h.Offers, o)
		return nil
	}

	var rows [][]string
	for _, s := range sections(src) {
		if s.Title == hakaCommonSection {
			rows = wikitext.Table(s.Body)
		}
	}
	for _, r := range rows {
		if len(r) < 3 || strings.HasPrefix(strings.TrimSpace(r[0]), "!") || strings.TrimSpace(r[1]) == "" {
			continue
		}
		q := hakaQtyRe.FindStringSubmatch(wikiPlain(r[1]))
		p := hakaPriceRe.FindStringSubmatch(wikiPlain(r[2]))
		if q == nil || p == nil {
			continue // header
		}
		o := content.HakaOffer{Item: ID(q[2]), Qty: hakaNumber(q[1]), Price: hakaNumber(p[1]), Note: strings.TrimSpace(p[2])}
		o.Image = icon(firstFile(r[0]), o.Item)
		if err := add(o); err != nil {
			return err
		}
	}
	if len(h.Offers) != hakaCommonOffers {
		return fmt.Errorf("extract: %d common offers in %s, want %d", len(h.Offers), hakaPage, hakaCommonOffers)
	}

	lines := strings.Split(src, "\n")
	for _, qo := range hakaQuestOffers {
		found := false
		for i, l := range lines {
			m := hakaQuestRe.FindStringSubmatch(strings.TrimSpace(l))
			if m == nil || !strings.EqualFold(m[2], qo.name) || i+1 >= len(lines) {
				continue
			}
			o := content.HakaOffer{Item: qo.item, Qty: 1, Quest: qo.quest, Image: icon(firstFile(lines[i+1]), qo.item)}
			if qo.perLevel {
				o.PricePerLevel = atoi(m[1])
			} else {
				o.Price = atoi(m[1])
			}
			if err := add(o); err != nil {
				return err
			}
			found = true
			break
		}
		if !found {
			return fmt.Errorf("extract: Haka quest offer %q not found in %s", qo.name, hakaPage)
		}
	}
	// « Troquer 1 chariot vide en échange de 10 000 points d'aventure » (forum:45560), not in the wiki table.
	if err := add(content.HakaOffer{Item: "chariot_vide", Qty: 1, Price: 10000, Image: images["chariot_vide"]}); err != nil {
		return err
	}
	h.Offers[len(h.Offers)-1].Source = "forum"
	// The event of March 2008 (forum:29833, prices also in the wiki): four dishes for boîtes d'asticots. The days are those of
	// its topic, every year (guess).
	for _, d := range []struct {
		item string
		bait int
	}{{"haka_menu_1", 160}, {"haka_burger", 90}, {"haka_soda", 60}, {"haka_frites", 40}} {
		if err := add(content.HakaOffer{Item: d.item, Qty: 1, Bait: d.bait, From: "03-14", Until: "03-17", Image: images[d.item]}); err != nil {
			return err
		}
		h.Offers[len(h.Offers)-1].Source = "forum"
	}
	// « 200 points d'aventure contre 1 cageot de citrouilles », during the contest (internal/game/halloween.go, same days).
	if err := add(content.HakaOffer{Item: "cageot_de_citrouilles", Qty: 1, Price: 200, From: "10-31", Until: "11-14", Image: "Cageot_chez_haka.gif"}); err != nil {
		return err
	}
	// The race (internal/game/regatta.go, same days): the sails (wiki) and the gear of the engine (forum:30237); prices are guesses.
	for _, o := range []content.HakaOffer{{Item: "voile_fleur", Price: 50, Source: "wiki"}, {Item: "voile_pirate", Price: 50, Source: "wiki"}, {Item: "engrenage_parfait", Price: 100, Source: "forum"}} {
		src := o.Source
		o.Qty, o.From, o.Until, o.Image, o.Note = 1, "07-15", "07-29", images[o.Item], "Prix inconnu."
		if err := add(o); err != nil {
			return err
		}
		h.Offers[len(h.Offers)-1].Source = src
	}
	log.Add("Pirogue de Haka", "%d offres communes et %d offres de quête ; retro_id d'action %d à %d (guess)", hakaCommonOffers, len(hakaQuestOffers),
		content.HakaRetroIDMin, retroID-1)
	log.Add("Valeurs devinées", "Pirogue de Haka : %d offres tirées chaque lundi à 4:00 (haka.offers_per_week), troc à %d %% d'énergie (haka.energy)", 12, 0)
	if b.Files == nil {
		b.Files = map[string]any{}
	}
	b.Files["haka.yaml"] = h
	return nil
}

// objectImages maps the resources and items of the bundle, and the objects added by a world step, to their icon.
func objectImages(b *Bundle) map[string]string {
	out := map[string]string{}
	for _, r := range b.Resources {
		out[r.ID] = r.Image
	}
	for _, it := range b.Items {
		out[it.ID] = it.Image
	}
	if ev, ok := b.Files["events.yaml"].(content.Events); ok {
		for _, it := range ev.Items {
			out[it.ID] = it.Image
		}
	}
	return out
}
