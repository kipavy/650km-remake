package content

// Plan 4c owns this file.

// Tickets are the scratch tickets and their prizes, read from data/tickets.yaml when it exists.
type Tickets struct{}

func loadTickets(dir string, c *Content) error { return readOptional(dir, "tickets.yaml", &c.Tickets) }

func (v *validator) validateTickets() {}
