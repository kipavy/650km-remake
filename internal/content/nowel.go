package content

// Plan 4c owns this file.

// Nowel is the Nowel season (tree, gifts, Grinch), read from data/nowel.yaml when it exists.
type Nowel struct{}

func loadNowel(dir string, c *Content) error { return readOptional(dir, "nowel.yaml", &c.Nowel) }

func (v *validator) validateNowel() {}
