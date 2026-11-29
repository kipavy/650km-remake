package main

import "testing"

func TestToText(t *testing.T) {
	in := `<div class="post">Bonjour<br />` +
		`<div class="quoteheader"><a href="x">Citation de: a le Jeu 29 Nov 2007, 12:37</a></div>` +
		`<div class="quote">dedans<div class="quote">encore</div></div>` +
		`<img src="http://forum.650km.com/Smileys/default/wink.gif" alt="Clin d'oeil" /> l&#039;île ` +
		`<a href="http://exemple.org/a">lien</a></div>`
	want := "Bonjour\n\n[Citation de: a le Jeu 29 Nov 2007, 12:37]\n\n> dedans\n> > encore\n\nl'île lien [http://exemple.org/a]"
	if got := toText(balancedDiv(in)); got != want {
		t.Errorf("toText:\n%q\nwant\n%q", got, want)
	}
}

func TestDecode1252(t *testing.T) {
	if got := decode1252([]byte{'l', 0xe9, 0x80, 0x9c}); got != "lé€œ" {
		t.Errorf("decode1252 = %q", got)
	}
}

func TestAddMessageDedup(t *testing.T) {
	tp := &Topic{}
	addMessage(tp, Message{ID: 0, Reply: 1, Author: "a", Date: "d", Body: "x"})
	addMessage(tp, Message{ID: 7, Reply: 1, Author: "a", Date: "d", Rank: "r", Body: "x"})
	addMessage(tp, Message{ID: 7, Reply: 1, Author: "a", Date: "d", Body: "x"})
	if len(tp.Messages) != 1 || tp.Messages[0].ID != 7 || tp.Messages[0].Rank != "r" {
		t.Errorf("messages = %+v", tp.Messages)
	}
}

func TestEmailMasked(t *testing.T) {
	if got := toText(`<div class="post">écris à jean.dupont@exemple.fr</div>`); got != "écris à [e-mail masqué]" {
		t.Errorf("toText = %q", got)
	}
}
