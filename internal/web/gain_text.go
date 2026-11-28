package web

import (
	"bytes"
	"html"
	"regexp"
	"strings"
)

var (
	gainTagRe   = regexp.MustCompile(`<[^>]*>`)
	gainSpaceRe = regexp.MustCompile(`\s+`)
)

// GainText renders the gathering result of the game page (bloc_resultat) for qty units of a resource named name,
// lower-cased as gain (ajax.go) does, and returns its visible text ("Vous récupérez 1 tissu"). The fidelity report
// checks it against the retro.
func GainText(qty int, name string) (string, error) {
	data := struct {
		Gain    *gainView
		Flash   *flash
		Combat  *combatView
		Journal []string
	}{Gain: &gainView{Name: strings.ToLower(name), Qty: qty}}
	var buf bytes.Buffer
	if err := loadTemplates()["blocs"].ExecuteTemplate(&buf, "bloc_resultat", data); err != nil {
		return "", err
	}
	text := html.UnescapeString(gainTagRe.ReplaceAllString(buf.String(), " "))
	return strings.TrimSpace(gainSpaceRe.ReplaceAllString(text, " ")), nil
}
