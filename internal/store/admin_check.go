package store

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"km650/internal/content"
	"km650/internal/game"
)

// orphanListMax is how many orphan ids an error of CheckStates lists.
const orphanListMax = 10

// CheckStates verifies that the content next defines every id the stored states refer to (game.ReferencedIDs). With
// cur set, only the ids that cur defines count: an id already unknown to the content in service is not a new
// break. Unreadable states are skipped. The error lists the first orphan ids with the number of players concerned.
func (s *Store) CheckStates(next, cur *content.Content) error {
	rows, err := s.db.Query(`SELECT state_json FROM players`)
	if err != nil {
		return err
	}
	defer rows.Close()
	players := map[game.Ref]int{}
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return err
		}
		st, err := decodeState(raw)
		if err != nil {
			continue
		}
		for _, r := range game.ReferencedIDs(st) {
			if !game.RefExists(next, r) && (cur == nil || game.RefExists(cur, r)) {
				players[r]++
			}
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(players) == 0 {
		return nil
	}
	refs := make([]game.Ref, 0, len(players))
	for r := range players {
		refs = append(refs, r)
	}
	sort.Slice(refs, func(i, j int) bool {
		if refs[i].Kind != refs[j].Kind {
			return refs[i].Kind < refs[j].Kind
		}
		return refs[i].ID < refs[j].ID
	})
	var lines []string
	for i, r := range refs {
		if i == orphanListMax {
			lines = append(lines, fmt.Sprintf("… et %d autres", len(refs)-orphanListMax))
			break
		}
		lines = append(lines, fmt.Sprintf("%s %q : %d joueur(s)", r.Kind, r.ID, players[r]))
	}
	return fmt.Errorf("%d id(s) encore utilisés par des joueurs absents du nouveau contenu : %s", len(refs), strings.Join(lines, " ; "))
}

// Ping checks the database with a SELECT 1, without writing.
func (s *Store) Ping(ctx context.Context) error {
	var one int
	return s.db.QueryRowContext(ctx, `SELECT 1`).Scan(&one)
}
