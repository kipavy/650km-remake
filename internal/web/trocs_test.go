package web

import (
	"database/sql"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"km650/internal/game"
	"km650/internal/store"
)

func TestTrocsMarkupMatchesCapture(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	e.setState(t, func(s *game.State) { s.Pos = cellB3 })
	body := e.get(t, c, "/jeu/trocs.html")
	if !strings.Contains(textOf(body), "Vous êtes en B-3 sur Île de test . Vous pouvez encore effectuer 4 proposition(s) de troc.") {
		t.Errorf("#message-information: %s", textOf(section(t, body, `id="message-information"`, "</div>")))
	}
	at := 0
	for _, want := range []string{`id="liste-messages"`, `class="menu-messages"`, `class="courrier-expediteur">De`,
		`class="courrier-position">Position`, `class="courrier-date">Reçu le`, `class="courrier-action">Etat de la proposition`, `class="viewport"`} {
		i := strings.Index(body[at:], want)
		if i < 0 {
			t.Fatalf("%q missing or out of order", want)
		}
		at += i
	}
}

// tradeEnv: Robinson (A, 50 bois) and Vendredi (B, 30 feuilles), friends, both in B-3.
func tradeEnv(t *testing.T) (e *testEnv, ca, cb *http.Cookie, a, b int64) {
	t.Helper()
	e = newEnv(t, "../../assets")
	ca, a = e.robinson(t)
	cb, b = e.survivor(t, "Vendredi")
	e.friends(t, a, b)
	e.stateOf(t, a, func(s *game.State) { openTrades(s); s.Pos = cellB3; s.Inventory = map[string]int{"bois": 50} })
	e.stateOf(t, b, func(s *game.State) { openTrades(s); s.Pos = cellB3; s.Inventory = map[string]int{"feuille": 30} })
	return
}

// openTrades makes a survivor old enough to trade: shown level 10, three days on the island (game.TradeOpen).
func openTrades(s *game.State) {
	s.Level = game.TradeMinLevel + 1
	s.Created = s.Created.Add(-game.TradeMinAge)
}

func (e *testEnv) propose(t *testing.T, c *http.Cookie, to int64, form url.Values) *http.Response {
	t.Helper()
	form.Set("ami", strconv.FormatInt(to, 10))
	return e.form(t, c, "/jeu/proposer_troc.html", form)
}

func onlyTrade(t *testing.T, e *testEnv, uid int64) store.Trade {
	t.Helper()
	list, err := e.st.Trades(uid)
	if err != nil || len(list) != 1 {
		t.Fatalf("trades: %+v %v", list, err)
	}
	return list[0]
}

func (e *testEnv) answer(t *testing.T, c *http.Cookie, id int64, choix string) string {
	t.Helper()
	return e.answerWith(t, c, e.csrf(t, c), id, choix)
}

// answerWith posts with a token read beforehand (reading it opens jouer.html, which saves the state).
func (e *testEnv) answerWith(t *testing.T, c *http.Cookie, token string, id int64, choix string) string {
	t.Helper()
	form := url.Values{"id": {strconv.FormatInt(id, 10)}, "choix": {choix}, "_csrf": {token}}
	return flashText(e.do(t, "POST", "/jeu/troc.html", form, c).Result())
}

