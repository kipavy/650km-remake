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
	cellRe          = regexp.MustCompile(`\b([A-I])\s*-?\s*([1-9])\b`)
	terrainLinkRe   = regexp.MustCompile(`\[\[Terrains#([^|\]]+)`)
	startIslandID   = "shaolan"
	topicIslands    = "Îles"
	topicIslandChk  = "Îles : contrôle croisé avec les pages d'île"
	topicIslandFill = "Îles : cases sans coordonnées"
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
				continue // filled by fillUncovered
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

	fillUncovered(&is, counts, byID, log)

	got := map[string]int{}
	for _, row := range is.Grid {
		for _, id := range row {
			got[id]++
		}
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

const beachID = "plage"

// fillUncovered gives every cell no terrain sheet covers one of the terrains
// whose island-page count is short of the coordinates found. When a single
// terrain is short by exactly the number of empty cells the result is certain
// (source wiki); otherwise cells are placed by a heuristic and the island is
// marked source guess:
//   - empty cells are split into coastal ones (outer ring, or next to a marine
//     terrain) and inland ones, each in reading order;
//   - plage takes coastal cells first, then marine terrains the remaining
//     coastal cells, then the other land terrains (largest shortfall first)
//     take inland cells first;
//   - shortfalls beyond the empty cells are dropped, extra empty cells become plage.
func fillUncovered(is *content.Island, counts map[string]int, byID map[string]terrainSheet, log *Log) {
	var coastal, inland []string
	have := map[string]int{}
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			id := is.Grid[r][c]
			if id != "" {
				have[id]++
				continue
			}
			label := content.CellLabel(r, c)
			if r == 0 || r == 8 || c == 0 || c == 8 || nextToMarine(is, r, c, byID) {
				coastal = append(coastal, label)
			} else {
				inland = append(inland, label)
			}
		}
	}
	empty := len(coastal) + len(inland)
	if empty == 0 {
		return
	}
	short := map[string]int{}
	total := 0
	for id, n := range counts {
		if d := n - have[id]; d > 0 {
			short[id] = d
			total += d
		}
	}
	if len(short) == 1 && total == empty {
		for id := range short {
			for _, l := range append(coastal, inland...) {
				set(is, l, id)
			}
			log.Add(topicIslandFill, "%s : %d cases sans coordonnées, seul %s manque (%d) : rempli avec certitude (wiki)", is.Name, empty, id, short[id])
		}
		return
	}

	is.Source = "guess"
	var marines, lands []string
	for _, id := range sortedKeys(short) {
		switch {
		case id == beachID:
		case byID[id].Marine:
			marines = append(marines, id)
		default:
			lands = append(lands, id)
		}
	}
	sort.SliceStable(lands, func(i, j int) bool { return short[lands[i]] > short[lands[j]] })
	take := func(id string, n int, first, then *[]string) int {
		placed := 0
		for _, q := range []*[]string{first, then} {
			for placed < n && len(*q) > 0 {
				set(is, (*q)[0], id)
				*q = (*q)[1:]
				placed++
			}
		}
		return placed
	}
	var parts []string
	place := func(id string, first, then *[]string) {
		got := take(id, short[id], first, then)
		parts = append(parts, fmt.Sprintf("%s %d/%d", id, got, short[id]))
	}
	if short[beachID] > 0 {
		place(beachID, &coastal, &inland)
	}
	for _, id := range marines {
		place(id, &coastal, &inland)
	}
	for _, id := range lands {
		place(id, &inland, &coastal)
	}
	if left := len(coastal) + len(inland); left > 0 {
		take(beachID, left, &coastal, &inland)
		parts = append(parts, fmt.Sprintf("%d cases restantes en %s", left, beachID))
	}
	log.Add(topicIslandFill, "%s : %d cases sans coordonnées, manques %v ; placement heuristique (guess) : %s",
		is.Name, empty, short, strings.Join(parts, ", "))
}

func nextToMarine(is *content.Island, r, c int, byID map[string]terrainSheet) bool {
	for dr := -1; dr <= 1; dr++ {
		for dc := -1; dc <= 1; dc++ {
			rr, cc := r+dr, c+dc
			if rr < 0 || rr > 8 || cc < 0 || cc > 8 || (dr == 0 && dc == 0) {
				continue
			}
			if byID[is.Grid[rr][cc]].Marine {
				return true
			}
		}
	}
	return false
}

func set(is *content.Island, label, id string) {
	r, c, _ := content.ParseCell(label)
	is.Grid[r][c] = id
}
