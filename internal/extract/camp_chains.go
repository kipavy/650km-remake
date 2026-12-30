package extract

import (
	"fmt"
	"regexp"
	"strings"

	"km650/internal/content"
	"km650/internal/wikitext"
)

// campPage is the wiki page of the camp elements.
const campPage = "Équipement du campement"

// campBaseChains are the evolution chains of the « Équipement de base » of Équipement du campement.wiki. The page has one
// table per level (Niveau 1..7) and does not say which row of a level follows which row of the previous one, nor in a
// stable order (muret before digue at level 1, after it at level 2): the families are read from the names and the
// descriptions (« permet d'encaisser les inondations » digue → parapet, « contre la faune » muret → mur). The links that a
// capture of the retro shows (campement.html: the image of the next element beside « Evoluer ») are marked retro. The
// extraction checks that every link goes from a level N to a level N+1 of the page.
var campBaseChains = [][]string{
	{"abri_de_fortune", "abri_en_bois", "abri_en_pierre", "abri_renforce_en_pierre_et_en_tole", "abri_en_tole", "abri_en_tole_renforce", "abri_en_brique"},
	{"barriere_en_bois", "barriere_en_bois_renforcee", "barriere_en_tole", "barriere_en_tole_barbelee", "barriere_en_tole_renforcee", "barriere_en_tole_renforcee_barbelee"},
	{"muret_de_pierre", "muret_de_pierre_renforce", "mur_de_tole", "mur_de_tole_renforce", "mur_blinde", "mur_blinde_renforce", "mur_en_brique"},
	{"digue_de_retenue", "digue_de_retenue_renforcee", "parapet_en_pierre", "parapet_en_tole", "parapet_en_tole_renforce", "parapet_en_tole_blinde", "parapet_en_brique"},
	{"douche", "douche_fermee", "douche_en_pierre", "douche_en_pierre_fermee", "douche_en_tole", "douche_en_tole_renforcee", "douche_en_brique"},
	{"recuperateur_d_eau", "recuperateur_d_eau_propre", "recuperateur_d_eau_filtree", "recuperateur_d_eau_filtree_pure", "recuperateur_d_eau_limpide", "recuperateur_d_eau_limpide_filtree", "recuperateur_d_eau_en_brique"},
	{"toit_de_feuilles", "toit_de_bois", "toit_de_bois_renforce", "toit_en_tole", "toit_en_tole_renforce", "toit_en_tole_blinde", "toit_en_tuile"},
}

// campChainsRetro are the evolution links seen in a capture (joueur/pages …2026-11-29T22-59-38-622Z-goto-jeu_campement.html:
// « Evoluer » with the image of abri en bois, douche fermée, récupérateur d'eau propre).
var campChainsRetro = map[string]string{
	"abri_de_fortune":    "abri_en_bois",
	"douche":             "douche_fermee",
	"recuperateur_d_eau": "recuperateur_d_eau_propre",
}

var (
	// « Ce niveau est disponible que si tous les autres équipements de base sont au Niveau 2 et avec au moins 1 point de
	// l'aptitude Construction. »
	campLevelCondRe = regexp.MustCompile(`(?i)équipements de base sont au Niveau\s*(\d+) et avec au moins\s*(\d+) points? de l'aptitude ([^.\n]+)`)
	// « Tous les équipements sont aux [[#Niveau 2|Niveau 2]] » (garde-manger)
	campAllLevelRe = regexp.MustCompile(`(?i)Tous les équipements sont aux\s*Niveau\s*(\d+)`)
	// « '''Maîtrise de la Terre''' : 20 », « '''Pêche :''' 10 »
	campAptitudeRe = regexp.MustCompile(`'''([^:\n]+?)\s*:?\s*'''\s*:?\s*(\d+)`)
	securityRe     = regexp.MustCompile(`Sécurité\s*:\s*\+?(\d+)`)
	resistanceRe   = regexp.MustCompile(`(?i)Résistance aux? maladies\s*:\s*\+(\d+)`)
)

