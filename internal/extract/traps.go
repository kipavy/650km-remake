package extract

import (
	"regexp"

	"km650/internal/content"
	"km650/internal/wikitext"
)

// trapFamily names the place and collect actions of a trap family. Actions.wiki
// draws them with icons whose names do not match the terrain sheets, so the ids
// follow Terrains.wiki ("Poser un piège.gif" for the collets) and the names and
// icons follow Actions.wiki and the archived images.
type trapFamily struct {
	place, placeName, placeImage       string
	collect, collectName, collectImage string
}

// trapFamilies is keyed by the first item of a "Nécessite" cell of the Pièges tables.
var trapFamilies = map[string]trapFamily{
	"collet": {"poser_un_piege", "Poser un collet", "Poser_un_collet.gif",
		"relever_un_piege", "Relever un collet", "Relever_un_collet.gif"},
	"piege_a_loup": {"poser_un_piege_a_loup", "Poser un piège à loup", "Poser_un_piège_à_loup.gif",
		"relever_un_piege_a_loup", "Relever un piège à loup", "Relever_un_piège_à_loup.gif"},
	// no icon archived for the bear pit
	"fosse_a_ours": {"creuser_votre_fosse_a_ours", "Creuser votre fosse à ours", "",
		"verifier_le_contenu_de_votre_fosse_a_ours", "Vérifier le contenu de votre fosse à ours", ""},
	"petit_filet_de_peche": {"poser_un_filet", "Poser un filet", "Poser_un_filet.gif",
		"relever_un_filet", "Relever un filet", "Relever_un_filet.gif"},
	"panier_de_crabes": {"poser_votre_panier_de_crabes", "Poser votre panier de crabes", "Poser_votre_panier_de_crabes.gif",
		"verifier_le_contenu_de_votre_panier_de_crabes", "Vérifier le contenu de votre panier de crabes", "Vérifier_le_contenu_de_votre_panier_de_crabes.gif"},
}

// trapTable reads one table of the Actions.wiki « Pièges » section: the subject
// resource is what the traps yield, each "Nécessite" cell lists the traps of a family.
// Placing and collecting cost no energy (Actions.wiki; the 5 % of forum:41550 is
// the config's traps.place_energy).
func trapTable(table [][]string, isResource map[string]bool, log *Log) []content.Action {
	if len(table) == 0 || len(table[0]) < 2 {
		return nil
	}
	subject := ID(stem(firstFile(table[0][0])))
	if !isResource[subject] {
		log.Add("Non modélisé", "Actions.wiki « Pièges » : ressource %q inconnue, table ignorée", subject)
		return nil
	}
	var out []content.Action
	for _, row := range table {
		label := -1
		for i, c := range row {
			if ID(wikitext.PlainText(c)) == "necessite" {
				label = i
			}
		}
		if label < 0 {
			continue
		}
		for _, cell := range row[label+1:] {
			alts := fileLinkRe.FindAllString(cell, -1)
			if len(alts) == 0 {
				continue
			}
			var items []string
			for _, ref := range alts {
				items = append(items, ID(refNames(ref)[0]))
			}
			f, ok := trapFamilies[items[0]]
			if !ok {
				log.Add("Non modélisé", "Actions.wiki « Pièges » : famille de pièges %v inconnue, ignorée", items)
				continue
			}
			out = append(out,
				content.Action{ID: f.place, Name: f.placeName, Image: f.placeImage, Kind: "trap_place", Yields: subject, Items: items, Source: "wiki"},
				content.Action{ID: f.collect, Name: f.collectName, Image: f.collectImage, Kind: "trap_collect", Yields: subject, Items: append([]string(nil), items...), Source: "wiki"})
		}
	}
	return out
}

// terrainOtherActions are the « Autre(s) : » lines of Terrains.wiki that name trap actions in prose.
var terrainOtherActions = []struct {
	re  *regexp.Regexp
	ids []string
}{
	{regexp.MustCompile(`Creuser\s*/\s*Vérifier le contenu de votre fosse`), []string{"creuser_votre_fosse_a_ours", "verifier_le_contenu_de_votre_fosse_a_ours"}},
	{regexp.MustCompile(`Poser\s*/\s*Vérifier le contenu de votre panier`), []string{"poser_votre_panier_de_crabes", "verifier_le_contenu_de_votre_panier_de_crabes"}},
	{regexp.MustCompile(`Poser\s*/\s*Relever un piège à loup`), []string{"poser_un_piege_a_loup", "relever_un_piege_a_loup"}},
}
