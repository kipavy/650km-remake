package web

import (
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"km650/internal/store"
)

// The chat between friends, GET and POST /jeu/chat.html?a=<uid> (retro: news of 2026-12-31, « Des bulles, l'heure, et un
// crochet vert quand ton ami a lu ton message »). Our page, not a copy: a form and a list that works without script; the
// script of the template only reads the page again every few seconds.

const (
	chatPage = "/jeu/chat.html"
	maxChat  = 500 // guess
)

func init() {
	routeGroups = append(routeGroups, func(s *server) {
		s.handle("GET /jeu/chat.html", s.jeuPage(http.HandlerFunc(s.chat)))
		s.handle("POST /jeu/chat.html", s.requireUser(http.HandlerFunc(s.chatPost)))
	})
}

type chatFriend struct {
	ID      int64
	Login   string
	Last    string
	When    string
	Unread  int
	Current bool
	at      time.Time
}

type chatBubble struct {
	Day  string // set on the first line of a day
	Time string
	Body string
	Mine bool
	Read bool
}

type chatData struct {
	pageBase
	Friends []chatFriend
	With    *recipient
	Lines   []chatBubble
	Max     int
}

func (s *server) chat(w http.ResponseWriter, r *http.Request) {
	uid, _, b, ok := s.socialPage(w, r)
	if !ok {
		return
	}
	d := chatData{pageBase: b, Max: maxChat}
	friends, err := s.writableFriends(uid)
	if err != nil {
		s.serverError(w, err)
		return
	}
	with := queryID(r, "a")
	for _, f := range friends {
		if f.ID == with {
			d.With = &f
		}
	}
	if d.With != nil {
		// Opening a conversation reads it: a page of another site must not do it in the player's place.
		if !crossSite(r) {
			if err := s.st.ChatRead(uid, with, s.now()); err != nil {
				s.serverError(w, err)
				return
			}
		}
		lines, err := s.st.Chat(uid, with)
		if err != nil {
			s.serverError(w, err)
			return
		}
		day := ""
		for _, l := range lines {
			at := l.SentAt.In(s.cfg.Location)
			v := chatBubble{Time: at.Format("15:04"), Body: l.Body, Mine: l.Mine, Read: l.Read}
			if k := at.Format("02/01/2006"); k != day {
				day, v.Day = k, k
			}
			d.Lines = append(d.Lines, v)
		}
	}
	peers, err := s.st.ChatPeers(uid)
	if err != nil {
		s.serverError(w, err)
		return
	}
	for _, f := range friends {
		v := chatFriend{ID: f.ID, Login: f.Login, Current: f.ID == with}
		if p, ok := peers[f.ID]; ok {
			at := p.Last.SentAt.In(s.cfg.Location)
			v.at, v.Unread, v.When = at, p.Unread, at.Format("02/01")
			if at.Format("02/01/2006") == s.now().In(s.cfg.Location).Format("02/01/2006") {
				v.When = at.Format("15:04")
			}
			v.Last = truncateRunes(strings.Join(strings.Fields(p.Last.Body), " "), 40)
		}
		d.Friends = append(d.Friends, v)
	}
	sort.SliceStable(d.Friends, func(i, j int) bool { return d.Friends[i].at.After(d.Friends[j].at) })
	if d.ChatUnread, err = s.st.ChatUnread(uid); err != nil { // the conversation just opened is read
		s.serverError(w, err)
		return
	}
	s.render(w, "chat", d)
}

func (s *server) chatPost(w http.ResponseWriter, r *http.Request) {
	if !guardPost(w, r, chatPage) {
		return
	}
	f, bad := formFields(r.PostForm, "a", "texte")
	if bad != "" {
		back(w, r, chatPage, true, bad)
		return
	}
	uid, _ := currentUser(r)
	to := parseID(f["a"])
	page := chatPage
	if to != 0 {
		page += "?a=" + strconv.Itoa(int(to))
	}
	body := strings.TrimSpace(strings.ReplaceAll(f["texte"], "\r\n", "\n"))
	switch {
	case body == "":
		back(w, r, page, true, "Votre message est vide.")
		return
	case utf8.RuneCountInString(body) > maxChat:
		back(w, r, page, true, "Le message ne doit pas dépasser "+strconv.Itoa(maxChat)+" caractères.")
		return
	}
	err := s.st.ChatSend(uid, to, body, s.now())
	switch {
	case errors.Is(err, store.ErrNotAllowed):
		back(w, r, chatPage, true, msgNoWrite)
	case err != nil:
		s.serverError(w, err)
	default:
		http.Redirect(w, r, page, http.StatusSeeOther)
	}
}
