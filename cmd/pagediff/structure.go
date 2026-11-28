package main

import (
	"fmt"
	"io"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"
)

// latin9 maps the 8 bytes where ISO-8859-15 differs from ISO-8859-1; the other bytes are their own code point.
var latin9 = map[byte]rune{0xA4: '€', 0xA6: 'Š', 0xA8: 'š', 0xB4: 'Ž', 0xB8: 'ž', 0xBC: 'Œ', 0xBD: 'œ', 0xBE: 'Ÿ'}

// DecodeISO885915 turns a capture of the retro (ISO-8859-15) into UTF-8. A file that is already valid UTF-8 with
// non-ASCII text is returned as is.
func DecodeISO885915(b []byte) string {
	if utf8.Valid(b) {
		for _, c := range b {
			if c >= 0x80 {
				return string(b)
			}
		}
	}
	var sb strings.Builder
	sb.Grow(len(b))
	for _, c := range b {
		if r, ok := latin9[c]; ok {
			sb.WriteRune(r)
		} else {
			sb.WriteRune(rune(c))
		}
	}
	return sb.String()
}

// Selector is an excluded subtree: "#id", "tag.class", "tag#id" or "tag".
type Selector struct {
	Tag, ID, Class string
}

func ParseSelector(s string) (Selector, error) {
	var sel Selector
	rest := strings.TrimSpace(s)
	if i := strings.IndexAny(rest, "#."); i >= 0 {
		sel.Tag, rest = rest[:i], rest[i:]
		switch rest[0] {
		case '#':
			sel.ID = rest[1:]
		case '.':
			sel.Class = rest[1:]
		}
	} else {
		sel.Tag = rest
	}
	if sel.Tag == "" && sel.ID == "" && sel.Class == "" || strings.ContainsAny(sel.ID+sel.Class, "#. ") {
		return sel, fmt.Errorf("sélecteur non pris en charge : %q", s)
	}
	return sel, nil
}

