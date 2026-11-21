package extract

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"km650/internal/content"
	"km650/internal/wikitext"
)

var (
	cellRe         = regexp.MustCompile(`\b([A-I])\s*-?\s*([1-9])\b`)
	terrainLinkRe  = regexp.MustCompile(`\[\[Terrains#([^|\]]+)`)
	startIslandID  = "shaolan"
	topicIslands   = "Îles"
	topicIslandChk = "Îles : contrôle croisé avec les pages d'île"
)

func parseCells(s string) []string {
	var out []string
	for _, m := range cellRe.FindAllStringSubmatch(s, -1) {
		out = appendUnique(out, m[1]+m[2])
	}
	return out
}

// Islands builds the 9x9 grid of every island from the cn<Island> fields of Terrains.wiki.
func Islands(dir string) ([]content.Island, error) {
	return islands(dir, nil)
}

func islands(dir string, log *Log) ([]content.Island, error) {
	sheets, err := terrainSheets(dir)
	if err != nil {
		return nil, err
	}
	byID := map[string]terrainSheet{}
	for _, s := range sheets {
		byID[s.ID] = s
	}
	var out []content.Island
	for _, name := range islandNames {
		is, ok, err := island(dir, name, sheets, byID, log)
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, is)
		}
	}
	return out, nil
}

func island(dir, name string, sheets []terrainSheet, byID map[string]terrainSheet, log *Log) (content.Island, bool, error) {
	is := content.Island{ID: ID(name), Name: name, Start: ID(name) == startIslandID, Special: map[string]string{}, Source: "wiki"}
	cells := map[string][]string{} // terrain id -> cells, from Terrains.wiki
	var order []string
	for _, s := range sheets {
		if raw, ok := s.Cells[name]; ok {
			if c := parseCells(raw); len(c) > 0 {
				cells[s.ID] = c
				order = append(order, s.ID)
			}
		}
	}
	if len(cells) == 0 {
		log.Add(topicIslands, "%s : aucune coordonnée dans Terrains.wiki (ses terrains enneigés n'y ont pas de fiche) ; île non générée", name)
		return is, false, nil
	}

	page, err := readPage(dir, name)
	if err != nil {
		return is, false, err
	}
	counts, rares := islandPageTables(page)
	for _, id := range sortedKeys(rares) {
		if _, known := byID[id]; !known {
			log.Add(topicIslandChk, "%s : terrain rare %q de la page d'île inconnu de Terrains.wiki", name, id)
			continue
		}
		got, want := cells[id], rares[id]
		if !sameSet(got, want) {
			log.Add(topicIslandChk, "%s : %s en %s dans Terrains.wiki, en %s sur %s.wiki ; corrigé d'après la page d'île",
				name, id, strings.Join(got, ", "), strings.Join(want, ", "), name)
			if _, ok := cells[id]; !ok {
				order = append(order, id)
			}
			cells[id] = want
		}
	}
	for _, id := range order {
		if k := byID[id].Kind; (k == rare || k == special) && rares[id] == nil {
			log.Add(topicIslandChk, "%s : %s (%s) absent du tableau des terrains rares de %s.wiki ; conservé", name, id, strings.Join(cells[id], ", "), name)
		}
	}

	claims := map[string][]string{}
	for _, id := range order {
		s := byID[id]
		for _, c := range cells[id] {
			if s.Overlay {
				if prev, ok := is.Special[c]; ok && prev != id {
					log.Add(topicIslands, "%s %s : lieu %s posé sur %s ; special garde %s", name, c, id, prev, id)
				}
				is.Special[c] = id
				continue
			}
			claims[c] = append(claims[c], id)
		}
	}
	for r := 0; r < 9; r++ {
		for col := 0; col < 9; col++ {
			label := content.CellLabel(r, col)
			ids := claims[label]
			switch {
			case len(ids) == 0:
				is.Grid[r][col] = Ocean.ID
				continue
			case len(ids) > 1:
				win := ids[0]
				for _, id := range ids {
					if k := byID[id].Kind; k == rare || k == special {
						win = id
					}
				}
				log.Add(topicIslands, "%s %s revendiquée par %s ; %s l'emporte", name, label, strings.Join(ids, " et "), win)
				ids = []string{win}
			}
			id := ids[0]
			is.Grid[r][col] = id
			if k := byID[id].Kind; k == rare || k == special {
				if prev, ok := is.Special[label]; ok {
					log.Add(topicIslands, "%s %s : %s sous le lieu %s ; special garde %s", name, label, id, prev, prev)
				} else {
					is.Special[label] = id
				}
			}
		}
	}

	got := map[string]int{}
	for _, row := range is.Grid {
		for _, id := range row {
			got[id]++
		}
	}
	if got[Ocean.ID] > 0 {
		log.Add(topicIslands, "%s : %d cases sans aucune fiche terrain deviennent %s (guess)", name, got[Ocean.ID], Ocean.ID)
	}
	for _, id := range sortedKeys(counts) {
		if counts[id] != got[id] {
			log.Add(topicIslandChk, "%s : %s compte %d sur %s.wiki, %d dans la grille", name, id, counts[id], name, got[id])
		}
	}
	return is, true, nil
}

// islandPageTables reads the "Terrains" (counts) and "Terrains rares" (cells) tables of an island page.
func islandPageTables(page string) (counts map[string]int, rares map[string][]string) {
	counts, rares = map[string]int{}, map[string][]string{}
	for _, s := range sections(page) {
		switch s.Title {
		case "Terrains":
			for _, row := range wikitext.Table(s.Body) {
				if len(row) >= 3 && atoi(row[2]) > 0 {
					counts[terrainRef(row[1])] += atoi(row[2])
				}
			}
		case "Terrains rares":
			for _, row := range wikitext.Table(s.Body) {
				if len(row) >= 3 {
					if c := parseCells(row[2]); len(c) > 0 {
						rares[terrainRef(row[1])] = c
					}
				}
			}
		}
	}
	return counts, rares
}

func terrainRef(cell string) string {
	if m := terrainLinkRe.FindStringSubmatch(cell); m != nil {
		return ID(m[1])
	}
	id := ID(wikitext.PlainText(cell))
	if singular, ok := map[string]string{"collines": "colline", "montagnes": "montagne"}[id]; ok {
		return singular
	}
	return id
}

func sameSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	x := append([]string(nil), a...)
	y := append([]string(nil), b...)
	sort.Strings(x)
	sort.Strings(y)
	return fmt.Sprint(x) == fmt.Sprint(y)
}

func sortedKeys[T any](m map[string]T) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
