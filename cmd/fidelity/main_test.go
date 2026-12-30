package main

import (
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"km650/internal/config"
	"km650/internal/content"
)

func loadMini(t *testing.T) *content.Content {
	t.Helper()
	c, err := content.Load("../../internal/content/testdata/mini")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func exampleOptions(t *testing.T) Options {
	t.Helper()
	ex, err := os.ReadFile("../../config.example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := parseYAMLFile("../../config.example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	return Options{Example: ex, Config: configView{example: doc}}
}

func TestFidelityCounts(t *testing.T) {
	c := loadMini(t)
	out := Report(c, config.Default(), exampleOptions(t))
	for _, want := range []string{"Valeurs devinées (guess)", "Config (guess)", "Part des estimations", "Écarts avec le rétro"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing section %q", want)
		}
	}
	total := len(c.Resources) + len(c.Terrains) + len(c.Islands) + len(c.Actions) + len(c.Items) + len(c.Recipes) + len(c.Levels) + len(c.Aptitudes) + len(c.Animals) + len(c.Diseases) + len(c.Shop)
	for _, row := range []string{"| animals |", "| diseases |", "| recipes |", "| levels |"} {
		if !strings.Contains(out, row) {
			t.Errorf("missing row %s", row)
		}
	}
	found := false
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "| **Total** |") {
			found = true
			if !strings.HasSuffix(line, "| "+strconv.Itoa(total)+" |") {
				t.Errorf("total line %q, want total %d", line, total)
			}
		}
	}
	if !found {
		t.Fatal("no total row")
	}
}

func TestFidelityPointsToLogs(t *testing.T) {
	out := Report(loadMini(t), config.Default(), exampleOptions(t))
	for _, want := range []string{"data/extract-log.md", "data/CHANGES.md", "sources/retro/releves.yaml"} {
		if !strings.Contains(out, want) {
			t.Errorf("report does not point to %s", want)
		}
	}
}

func TestFilesCoversAllContentMaps(t *testing.T) {
	c := loadMini(t)
	got := map[string]bool{}
	for _, f := range files(c) {
		got[f.name] = true
	}
	ct := reflect.TypeOf(content.Content{})
	for i := 0; i < ct.NumField(); i++ {
		f := ct.Field(i)
		if f.Type.Kind() != reflect.Map && f.Type.Kind() != reflect.Slice {
			continue
		}
		if f.Name == "News" { // texts of the remake, not game data
			continue
		}
		elem := f.Type.Elem()
		if elem.Kind() != reflect.Struct {
			t.Errorf("Content.%s holds %s, not a struct with Source", f.Name, elem)
			continue
		}
		if _, ok := elem.FieldByName("Source"); !ok {
			t.Errorf("Content.%s: %s has no Source field, the report cannot count it", f.Name, elem.Name())
			continue
		}
		if !got[strings.ToLower(f.Name)] {
			t.Errorf("Content.%s missing from the report", f.Name)
		}
	}
}

