package main

import (
	"strconv"
	"strings"
	"testing"

	"km650/internal/config"
	"km650/internal/content"
)

func TestFidelityCounts(t *testing.T) {
	c, err := content.Load("../../internal/content/testdata/mini")
	if err != nil {
		t.Fatal(err)
	}
	out := Report(c, config.Default())
	if !strings.Contains(out, "guess") || !strings.Contains(out, "Valeurs devinées (guess)") || !strings.Contains(out, "Config (guess)") {
		t.Errorf("missing sections:\n%s", out)
	}
	total := len(c.Resources) + len(c.Terrains) + len(c.Islands) + len(c.Actions) + len(c.Items) + len(c.Recipes) + len(c.Levels) + len(c.Aptitudes) + len(c.Animals) + len(c.Diseases)
	if len(c.Animals) == 0 || len(c.Diseases) == 0 {
		t.Fatal("mini data has no animals or diseases")
	}
	for _, row := range []string{"| animals |", "| diseases |"} {
		if !strings.Contains(out, row) {
			t.Errorf("missing row %s:\n%s", row, out)
		}
	}
	if !strings.Contains(out, "| **Total** |") {
		t.Fatalf("no total row:\n%s", out)
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "| **Total** |") {
			if !strings.HasSuffix(line, "| "+strconv.Itoa(total)+" |") {
				t.Errorf("total line %q, want total %d", line, total)
			}
		}
	}
	if !strings.Contains(out, "gather.high") {
		t.Errorf("config guess keys missing:\n%s", out)
	}
}

func TestFidelityPointsToLogs(t *testing.T) {
	c, err := content.Load("../../internal/content/testdata/mini")
	if err != nil {
		t.Fatal(err)
	}
	out := Report(c, config.Default())
	for _, want := range []string{"data/extract-log.md", "data/CHANGES.md"} {
		if !strings.Contains(out, want) {
			t.Errorf("report does not point to %s", want)
		}
	}
}

// The report covers the files of plan 4 (living world) and its config guesses, on the real data.
func TestFidelityWorldFiles(t *testing.T) {
	c, err := content.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	out := Report(c, config.Default())
	for _, want := range []string{"| events |", "| haka |", "| ruins |", "| quests |", "| tickets |", "| nowel |", "| ancients |",
		"ruins.entry_energy", "haka.offers_per_week", "nowel.season", "events.weekend_chance"} {
		if !strings.Contains(out, want) {
			t.Errorf("report lacks %q", want)
		}
	}
}
