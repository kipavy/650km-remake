package web

import (
	"errors"
	"net/http"
	"strconv"

	"km650/internal/game"
	"km650/internal/store"
)

// amis.html, liste_noire.html and trouver_ami.html after [J]amis.html:269-306, liste_noire.html:269-306 and
// trouver_ami.html:269-306: the #message-information « Vous avez N/M amis … » and the #menu-fabrication of the ranks
// are common (bloc_social_amis). The list of friends, the friend sheet, the search result and the invitation buttons
// are not captured (guess).

const (
	msgNoInvite     = "Impossible d'inviter ce survivant." // neutral: the recipient's blacklist or option is not told
	msgInviteSent   = "Votre demande d'amitié a été envoyée."
	msgNoSuchPlayer = "Ce survivant n'existe pas."
	msgNotFriend    = "Ce survivant n'est pas votre ami."
	msgInviteGone   = "Cette invitation n'existe plus."
	msgFriendsFull  = "Vous avez atteint votre nombre maximum d'amis."
	msgOtherFull    = "Ce survivant a atteint son nombre maximum d'amis."
	msgNotBlacklist = "Ce survivant n'est pas dans votre liste noire."
	friendsPage     = "/jeu/amis.html"
	blacklistPage   = "/jeu/liste_noire.html"
	findFriendPage  = "/jeu/trouver_ami.html"
	invitationsPage = "/jeu/amis.html?nb=0"
)

// inviteErrors are the texts of the refusals of store.Invite (guess, the retro texts are not captured).
var inviteErrors = []struct {
	err error
	msg string
}{
	{store.ErrSelf, "Vous ne pouvez pas être votre propre ami."},
	{store.ErrNoUser, msgNoSuchPlayer},
	{store.ErrAlreadyFriends, "Ce survivant est déjà votre ami."},
	{store.ErrAlreadyInvited, "Vous avez déjà proposé votre amitié à ce survivant."},
	{store.ErrBlacklisted, "Ce survivant est dans votre liste noire."},
	{store.ErrFriendsFull, msgFriendsFull},
	{store.ErrOtherFull, msgOtherFull},
	{store.ErrNotAllowed, msgNoInvite},
	{store.ErrNoInvite, msgInviteGone},
	{store.ErrNotFriend, msgNotFriend},
}

func socialError(err error) (string, bool) {
	for _, e := range inviteErrors {
		if errors.Is(err, e.err) {
			return e.msg, true
		}
	}
	return "", false
}

// amisHeader is the #message-information of the three pages.
type amisHeader struct {
	Count, Max   int
	Cell, Island string
}

type friendView struct {
	ID                     int64
	Login                  string
	Stars                  int
	Cell, Island, LastSeen string
}

type friendInviteView struct {
	ID    int64
	Login string
	Date  string
}

type amisData struct {
	pageBase
	amisHeader
	Nb          int // shown rank, -1 for none (the capture of amis.html without ?nb= lists nobody)
	Friends     []friendView
	Invitations []friendInviteView
	StarChoices []int
}

// maxFriendsOf is the friend limit of uid from his saved state (game.MinFriends without state).
func (s *server) maxFriendsOf(uid int64) (int, error) {
	st, err := s.st.GetPlayer(uid)
	if errors.Is(err, store.ErrNoPlayer) {
		return game.MinFriends, nil
	}
	if err != nil {
		return 0, err
	}
	return game.MaxFriends(st), nil
}

func (s *server) amisHeader(uid int64, st *game.State) (amisHeader, error) {
	n, err := s.st.FriendCount(uid)
	if err != nil {
		return amisHeader{}, err
	}
	h := amisHeader{Count: n, Max: game.MaxFriends(st)}
	h.Cell, h.Island = s.where(st.Pos)
	return h, nil
}

// amis is GET /jeu/amis.html[?nb=0…5].
func (s *server) amis(w http.ResponseWriter, r *http.Request) {
	uid, st, b, ok := s.socialPage(w, r)
	if !ok {
		return
	}
	h, err := s.amisHeader(uid, &st)
	if err != nil {
		s.serverError(w, err)
		return
	}
	d := amisData{pageBase: b, amisHeader: h, Nb: -1, StarChoices: []int{5, 4, 3, 2, 1, 0}}
	if v := r.URL.Query().Get("nb"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 && n <= game.MaxStars {
			d.Nb = n
		}
	}
	if d.Nb >= 0 {
		fs, err := s.st.Friends(uid, d.Nb)
		if err != nil {
			s.serverError(w, err)
			return
		}
		for _, f := range fs {
			v := friendView{ID: f.ID, Login: f.Login, Stars: f.Stars, LastSeen: s.frDate(f.LastSeen)}
			if f.Pos.Island != "" {
				v.Cell, v.Island = s.where(f.Pos)
			}
			d.Friends = append(d.Friends, v)
		}
	}
	if d.Nb <= 0 { // guess: the pending invitations with the new friends
		invs, err := s.st.Invitations(uid)
		if err != nil {
			s.serverError(w, err)
			return
		}
		for _, i := range invs {
			d.Invitations = append(d.Invitations, friendInviteView{ID: i.ID, Login: i.FromLogin, Date: s.frDate(i.Created)})
		}
	}
	s.render(w, "amis", d)
}

