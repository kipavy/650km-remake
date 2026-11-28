package content

// Plan 4b owns this file.

// Ruins are the ruin plans and rooms, read from data/ruins/*.yaml (one file per island, plus the rooms).
type Ruins struct{}

func loadRuins(dir string, c *Content) error { return nil }

func (v *validator) validateRuins() {}
