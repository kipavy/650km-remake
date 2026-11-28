package web

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"km650/internal/game"
	"km650/internal/store"
)

// messagerie.html after [J]messagerie.html:269-309 (Reçus | Envoyés, « Messages stockés : N/50 », .courrier-table).
// Reading, writing and the rows of the list are not captured (guess, with the classes of style.css: .courrier-*,
// #lire-message, #courrier-sujet, #courrier-contenu, #contenu-message).

const (
	maxSubject = 60   // guess
	maxBody    = 2000 // guess

	msgGone      = "Ce message n'existe pas."             // guess, also for the messages of other players
	msgBoxFull   = "La boîte de ce survivant est pleine." // guess
	msgNoWrite   = "Impossible d'écrire à ce survivant."  // guess, neutral (no reason given)
	msgSent      = "Votre message a été envoyé."          // guess
	msgDeleted   = "Le message a été supprimé."           // guess
	senderGone   = "Survivant disparu"                    // guess: the sender's account was deleted
	senderSystem = "Message automatique"                  // guess
)

type messageRow struct {
	ID           int64
	Subject, Who string
	Date         string
	Read         bool
}

type messagerieData struct {
	pageBase
	Sent       bool
	Count, Cap int
	Rows       []messageRow
}

// sender is the name shown for the sender of m.
func sender(m store.Message) string {
	switch {
	case m.FromID != 0:
		return m.From
	case m.Kind == store.KindPlayer:
		return senderGone
	}
	return senderSystem
}

func (s *server) messagerie(w http.ResponseWriter, r *http.Request) {
	uid, _, b, ok := s.socialPage(w, r)
	if !ok {
		return
	}
	s.expireTrades()
	d := messagerieData{pageBase: b, Sent: r.URL.Query().Get("id") == "1", Cap: game.MessageBoxCap}
	var err error
	if d.Count, err = s.st.BoxCount(uid); err != nil {
		s.serverError(w, err)
		return
	}
	var list []store.Message
	if d.Sent {
		list, err = s.st.Outbox(uid)
	} else {
		list, err = s.st.Inbox(uid)
	}
	if err != nil {
		s.serverError(w, err)
		return
	}
	for _, m := range list {
		row := messageRow{ID: m.ID, Subject: m.Subject, Date: s.frDate(m.SentAt), Read: m.Read || d.Sent, Who: sender(m)}
		if d.Sent {
			row.Who = m.To
		}
		d.Rows = append(d.Rows, row)
	}
	s.render(w, "messagerie", d)
}

type messageData struct {
	pageBase
	Msg      store.Message
	From     string
	Date     string
	Received bool
	CanReply bool
	Invite   int64 // pending invitation of an invitation message: Accepter, Refuser, Liste noire (amis.go)
	Trade    int64 // trade of a trade message: link to troc.html (trocs.go)
}

// lireMessage is GET /jeu/lire_message.html?id= (guess): it shows the message and marks it read, so it refuses
// cross-site requests.
func (s *server) lireMessage(w http.ResponseWriter, r *http.Request) {
	uid, _, b, ok := s.socialPage(w, r)
	if !ok {
		return
	}
	m, err := s.st.Message(uid, queryID(r, "id"))
	if errors.Is(err, store.ErrNoMessage) {
		back(w, r, "/jeu/messagerie.html", true, msgGone)
		return
	}
	if err != nil {
		s.serverError(w, err)
		return
	}
	received := m.ToID == uid
	if received && !m.Read {
		if err := s.st.MarkRead(uid, m.ID, s.now()); err != nil {
			s.serverError(w, err)
			return
		}
		m.Read = true
	}
	d := messageData{pageBase: b, Msg: m, From: sender(m), Date: s.frDate(m.SentAt), Received: received,
		CanReply: received && m.FromID != 0 && m.Kind == store.KindPlayer}
	if received {
		s.messageActions(uid, &d)
	}
	s.render(w, "message", d)
}

// messageActions fills the actions of an automatic message received by uid (invitation, trade).
func (s *server) messageActions(uid int64, d *messageData) {
	switch d.Msg.Kind {
	case store.KindInvite:
		if inv, err := s.st.Invitation(uid, d.Msg.RefID); err == nil {
			d.Invite = inv.ID
		}
	case store.KindTrade:
		if t, err := s.st.Trade(uid, d.Msg.RefID); err == nil {
			d.Trade = t.ID
		}
	}
}

type recipient struct {
	ID    int64
	Login string
}

type ecrireData struct {
	pageBase
	To      *recipient  // fixed recipient (?a=), nil to choose among Friends
	Friends []recipient // guess: the recipients are the friends (650km.wiki:59)
	Subject string
	Body    string
	Error   string
}

