package extract

import (
	"embed"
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
	topicIslandImg = "Îles : carte (image) contre Terrains.wiki"
)

func parseCells(s string) []string {
	var out []string
	for _, m := range cellRe.FindAllStringSubmatch(s, -1) {
		out = appendUnique(out, m[1]+m[2])
	}
	return out
}

// Islands builds every island from the transcription of its map image
// (grids/<island>.txt), cross-checked against the cn<Island> fields of
// Terrains.wiki, which also place the locations drawn on no map.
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
	is.MapImage, is.MapGrid = islandMap(is.ID, name)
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
	img, err := imageGrid(is.ID, byID)
	if err != nil {
		return is, false, err
	}
	counts, rares := islandPageTables(page)

	claims := map[string][]string{}
	for _, id := range order {
		s := byID[id]
		for _, c := range cells[id] {
			if s.Overlay { // shown by the wiki maps only: the cell keeps its terrain (name and actions)
				log.Add(topicIslands, "%s %s : lieu %s sans effet sur le terrain de la case (ne le remplace pas)", name, c, id)
				continue
			}
			claims[c] = append(claims[c], id)
		}
	}
	onImage := map[string]bool{}
	for r := 0; r < 9; r++ {
		for col := 0; col < 9; col++ {
			label := content.CellLabel(r, col)
			id := img[r][col]
			if label == "E3" && ID(name) == templeIsland {
				// The map is older than the temple. Without this cell it has 19 marais, for 18 in Namoha.wiki.
				id = claimWinner(claims[label], byID)
			}
			is.Grid[r][col] = id
			onImage[id] = true
			if wiki := claimWinner(claims[label], byID); wiki != "" && wiki != id {
				log.Add(topicIslandImg, "%s %s : %s sur la carte, %s dans Terrains.wiki ; la carte l'emporte", name, label, id, wiki)
			}
			if k := byID[id].Kind; k == rare || k == special {
				if prev, ok := is.Special[label]; ok {
					log.Add(topicIslands, "%s %s : %s sous le lieu %s ; special garde %s", name, label, id, prev, prev)
				} else {
					is.Special[label] = id
				}
			}
		}
	}
	// rare locations of Terrains.wiki that the map does not show at all are kept
	// as locations on top of the mapped terrain
	for _, id := range order {
		s := byID[id]
		if s.Overlay || (s.Kind != rare && s.Kind != special) || onImage[id] {
			continue
		}
		for _, c := range cells[id] {
			if _, ok := is.Special[c]; !ok {
				is.Special[c] = id
				r, col, _ := content.ParseCell(c)
				log.Add(topicIslandImg, "%s %s : %s absent de la carte (qui montre %s) ; gardé dans special seulement", name, c, id, is.Grid[r][col])
			}
		}
	}
	for _, id := range sortedKeys(rares) {
		if byID[id].Overlay { // not placed on the cells (logged above)
			continue
		}
		var mapped []string
		for r := 0; r < 9; r++ {
			for col := 0; col < 9; col++ {
				if is.Grid[r][col] == id || is.Special[content.CellLabel(r, col)] == id {
					mapped = append(mapped, content.CellLabel(r, col))
				}
			}
		}
		if !sameSet(mapped, rares[id]) {
			log.Add(topicIslandChk, "%s : %s en %s sur %s.wiki, en %s sur la carte", name, id, strings.Join(rares[id], ", "), name, strings.Join(mapped, ", "))
		}
	}

	got := map[string]int{}
	for _, row := range is.Grid {
		for _, id := range row {
			got[id]++
		}
	}
	for _, id := range sortedKeys(counts) {
		if counts[id] != got[id] {
			log.Add(topicIslandChk, "%s : %s compte %d sur %s.wiki, %d sur la carte", name, id, counts[id], name, got[id])
		}
	}
	applyRetroIsland(&is, byID[ruinTerrain].Cells[name], log)
	applyUnder(&is, byID, log)
	return is, true, nil
}

// imageGrid reads the checked-in transcription of the island's map image
// (grids/<island>.txt: 9 lines of 9 terrain ids, '#' starts a comment).
func imageGrid(island string, byID map[string]terrainSheet) ([9][9]string, error) {
	var g [9][9]string
	b, err := gridFiles.ReadFile("grids/" + island + ".txt")
	if err != nil {
		return g, err
	}
	r := 0
	for _, line := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Fields(line)
		if r >= 9 || len(f) != 9 {
			return g, fmt.Errorf("grids/%s.txt: line %d: want 9 rows of 9 terrain ids", island, r+1)
		}
		for c, id := range f {
			if _, ok := byID[id]; !ok {
				return g, fmt.Errorf("grids/%s.txt: %s: unknown terrain %q", island, content.CellLabel(r, c), id)
			}
			g[r][c] = id
		}
		r++
	}
	if r != 9 {
		return g, fmt.Errorf("grids/%s.txt: %d rows, want 9", island, r)
	}
	return g, nil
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

//go:embed grids/*.txt
var gridFiles embed.FS

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// claimWinner resolves a cell claimed by several Terrains.wiki sheets: a rare
// or special terrain beats a classic one.
func claimWinner(ids []string, byID map[string]terrainSheet) string {
	win := ""
	for _, id := range ids {
		if k := byID[id].Kind; win == "" || k == rare || k == special {
			win = id
		}
	}
	return win
}

// mapGrid is the 9x9 grid of every 500x525 island map of the wiki (Carte_shaolan.jpg and
// the <Île>_environnement.jpg maps share the frame): grid lines measured at x, y = 20 + 53.33·k,
// column numbers above and row letters on the left, the land/sea caption below.
var mapGrid = content.MapGrid{X: 20, Y: 20, Cell: 53.33, Width: 500, Height: 525}

// mapIllustrations lists the illustrated island maps; Carte_nahoma.jpg is a 70x70 tile, not a map,
// and Carte_nowel.jpg belongs to Nowel, which is not generated.
var mapIllustrations = map[string]string{"shaolan": "Carte_shaolan.jpg"}

// islandMap returns the map image of an island: its illustration, else its icon map.
func islandMap(id, name string) (string, content.MapGrid) {
	if f, ok := mapIllustrations[id]; ok {
		return f, mapGrid
	}
	return fileName(name + "_environnement.jpg"), mapGrid
}
