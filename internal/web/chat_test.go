package web

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"km650/internal/game"
)

func TestChat(t *testing.T) {
	e := newEnv(t, "../../assets")
	a, aid := e.survivor(t, "anouk")
	b, bid := e.survivor(t, "basile")
	c, _ := e.survivor(t, "chloe")
	to := func(id int64) string { return fmt.Sprintf("/jeu/chat.html?a=%d", id) }
	say := func(id int64, text string) url.Values { return url.Values{"a": {fmt.Sprint(id)}, "texte": {text}} }

	// Not friends: nothing is sent, and the page does not tell the name.
	if got := flashText(e.form(t, a, "/jeu/chat.html", say(bid, "coucou"))); got != msgNoWrite {
		t.Errorf("stranger: %q", got)
	}
	if body := e.get(t, a, to(bid)); strings.Contains(body, "basile") {
		t.Error("the page names a stranger")
	}

	e.friends(t, aid, bid)
	e.form(t, a, "/jeu/chat.html", say(bid, `<b>coucou</b> & "ça va" ?`))
	if body := e.get(t, a, to(bid)); !strings.Contains(body, "&lt;b&gt;coucou&lt;/b&gt;") || strings.Contains(body, "<b>coucou") || strings.Contains(body, "r-lu") {
		t.Error("line missing, not escaped, or read too early")
	}
	// Received: counted on every page until the conversation is opened, by a page of the game only.
	if body := e.get(t, b, "/jeu/jouer.html"); !strings.Contains(body, `class="r-pastille">1<`) {
		t.Error("no unread count")
	}
	e.ajaxGet(t, b, to(aid), map[string]string{"Sec-Fetch-Site": "cross-site"})
	if n, err := e.st.ChatUnread(bid); err != nil || n != 1 {
		t.Errorf("after a cross-site visit: %d unread, %v", n, err)
	}
	e.sameSite(t, b, to(aid))
	if n, err := e.st.ChatUnread(bid); err != nil || n != 0 {
		t.Errorf("after the visit: %d unread, %v", n, err)
	}
	if body := e.get(t, a, to(bid)); !strings.Contains(body, `class="r-lu"`) {
		t.Error("no read tick")
	}
	// A third player sees nothing of it; empty and long lines are refused.
	if body := e.get(t, c, to(aid)); strings.Contains(body, "coucou") {
		t.Error("conversation of others shown")
	}
	for _, bad := range []string{"  ", strings.Repeat("é", maxChat+1)} {
		if flashText(e.form(t, a, "/jeu/chat.html", say(bid, bad))) == "" {
			t.Errorf("%d characters accepted", len(bad))
		}
	}
	if lines, err := e.st.Chat(aid, bid); err != nil || len(lines) != 1 {
		t.Errorf("%d lines, %v", len(lines), err)
	}
}

func TestHakaShopPage(t *testing.T) {
	e, c := hakaWeb(t, 100)
	srv := e.h.(*server)
	o := &srv.content.Haka.Offers[0] // ficelle
	o.Always, o.Qty, o.Price = true, 1, 10
	body := e.get(t, c, "/jeu/haka.html")
	for _, want := range []string{`name="haka_ficelle"`, "Toujours à bord", "Trésors de la semaine", `data-prix="10"`, `id="haka-solde">100<`} {
		if !strings.Contains(body, want) {
			t.Errorf("haka.html lacks %q", want)
		}
	}
	if !strings.Contains(e.get(t, c, "/jeu/jouer.html"), `href="/jeu/haka.html"`) {
		t.Error("no link on the pirogue")
	}
	if got := flashText(e.form(t, c, "/jeu/haka.html", url.Values{"haka_ficelle": {"4"}, "haka_loupe": {"1"}, "haka_boite_de_the": {""}})); !strings.Contains(got, "4 x ficelle") {
		t.Errorf("order: %q", got)
	}
	if st := e.state(t); st.AP != 20 || st.Inventory["ficelle"] != 4 || st.Inventory["loupe"] != 2 {
		t.Errorf("after the order: AP %d, %v", st.AP, st.Inventory)
	}
	for _, bad := range []url.Values{{"haka_ficelle": {"-1"}}, {"haka_ficelle": {"x"}}, {"haka_ficelle": {"1", "1"}}, {"haka_ficelle": {"3"}}, {"haka_loupe": {"1"}}, {}} {
		if e.form(t, c, "/jeu/haka.html", bad); e.state(t).AP != 20 {
			t.Errorf("%v traded", bad)
		}
	}
	e.setState(t, func(s *game.State) { s.Pos = game.Pos{Island: "test", Row: 2, Col: 2} })
	if body := e.get(t, c, "/jeu/haka.html"); !strings.Contains(body, "Haka n'est pas ici") || strings.Contains(body, `name="haka_ficelle"`) {
		t.Error("the shop can be used from afar")
	}
}
