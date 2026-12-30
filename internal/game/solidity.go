package game

import (
	"math"
	"strings"

	"km650/internal/content"
)

// solidityPerPoint is the solidity added per point of the building aptitudes (guess: no source gives a figure).
const solidityPerPoint = 0.01

// newSolidity is the solidity of a camp element built now. forum:42408: Bivouac « augmente la solidité des futures
// constructions », Construction that of the « constructions évoluées », Architecture that of the « constructions
// renforcées », « mais n'influence pas la solidité de celles déjà construites »; Génie logistique helps them all.
func newSolidity(s *State, c *content.Content, item string) int {
	it := c.Items[item]
	apt := "bivouac"
	switch {
	case strings.Contains(item, "renforce"):
		apt = "architecture"
	case it.EvolvesFrom != "":
		apt = "construction"
	}
	points := Aptitude(s, apt) + Aptitude(s, "logistique")
	return int(math.Round(float64(it.Durability) * (1 + solidityPerPoint*float64(points))))
}

// setSolidity records the solidity of the element just built, in place of old when it evolved.
func setSolidity(s *State, c *content.Content, item, old string) {
	delete(s.CampSolidity, old)
	if n := newSolidity(s, c, item); n != c.Items[item].Durability {
		if s.CampSolidity == nil {
			s.CampSolidity = map[string]int{}
		}
		s.CampSolidity[item] = n
	}
}

// CampSolidity is the solidity of an element of the camp: nothing wears it down in the V2 (no source shows any wear).
func CampSolidity(s *State, c *content.Content, item string) int {
	if n, ok := s.CampSolidity[item]; ok && s.Inventory[item] > 0 {
		return n
	}
	return c.Items[item].Durability
}
