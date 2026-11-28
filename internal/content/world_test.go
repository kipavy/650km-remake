package content

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsWorldKind(t *testing.T) {
	for kind, want := range map[string]bool{
		"haka_trade": true, "ruin_move": true, "quest_step": true, "event_x": false, "ticket_x": false, "nowel_fly": true,
		"ancien_offer": true, "haka_": false, "move": false, "ruins_x": false, "": false,
	} {
		if got := IsWorldKind(kind); got != want {
			t.Errorf("IsWorldKind(%q) = %v", kind, got)
		}
	}
}

func TestValidateWorldKind(t *testing.T) {
	c := loadMini(t)
	a := c.Actions["ramasser_des_feuilles"]
	a.Kind = "haka_trade"
	c.Actions[a.ID] = a
	if err := c.Validate(); err != nil {
		t.Fatalf("world kind refused: %v", err)
	}
	a.Kind = "haka_"
	c.Actions[a.ID] = a
	mustContain(t, c.Validate(), "invalid kind")
}

// The world files are optional; when present they are read strictly by their sub-plan's type.
func TestLoadWorldFilesOptional(t *testing.T) {
	loadMini(t)
	for _, f := range []string{"events.yaml", "haka.yaml", "tickets.yaml", "nowel.yaml", "ancients.yaml"} {
		dir := copyMini(t)
		if err := os.WriteFile(filepath.Join(dir, f), []byte("inconnu: 1\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err := Load(dir)
		mustContain(t, err, f, "inconnu")
	}
}

func TestValidateItemAptitude(t *testing.T) {
	c := loadMini(t)
	for id, it := range c.Items {
		if it.Use != nil {
			u := *it.Use
			u.Aptitude = map[string]int{"nope": 1}
			it.Use = &u
			c.Items[id] = it
			mustContain(t, c.Validate(), "items.yaml: "+id, `aptitude "nope"`)
			return
		}
	}
	t.Skip("no usable item in the mini content")
}
