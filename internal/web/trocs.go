package web

import (
	"errors"
	"log"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"km650/internal/game"
	"km650/internal/store"
)

// trocs.html after [J]trocs.html:269-303 (« Vous êtes en B-3 sur Shaolan. Vous pouvez encore effectuer 2
// proposition(s) de troc. », #liste-messages with De, Position, Reçu le, Etat de la proposition). The rows, the detail of
// a trade and the proposal form are not captured (guess, with the classes of style.css: .courrier-*, #proposer-troc,
// .troc-ressource-nbr, .troc-proposition).

const (
	tradesPage     = "/jeu/trocs.html"
	msgNoTrade     = "Ce troc n'existe pas."                    // guess, also for the trades of other players
	msgClosed      = "Cette proposition n'est plus valable."    // guess
	msgProposed    = "Votre proposition de troc a été envoyée." // guess
	msgNoTradeLeft = "Vous ne pouvez plus proposer de troc aujourd'hui."
)

var tradeStates = map[string]string{
	store.TradePending: "En attente", store.TradeAccepted: "Acceptée", store.TradeRefused: "Refusée",
	store.TradeCancelled: "Annulée", store.TradeExpired: "Expirée",
}

// expireTrades runs the lazy expiry of the trades (trocs.html, messagerie.html); a failure is only logged.
func (s *server) expireTrades() {
	if err := s.st.ExpireTrades(s.now()); err != nil {
		log.Printf("web: expire trades: %v", err)
	}
}

// tradePosition is the « Position » column: the proposer's cell at creation.
func (s *server) tradePosition(t store.Trade) string {
	name := s.content.Islands[t.Island].Name
	if name == "" {
		name = t.Island
	}
	cell := t.Cell
	if len(cell) > 1 {
		cell = cell[:1] + "-" + cell[1:]
	}
	return cell + " sur " + name
}

type tradeRow struct {
	ID       int64
	Who      string // the proposer, « Vous » for a sent proposal (guess)
	Position string
	Date     string
	State    string
	Pending  bool
	Received bool
}

type trocsData struct {
	pageBase
	Cell, Island string
	Left         int
	Rows         []tradeRow
}

func (s *server) trocs(w http.ResponseWriter, r *http.Request) {
	uid, st, b, ok := s.socialPage(w, r)
	if !ok {
		return
	}
	s.expireTrades()
	d := trocsData{pageBase: b}
	d.Cell, d.Island = s.where(st.Pos)
	var err error
	if d.Left, err = s.st.TradesLeft(uid, game.TradeDayStart(s.cfg, s.now())); err != nil {
		s.serverError(w, err)
		return
	}
	list, err := s.st.Trades(uid)
	if err != nil {
		s.serverError(w, err)
		return
	}
	for _, t := range list {
		row := tradeRow{ID: t.ID, Who: t.FromLogin, Position: s.tradePosition(t), Date: s.frDate(t.Created),
			State: tradeStates[t.State], Pending: t.State == store.TradePending, Received: t.To == uid}
		if !row.Received {
			row.Who = "Vous → " + t.ToLogin
		}
		d.Rows = append(d.Rows, row)
	}
	s.render(w, "trocs", d)
}

type tradeLine struct {
	Name, Image string
	Qty         int
}

