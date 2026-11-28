package content

// Plan 4c owns this file.

// Tickets are the scratch tickets and their prizes, read from data/tickets.yaml when it exists.
type Tickets struct {
	Games []TicketGame `yaml:"games"`
}

// TicketGame is one scratch ticket of extras.html (minijeu=<ID>), one ticket per game and per day.
type TicketGame struct {
	ID       string        `yaml:"id"`       // value of minijeu= (retro)
	Name     string        `yaml:"name"`     // « Le coffre d'abondance. »
	Subtitle string        `yaml:"subtitle"` // « (ressources) »
	Alt      string        `yaml:"alt"`      // alt text of the ticket image
	Prizes   []TicketPrize `yaml:"prizes"`
	Source   string        `yaml:"source"`
	Note     string        `yaml:"note,omitempty"`
}

// TicketPrize is one possible outcome of a ticket, drawn with probability Weight / sum of the weights. A prize gives
// Items, AP adventure points, or Min..Max units of one resource drawn from Pool; none of them is a losing ticket.
type TicketPrize struct {
	Weight int            `yaml:"weight"`
	Items  map[string]int `yaml:"items,omitempty"`
	AP     int            `yaml:"ap,omitempty"`
	Pool   []string       `yaml:"pool,omitempty"`
	Min    int            `yaml:"min,omitempty"`
	Max    int            `yaml:"max,omitempty"`
	Source string         `yaml:"source"` // of the prize itself (the weight is always a guess)
}

// Game returns the ticket game id.
func (t Tickets) Game(id string) (TicketGame, bool) {
	for _, g := range t.Games {
		if g.ID == id {
			return g, true
		}
	}
	return TicketGame{}, false
}

func loadTickets(dir string, c *Content) error { return readOptional(dir, "tickets.yaml", &c.Tickets) }

func (v *validator) validateTickets() {
	const file = "tickets.yaml"
	seen := map[string]bool{}
	for _, g := range v.c.Tickets.Games {
		if g.ID == "" || seen[g.ID] {
			v.add(file, g.ID, "empty or duplicate id")
		}
		seen[g.ID] = true
		v.source(file, g.ID, g.Source)
		total := 0
		for i, p := range g.Prizes {
			v.source(file, g.ID, p.Source)
			if p.Weight < 0 {
				v.add(file, g.ID, "prize #%d: negative weight", i)
			}
			total += p.Weight
			for id, q := range p.Items {
				if !v.isItem(id) && !v.isResource(id) || q < 1 {
					v.add(file, g.ID, "prize #%d: bad item %s x %d", i, id, q)
				}
			}
			if p.AP < 0 {
				v.add(file, g.ID, "prize #%d: negative ap", i)
			}
			if len(p.Pool) > 0 && (p.Min < 1 || p.Max < p.Min) {
				v.add(file, g.ID, "prize #%d: bad range %d..%d", i, p.Min, p.Max)
			}
			for _, id := range p.Pool {
				if !v.isResource(id) {
					v.add(file, g.ID, "prize #%d: pool %s is not a resource", i, id)
				}
			}
		}
		if total <= 0 {
			v.add(file, g.ID, "no prize weight")
		}
	}
}
