package extract

import (
	"fmt"
	"regexp"
	"strings"

	"km650/internal/content"
	"km650/internal/wikitext"
)

const topicBrothers = "Les six frères"

var (
	brotherPlaceRe = regexp.MustCompile(`\[\[(\w+)\]\]\s*-\s*([A-I][1-9])`)
	brotherHoursRe = regexp.MustCompile(`(\d\d)h(\d\d) à (\d\d)h(\d\d)`)
	brotherKindRe  = regexp.MustCompile(`!colspan="\d+"\|Échanges - (.+)`)
	brotherTradeRe = regexp.MustCompile(`^\|\s*(\d+)\s+(.+?)<br\s*/?>\s*'''>'''\s*(\d+)\s+(.+)$`)
	brotherSayRe   = regexp.MustCompile(`^\|colspan="\d+"\|''(.+)''\s*$`)
	clothesLinkRe  = regexp.MustCompile(`\[\[Vêtements#([^|\]]+)\|([^\]]+)\]\]`)
	imageLinkRe    = regexp.MustCompile(`\[\[Image:[^|\]]+\|[^\]]*link=[^#\]]*#:?([^\]|]+)\]\]`)
)

// brotherRetro are the brothers seen on the retro. Chuck, « Négocier avec Chuck » a#1126 on Shaolan C-6, is there at
// 23:33-23:39 (2026-11-28) and at 11:41-11:46 (2026-12-01), hours of the game clock (heure.swf), never seen absent:
// outside the 01h00-07h30 of the wiki, he is taken to be there at every hour. The other brothers are unseen: their id
// is a guess (5200-5205) and, like Chuck, they are taken to be there at every hour (guess: the rule seen for Chuck).
var brotherRetro = map[string]struct {
	RetroID int
	AnyHour bool
}{"chuck": {1126, true}}

// brotherRetroIDMin is the first guessed retro id of a brother's action (plan 4c range, after the Ancients).
const brotherRetroIDMin = 5200

