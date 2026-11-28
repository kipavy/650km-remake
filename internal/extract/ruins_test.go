package extract

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"km650/internal/content"
)

// TestRuinPathsMatchWiki: every path of the Ruines de <Île>.wiki pages leads, on our plan, to the announced room;
// « x » ends on a dead end (or on a gated room, whose exits open with its action). Shortcuts do not count as moves.
func TestRuinPathsMatchWiki(t *testing.T) {
	b, _, err := Extract(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	cat := b.Files["ruins/salles.yaml"].(map[string]any)
	fixed := cat["fixed"].(map[string]map[string]string)
	gated := map[string]bool{}
	for _, r := range cat["rooms"].([]content.RuinRoom) {
		if r.Gate {
			gated[r.ID] = true
		}
	}
	// the names used in the pages for the invariable rooms
	names := map[string]string{"lions": "armoire_aux_lions", "porte bleue": "porte_bleue", "clef cruciforme": "clef_cruciforme",
		"cruciforme": "clef_cruciforme", "roger et ginette": "roger_et_ginette", "alcôve": "roger_et_ginette", "dino": "dino_sauvage",
		"élu": "elu", "ressources": "ressources", "dés": "des", "graines": "graines",
		"attraper les papillons": "papillons_1", "lâcher de papillons": "papillons_2"}
	pathRe := regexp.MustCompile(`^\*\d+ mouvements : ([GCD][GCD()a-zA-Zâéèô' ]*?)(x-)?\s*$`)
	tokRe := regexp.MustCompile(`[GCD]|\(([^)]*)\)`)
	checked := 0
	for _, is := range RuinIslands {
		plan := b.Files["ruins/"+is+".yaml"].(content.RuinPlan)
		src, err := readPage(wikiDir, "Ruines de "+strings.ToUpper(is[:1])+is[1:])
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(src, "\n") {
			m := pathRe.FindStringSubmatch(strings.TrimSpace(line))
			if m == nil {
				continue // includes the paths the page marks « n'est plus valable »
			}
			if obsoleteRuinPaths[is+" "+m[1]] {
				continue
			}
			cur := content.RuinEntrance
			ok := true
			for _, tok := range tokRe.FindAllStringSubmatch(m[1], -1) {
				cell, _ := plan.Cell(cur)
				if tok[1] == "" && tok[0] != "" && len(tok[0]) == 1 {
					next := cell.Exit(tok[0])
					if next == "" {
						t.Errorf("%s %s: %s has no exit %s", is, line, cur, tok[0])
						ok = false
						break
					}
					for c, _ := plan.Cell(next); c.Kind == content.RuinShortcut; c, _ = plan.Cell(next) {
						next = c.C
					}
					cur = next
					continue
				}
				want, known := names[tok[1]]
				if !known {
					t.Fatalf("%s: unknown room name %q", is, tok[1])
				}
				if cell.Kind != want {
					t.Errorf("%s %s: %s is %s, want %s", is, line, cur, cell.Kind, want)
					ok = false
				}
			}
			if ok && m[2] != "" {
				cell, _ := plan.Cell(cur)
				room := fixed[cell.Kind][is]
				if room == "" {
					room = fixed[cell.Kind][""]
				}
				if (cell.G != "" || cell.C != "" || cell.D != "") && !gated[room] {
					t.Errorf("%s %s: %s is not a dead end", is, line, cur)
				}
			}
			checked++
		}
	}
	if checked < 70 {
		t.Errorf("only %d paths checked", checked)
	}
}

// obsoleteRuinPaths go through GCDCCDCGCGCG on Inaho, which the page marks « n'est plus valable le 19/02/2012 » on
// its lions path: the élu path that starts the same way is as stale.
var obsoleteRuinPaths = map[string]bool{"inaho GCDCCDCGCGCGDCCCCD(élu)": true}

// TestRoomsExtracted: the rooms of Salles des ruines.wiki, with their issues. The pierre d'affûtage of the heap of
// stones is an item of plan 4a (events.yaml): referenced once 4a is there, dropped and logged before.
func TestRoomsExtracted(t *testing.T) {
	b, log, err := Extract(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	rooms := map[string]content.RuinRoom{}
	for _, r := range b.Files["ruins/salles.yaml"].(map[string]any)["rooms"].([]content.RuinRoom) {
		rooms[r.ID] = r
	}
	if len(rooms) < 70 {
		t.Errorf("%d rooms", len(rooms))
	}
	tas := rooms["salle_du_tas_de_pierres"]
	if tas.Category != "bisounours" || len(tas.Actions) != 1 {
		t.Fatalf("tas de pierres: %+v", tas)
	}
	var got []string
	affutage := false
	for _, o := range tas.Actions[0].Outcomes {
		switch {
		case o.Give["pierre"] > 0:
			got = append(got, "p"+strconv.Itoa(o.Give["pierre"]))
		case o.Give["pierre_d_affutage"] == 1:
			affutage = true
		case o.Give == nil && o.Vitals == nil && o.Disease == "":
			got = append(got, "rien")
		}
	}
	if strings.Join(got, ",") != "p20,p50,p100,rien" {
		t.Errorf("tas de pierres: %v", got)
	}
	if !affutage && !strings.Contains(log.Markdown(), "Pierre d'affûtage") {
		t.Error("the dropped pierre d'affûtage is not logged")
	}
	st := rooms["salle_de_la_stalactite"].Actions[0]
	if st.Name != "Boire l'eau de la stalactite" || st.Image != "Stalagtite.gif" || len(st.Outcomes) != 3 ||
		st.Outcomes[0].Vitals[content.Hygiene] != 50 || st.Outcomes[1].Vitals[content.Sante] != 20 || st.Outcomes[2].Disease != "diarrhee" {
		t.Errorf("stalactite: %+v", st)
	}
	lions := rooms["salle_de_l_armoire_aux_lions"]
	if lions.Category != "" || len(lions.Actions) == 0 || lions.Actions[0].Energy != 15 {
		t.Errorf("armoire aux lions: %+v", lions)
	}
	if pb := rooms["salle_de_la_porte_bleue"]; !pb.Gate || pb.Actions[0].Requires["rubis"] != 2 {
		t.Errorf("porte bleue: %+v", pb)
	}
	if fl := rooms["salle_des_fleches"]; len(fl.Islands) != 1 || fl.Islands[0] != "inaho" {
		t.Errorf("salle des flèches: islands %v", fl.Islands)
	}
	ids := map[int]string{}
	for _, r := range rooms {
		for _, a := range r.Actions {
			if a.RetroID < 3000 || a.RetroID > 3999 || ids[a.RetroID] != "" {
				t.Errorf("%s: retro id %d", a.ID, a.RetroID)
			}
			ids[a.RetroID] = a.ID
		}
	}
}
