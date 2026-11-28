package content

// Plan 4a owns this file.

// Events are the daily events (mini-événements, micro-événements), read from data/events.yaml when it exists.
type Events struct{}

func loadEvents(dir string, c *Content) error { return readOptional(dir, "events.yaml", &c.Events) }

func (v *validator) validateEvents() {}