// ecrireMessage is GET /jeu/ecrire_message.html?a=<uid>[&re=<id>] (guess).
func (s *server) ecrireMessage(w http.ResponseWriter, r *http.Request) {
	uid, _, b, ok := s.socialPage(w, r)
	if !ok {
		return
	}
	d := ecrireData{pageBase: b}
	to := queryID(r, "a")
	if re := queryID(r, "re"); re != 0 {
		if m, err := s.st.Message(uid, re); err == nil && m.ToID == uid && m.FromID != 0 {
			to = m.FromID
			d.Subject = m.Subject
			if !strings.HasPrefix(d.Subject, "Re: ") {
				d.Subject = "Re: " + d.Subject
			}
			d.Subject = truncateRunes(d.Subject, maxSubject)
		}
	}
	s.renderEcrire(w, uid, to, d)
}

func (s *server) renderEcrire(w http.ResponseWriter, uid, to int64, d ecrireData) {
	if to != 0 && to != uid { // only a friend: ?a= must not reveal the login of any account
		friend, err := s.st.AreFriends(uid, to)
		if err != nil {
			s.serverError(w, err)
			return
		}
		if login, err := s.st.Login(to); err == nil && friend {
			d.To = &recipient{to, login}
		}
	}
	if d.To == nil {
		var err error
		if d.Friends, err = s.writableFriends(uid); err != nil {
			s.serverError(w, err)
			return
		}
	}
	s.render(w, "ecrire_message", d)
}

// writableFriends lists the players uid may write to, for the recipient list of ecrire_message.html.
func (s *server) writableFriends(uid int64) ([]recipient, error) {
	fs, err := s.st.Friends(uid, -1)
	var out []recipient
	for _, f := range fs {
		out = append(out, recipient{f.ID, f.Login})
	}
	return out, err
}

func truncateRunes(v string, n int) string {
	if utf8.RuneCountInString(v) <= n {
		return v
	}
	return string([]rune(v)[:n])
}

func (s *server) ecrireMessagePost(w http.ResponseWriter, r *http.Request) {
	if !guardPost(w, r, "/jeu/messagerie.html") {
		return
	}
	f, bad := formFields(r.PostForm, "destinataire", "sujet", "corps")
	if bad != "" {
		back(w, r, "/jeu/messagerie.html", true, bad)
		return
	}
	uid, _ := currentUser(r)
	to := parseID(f["destinataire"])
	subject := f["sujet"]
	body := strings.ReplaceAll(r.PostForm.Get("corps"), "\r\n", "\n") // the body keeps its spaces
	retry := func(msg string) {
		st, ok := s.loadState(w, r, nil)
		if !ok {
			return
		}
		b := s.base(w, r, &st)
		s.renderEcrire(w, uid, to, ecrireData{pageBase: b, Subject: subject, Body: body, Error: msg})
	}
	switch {
	case to == 0:
		retry("Choisissez un destinataire.")
		return
	case subject == "" || strings.TrimSpace(body) == "":
		retry("Le sujet et le message sont obligatoires.")
		return
	case utf8.RuneCountInString(subject) > maxSubject:
		retry("Le sujet ne doit pas dépasser " + strconv.Itoa(maxSubject) + " caractères.")
		return
	case utf8.RuneCountInString(body) > maxBody:
		retry("Le message ne doit pas dépasser " + strconv.Itoa(maxBody) + " caractères.")
		return
	}
	_, err := s.st.SendMessage(uid, to, subject, body, s.now())
	switch {
	case errors.Is(err, store.ErrBoxFull):
		retry(msgBoxFull)
	case errors.Is(err, store.ErrNotAllowed):
		retry(msgNoWrite)
	case err != nil:
		s.serverError(w, err)
	default:
		back(w, r, "/jeu/messagerie.html?id=1", false, msgSent)
	}
}

// supprimerMessage is POST /jeu/supprimer_message.html (id).
func (s *server) supprimerMessage(w http.ResponseWriter, r *http.Request) {
	if !guardPost(w, r, "/jeu/messagerie.html") {
		return
	}
	f, bad := formFields(r.PostForm, "id")
	if bad != "" {
		back(w, r, "/jeu/messagerie.html", true, bad)
		return
	}
	uid, _ := currentUser(r)
	id := parseID(f["id"])
	page := "/jeu/messagerie.html"
	if m, err := s.st.Message(uid, id); err == nil && m.ToID != uid {
		page = "/jeu/messagerie.html?id=1"
	}
	err := s.st.DeleteMessage(uid, id)
	switch {
	case errors.Is(err, store.ErrNoMessage):
		back(w, r, page, true, msgGone)
	case err != nil:
		s.serverError(w, err)
	default:
		back(w, r, page, false, msgDeleted)
	}
}
