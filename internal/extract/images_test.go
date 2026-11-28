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

func TestStripFormat(t *testing.T) {
	for in, want := range map[string]string{
		"78178999.gif\u200e":       "78178999.gif",
		"\ufeffa\u200bb\u200f.png": "ab.png",
		"Arc_de_chasse.gif":        "Arc_de_chasse.gif",
	} {
		if got := stripFormat(in); got != want {
			t.Errorf("stripFormat(%q) = %q, want %q", in, got, want)
		}
	}
}

// No image name of the extraction carries an invisible formatting character (fouet_en_ivoire had a U+200E: a 404).
func TestNoInvisibleCharsInImageNames(t *testing.T) {
	b, _, err := Extract(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	check := func(id, image string) {
		if stripFormat(image) != image {
			t.Errorf("%s: image %q has an invisible character", id, image)
		}
	}
	for _, i := range b.Items {
		check(i.ID, i.Image)
	}
	for _, r := range b.Resources {
		check(r.ID, r.Image)
	}
	for _, a := range b.Animals {
		check(a.ID, a.Image)
	}
	for _, i := range b.Items {
		if i.ID == "fouet_en_ivoire" && i.Image != "78178999.gif" {
			t.Errorf("fouet_en_ivoire image %q", i.Image)
		}
	}
}