func rawStates(t *testing.T, e *testEnv) map[int64]string {
	t.Helper()
	db, err := sql.Open("sqlite", e.path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rows, err := db.Query(`SELECT user_id, state_json FROM players`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[int64]string{}
	for rows.Next() {
		var id int64
		var raw string
		rows.Scan(&id, &raw)
		out[id] = raw
	}
	return out
}

func TestTradeFlowWeb(t *testing.T) {
	e, ca, cb, a, b := tradeEnv(t)
	if body := e.get(t, ca, "/jeu/proposer_troc.html?ami="+strconv.FormatInt(b, 10)); !strings.Contains(body, `name="donne_bois"`) ||
		strings.Contains(body, `name="donne_feuille"`) || !strings.Contains(body, `name="demande_feuille"`) {
		t.Fatal("proposal form: give lines are the owned resources, ask lines every resource")
	}
	resp := e.propose(t, ca, b, url.Values{"donne_bois": {"20"}, "demande_feuille": {"10"}, "demande_bois": {""}})
	if resp.Header.Get("Location") != "/jeu/trocs.html" || flashText(resp) != msgProposed {
		t.Fatalf("propose: %q %q", resp.Header.Get("Location"), flashText(resp))
	}
	tr := onlyTrade(t, e, b)
	if body := textOf(e.get(t, cb, "/jeu/trocs.html")); !strings.Contains(body, "Robinson") || !strings.Contains(body, "En attente") {
		t.Errorf("B's list: %s", body)
	}
	if body := textOf(e.get(t, ca, "/jeu/trocs.html")); !strings.Contains(body, "Vous pouvez encore effectuer 3 proposition(s)") {
		t.Errorf("A's count: %s", body)
	}
	// C sees nothing, the same way as an unknown id
	cc, _ := e.survivor(t, "Crusoe")
	for _, id := range []int64{tr.ID, tr.ID + 100} {
		resp := e.do(t, "GET", "/jeu/troc.html?id="+strconv.FormatInt(id, 10), nil, cc).Result()
		if resp.Header.Get("Location") != "/jeu/trocs.html" || flashText(resp) != msgNoTrade {
			t.Errorf("C views %d: %q", id, flashText(resp))
		}
	}
	if got := e.answer(t, cc, tr.ID, "accepter"); got != msgNoTrade {
		t.Errorf("C accepts: %q", got)
	}
	if body := e.get(t, cb, "/jeu/troc.html?id="+strconv.FormatInt(tr.ID, 10)); !strings.Contains(body, `value="accepter"`) || strings.Contains(body, `value="annuler"`) {
		t.Error("B's buttons")
	}
	if got := e.answer(t, cb, tr.ID, "accepter"); got != "Le troc est fait." {
		t.Fatalf("accept: %q", got)
	}
	sa, _ := e.st.GetPlayer(a)
	sb, _ := e.st.GetPlayer(b)
	if sa.Inventory["bois"] != 30 || sa.Inventory["feuille"] != 10 || sb.Inventory["bois"] != 20 || sb.Inventory["feuille"] != 20 {
		t.Fatalf("A %v, B %v", sa.Inventory, sb.Inventory)
	}
	if in, _ := e.st.Inbox(a); len(in) != 1 || in[0].Kind != store.KindTrade {
		t.Errorf("A's message: %+v", in)
	}
	if got := e.answer(t, cb, tr.ID, "accepter"); got != msgClosed {
		t.Errorf("second acceptance: %q", got)
	}
}

func TestTradeNeedsSameCell(t *testing.T) {
	e, ca, cb, a, b := tradeEnv(t)
	e.propose(t, ca, b, url.Values{"donne_bois": {"5"}})
	tr := onlyTrade(t, e, a)
	e.stateOf(t, b, func(s *game.State) { s.Pos = cellB4 })
	tok := e.csrf(t, cb)
	before := rawStates(t, e)
	if got := e.answerWith(t, cb, tok, tr.ID, "accepter"); got != "Vous devez être sur la même case que ce survivant pour accepter." {
		t.Fatalf("other cell: %q", got)
	}
	after := rawStates(t, e)
	if after[a] != before[a] || after[b] != before[b] {
		t.Error("a refused trade changed a state")
	}
	if onlyTrade(t, e, a).State != store.TradePending {
		t.Error("a refused trade is no longer pending")
	}
	e.stateOf(t, b, func(s *game.State) { s.Pos = cellB3 })
	if got := e.answer(t, cb, tr.ID, "accepter"); got != "Le troc est fait." {
		t.Fatalf("same cell: %q", got)
	}
}

func TestTradeRefusedLeavesBothUntouchedWeb(t *testing.T) {
	e, ca, cb, a, b := tradeEnv(t)
	e.propose(t, ca, b, url.Values{"donne_bois": {"5"}, "demande_feuille": {"30"}})
	tr := onlyTrade(t, e, a)
	e.stateOf(t, b, func(s *game.State) { s.Inventory["feuille"] = 29 })
	tok := e.csrf(t, cb)
	before := rawStates(t, e)
	if got := e.answerWith(t, cb, tok, tr.ID, "accepter"); !strings.Contains(got, "pas assez") {
		t.Fatalf("stock: %q", got)
	}
	after := rawStates(t, e)
	if after[a] != before[a] || after[b] != before[b] {
		t.Error("state_json changed")
	}
	if onlyTrade(t, e, a).State != store.TradePending {
		t.Error("no longer pending")
	}
	// refuse and cancel
	if got := e.answer(t, ca, tr.ID, "refuser"); got != msgClosed {
		t.Errorf("the proposer refuses: %q", got)
	}
	if got := e.answer(t, cb, tr.ID, "refuser"); got != "Vous avez refusé cette proposition de troc." {
		t.Errorf("refuse: %q", got)
	}
	e.propose(t, ca, b, url.Values{"donne_bois": {"5"}})
	list, _ := e.st.Trades(a)
	if got := e.answer(t, ca, list[0].ID, "annuler"); got != "Votre proposition de troc a été annulée." {
		t.Errorf("cancel: %q", got)
	}
	// the refused and cancelled ones do not count: four more, not five
	for i := range game.TradesPerDay {
		if got := flashText(e.propose(t, ca, b, url.Values{"donne_bois": {"5"}})); got != msgProposed {
			t.Fatalf("proposal %d: %q", i+1, got)
		}
	}
	if got := flashText(e.propose(t, ca, b, url.Values{"donne_bois": {"5"}})); got != msgNoTradeLeft {
		t.Errorf("5th proposal: %q", got)
	}
}

func TestProposerTrocStrictParsing(t *testing.T) {
	e, ca, _, a, b := tradeEnv(t)
	cases := []url.Values{
		{"donne_bois": {"5"}, "extra": {"1"}},
		{"donne_bois": {"5", "6"}},
		{"donne_bois": {"cinq"}},
		{"donne_bois": {"-5"}},
		{"donne_manuel_de_survie_1": {"1"}},
		{"donne_bois": {"101"}},
		{"donne_bois": {"60"}}, // owns 50
		{"demande_feuille": {"5"}},
	}
	for _, f := range cases {
		if resp := e.propose(t, ca, b, f); resp.Header.Get("Location") == "/jeu/trocs.html" && flashText(resp) == msgProposed {
			t.Errorf("%v accepted", f)
		}
	}
	if list, _ := e.st.Trades(a); len(list) != 0 {
		t.Fatalf("%d trades created", len(list))
	}
	_, c := e.survivor(t, "Crusoe")
	if resp := e.propose(t, ca, c, url.Values{"donne_bois": {"5"}}); flashText(resp) != msgNotFriend {
		t.Errorf("to a stranger: %q", flashText(resp))
	}
}
