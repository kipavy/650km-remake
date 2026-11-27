package extract

import (
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"km650/internal/wikitext"
)

var (
	headingRe    = regexp.MustCompile(`^(=+)\s*(.*?)\s*=+\s*$`)
	itemNameRe   = regexp.MustCompile(`(?s)<h[34]>(.*?)</h[34]>`)
	durabilityRe = regexp.MustCompile(`Solidit[ée]\s*:\s*(\d+)`)
	lotRe        = regexp.MustCompile(`Lot de (\d+)`)
	trapUsesRe   = regexp.MustCompile(`Relevab\w*\s+(\d+)\s+fois`) // Pièges.wiki: "Relevabe 10 fois" (sic)
	bookLinkRe   = regexp.MustCompile(`\[\[Livres#[^|\]]*\|([^\]]+)\]\]`)
	bookTextRe   = regexp.MustCompile(`(?i)\b((?:livres?|manuels?|livret|journal)\b[^\n<\[\]|]*?\d+)`)
	// a quantity directly followed by a file link or an {{objet|...}} template
	ingredientRe = regexp.MustCompile(`(\d{1,3}(?:[  ]\d{3})+|\d+)\s*(\[\[(?:Image|Fichier|File):[^\]]*\]\]|\{\{[Oo]bjet\|[^}]*\}\})`)
)

func readPage(dir, title string) (string, error) {
	b, err := os.ReadFile(filepath.Join(dir, title+".wiki"))
	if err != nil {
		return "", err
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n"), nil
}

type section struct {
	Level int
	Title string
	Path  []string // titles of the enclosing sections, outermost first
	Body  string
}

// sections splits a page on its == headings ==; text before the first heading has Level 0.
func sections(src string) []section {
	var out []section
	cur := section{}
	var stack []section
	var body []string
	flush := func() {
		cur.Body = strings.Join(body, "\n")
		out = append(out, cur)
		body = nil
	}
	for _, line := range strings.Split(src, "\n") {
		m := headingRe.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil || len(m[1]) < 2 {
			body = append(body, line)
			continue
		}
		flush()
		level := len(m[1])
		for len(stack) > 0 && stack[len(stack)-1].Level >= level {
			stack = stack[:len(stack)-1]
		}
		path := make([]string, 0, len(stack))
		for _, s := range stack {
			path = append(path, s.Title)
		}
		cur = section{Level: level, Title: m[2], Path: path}
		stack = append(stack, cur)
	}
	flush()
	return out
}

func (s section) under(title string) bool {
	if s.Title == title {
		return true
	}
	for _, p := range s.Path {
		if p == title {
			return true
		}
	}
	return false
}

// ingredient is one "N[[Image:X|link=Page#Anchor]]" or "N{{objet|X|Page}}" entry;
// Names holds the candidate names (anchor, then file stem) to resolve later.
type ingredient struct {
	Qty   int
	Names []string
}

func ingredients(cell string) []ingredient {
	var out []ingredient
	for _, m := range ingredientRe.FindAllStringSubmatch(cell, -1) {
		qty, _ := strconv.Atoi(strings.NewReplacer(" ", "", " ", "").Replace(m[1]))
		out = append(out, ingredient{Qty: qty, Names: refNames(m[2])})
	}
	return out
}

// refNames returns the candidate names of a file link or objet template.
func refNames(ref string) []string {
	var names []string
	if strings.HasPrefix(ref, "{{") {
		parts := strings.Split(strings.Trim(ref, "{}"), "|")
		if len(parts) > 1 {
			names = append(names, cleanName(parts[1]))
		}
		return names
	}
	inner := strings.TrimSuffix(strings.TrimPrefix(ref, "[["), "]]")
	parts := strings.Split(inner, "|")
	file := parts[0][strings.Index(parts[0], ":")+1:]
	// the file is the more reliable name: anchors are sometimes copy-pasted
	// from another row ("Tissu épais.gif|link=...#Fer de pioche")
	names = append(names, cleanName(stem(file)))
	for _, p := range parts[1:] {
		p = strings.TrimSpace(p)
		if strings.HasPrefix(p, "link=") {
			if i := strings.Index(p, "#"); i >= 0 {
				names = append(names, cleanName(p[i+1:]))
			}
		}
	}
	return names
}

func stem(file string) string {
	file = strings.TrimSpace(file)
	if i := strings.LastIndex(file, "."); i > 0 {
		return file[:i]
	}
	return file
}

func cleanName(s string) string {
	if u, err := url.PathUnescape(s); err == nil {
		s = u
	}
	s = strings.ReplaceAll(s, "_", " ")
	return strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(s), ":"))
}

func firstFile(cell string) string {
	if fl := wikitext.FileLinks(cell); len(fl) > 0 {
		return fileName(fl[0])
	}
	return ""
}

// fileName returns the canonical wiki file name (as in images.json): spaces as
// underscores, first letter upper-cased.
func fileName(f string) string {
	f = strings.ReplaceAll(strings.TrimSpace(f), " ", "_")
	if f == "" {
		return f
	}
	r := []rune(f)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

func atoi(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}