// rankPage is amis.html for the rank nb, or without rank.
func rankPage(nb int) string {
	if nb < 0 || nb > game.MaxStars {
		return friendsPage
	}
	return friendsPage + "?nb=" + strconv.Itoa(nb)
}

// amisPost is POST /jeu/amis.html (ami, etoiles): ranks a friend (guess).
func (s *server) amisPost(w http.ResponseWriter, r *http.Request) {
	if !guardPost(w, r, friendsPage) {
		return
	}
	f, bad := formFields(r.PostForm, "ami", "etoiles")
	if bad != "" {
		back(w, r, friendsPage, true, bad)
		return
	}
	uid, _ := currentUser(r)
	stars, err := strconv.Atoi(f["etoiles"])
	if err != nil {
		stars = -1
	}
	err = s.st.SetStars(uid, parseID(f["ami"]), stars)
	switch {
	case errors.Is(err, store.ErrBadStars):
		back(w, r, friendsPage, true, "Classement invalide.")
	case errors.Is(err, store.ErrNotFriend):
		back(w, r, friendsPage, true, msgNotFriend)
	case err != nil:
		s.serverError(w, err)
	default:
		back(w, r, rankPage(stars), false, "Votre ami a été classé.")
	}
}

// supprimerAmi is GET /jeu/supprimer_ami.html?ami=&nb=, the link of SupprimerAmi() ([J]amis.html:271-276).
func (s *server) supprimerAmi(w http.ResponseWriter, r *http.Request) {
	uid, _ := currentUser(r)
	page := friendsPage
	if nb, err := strconv.Atoi(r.URL.Query().Get("nb")); err == nil {
		page = rankPage(nb)
	}
	friend := queryID(r, "ami")
	login, _ := s.st.Login(friend)
	err := s.st.RemoveFriend(uid, friend)
	switch {
	case errors.Is(err, store.ErrNotFriend):
		back(w, r, page, true, msgNotFriend)
	case err != nil:
		s.serverError(w, err)
	default:
		back(w, r, page, false, login+" ne fait plus partie de vos amis.")
	}
}

type listeNoireData struct {
	pageBase
	amisHeader
	Blocked []store.Blocked
}

// listeNoire is GET /jeu/liste_noire.html.
func (s *server) listeNoire(w http.ResponseWriter, r *http.Request) {
	uid, st, b, ok := s.socialPage(w, r)
	if !ok {
		return
	}
	h, err := s.amisHeader(uid, &st)
	if err != nil {
		s.serverError(w, err)
		return
	}
	d := listeNoireData{pageBase: b, amisHeader: h}
	if d.Blocked, err = s.st.Blacklist(uid); err != nil {
		s.serverError(w, err)
		return
	}
	s.render(w, "liste_noire", d)
}

// listeNoirePost is POST /jeu/liste_noire.html (ami): puts a player in the blacklist, from the friend sheet (guess).
func (s *server) listeNoirePost(w http.ResponseWriter, r *http.Request) {
	if !guardPost(w, r, blacklistPage) {
		return
	}
	f, bad := formFields(r.PostForm, "ami")
	if bad != "" {
		back(w, r, blacklistPage, true, bad)
		return
	}
	uid, _ := currentUser(r)
	who := parseID(f["ami"])
	name := "Ce survivant" // the login only of a friend: the form must not reveal the login of any account
	friend, err := s.st.AreFriends(uid, who)
	if err != nil {
		s.serverError(w, err)
		return
	}
	if login, err := s.st.Login(who); err == nil && friend {
		name = login
	}
	err = s.st.AddBlacklist(uid, who, s.now())
	if msg, ok := socialError(err); ok {
		back(w, r, blacklistPage, true, msg)
		return
	}
	if err != nil {
		s.serverError(w, err)
		return
	}
	back(w, r, blacklistPage, false, name+" a été ajouté à votre liste noire.")
}

// supprimerListeNoire is GET /jeu/supprimer_liste_noire.html?ami=, the link of SupprimerListeNoire()
// ([J]liste_noire.html:271-276).
func (s *server) supprimerListeNoire(w http.ResponseWriter, r *http.Request) {
	uid, _ := currentUser(r)
	who := queryID(r, "ami")
	login, _ := s.st.Login(who)
	err := s.st.Unblacklist(uid, who)
	switch {
	case errors.Is(err, store.ErrNotBlacklisted):
		back(w, r, blacklistPage, true, msgNotBlacklist)
	case err != nil:
		s.serverError(w, err)
	default:
		back(w, r, blacklistPage, false, login+" a été retiré de votre liste noire.")
	}
}