func (s *server) tradeLines(m map[string]int) []tradeLine {
	var out []tradeLine
	for id, q := range m {
		out = append(out, tradeLine{Name: s.name(id), Image: s.image(id), Qty: q})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

type trocData struct {
	pageBase
	Trade      store.Trade
	Position   string
	Date       string
	Expires    string
	State      string
	Give, Want []tradeLine
	Received   bool
	CanAnswer  bool
	CanCancel  bool
}

// troc is GET /jeu/troc.html?id= (guess): the detail of a trade, with its buttons.
func (s *server) troc(w http.ResponseWriter, r *http.Request) {
	uid, _, b, ok := s.socialPage(w, r)
	if !ok {
		return
	}
	s.expireTrades()
	t, err := s.st.Trade(uid, queryID(r, "id"))
	if errors.Is(err, store.ErrNoTrade) {
		back(w, r, tradesPage, true, msgNoTrade)
		return
	}
	if err != nil {
		s.serverError(w, err)
		return
	}
	pending := t.State == store.TradePending
	d := trocData{pageBase: b, Trade: t, Position: s.tradePosition(t), Date: s.frDate(t.Created), Expires: s.frDate(t.Expires),
		State: tradeStates[t.State], Give: s.tradeLines(t.Give), Want: s.tradeLines(t.Want), Received: t.To == uid,
		CanAnswer: pending && t.To == uid, CanCancel: pending && t.From == uid}
	s.render(w, "troc", d)
}

// trocPost is POST /jeu/troc.html (id, choix = accepter | refuser | annuler) (guess).
func (s *server) trocPost(w http.ResponseWriter, r *http.Request) {
	if !guardPost(w, r, tradesPage) {
		return
	}
	f, bad := formFields(r.PostForm, "id", "choix")
	if bad != "" {
		back(w, r, tradesPage, true, bad)
		return
	}
	uid, _ := currentUser(r)
	id := parseID(f["id"])
	now := s.now()
	var err error
	var done string
	switch f["choix"] {
	case "accepter":
		var res game.Result
		err = s.st.AcceptTrade(uid, id, game.TradeDayStart(s.cfg, now), now, func(t store.Trade, from, to *game.State) error {
			game.Repair(from, s.content)
			game.Repair(to, s.content)
			var err error
			_, res, err = game.ApplyTrade(from, to, s.content, s.cfg, t.Give, t.Want, now)
			return err
		})
		done = strings.Join(res.Messages, " ")
	case "refuser":
		err, done = s.st.RefuseTrade(uid, id, now), "Vous avez refusé cette proposition de troc."
	case "annuler":
		err, done = s.st.CancelTrade(uid, id, now), "Votre proposition de troc a été annulée."
	default:
		back(w, r, tradesPage, true, badRequest)
		return
	}
	switch {
	case errors.Is(err, game.ErrRefused):
		back(w, r, tradesPage, true, refusalText(err))
	case errors.Is(err, store.ErrNoTrade):
		back(w, r, tradesPage, true, msgNoTrade)
	case errors.Is(err, store.ErrTradeClosed):
		back(w, r, tradesPage, true, msgClosed)
	case errors.Is(err, store.ErrNotFriend):
		back(w, r, tradesPage, true, msgNotFriend)
	case errors.Is(err, store.ErrTradeQuota):
		back(w, r, tradesPage, true, "Vous avez déjà conclu tous vos trocs du jour.")
	case errors.Is(err, store.ErrTradeQuotaOther):
		back(w, r, tradesPage, true, "Ce survivant a déjà conclu tous ses trocs du jour.")
	case errors.Is(err, store.ErrNoPlayer):
		back(w, r, tradesPage, true, msgNoTrade)
	case err != nil:
		s.serverError(w, err)
	default:
		back(w, r, tradesPage, false, done)
	}
}

type resourceLine struct {
	ID, Name, Image string
	Have            int
}

type proposerData struct {
	pageBase
	Friend     recipient
	Left       int
	Give, Want []resourceLine
}

// proposer is the friend of ?ami=, or ok=false with the answer written.
func (s *server) tradeFriend(w http.ResponseWriter, r *http.Request, uid, friend int64) (recipient, bool) {
	ok, err := s.st.AreFriends(uid, friend)
	if err != nil {
		s.serverError(w, err)
		return recipient{}, false
	}
	if !ok {
		back(w, r, friendsPage, true, msgNotFriend)
		return recipient{}, false
	}
	login, err := s.st.Login(friend)
	if err != nil {
		s.serverError(w, err)
		return recipient{}, false
	}
	return recipient{friend, login}, true
}

// proposerTroc is GET /jeu/proposer_troc.html?ami= (guess): a line per resource owned (to give) and per tradable
// resource of the game (to ask), fields donne_<id> and demande_<id>.
func (s *server) proposerTroc(w http.ResponseWriter, r *http.Request) {
	uid, st, b, ok := s.socialPage(w, r)
	if !ok {
		return
	}
	friend, ok := s.tradeFriend(w, r, uid, queryID(r, "ami"))
	if !ok {
		return
	}
	d := proposerData{pageBase: b, Friend: friend}
	var err error
	if d.Left, err = s.st.TradesLeft(uid, game.TradeDayStart(s.cfg, s.now())); err != nil {
		s.serverError(w, err)
		return
	}
	for id := range s.content.Resources {
		if !game.Tradable(s.content, id) {
			continue
		}
		l := resourceLine{ID: id, Name: s.name(id), Image: s.image(id), Have: st.Inventory[id]}
		if l.Have > 0 {
			d.Give = append(d.Give, l)
		}
		d.Want = append(d.Want, l)
	}
	for _, list := range [][]resourceLine{d.Give, d.Want} {
		sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	}
	s.render(w, "proposer_troc", d)
}

// parseOffer reads the donne_<id> and demande_<id> fields strictly: any other field, a repeated field, or a value that
// is not a whole number refuses the form; empty and 0 are ignored.
func (s *server) parseOffer(form url.Values) (give, want map[string]int, bad string) {
	give, want = map[string]int{}, map[string]int{}
	for k, vs := range form {
		if k == "_csrf" || k == "ami" {
			if len(vs) != 1 {
				return nil, nil, badRequest
			}
			continue
		}
		side, id := give, ""
		if rest, ok := strings.CutPrefix(k, "donne_"); ok {
			id = rest
		} else if rest, ok := strings.CutPrefix(k, "demande_"); ok {
			side, id = want, rest
		}
		if id == "" || len(vs) != 1 || !game.Tradable(s.content, id) {
			return nil, nil, badRequest
		}
		v := strings.TrimSpace(vs[0])
		if v == "" {
			continue
		}
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return nil, nil, "Quantité invalide."
		}
		if n > 0 {
			side[id] = n
		}
	}
	return give, want, ""
}

// proposerTrocPost is POST /jeu/proposer_troc.html (ami, donne_<id>, demande_<id>).
func (s *server) proposerTrocPost(w http.ResponseWriter, r *http.Request) {
	if !guardPost(w, r, tradesPage) {
		return
	}
	uid, _ := currentUser(r)
	friend := parseID(r.PostForm.Get("ami"))
	page := tradesPage
	if friend != 0 {
		page = "/jeu/proposer_troc.html?ami=" + strconv.FormatInt(friend, 10)
	}
	give, want, bad := s.parseOffer(r.PostForm)
	if bad == "" && friend == 0 {
		bad = badRequest
	}
	if bad != "" {
		back(w, r, page, true, bad)
		return
	}
	if err := game.ValidateOffer(s.content, give, want); err != nil {
		back(w, r, page, true, refusalText(err))
		return
	}
	now := s.now()
	st, err := s.st.GetPlayer(uid)
	if err != nil {
		s.serverError(w, err)
		return
	}
	game.Repair(st, s.content)
	game.Advance(st, s.content, s.cfg, now) // on a copy: only to check the stocks after spoilage (guess)
	if st.InComa {
		back(w, r, page, true, "Vous êtes dans le coma.")
		return
	}
	if game.Paused(st) {
		back(w, r, page, true, game.PausedMessage)
		return
	}
	if err := game.TradeOpen(st, now); err != nil {
		back(w, r, page, true, refusalText(err))
		return
	}
	switch linked, err := s.st.ReferredSince(uid, friend, now.Add(-game.ReferralNoTrade)); {
	case err != nil:
		s.serverError(w, err)
		return
	case linked:
		back(w, r, page, true, "Pas de troc entre parrain et filleul pendant 14 jours.")
		return
	}
	for id, q := range give {
		if st.Inventory[id] < q {
			back(w, r, page, true, "Vous n'avez pas assez de "+s.name(id)+".")
			return
		}
	}
	_, err = s.st.ProposeTrade(uid, friend, give, want, st.Pos, game.TradeDayStart(s.cfg, now), now)
	switch {
	case errors.Is(err, store.ErrTradeQuota):
		back(w, r, page, true, msgNoTradeLeft)
	case errors.Is(err, store.ErrNotFriend), errors.Is(err, store.ErrSelf):
		back(w, r, friendsPage, true, msgNotFriend)
	case err != nil:
		s.serverError(w, err)
	default:
		back(w, r, tradesPage, false, msgProposed)
	}
}
