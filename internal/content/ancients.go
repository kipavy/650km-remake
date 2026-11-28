package content

// Plan 4c owns this file.

// Ancients is the Réveil des Anciens (offerings, allies and enemies), read from data/ancients.yaml when it exists.
type Ancients struct{}

func loadAncients(dir string, c *Content) error {
	return readOptional(dir, "ancients.yaml", &c.Ancients)
}

func (v *validator) validateAncients() {}