func TestConfigGuessKeysParsed(t *testing.T) {
	ex, err := os.ReadFile("../../config.example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	keys := GuessKeys(ex)
	has := map[string]bool{}
	for _, k := range keys {
		has[k] = true
	}
	for _, want := range []string{"gather.small", "traps.yield_max.collet", "hunt.encounter_per_hunt", "disease.hygiene_mid"} {
		if !has[want] {
			t.Errorf("%s not listed: %v", want, keys)
		}
	}
	for _, not := range []string{"coma.duration", "decay", "traps.yield_max", "listen", "hunt.rounds", "hunt.encounter_base", "energy.tick"} {
		if has[not] {
			t.Errorf("%s listed", not)
		}
	}
	out := Report(loadMini(t), config.Default(), exampleOptions(t))
	if !strings.Contains(out, "| gather.small | [1, 5] |") {
		t.Error("effective value of gather.small missing")
	}
}

func TestRelevesActionQuantity(t *testing.T) {
	c := loadMini(t)
	act := c.Actions["ramasser_des_feuilles"]
	act.Min, act.Max = 2, 10
	c.Actions["rechercher_de_la_tole"] = act
	rs := []Releve{{ID: "tole_range", Kind: "action_quantity", Action: "rechercher_de_la_tole", Observed: []int{10, 4, 2, 9}}}
	gaps := CheckReleves(rs, c, config.Default(), configView{})
	if len(gaps) != 1 || !gaps[0].OK || gaps[0].Remake != "2–10" {
		t.Errorf("2-10: %+v", gaps)
	}
	act.Min, act.Max = 1, 5
	c.Actions["rechercher_de_la_tole"] = act
	gaps = CheckReleves(rs, c, config.Default(), configView{})
	if gaps[0].OK {
		t.Errorf("1-5 accepted: %+v", gaps)
	}
	out := Report(c, config.Default(), Options{Releves: rs})
	if !strings.Contains(out, "| tole_range | observé 10, 4, 2, 9 | 1–5 | ✗ |") {
		t.Errorf("report row missing:\n%s", out)
	}
}

func TestRelevesConfig(t *testing.T) {
	opt := exampleOptions(t)
	rs := []Releve{{ID: "coma_duration", Kind: "config", Key: "coma.duration", Expected: "1h"}}
	gaps := CheckReleves(rs, loadMini(t), config.Default(), opt.Config)
	if !gaps[0].OK {
		t.Errorf("%+v", gaps)
	}
	// a config file that sets the key wins over the example
	f, err := os.CreateTemp(t.TempDir(), "*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString("coma:\n  duration: \"4h\"\n")
	f.Close()
	opt.Config.file, _ = parseYAMLFile(f.Name())
	if gaps := CheckReleves(rs, loadMini(t), config.Default(), opt.Config); gaps[0].OK {
		t.Errorf("4h accepted: %+v", gaps)
	}
}

func TestRelevesMessageAndEnergy(t *testing.T) {
	c := loadMini(t)
	rs := []Releve{
		{ID: "un", Kind: "message", Resource: "bois", Qty: 1, Text: "1 bois"},
		{ID: "plusieurs", Kind: "message", Resource: "bois", Qty: 5, Text: "5 unités de bois"},
		{ID: "faux", Kind: "message", Resource: "bois", Qty: 1, Text: "1 unités de bois"},
		{ID: "move", Kind: "move_energy", Expected: strconv.Itoa(c.Actions["se_deplacer"].Energy)},
	}
	if _, ok := c.Actions["se_deplacer"]; !ok {
		rs = rs[:3]
	}
	for _, g := range CheckReleves(rs, c, config.Default(), configView{}) {
		if g.OK == (g.ID == "faux") {
			t.Errorf("%+v", g)
		}
	}
}

// TestRelevesChance: a chance observation passes when the remake's chance lies in the 95 % Wilson interval.
func TestRelevesChance(t *testing.T) {
	opt := exampleOptions(t)
	c := loadMini(t)
	if lo, hi := wilson(1, 30); lo < 0.005 || lo > 0.007 || hi < 0.16 || hi > 0.17 {
		t.Errorf("wilson(1, 30) = %v, %v", lo, hi)
	}
	rs := []Releve{
		{ID: "ok", Kind: "chance", Key: "move_finds.chance", Successes: 3, Trials: 433},
		{ID: "trop_haut", Kind: "chance", Key: "move_finds.chance", Successes: 0, Trials: 2000},
		{ID: "absente", Kind: "chance", Key: "nope.chance", Successes: 1, Trials: 2},
	}
	for _, g := range CheckReleves(rs, c, config.Default(), opt.Config) {
		if g.OK != (g.ID == "ok") {
			t.Errorf("%+v", g)
		}
	}
}

func TestRelevesFromJoueurLog(t *testing.T) {
	c := loadMini(t)
	f, err := os.Open("testdata/log.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	st, err := ReadJoueurLog(f, c, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	// 3 gains (one of 25, out of 1-10), 3 costs (one of 7 instead of 5); the regeneration line and the junk lines
	// are skipped
	if st.Observations != 6 || st.OutOfRange != 2 {
		t.Errorf("stats %+v", st)
	}
	if st.PerAction["ramasser_des_feuilles"] != [2]int{6, 2} {
		t.Errorf("per action %v", st.PerAction)
	}
}

func TestRelevesFileLoads(t *testing.T) {
	rs, err := LoadReleves("../../sources/retro/releves.yaml")
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, r := range rs {
		ids[r.ID] = true
	}
	for _, want := range []string{"tole_range", "coma_duration", "tissu_singulier", "move_jungle_energy"} {
		if !ids[want] {
			t.Errorf("%s missing", want)
		}
	}
}

func TestFidelityDocUpToDate(t *testing.T) {
	c, err := content.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load("../../config.example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	opt := exampleOptions(t)
	opt.Config.file = opt.Config.example
	if opt.Releves, err = LoadReleves("../../sources/retro/releves.yaml"); err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("../../docs/fidelity.md")
	if err != nil {
		t.Fatal(err)
	}
	if got := Report(c, cfg, opt); got != string(want) {
		t.Error("docs/fidelity.md is stale: go run ./cmd/fidelity -config config.example.yaml > docs/fidelity.md")
	}
}
