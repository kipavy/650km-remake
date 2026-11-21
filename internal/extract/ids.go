// Package extract turns the archived Fandom wiki into the content YAML under data/.
package extract

import (
	"fmt"
	"sort"
	"strings"
)

var accents = strings.NewReplacer(
	"à", "a", "â", "a", "ä", "a", "á", "a", "ã", "a", "å", "a",
	"ç", "c",
	"é", "e", "è", "e", "ê", "e", "ë", "e",
	"î", "i", "ï", "i", "í", "i", "ì", "i",
	"ô", "o", "ö", "o", "ó", "o", "ò", "o", "õ", "o",
	"ù", "u", "û", "u", "ü", "u", "ú", "u",
	"ÿ", "y", "ñ", "n", "œ", "oe", "æ", "ae",
)

// ID derives a snake_case ASCII content id from a French name.
func ID(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	s = strings.ReplaceAll(s, "&", " et ")
	s = accents.Replace(s)
	var b strings.Builder
	sep := true
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			sep = false
		} else if !sep {
			b.WriteByte('_')
			sep = true
		}
	}
	return strings.TrimRight(b.String(), "_")
}

// bookAliases maps book names used outside Livres.wiki to its section names.
var bookAliases = map[string]string{
	"livret du pecheur": "livre de peche",
	"livre du chasseur": "livre de chasse",
}

// bookKey normalises a book name so that "Livre d'arme 2", "Livres d'armes 2"
// and "livre d'armes 2" compare equal.
func bookKey(name string) string {
	words := strings.Split(ID(name), "_")
	for i, w := range words {
		if len(w) > 2 && strings.HasSuffix(w, "s") {
			words[i] = strings.TrimSuffix(w, "s")
		}
	}
	k := strings.Join(words, " ")
	for from, to := range bookAliases {
		if strings.HasPrefix(k, from) {
			k = to + strings.TrimPrefix(k, from)
		}
	}
	return k
}

// Log collects extraction notes (skipped data, conflicts, corrections).
type Log struct {
	entries map[string][]string
}

func (l *Log) Add(topic, format string, args ...any) {
	if l == nil {
		return
	}
	if l.entries == nil {
		l.entries = map[string][]string{}
	}
	l.entries[topic] = append(l.entries[topic], fmt.Sprintf(format, args...))
}

// Markdown renders the log grouped by topic, sorted for stable diffs.
func (l *Log) Markdown() string {
	var b strings.Builder
	b.WriteString("# Journal d'extraction (généré par cmd/extract-wiki, ne pas éditer)\n")
	topics := make([]string, 0, len(l.entries))
	for t := range l.entries {
		topics = append(topics, t)
	}
	sort.Strings(topics)
	for _, t := range topics {
		lines := append([]string(nil), l.entries[t]...)
		sort.Strings(lines)
		fmt.Fprintf(&b, "\n## %s\n\n", t)
		prev := ""
		for _, line := range lines {
			if line != prev {
				fmt.Fprintf(&b, "- %s\n", line)
			}
			prev = line
		}
	}
	return b.String()
}