// extractBrothers extracts Les six frères -> brothers.yaml: one brother per island, his cell and hours, his dialogue and
// his trades. A set of clothes (« Ensemble en tissu ») is the pieces of its section of Vêtements.wiki, one of each.
func extractBrothers(dir string, b *Bundle, log *Log) error {
	page, err := readPage(dir, "Les six frères")
	if err != nil {
		return err
	}
	sets, err := clothesSets(dir)
	if err != nil {
		return err
	}
	items := map[string]bool{}
	for _, it := range b.Items {
		items[it.ID] = true
	}
	var out content.Brothers
	for _, s := range sections(page) {
		if s.Level != 3 || len(s.Path) == 0 || s.Path[len(s.Path)-1] != "Les Frères" {
			continue
		}
		name := strings.TrimSpace(s.Title)
		id := ID(name)
		br := content.Brother{ID: id, Name: name, Source: "wiki", HoursSource: "wiki"}
		if m := brotherPlaceRe.FindStringSubmatch(s.Body); m != nil {
			br.Island, br.Cell = ID(m[1]), m[2]
		}
		for _, m := range brotherHoursRe.FindAllStringSubmatch(s.Body, -1) {
			br.Hours = append(br.Hours, m[1]+":"+m[2]+"-"+m[3]+":"+m[4])
		}
		if m := brotherKindRe.FindStringSubmatch(s.Body); m != nil {
			br.Category = strings.TrimSpace(wikitext.PlainText(m[1]))
		}
		retroID, src := brotherRetroIDMin+len(out.List), "guess"
		if r, ok := brotherRetro[id]; ok {
			retroID, src = r.RetroID, "retro"
			if r.AnyHour {
				br.AnyHour, br.HoursSource = true, "retro"
				log.Add(topicBrothers, "%s : présent à toute heure (rétro : a#%d vu à 23h33 et 11h41, hors des heures du wiki %s)", name, r.RetroID, strings.Join(br.Hours, ", "))
			}
		} else {
			br.AnyHour, br.HoursSource = true, "guess"
			log.Add(topicBrothers, "%s : a#%d guess, présent à toute heure comme Chuck sur le rétro (guess ; heures du wiki %s)", name, retroID, strings.Join(br.Hours, ", "))
		}
		br.Action = content.Action{ID: "negocier_avec_" + id, Name: "Négocier avec " + name, RetroID: retroID, RetroIDSource: src,
			Kind: "frere_negocier", Source: src}
		for _, line := range strings.Split(s.Body, "\n") {
			line = strings.TrimSpace(line)
			if m := brotherSayRe.FindStringSubmatch(line); m != nil {
				br.Dialogue = strings.TrimSpace(strings.ReplaceAll(wikitext.PlainText(m[1]), "'''", ""))
				continue
			}
			m := brotherTradeRe.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			give, gok := tradeSide(atoi(m[1]), m[2], sets)
			get, tok := tradeSide(atoi(m[3]), m[4], sets)
			label := fmt.Sprintf("%s %s > %s %s", m[1], tradeLabel(m[2]), m[3], tradeLabel(m[4]))
			if !gok || !tok || !allKnown(items, give) || !allKnown(items, get) {
				log.Add("Non modélisé", "%s : échange « %s » ignoré (objet non extrait)", name, label)
				continue
			}
			br.Trades = append(br.Trades, content.BrotherTrade{Label: label, Give: give, Get: get, Source: "wiki"})
		}
		if br.Island == "" || len(br.Hours) == 0 || br.Dialogue == "" || len(br.Trades) == 0 {
			return fmt.Errorf("Les six frères.wiki: %s: island %q, hours %v, dialogue %q, %d trades", name, br.Island, br.Hours, br.Dialogue, len(br.Trades))
		}
		out.List = append(out.List, br)
	}
	if len(out.List) != 6 {
		return fmt.Errorf("Les six frères.wiki: %d brothers, want 6", len(out.List))
	}
	log.Add(topicBrothers, "négociation (guess, aucune page de résultat capturée) : le dialogue du wiki, puis le premier échange du wiki dont le joueur a les objets ; énergie 0 (guess)")
	if b.Files == nil {
		b.Files = map[string]any{}
	}
	b.Files["brothers.yaml"] = out
	return nil
}

// tradeSide reads one side of a trade: n sets of clothes (each piece of the set n times) or n of one item.
func tradeSide(n int, s string, sets map[string][]string) (map[string]int, bool) {
	if n <= 0 {
		return nil, false
	}
	if m := clothesLinkRe.FindStringSubmatch(s); m != nil {
		pieces, ok := sets[strings.ReplaceAll(m[1], "_", " ")]
		if !ok {
			return nil, false
		}
		out := map[string]int{}
		for _, p := range pieces {
			out[p] = n
		}
		return out, true
	}
	if m := imageLinkRe.FindStringSubmatch(s); m != nil {
		return map[string]int{ID(m[1]): n}, true
	}
	return nil, false
}

// tradeLabel is the plain name of one side of a trade.
func tradeLabel(s string) string {
	if m := clothesLinkRe.FindStringSubmatch(s); m != nil {
		return strings.TrimSpace(m[2])
	}
	if m := imageLinkRe.FindStringSubmatch(s); m != nil {
		return strings.TrimSpace(m[1])
	}
	return strings.TrimSpace(wikitext.PlainText(s))
}

func allKnown(items map[string]bool, m map[string]int) bool {
	for id := range m {
		if !items[id] {
			return false
		}
	}
	return true
}

// clothesSets reads the pieces of each section of Vêtements.wiki: the names of the first row of its table.
func clothesSets(dir string) (map[string][]string, error) {
	src, err := readPage(dir, "Vêtements")
	if err != nil {
		return nil, err
	}
	out := map[string][]string{}
	for _, s := range sections(src) {
		t := wikitext.Table(s.Body)
		if s.Level != 3 || len(t) == 0 {
			continue
		}
		for _, c := range t[0] {
			if n := strings.TrimSpace(wikitext.PlainText(c)); n != "" {
				out[strings.TrimSpace(s.Title)] = append(out[strings.TrimSpace(s.Title)], ID(n))
			}
		}
	}
	return out, nil
}
