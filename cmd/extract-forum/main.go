// Command extract-forum converts the archived SMF forum (Wayback captures, ISO-8859-1 HTML) into one text file per topic
// under sources/forum/, plus an index. The messages of every capture of a topic (pages, ".msg" pages, session-id variants,
// printpage) are merged and deduplicated. Only the pseudonym and the rank of the author are kept: no profile, signature,
// avatar or IP. The output is deterministic: run it again on the same archive and nothing changes.
//
//	go run ./cmd/extract-forum -in /srv/650km/archive/forum -out sources/forum
package main

import (
	"bytes"
	"flag"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

func main() {
	in := flag.String("in", "/srv/650km/archive/forum", "directory of the archived forum pages")
	out := flag.String("out", "sources/forum", "output directory")
	flag.Parse()
	if err := run(*in, *out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// Message is one post of a topic.
type Message struct {
	ID     int    // SMF msg id; 0 for a post only seen in a printpage
	Reply  int    // « Réponse #N », 0 for the first post; -1 when unknown
	Date   string // as shown, e.g. "Jeu 29 Nov 2007, 19:17"
	Author string
	Rank   string // first line under the pseudonym (membergroup or post-count rank)
	Body   string
}

// Topic gathers the messages of every capture of one topic.
type Topic struct {
	ID       int
	Title    string
	Board    string
	BoardID  string
	Messages []Message
	Pages    int // captures read
}

var (
	reTopicFile = regexp.MustCompile(`topic[=_](\d+)`)
	reTitle     = regexp.MustCompile(`(?s)<title>(.*?)</title>`)
	reNavBoard  = regexp.MustCompile(`<a href="[^"]*\?board=(\d+)\.\d+" class="nav">([^<]*)</a>`)
	reMsgHead   = regexp.MustCompile(`(?s)topic=\d+\.msg(\d+)#msg\d+"><b>([^<]*)</b>([^<]*)</a>`)
	reReply     = regexp.MustCompile(`#(\d+)`)
	reAuthor    = regexp.MustCompile(`(?s)<td class="windowbg" valign="top" rowspan="2"[^>]*>\s*<b>(?:<a [^>]*>)?([^<]*)(?:</a>)?</b>\s*(?:<div class="smalltext">\s*([^<]*)<)?`)
	rePrintMeta = regexp.MustCompile(`(?s)Post(?:&eacute;|é) par: <b>([^<]*)</b> le <b>([^<]*)</b>\s*<hr />\s*<div style="margin: 0 5ex;">`)
	rePrintNav  = regexp.MustCompile(`(?s)<h2 class="normaltext">(.*?) => (.*?) => Discussion`)
	rePrintTtl  = regexp.MustCompile(`(?s)Titre: <b>(.*?)</b>`)
)

func run(in, out string) error {
	entries, err := os.ReadDir(in)
	if err != nil {
		return err
	}
	topics := map[int]*Topic{}
	get := func(id int) *Topic {
		if topics[id] == nil {
			topics[id] = &Topic{ID: id}
		}
		return topics[id]
	}
	var printpages []string
	for _, e := range entries {
		name := e.Name()
		m := reTopicFile.FindStringSubmatch(name)
		if m == nil || e.IsDir() || !strings.HasSuffix(name, ".html") {
			continue
		}
		id, _ := strconv.Atoi(m[1])
		if strings.Contains(name, "printpage") {
			printpages = append(printpages, name)
			continue
		}
		b, err := readLatin1(filepath.Join(in, name))
		if err != nil {
			return err
		}
		if !strings.Contains(b, `class="post"`) {
			continue // error, login or challenge page
		}
		t := get(id)
		t.Pages++
		parsePage(t, b)
	}
	sort.Strings(printpages)
	for _, name := range printpages {
		id, _ := strconv.Atoi(reTopicFile.FindStringSubmatch(name)[1])
		b, err := readLatin1(filepath.Join(in, name))
		if err != nil {
			return err
		}
		if !strings.Contains(b, `margin: 0 5ex;`) {
			continue
		}
		t := get(id)
		t.Pages++
		parsePrintpage(t, b)
	}

	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	old, _ := filepath.Glob(filepath.Join(out, "*.txt"))
	for _, f := range old {
		os.Remove(f)
	}
	ids := make([]int, 0, len(topics))
	for id, t := range topics {
		if len(t.Messages) > 0 {
			ids = append(ids, id)
		}
	}
	sort.Ints(ids)
	var idx strings.Builder
	idx.WriteString("topic\tmessages\tcaptures\tpremier\tdernier\tforum\ttitre\n")
	total := 0
	for _, id := range ids {
		t := topics[id]
		sortMessages(t.Messages)
		total += len(t.Messages)
		if err := os.WriteFile(filepath.Join(out, fmt.Sprintf("%d.txt", id)), []byte(render(t)), 0o644); err != nil {
			return err
		}
		fmt.Fprintf(&idx, "%d\t%d\t%d\t%s\t%s\t%s\t%s\n", id, len(t.Messages), t.Pages, t.Messages[0].Date,
			t.Messages[len(t.Messages)-1].Date, tsv(t.Board), tsv(t.Title))
	}
	if err := os.WriteFile(filepath.Join(out, "index.tsv"), []byte(idx.String()), 0o644); err != nil {
		return err
	}
	fmt.Printf("%d sujets, %d messages\n", len(ids), total)
	return nil
}

func tsv(s string) string { return strings.NewReplacer("\t", " ", "\n", " ").Replace(s) }

func readLatin1(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return decode1252(raw), nil
}

// cp1252 maps the bytes 0x80-0x9F of Windows-1252 (what browsers use for a page declared ISO-8859-1); the other bytes
// are Latin-1.
var cp1252 = [32]rune{'€', 0x81, '‚', 'ƒ', '„', '…', '†', '‡', 'ˆ', '‰', 'Š', '‹', 'Œ', 0x8d, 'Ž', 0x8f,
	0x90, '‘', '’', '“', '”', '•', '–', '—', '˜', '™', 'š', '›', 'œ', 0x9d, 'ž', 'Ÿ'}

func decode1252(b []byte) string {
	var sb strings.Builder
	sb.Grow(len(b) + len(b)/8)
	for _, c := range b {
		switch {
		case c < 0x80:
			sb.WriteByte(c)
		case c < 0xa0:
			sb.WriteRune(cp1252[c-0x80])
		default:
			sb.WriteRune(rune(c))
		}
	}
	return sb.String()
}

func parsePage(t *Topic, b string) {
	if t.Title == "" {
		if m := reTitle.FindStringSubmatch(b); m != nil {
			t.Title = clean(m[1])
		}
	}
	if t.Board == "" {
		if ms := reNavBoard.FindAllStringSubmatch(b, -1); len(ms) > 0 {
			last := ms[len(ms)-1]
			t.BoardID, t.Board = last[1], clean(last[2])
		}
	}
	chunks := strings.Split(b, `<td class="windowbg3" colspan="2">`)
	for _, c := range chunks[1:] {
		h := reMsgHead.FindStringSubmatch(c)
		if h == nil {
			continue
		}
		id, _ := strconv.Atoi(h[1])
		reply := 0
		if r := reReply.FindStringSubmatch(html.UnescapeString(h[2])); r != nil {
			reply, _ = strconv.Atoi(r[1])
		}
		msg := Message{ID: id, Reply: reply, Date: clean(h[3])}
		if a := reAuthor.FindStringSubmatch(c); a != nil {
			msg.Author, msg.Rank = clean(a[1]), clean(a[2])
		}
		i := strings.Index(c, `<div class="post">`)
		if i < 0 {
			continue
		}
		msg.Body = toText(balancedDiv(c[i:]))
		addMessage(t, msg)
	}
}

func parsePrintpage(t *Topic, b string) {
	if t.Title == "" {
		if m := rePrintTtl.FindStringSubmatch(b); m != nil {
			t.Title = clean(m[1])
		}
	}
	if t.Board == "" {
		if m := rePrintNav.FindStringSubmatch(b); m != nil {
			t.Board = clean(m[2])
		}
	}
	locs := rePrintMeta.FindAllStringSubmatchIndex(b, -1)
	for n, l := range locs {
		start := l[1] - len(`<div style="margin: 0 5ex;">`)
		msg := Message{ID: 0, Reply: n, Author: clean(b[l[2]:l[3]]), Date: clean(b[l[4]:l[5]]),
			Body: toText(balancedDiv(b[start:]))}
		addMessage(t, msg)
	}
}

// addMessage keeps one copy of each post: same msg id, or, for a printpage post, same author and date.
func addMessage(t *Topic, m Message) {
	for i, o := range t.Messages {
		if m.ID != 0 && o.ID == m.ID || (m.ID == 0 || o.ID == 0) && o.Author == m.Author && o.Date == m.Date {
			if o.ID == 0 && m.ID != 0 { // a page capture is richer than a printpage one (rank, msg id)
				t.Messages[i] = m
			} else if len(m.Body) > len(o.Body) && o.ID == m.ID {
				t.Messages[i].Body = m.Body
			}
			return
		}
	}
	t.Messages = append(t.Messages, m)
}

// sortMessages orders the posts by reply number, then msg id (a later capture may renumber after a deletion).
func sortMessages(ms []Message) {
	sort.SliceStable(ms, func(i, j int) bool {
		if ms[i].Reply != ms[j].Reply {
			return ms[i].Reply < ms[j].Reply
		}
		return ms[i].ID < ms[j].ID
	})
}

func render(t *Topic) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\nforum: %s\nsource: http://forum.650km.com/index.php?topic=%d.0\nmessages: %d (captures lues : %d)\n",
		t.Title, t.Board, t.ID, len(t.Messages), t.Pages)
	for _, m := range t.Messages {
		id := "printpage"
		if m.ID != 0 {
			id = fmt.Sprintf("msg%d", m.ID)
		}
		author := m.Author
		if m.Rank != "" {
			author += " (" + m.Rank + ")"
		}
		fmt.Fprintf(&b, "\n--- #%d · %s · %s · %s\n%s\n", m.Reply, id, m.Date, author, m.Body)
	}
	return b.String()
}

// balancedDiv returns the element starting at s (a <div ...>) up to its matching </div>.
func balancedDiv(s string) string {
	depth := 0
	for i := 0; i < len(s); {
		switch {
		case strings.HasPrefix(s[i:], "<div"):
			depth++
			i += 4
		case strings.HasPrefix(s[i:], "</div>"):
			depth--
			i += 6
			if depth == 0 {
				return s[:i]
			}
		default:
			i++
		}
	}
	return s
}

var (
	reSmiley  = regexp.MustCompile(`<img [^>]*Smileys/[^>]*>`)
	reImg     = regexp.MustCompile(`<img [^>]*src="([^"]*)"[^>]*>`)
	reLink    = regexp.MustCompile(`(?s)<a [^>]*href="([^"]*)"[^>]*>(.*?)</a>`)
	reQHead   = regexp.MustCompile(`(?s)<div class="quoteheader">(.*?)</div>`)
	reTag     = regexp.MustCompile(`<[^>]*>`)
	reSpaces  = regexp.MustCompile(`[ \t\x{a0}]+`)
	reBlank   = regexp.MustCompile(`\n{3,}`)
	reBreak   = regexp.MustCompile(`(?i)<br\s*/?>|</?(p|li|tr|table)[^>]*>`)
	reCodeHdr = regexp.MustCompile(`(?s)<div class="codeheader">.*?</div>`)
	reEmail   = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)
)