// campChains adds to the camp elements their evolution chain, their security, whether they are base equipment and the
// conditions the wiki gives to build or evolve them (Équipement du campement.wiki).
func campChains(dir string, b *Bundle, log *Log) error {
	src, err := readPage(dir, campPage)
	if err != nil {
		return err
	}
	idx := map[string]int{}
	for i, it := range b.Items {
		idx[it.ID] = i
	}
	apts := map[string]bool{}
	for _, a := range b.Aptitudes {
		apts[a.ID] = true
	}
	aptitude := func(name string) (string, bool) {
		id := ID(name)
		return id, apts[id]
	}
	item := func(id string) (*content.Item, error) {
		i, ok := idx[id]
		if !ok || b.Items[i].Category != "camp" {
			return nil, fmt.Errorf("extract: camp chain element %q is not a camp item of %s", id, campPage)
		}
		return &b.Items[i], nil
	}
	link := func(from, to, source string) error {
		f, err := item(from)
		if err != nil {
			return err
		}
		t, err := item(to)
		if err != nil {
			return err
		}
		if f.Level == 0 || t.Level != f.Level+1 {
			return fmt.Errorf("extract: camp chain %s (level %d) → %s (level %d) is not between successive levels", from, f.Level, to, t.Level)
		}
		if f.EvolvesTo != "" || t.EvolvesFrom != "" {
			return fmt.Errorf("extract: camp chain %s → %s: element already chained", from, to)
		}
		f.EvolvesTo, f.EvolvesSource = to, source
		t.EvolvesFrom = from
		return nil
	}

	for _, s := range sections(src) {
		base := s.under("Équipement de base")
		cond := campLevelCondRe.FindStringSubmatch(strings.SplitN(s.Body, "{|", 2)[0])
		for _, table := range wikitext.Tables(s.Body) {
			if len(table) < 2 {
				continue
			}
			unlock := -1
			for i, h := range table[0] {
				if ID(wikitext.PlainText(h)) == "se_debloque_avec" {
					unlock = i
				}
			}
			prev, prevLevel := "", 0
			for _, row := range table[1:] {
				m := itemNameRe.FindStringSubmatch(strings.Join(row, "\n"))
				if m == nil {
					continue
				}
				id := ID(wikitext.PlainText(m[1]))
				i, ok := idx[id]
				if !ok || b.Items[i].Category != "camp" {
					continue
				}
				it := &b.Items[i]
				if sm := securityRe.FindStringSubmatch(strings.Join(row, "\n")); sm != nil {
					it.Security = atoi(sm[1])
				}
				if rm := resistanceRe.FindStringSubmatch(strings.Join(row, "\n")); rm != nil {
					it.Resistance = atoi(rm[1])
				}
				it.Firepit = strings.HasPrefix(id, "protege_feu")
				if base {
					it.CampBase = true
					if cond != nil {
						apt, ok := aptitude(strings.TrimSpace(cond[3]))
						if !ok {
							return fmt.Errorf("extract: %s, %s: unknown aptitude %q", campPage, s.Title, cond[3])
						}
						it.RequiresBaseLevel = atoi(cond[1])
						it.RequiresAptitudes = map[string]int{apt: atoi(cond[2])}
					}
				}
				if unlock >= 0 && unlock < len(row) {
					cell := row[unlock]
					if am := campAllLevelRe.FindStringSubmatch(wikitext.PlainText(cell)); am != nil {
						it.RequiresBaseLevel = atoi(am[1])
					}
					for _, am := range campAptitudeRe.FindAllStringSubmatch(cell, -1) {
						apt, ok := aptitude(am[1])
						if !ok {
							log.Add("Non modélisé", "%s : condition « %s : %s » (aptitude inconnue) non modélisée", id, am[1], am[2])
							continue
						}
						if it.RequiresAptitudes == nil {
							it.RequiresAptitudes = map[string]int{}
						}
						it.RequiresAptitudes[apt] = atoi(am[2])
					}
				}
				// Outside the base equipment, an evolution is the next row of the same table, one level up
				// (bassin de pisciculture → à bac, jardin → jardin botanique → potager, protège feu → renforcé…).
				if !base && prev != "" && it.Level == prevLevel+1 && it.Level > 1 {
					if err := link(prev, id, "wiki"); err != nil {
						return err
					}
				}
				prev, prevLevel = id, it.Level
			}
		}
	}
	for _, chain := range campBaseChains {
		for k := 0; k+1 < len(chain); k++ {
			source := "wiki"
			if campChainsRetro[chain[k]] == chain[k+1] {
				source = "retro"
			}
			if err := link(chain[k], chain[k+1], source); err != nil {
				return err
			}
		}
	}
	for from, to := range campChainsRetro {
		if b.Items[idx[from]].EvolvesTo != to {
			return fmt.Errorf("extract: retro camp chain %s → %s missing from campBaseChains", from, to)
		}
	}
	for _, it := range b.Items {
		if it.Category == "camp" && it.CampBase && it.EvolvesTo == "" && it.EvolvesFrom == "" {
			return fmt.Errorf("extract: base camp element %q is in no chain of campBaseChains", it.ID)
		}
	}
	return nil
}
