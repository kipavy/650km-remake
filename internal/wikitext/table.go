package wikitext

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	fileLinkPrefixes = []string{"fichier:", "file:", "image:"}
	spanAttr         = regexp.MustCompile(`(?i)\b(colspan|rowspan)\s*=\s*"?(\d+)"?`)
	htmlTag          = regexp.MustCompile(`<[^>]*>`)
	brTag            = regexp.MustCompile(`(?i)<br\s*/?>`)
	spaces           = regexp.MustCompile(`\s+`)
)

type cell struct {
	text    string
	colspan int
	rowspan int
}

// Table parses the first {| ... |} table in src; each row is its cells' text.
func Table(src string) [][]string {
	t := Tables(src)
	if len(t) == 0 {
		return nil
	}
	return t[0]
}

// Tables parses every top-level {| ... |} table in src.
func Tables(src string) [][][]string {
	var out [][][]string
	var cur []string
	depth := 0
	for _, line := range strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n") {
		trim := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trim, "{|"):
			if depth == 0 {
				cur = nil
			} else {
				cur = append(cur, line)
			}
			depth++
		case strings.HasPrefix(trim, "|}") && depth > 0:
			depth--
			if depth == 0 {
				out = append(out, buildTable(cur))
			} else {
				cur = append(cur, line)
			}
		case depth > 0:
			cur = append(cur, line)
		}
	}
	return out
}

func buildTable(lines []string) [][]string {
	var rows [][]cell
	var row []cell
	flush := func() {
		if len(row) > 0 {
			rows = append(rows, row)
		}
		row = nil
	}
	appendToLast := func(line string) {
		if len(row) > 0 {
			row[len(row)-1].text += "\n" + line
		}
	}
	nested := 0
	for _, line := range lines {
		trim := strings.TrimSpace(line)
		// nested tables stay inside the current cell's text
		if strings.HasPrefix(trim, "{|") {
			nested++
		}
		if nested > 0 {
			appendToLast(line)
			if strings.HasPrefix(trim, "|}") {
				nested--
			}
			continue
		}
		switch {
		case strings.HasPrefix(trim, "|-"):
			flush()
		case strings.HasPrefix(trim, "|+"):
		case strings.HasPrefix(trim, "|") || strings.HasPrefix(trim, "!"):
			sep := "||"
			if trim[0] == '!' {
				sep = "!!"
			}
			for _, raw := range splitCells(trim[1:], sep) {
				row = append(row, parseCell(raw))
			}
		default:
			appendToLast(line)
		}
	}
	flush()
	return expandSpans(rows)
}

// splitCells splits a cell line on sep (and on "||") outside links and templates.
func splitCells(s, sep string) []string {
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
		case depth == 0 && i+1 < len(s) && (s[i:i+2] == sep || s[i:i+2] == "||"):
			parts = append(parts, s[last:i])
			last = i + 2
			i++
		}
	}
	return append(parts, s[last:])
}

func parseCell(raw string) cell {
	c := cell{colspan: 1, rowspan: 1}
	if bar := indexTop(raw, '|'); bar >= 0 && !strings.Contains(raw[:bar], "[[") && strings.Contains(raw[:bar], "=") {
		attrs := raw[:bar]
		raw = raw[bar+1:]
		for _, m := range spanAttr.FindAllStringSubmatch(attrs, -1) {
			n, _ := strconv.Atoi(m[2])
			if n < 1 {
				n = 1
			}
			if strings.EqualFold(m[1], "colspan") {
				c.colspan = n
			} else {
				c.rowspan = n
			}
		}
	}
	c.text = raw
	return c
}

func expandSpans(rows [][]cell) [][]string {
	var out [][]string
	pending := map[int]cell{} // column -> cell carried down, rowspan = rows still to fill
	for _, r := range rows {
		var line []string
		col := 0
		fill := func() {
			for {
				p, ok := pending[col]
				if !ok {
					return
				}
				line = append(line, strings.TrimSpace(p.text))
				if p.rowspan > 1 {
					p.rowspan--
					pending[col] = p
				} else {
					delete(pending, col)
				}
				col++
			}
		}
		for _, c := range r {
			fill()
			for k := 0; k < c.colspan; k++ {
				line = append(line, strings.TrimSpace(c.text))
				if c.rowspan > 1 {
					pending[col] = cell{text: c.text, rowspan: c.rowspan - 1}
				}
				col++
			}
		}
		fill()
		out = append(out, line)
	}
	return out
}

// FileLinks returns the file names of [[Fichier:X]], [[File:X]] and [[Image:X|...]] links.
func FileLinks(s string) []string {
	var out []string
	for i := 0; i+1 < len(s); i++ {
		if s[i:i+2] != "[[" {
			continue
		}
		rest := s[i+2:]
		for _, p := range fileLinkPrefixes {
			if len(rest) >= len(p) && strings.EqualFold(rest[:len(p)], p) {
				body := rest[len(p):]
				end := strings.Index(body, "]]")
				if end < 0 {
					break
				}
				out = append(out, strings.TrimSpace(splitTop(body[:end])[0]))
				break
			}
		}
	}
	return out
}

// PlainText strips links, file embeds, HTML tags and bold/italic markers.
func PlainText(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if i+1 < len(s) && s[i:i+2] == "[[" {
			if end := matchLink(s, i); end >= 0 {
				inner := s[i+2 : end]
				lower := strings.ToLower(inner)
				isFile := false
				for _, p := range fileLinkPrefixes {
					if strings.HasPrefix(lower, p) {
						isFile = true
					}
				}
				if !isFile {
					parts := splitTop(inner)
					b.WriteString(PlainText(parts[len(parts)-1]))
				}
				i = end + 1
				continue
			}
		}
		b.WriteByte(s[i])
	}
	t := brTag.ReplaceAllString(b.String(), " ")
	t = htmlTag.ReplaceAllString(t, "")
	t = strings.NewReplacer("'''", "", "''", "").Replace(t)
	return strings.TrimSpace(spaces.ReplaceAllString(t, " "))
}

func matchLink(s string, start int) int {
	depth := 0
	for i := start; i+1 < len(s); i++ {
		switch s[i : i+2] {
		case "[[":
			depth++
			i++
		case "]]":
			depth--
			if depth == 0 {
				return i
			}
			i++
		}
	}
	return -1
}