// toText converts a post body to plain text; quotes become lines prefixed with "> ".
func toText(s string) string {
	s = reSmiley.ReplaceAllString(s, "")
	s = reImg.ReplaceAllString(s, "[image $1]")
	s = reQHead.ReplaceAllStringFunc(s, func(q string) string {
		return "\n\x01QH" + reTag.ReplaceAllString(reQHead.FindStringSubmatch(q)[1], "") + "\n"
	})
	s = reLink.ReplaceAllStringFunc(s, func(a string) string {
		m := reLink.FindStringSubmatch(a)
		txt := strings.TrimSpace(reTag.ReplaceAllString(m[2], ""))
		if txt == "" || txt == m[1] || strings.HasPrefix(m[1], "javascript") {
			return m[2]
		}
		return m[2] + " [" + m[1] + "]"
	})
	s = reCodeHdr.ReplaceAllString(s, "\n")
	// quotes: mark the lines inside <div class="quote"> ... </div>, nested quotes included
	var out bytes.Buffer
	depth, quote := 0, []int{}
	for i := 0; i < len(s); {
		switch {
		case strings.HasPrefix(s[i:], `<div class="quote">`):
			depth++
			quote = append(quote, depth)
			out.WriteString("\n\x01QS")
			i += len(`<div class="quote">`)
		case strings.HasPrefix(s[i:], "<div"):
			depth++
			if j := strings.IndexByte(s[i:], '>'); j >= 0 {
				i += j + 1
			} else {
				i = len(s)
			}
		case strings.HasPrefix(s[i:], "</div>"):
			if len(quote) > 0 && quote[len(quote)-1] == depth {
				quote = quote[:len(quote)-1]
				out.WriteString("\n\x01QE\n")
			}
			depth--
			i += 6
		default:
			out.WriteByte(s[i])
			i++
		}
	}
	s = reBreak.ReplaceAllString(out.String(), "\n")
	s = html.UnescapeString(reTag.ReplaceAllString(s, ""))
	var lines []string
	level := 0
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimSpace(reSpaces.ReplaceAllString(l, " "))
		for {
			switch {
			case strings.HasPrefix(l, "\x01QS"):
				level++
				l = strings.TrimSpace(l[3:])
				continue
			case strings.HasPrefix(l, "\x01QE"):
				level--
				l = strings.TrimSpace(l[3:])
				continue
			case strings.HasPrefix(l, "\x01QH"):
				l = "[" + strings.TrimSpace(l[3:]) + "]"
			}
			break
		}
		if level < 0 {
			level = 0
		}
		lines = append(lines, strings.Repeat("> ", level)+l)
	}
	s = strings.Join(lines, "\n")
	s = regexp.MustCompile(`(?m)^(> )+$`).ReplaceAllString(s, "")
	s = reEmail.ReplaceAllString(s, "[e-mail masqué]") // personal data: never kept
	return strings.TrimSpace(reBlank.ReplaceAllString(s, "\n\n"))
}

// clean unescapes an inline HTML fragment and collapses its spaces.
func clean(s string) string {
	s = html.UnescapeString(reTag.ReplaceAllString(s, ""))
	return strings.TrimSpace(reSpaces.ReplaceAllString(strings.ReplaceAll(s, "\n", " "), " "))
}