func (sel Selector) match(n *html.Node) bool {
	if sel.Tag != "" && n.Data != sel.Tag {
		return false
	}
	if sel.ID != "" && attr(n, "id") != sel.ID {
		return false
	}
	if sel.Class != "" && !slices.Contains(strings.Fields(attr(n, "class")), sel.Class) {
		return false
	}
	return true
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

// Element is a normalised element: tag, id and sorted classes; text and other attributes are dropped.
type Element struct {
	Tag, ID string
	Classes []string
	Parent  int // index of the nearest ancestor with an id, -1 at the root
}

// Key is "tag.class1.class2", the name of an element without id.
func (e Element) Key() string {
	if len(e.Classes) == 0 {
		return e.Tag
	}
	return e.Tag + "." + strings.Join(e.Classes, ".")
}

var numericID = regexp.MustCompile(`^\d+$`)

// maskID hides the ids that change from one page to the other: an action link a#<number> becomes a#<action>,
// except the 8 move arrows d36..d43, whose ids are not numeric anyway.
func maskID(tag, id string) string {
	if tag == "a" && numericID.MatchString(id) {
		return "<action>"
	}
	return id
}

// Normalize parses a page and returns its elements in document order, without script, style and the excluded
// subtrees.
func Normalize(r io.Reader, exclude []Selector) ([]Element, error) {
	doc, err := html.Parse(r)
	if err != nil {
		return nil, err
	}
	var out []Element
	var walk func(n *html.Node, parent int)
	walk = func(n *html.Node, parent int) {
		if n.Type == html.ElementNode {
			if n.Data == "script" || n.Data == "style" || n.Data == "noscript" {
				return
			}
			for _, sel := range exclude {
				if sel.match(n) {
					return
				}
			}
			classes := strings.Fields(attr(n, "class"))
			sort.Strings(classes)
			e := Element{Tag: n.Data, ID: maskID(n.Data, attr(n, "id")), Classes: classes, Parent: parent}
			out = append(out, e)
			if e.ID != "" {
				parent = len(out) - 1
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, parent)
		}
	}
	walk(doc, -1)
	return out, nil
}

// Diff is the structural difference between a capture and our page.
type Diff struct {
	CaptureIDs, CommonIDs int
	OnlyCapture, OnlyOurs []string            // ids present on one side
	Classes               []string            // "id: capture [a b] / ours [a c]"
	OutOfOrder            []string            // common ids outside the longest common subsequence
	Children              map[string][]string // id -> "tag.class: capture n / ours m"
}

// Score is the share of the capture's ids found in our page (1 when the capture has none).
func (d Diff) Score() float64 {
	if d.CaptureIDs == 0 {
		return 1
	}
	return float64(d.CommonIDs) / float64(d.CaptureIDs)
}

// idsOf lists the distinct ids in document order, with their element.
func idsOf(els []Element) ([]string, map[string]Element) {
	var order []string
	byID := map[string]Element{}
	for _, e := range els {
		if e.ID == "" {
			continue
		}
		if _, dup := byID[e.ID]; !dup {
			order = append(order, e.ID)
			byID[e.ID] = e
		}
	}
	return order, byID
}

// childCounts counts, under each element with an id, the elements without id down to the next id, by Key.
func childCounts(els []Element) map[string]map[string]int {
	out := map[string]map[string]int{}
	for _, e := range els {
		if e.ID != "" || e.Parent < 0 {
			continue
		}
		pid := els[e.Parent].ID
		if out[pid] == nil {
			out[pid] = map[string]int{}
		}
		out[pid][e.Key()]++
	}
	return out
}

// lcs returns the longest common subsequence of a and b.
func lcs(a, b []string) []string {
	n, m := len(a), len(b)
	t := make([][]int, n+1)
	for i := range t {
		t[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				t[i][j] = t[i+1][j+1] + 1
			} else {
				t[i][j] = max(t[i+1][j], t[i][j+1])
			}
		}
	}
	var out []string
	for i, j := 0, 0; i < n && j < m; {
		switch {
		case a[i] == b[j]:
			out = append(out, a[i])
			i++
			j++
		case t[i+1][j] >= t[i][j+1]:
			i++
		default:
			j++
		}
	}
	return out
}

// Compare diffs the normalised capture against our normalised page.
func Compare(capture, ours []Element) Diff {
	capOrder, capBy := idsOf(capture)
	ourOrder, ourBy := idsOf(ours)
	d := Diff{CaptureIDs: len(capOrder), Children: map[string][]string{}}
	var capCommon, ourCommon []string
	for _, id := range capOrder {
		if _, ok := ourBy[id]; ok {
			d.CommonIDs++
			capCommon = append(capCommon, id)
		} else {
			d.OnlyCapture = append(d.OnlyCapture, id)
		}
	}
	for _, id := range ourOrder {
		if _, ok := capBy[id]; ok {
			ourCommon = append(ourCommon, id)
		} else {
			d.OnlyOurs = append(d.OnlyOurs, id)
		}
	}
	for _, id := range capCommon {
		if c, o := capBy[id].Classes, ourBy[id].Classes; !slices.Equal(c, o) {
			d.Classes = append(d.Classes, fmt.Sprintf("%s : capture [%s] / remake [%s]", id, strings.Join(c, " "), strings.Join(o, " ")))
		}
	}
	inOrder := map[string]bool{}
	for _, id := range lcs(capCommon, ourCommon) {
		inOrder[id] = true
	}
	for _, id := range capCommon {
		if !inOrder[id] {
			d.OutOfOrder = append(d.OutOfOrder, id)
		}
	}
	cc, oc := childCounts(capture), childCounts(ours)
	for _, id := range capCommon {
		keys := map[string]bool{}
		for k := range cc[id] {
			keys[k] = true
		}
		for k := range oc[id] {
			keys[k] = true
		}
		var ks []string
		for k := range keys {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		for _, k := range ks {
			if cc[id][k] != oc[id][k] {
				d.Children[id] = append(d.Children[id], fmt.Sprintf("%s : capture %d / remake %d", k, cc[id][k], oc[id][k]))
			}
		}
	}
	return d
}
