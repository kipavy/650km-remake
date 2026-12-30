package web

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"slices"

	"km650/internal/game"
)

// « Chercher des survivants » (retro_id 19, [J]jouer.html:841, plan 3b) lists the players present on the cell
// (650km.wiki:57) and, with the chance game.SurvivorChance, one player passing by a crash site or ruins of the island
// in the last 24 h (guess, mécaniques §11). The result is not captured: the list and its invitation buttons are a guess,
// in the result block of the ###RAWR### answer (bloc_social_survivants).

const searchAction = "chercher_des_survivants"

func init() { registerActionHook(searchAction, (*server).survivorsHook) }

type survivorView struct {
	ID      int64
	Login   string
	Friend  bool
	Passing bool // found by chance on another cell of the island
}

type survivorsData struct {
	CSRF      string
	Survivors []survivorView
}

func (s *server) survivorsHook(r *http.Request, uid int64, st *game.State, res *game.Result) []template.HTML {
	list, err := s.st.PlayersOn(uid, st.Pos.Island)
	if err != nil {
		log.Printf("web: survivors: %v", err)
		return nil
	}
	now := s.now()
	var found []survivorView
	var passing []survivorView
	for _, p := range list {
		if !p.PausedUntil.IsZero() {
			continue // in pause: away from the game
		}
		v := survivorView{ID: p.ID, Login: p.Login, Friend: p.Friend}
		if p.Pos == st.Pos {
			found = append(found, v)
			continue
		}
		t, ok := game.TerrainAt(s.content, p.Pos)
		if ok && game.SurvivorTerrains[t.ID] && now.Sub(p.UpdatedAt) < game.SurvivorWindow {
			v.Passing = true
			passing = append(passing, v)
		}
	}
	if s.rng.Float64() < game.SurvivorChance(game.Aptitude(st, game.AppelALAide))*game.EventSurvivorMult(s.content, s.cfg, now) && len(passing) > 0 {
		found = append(found, passing[s.rng.Intn(len(passing))])
	}
	if len(found) == 0 {
		return nil // the message of the action: « Vous n'avez trouvé aucun survivant »
	}
	none := s.content.Actions[searchAction].Message
	res.Messages = slices.DeleteFunc(res.Messages, func(m string) bool { return m == none })
	res.Messages = append([]string{fmt.Sprintf("Vous avez trouvé %d survivant(s) !", len(found))}, res.Messages...) // guess
	var buf bytes.Buffer
	if err := s.pages["blocs"].ExecuteTemplate(&buf, "bloc_social_survivants", survivorsData{CSRF: csrfToken(r), Survivors: found}); err != nil {
		panic(err)
	}
	return []template.HTML{template.HTML(buf.String())} // produced by html/template
}
