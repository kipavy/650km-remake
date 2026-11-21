// Package wikitext parses the subset of MediaWiki markup used by the archived wiki.
package wikitext

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Template is a parsed {{Name|a|b=c}} call. Positional params are keyed "1", "2"...
type Template struct {
	Name   string
	Params map[string]string
}

// Templates returns every {{name|...}} in src, outer templates before the ones nested in them.
func Templates(src, name string) []Template {
	var out []Template
	for i := 0; i+1 < len(src); i++ {
		if src[i] != '{' || src[i+1] != '{' || (i+2 < len(src) && src[i+2] == '{') {
			continue
		}
		end := matchEnd(src, i)
		if end < 0 {
			continue
		}
		parts := splitTop(src[i+2 : end])
		if sameName(parts[0], name) {
			out = append(out, Template{Name: strings.TrimSpace(parts[0]), Params: parseParams(parts[1:])})
		}
	}
	return out
}

// Inner returns the first parameter of every {{tmpl|X}} found in s.
func Inner(s, tmpl string) []string {
	var out []string
	for _, t := range Templates(s, tmpl) {
		if v, ok := t.Params["1"]; ok {
			out = append(out, v)
		}
	}
	return out
}

func sameName(got, want string) bool {
	got, want = strings.TrimSpace(got), strings.TrimSpace(want)
	if got == "" || want == "" {
		return false
	}
	g, gs := utf8.DecodeRuneInString(got)
	w, ws := utf8.DecodeRuneInString(want)
	return unicode.ToLower(g) == unicode.ToLower(w) && got[gs:] == want[ws:]
}

// matchEnd returns the index of the "}}" closing the "{{" at start, or -1.
func matchEnd(s string, start int) int {
	depth := 0
	for i := start; i+1 < len(s); i++ {
		switch {
		case s[i] == '{' && s[i+1] == '{':
			depth++
			i++
		case s[i] == '}' && s[i+1] == '}':
			depth--
			if depth == 0 {
				return i
			}
			i++
		}
	}
	return -1
}

// splitTop splits on '|' outside nested {{ }} and [[ ]].
func splitTop(s string) []string {
	var parts []string
	depth, last := 0, 0
	for i := 0; i < len(s); i++ {
		switch {
		case i+1 < len(s) && (s[i:i+2] == "{{" || s[i:i+2] == "[["):
			depth++
			i++
		case i+1 < len(s) && (s[i:i+2] == "}}" || s[i:i+2] == "]]"):
			depth--
			i++
		case s[i] == '|' && depth == 0:
			parts = append(parts, s[last:i])
			last = i + 1
		}
	}
	return append(parts, s[last:])
}

// indexTop returns the index of the first byte c outside nested {{ }} and [[ ]], or -1.
func indexTop(s string, c byte) int {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch {
		case i+1 < len(s) && (s[i:i+2] == "{{" || s[i:i+2] == "[["):
			depth++
			i++
		case i+1 < len(s) && (s[i:i+2] == "}}" || s[i:i+2] == "]]"):
			depth--
			i++
		case s[i] == c && depth == 0:
			return i
		}
	}
	return -1
}

func parseParams(parts []string) map[string]string {
	params := make(map[string]string, len(parts))
	pos := 0
	for _, p := range parts {
		if eq := indexTop(p, '='); eq >= 0 {
			params[strings.TrimSpace(p[:eq])] = strings.TrimSpace(p[eq+1:])
			continue
		}
		pos++
		params[strconv.Itoa(pos)] = strings.TrimSpace(p)
	}
	return params
}
