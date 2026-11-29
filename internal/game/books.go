package game

import (
	"encoding/binary"
	"hash/fnv"
	"log"
	"math/rand"
	"slices"
	"sort"
	"strings"

	"km650/internal/config"
	"km650/internal/content"
)

// bookObjectiveMaxLevel: up to this level a book asked by an objective is always found on its cell (forum:46409).
const bookObjectiveMaxLevel = 10

// playerSeed derives the per-player seed of the book cells from the creation time (the
// first hour tick for saves without one) and the start cell; never 0.
func playerSeed(s *State) int64 {
	t := s.Created
	if t.IsZero() {
		t = s.LastHour
	}
	h := fnv.New64a()
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], uint64(t.UnixNano()))
	h.Write(b[:])
	h.Write([]byte(s.Start.Island))
	h.Write([]byte(content.CellLabel(s.Start.Row, s.Start.Col)))
	if seed := int64(h.Sum64()); seed != 0 {
		return seed
	}
	return 1
}

// landCells lists the non-marine cell labels of an island, in reading order.
func landCells(c *content.Content, island string) []string {
	var out []string
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			if t, ok := terrainAt(c, Pos{Island: island, Row: row, Col: col}); ok && !t.Marine {
				out = append(out, content.CellLabel(row, col))
			}
		}
	}
	return out
}

func isBook(c *content.Content, id string) bool {
	it, ok := c.Items[id]
	return ok && it.BookLevel >= 1
}

// assignBookCells keeps the existing book cells, drops those of unknown books and gives every
// other book of level >= 1 a land cell of the start island drawn from s.Seed, unused cells first.
func assignBookCells(s *State, c *content.Content) {
	if c == nil {
		return
	}
	for id := range s.BookCells {
		if !isBook(c, id) {
			log.Printf("repair: book cell of unknown book %q dropped", id)
			delete(s.BookCells, id)
		}
	}
	var missing []string
	for id := range c.Items {
		if _, ok := s.BookCells[id]; !ok && isBook(c, id) {
			missing = append(missing, id)
		}
	}
	land := landCells(c, s.Start.Island)
	if len(missing) == 0 || len(land) == 0 {
		return
	}
	sort.Strings(missing)
	if s.Seed == 0 {
		s.Seed = playerSeed(s)
	}
	order := rand.New(rand.NewSource(s.Seed)).Perm(len(land))
	used := map[string]bool{}
	for _, l := range s.BookCells {
		used[l] = true
	}
	if s.BookCells == nil {
		s.BookCells = map[string]string{}
	}
	next, extra := 0, 0
	for _, id := range missing {
		for next < len(order) && used[land[order[next]]] {
			next++
		}
		var l string
		if next < len(order) {
			l = land[order[next]]
		} else { // more books than cells: share them
			l = land[order[extra%len(order)]]
			extra++
		}
		used[l] = true
		s.BookCells[id] = l
	}
}

// findBookOnCell gives the unowned books lying on the player's cell of the start island: always
// when a current objective (level <= 10) asks for it, else with cfg.BookOtherChance from its level on.
func findBookOnCell(s *State, c *content.Content, cfg config.Config, r RNG, res *Result) {
	if s.Pos.Island != s.Start.Island {
		return
	}
	label := content.CellLabel(s.Pos.Row, s.Pos.Col)
	var ids []string
	for id, l := range s.BookCells {
		if l == label && isBook(c, id) && s.Inventory[id] <= 0 {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return
	}
	sort.Strings(ids)
	var asked []string
	if s.Level <= bookObjectiveMaxLevel {
		for _, p := range Progress(s, c) {
			if p.Objective.Kind == "own_item" && !p.Done {
				asked = append(asked, p.Objective.Target)
			}
		}
	}
	for _, id := range ids {
		it := c.Items[id]
		if !slices.Contains(asked, id) && (s.Level < it.BookLevel || r.Float64() >= cfg.BookOtherChance) {
			continue
		}
		if s.Inventory == nil {
			s.Inventory = map[string]int{}
		}
		s.Inventory[id]++
		res.Messages = append(res.Messages, "Vous récupérez 1 "+strings.ToLower(Name(c, id))) // retro text (joueur, 2026-11-29)
	}
}
