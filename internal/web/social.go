package web

import (
	"net/http"
	"strconv"
	"time"

	"km650/internal/content"
	"km650/internal/game"
)

// Helpers shared by the social pages (messagerie, amis, trocs, survivants, compte).

// socialPage loads the player's state (clocks advanced) and the chrome of the page; ok is false when a response was
// already written.
func (s *server) socialPage(w http.ResponseWriter, r *http.Request) (uid int64, st game.State, b pageBase, ok bool) {
	st, ok = s.loadState(w, r, nil)
	if !ok {
		return 0, st, b, false
	}
	uid, _ = currentUser(r)
	return uid, st, s.base(w, r, &st), true
}

// queryID reads a positive integer parameter of the URL; 0 when it is absent or invalid.
func queryID(r *http.Request, key string) int64 {
	return parseID(r.URL.Query().Get(key))
}

func parseID(v string) int64 {
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n <= 0 {
		return 0
	}
	return n
}

// frDate formats an instant in the game's time zone (guess: the format of « Reçu le » is not captured).
func (s *server) frDate(t time.Time) string {
	return t.In(s.cfg.Location).Format("02/01/2006 à 15:04")
}

// where returns the label of the cell (« B-3 ») and the name of the island of p, as in [J]amis.html:286.
func (s *server) where(p game.Pos) (cell, island string) {
	label := content.CellLabel(p.Row, p.Col)
	if len(label) > 1 {
		label = label[:1] + "-" + label[1:]
	}
	name := s.content.Islands[p.Island].Name
	if name == "" {
		name = p.Island
	}
	return label, name
}

// back sends the player to page (a fixed handler constant) with a message.
func back(w http.ResponseWriter, r *http.Request, page string, isErr bool, msg string) {
	redirectFlash(w, r, page, flash{Error: isErr, Messages: []string{msg}})
}
