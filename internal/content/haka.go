package content

// Plan 4a owns this file.

// Haka is the Pirogue de Haka catalogue, read from data/haka.yaml when it exists.
type Haka struct{}

func loadHaka(dir string, c *Content) error { return readOptional(dir, "haka.yaml", &c.Haka) }

func (v *validator) validateHaka() {}