type trouverAmiData struct {
	pageBase
	amisHeader
	Searched bool
	Login    string // the search
	Found    *recipient
	Self     bool
	Friend   bool
	Error    string
}

// trouverAmi is GET and POST /jeu/trouver_ami.html: form#form-recherche-ami (login, submit « Rechercher »,
// [J]trouver_ami.html:293-299); the result is in the second #message (guess).
func (s *server) trouverAmi(w http.ResponseWriter, r *http.Request) {
	var login string
	searched := r.Method == http.MethodPost
	if searched {
		if !guardPost(w, r, findFriendPage) {
			return
		}
		form := r.PostForm
		if _, ok := form["submit"]; !ok { // the submit button is absent when the form is sent from script
			form.Set("submit", "Rechercher")
		}
		f, bad := formFields(form, "login", "submit")
		if bad != "" {
			back(w, r, findFriendPage, true, bad)
			return
		}
		login = f["login"]
	}
	uid, st, b, ok := s.socialPage(w, r)
	if !ok {
		return
	}
	h, err := s.amisHeader(uid, &st)
	if err != nil {
		s.serverError(w, err)
		return
	}
	d := trouverAmiData{pageBase: b, amisHeader: h, Searched: searched, Login: login}
	if searched {
		id, found, err := s.st.FindByLogin(login)
		switch {
		case login == "" || errors.Is(err, store.ErrNoUser):
			d.Error = msgNoSuchPlayer
		case err != nil:
			s.serverError(w, err)
			return
		default:
			d.Found = &recipient{id, found}
			d.Self = id == uid
			if d.Friend, err = s.st.AreFriends(uid, id); err != nil {
				s.serverError(w, err)
				return
			}
		}
	}
	s.render(w, "trouver_ami", d)
}

// inviterAmi is POST /jeu/inviter_ami.html (ami[, depuis=jouer]) (guess): the button of trouver_ami.html and of the
// survivors found on the cell.
func (s *server) inviterAmi(w http.ResponseWriter, r *http.Request) {
	if !guardPost(w, r, findFriendPage) {
		return
	}
	page := findFriendPage
	fields := []string{"ami"}
	if r.PostForm.Get("depuis") == "jouer" {
		page = "/jeu/jouer.html"
		fields = append(fields, "depuis")
	}
	f, bad := formFields(r.PostForm, fields...)
	if bad != "" {
		back(w, r, page, true, bad)
		return
	}
	uid, _ := currentUser(r)
	max, err := s.maxFriendsOf(uid)
	if err != nil {
		s.serverError(w, err)
		return
	}
	_, err = s.st.Invite(uid, parseID(f["ami"]), max, s.now())
	if msg, ok := socialError(err); ok {
		back(w, r, page, true, msg)
		return
	}
	if err != nil {
		s.serverError(w, err)
		return
	}
	back(w, r, page, false, msgInviteSent)
}

// invitation is POST /jeu/invitation.html (id, choix = accepter | refuser | liste_noire): the buttons of an invitation
// message (guess).
func (s *server) invitation(w http.ResponseWriter, r *http.Request) {
	if !guardPost(w, r, "/jeu/messagerie.html") {
		return
	}
	f, bad := formFields(r.PostForm, "id", "choix")
	if bad != "" {
		back(w, r, "/jeu/messagerie.html", true, bad)
		return
	}
	uid, _ := currentUser(r)
	inv, err := s.st.Invitation(uid, parseID(f["id"]))
	if err == nil {
		switch f["choix"] {
		case "accepter":
			var own, other int
			if own, err = s.maxFriendsOf(uid); err == nil {
				if other, err = s.maxFriendsOf(inv.From); err == nil {
					err = s.st.AcceptInvite(uid, inv.ID, own, other, s.now())
				}
			}
			if err == nil {
				back(w, r, invitationsPage, false, "Vous êtes maintenant ami avec "+inv.FromLogin+".")
				return
			}
		case "refuser":
			if err = s.st.RefuseInvite(uid, inv.ID); err == nil {
				back(w, r, "/jeu/messagerie.html", false, "Vous avez refusé l'invitation de "+inv.FromLogin+".")
				return
			}
		case "liste_noire":
			if _, err = s.st.BlacklistFromInvite(uid, inv.ID, s.now()); err == nil {
				back(w, r, blacklistPage, false, inv.FromLogin+" a été ajouté à votre liste noire.")
				return
			}
		default:
			back(w, r, "/jeu/messagerie.html", true, badRequest)
			return
		}
	}
	if msg, ok := socialError(err); ok {
		back(w, r, "/jeu/messagerie.html", true, msg)
		return
	}
	s.serverError(w, err)
}
