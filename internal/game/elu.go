package game

import (
	"slices"
	"strings"

	"km650/internal/content"
)

// melody is the tune of the harp (La quête de l'élu légendaire.wiki): J-V-V-V-V-V-R-R-V-…-R-R-R-R-B.
const melody = "JVVVVVRRVVVVVRRVVVVVRRBVJRRRRB"

// playNote adds a note of the ocarina; done reports a wrong note, for which the caller draws a sanction. The last note gives
// a bouclier des anciens and 20 adventure points, and breaks the ocarina.
func playNote(s *State, c *content.Content, note string, res *Result) (wrong bool) {
	run := s.Ruin
	run.Notes += note
	if !strings.HasPrefix(melody, run.Notes) {
		return true
	}
	if run.Notes != melody {
		res.Messages = append(res.Messages, "Vous soufflez dans l'instrument et un son se fait entendre. Les oiseaux semblent attendre la suite.")
		return false
	}
	removeOne(s, content.Ocarina)
	ruinDone(run)
	res.Messages = append(res.Messages, "Les oiseaux miment votre musique et les cristaux s'illuminent d'une vive lumière blanche. La harpe s'avance vers vous, et l'ocarina se brise.")
	giveFound(s, c, res, "bouclier_des_anciens", 1)
	s.AP += 20
	res.Messages = append(res.Messages, "Vous gagnez 20 points d'aventure.")
	return false
}

func ruinDone(run *RuinRun) {
	if run.Done == nil {
		run.Done = map[string]bool{}
	}
	run.Done[run.Cell] = true
}

// possibleOutcomes leaves out the outcomes that ask for clothes the player does not wear; when he wears them, that outcome
// is the only one (« L'ocarina, nécessite la tenue entière de l'élu équipée »).
func possibleOutcomes(s *State, outs []content.RuinOutcome) []content.RuinOutcome {
	var out []content.RuinOutcome
	for _, o := range outs {
		if len(o.Worn) == 0 {
			out = append(out, o)
		} else if !slices.ContainsFunc(o.Worn, func(id string) bool { return !questEquipped(s, id) }) {
			return []content.RuinOutcome{o}
		}
	}
	return out
}

// wearAll takes n points of solidity from everything the player wears.
func wearAll(s *State, c *content.Content, n int, res *Result) {
	var rd CombatRound
	for _, slot := range sortedSlots(s.Equipped) {
		wearSlot(s, c, slot, n, &rd)
	}
	res.Messages = append(res.Messages, "Tout votre équipement s'abîme.")
	for _, id := range rd.Broken {
		res.Messages = append(res.Messages, "Détruit : "+strings.ToLower(Name(c, id))+".")
	}
}

// mend gives n points of solidity back to the worn item, up to its best.
func mend(s *State, c *content.Content, id string, n int) {
	if left, worn := s.Wear[id]; worn {
		if s.Wear[id] = left + n; s.Wear[id] >= c.Items[id].Durability {
			delete(s.Wear, id)
		}
	}
}

func sortedSlots(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}
