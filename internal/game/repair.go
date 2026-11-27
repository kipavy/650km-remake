package game

import "km650/internal/content"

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
// the camp or the start, and a camp installed before the hamac rule gets its hamac.
func Repair(s *State, c *content.Content) {
	if _, ok := terrainAt(c, s.Pos); !ok {
		for _, p := range s.fallbacks(c) {
			if _, ok := terrainAt(c, p); ok {
				s.Pos = p
				break
			}
		}
		appendLog(s, repairLog)
	}
	if _, ok := c.Items[NapItem]; ok && s.Camp != nil && s.Inventory[NapItem] <= 0 {
		if s.Inventory == nil {
			s.Inventory = map[string]int{}
		}
		s.Inventory[NapItem] = 1
		appendLog(s, "Vous recevez : "+Name(c, NapItem)+".")
	}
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
