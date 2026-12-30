package game

import (
	"log"
	"time"

	"km650/internal/content"
)

// LogCap is the number of log lines kept.
const LogCap = 20

const repairLog = "Vous vous réveillez ailleurs…"

// appendLog adds a line, keeping the last LogCap and the unseen marker consistent.
func appendLog(s *State, msg string) {
	s.Log = append(s.Log, msg)
	if drop := len(s.Log) - LogCap; drop > 0 {
		s.Log = append([]string(nil), s.Log[drop:]...)
		s.LogSeen = max(s.LogSeen-drop, 0)
	}
}

// TakeLog returns the log lines not yet shown and marks them seen.
func TakeLog(s *State) []string {
	seen := min(max(s.LogSeen, 0), len(s.Log))
	out := append([]string(nil), s.Log[seen:]...)
	s.LogSeen = len(s.Log)
	return out
}

// Repair fixes states the current content cannot play: a position outside any island goes back to
// the camp or the start.
func Repair(s *State, c *content.Content) {
	if s.Disease != nil {
		if _, ok := c.Diseases[s.Disease.ID]; !ok {
			log.Printf("repair: unknown disease %q dropped", s.Disease.ID)
			s.Disease = nil
		}
	}
	repairOmelette(s, c)
	if len(s.Log) > LogCap { // saves from before the cap
		drop := len(s.Log) - LogCap
		s.Log = append([]string(nil), s.Log[drop:]...)
		s.LogSeen = max(s.LogSeen-drop, 0)
	}
	if s.Camp != nil {
		if _, ok := terrainAt(c, *s.Camp); !ok {
			log.Printf("repair: camp %+v is not a valid cell, cleared", *s.Camp)
			s.Camp = nil
			appendLog(s, "Votre campement a disparu.")
		}
	}
	if _, ok := terrainAt(c, s.Pos); !ok {
		old := s.Pos
		for _, p := range s.fallbacks(c) {
			if _, ok := terrainAt(c, p); ok {
				s.Pos = p
				break
			}
		}
		if s.Pos != old {
			log.Printf("repair: position %+v is not a valid cell, moved to %+v", old, s.Pos)
			appendLog(s, repairLog)
		}
	}
	repairWear(s, c)
	repairTraps(s, c)
	// saves from before the dolphin and the book cells
	discoverIsland(s, s.Start.Island)
	for island := range s.Visited {
		if _, ok := c.Islands[island]; ok {
			discoverIsland(s, island)
		}
	}
	assignBookCells(s, c)
	ensureObjectives(s, c)
	giveNewManual(s, c)
	if giveAddon(s, c) {
		appendLog(s, "Vous recevez : "+Name(c, AddonItem)+".")
	}
}

// giveNewManual gives the manuel de survie 7 to the survivors of before 2026-12-31 who own the 6: the outils de jardinage
// moved from one to the other (retro, news of 2026-12-27: « les possesseurs du manuel 6 reçoivent le 7 »).
func giveNewManual(s *State, c *content.Content) {
	const from, to = "manuel_de_survie_6", "manuel_de_survie_7"
	if _, ok := c.Items[to]; !ok || s.Inventory[from] <= 0 || s.Inventory[to] > 0 || !s.Created.Before(time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)) {
		return
	}
	s.Inventory[to] = 1
	appendLog(s, "Vous recevez : "+Name(c, to)+".")
}

func (s *State) fallbacks(c *content.Content) []Pos {
	var out []Pos
	if s.Camp != nil {
		out = append(out, *s.Camp)
	}
	out = append(out, s.Start)
	if island, row, col, err := c.StartPos(); err == nil {
		out = append(out, Pos{Island: island, Row: row, Col: col})
	}
	return out
}

// repairWear migrates wear saved per slot to the id equipped in that slot, keeps id-keyed
// entries and drops the rest, then the wear of items no longer owned.
func repairWear(s *State, c *content.Content) {
	if len(s.Wear) == 0 {
		pruneWear(s)
		return
	}
	out := map[string]int{}
	for k, v := range s.Wear {
		if _, ok := c.Items[k]; ok {
			out[k] = v
		} else if id, ok := s.Equipped[k]; ok {
			if _, known := c.Items[id]; known {
				out[id] = v
			}
		}
	}
	s.Wear = out
	pruneWear(s)
}
