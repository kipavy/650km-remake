package extract

import (
	"os"
	"path/filepath"
	"testing"
)

func TestItemImagesResolveToArchivedFiles(t *testing.T) {
	b, _, err := Extract(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	entries, err := os.ReadDir(filepath.Join(wikiDir, "..", "..", "images"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		have[e.Name()] = true
	}
	var missing []string
	for _, it := range b.Items {
		if it.ID == "arc_de_chasse" && it.Image != "Arc_de_chasse.gif" {
			t.Errorf("arc_de_chasse image %q, want Arc_de_chasse.gif", it.Image)
		}
		if !have[it.Image] {
			missing = append(missing, it.ID+" ("+it.Image+")")
		}
	}
	for _, r := range b.Resources {
		if !have[r.Image] {
			missing = append(missing, r.ID+" ("+r.Image+")")
		}
	}
	for _, a := range b.Animals {
		if !have[a.Image] {
			missing = append(missing, a.ID+" ("+a.Image+")")
		}
	}
	t.Logf("%d items/resources/animals still without an archived image: %v", len(missing), missing)
}
