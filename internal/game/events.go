package game

// Plan 4a owns this file: daily events (mini-événements of the week-end, micro-événements).

import (
	"slices"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// ActiveEvent is an event in force (World.Events).
type ActiveEvent struct {
	ID          string
	From, Until time.Time
}

// EventByID returns the catalogue event id (entry point of the admin, plan 5: an override of kind event names one).
func EventByID(c *content.Content, id string) (content.Event, bool) { return c.Events.Event(id) }

// eventsAt draws the events active at now from the calendar and adds the overrides in force (ov):
//   - a week-end event, from Friday 12:00 to Monday 12:00 (wiki), with the chance cfg.World.Events.WeekendChance;
//   - 0 to MicroPerDay micro-events a day, starting between MicroFrom and MicroUntil and lasting MicroMinMinutes to
//     MicroMaxMinutes (calendar guessed, length wiki).
//
// The draws use a RNG seeded by cfg.World.Seed and the date: every player sees the same events. An override with Open
// forces its event over its window (when the catalogue has it); without Open it cancels it. The last one wins.
func eventsAt(c *content.Content, cfg config.Config, now time.Time, ov []config.EventWindow) []ActiveEvent {
	loc := location(cfg)
	var out []ActiveEvent
	add := func(e ActiveEvent) {
		if !hasEvent(out, e.ID) {
			out = append(out, e)
		}
	}
	if from, until, ok := weekendWindow(now, loc); ok {
		if id, ok := weekendDraw(c, cfg, from, loc); ok {
			add(ActiveEvent{ID: id, From: from, Until: until})
		}
	}
	today := localMidnight(now, loc)
	for _, day := range []time.Time{today.AddDate(0, 0, -1), today} { // a micro-event may run past midnight
		for _, m := range microDraws(c, cfg, day, loc) {
			if !now.Before(m.From) && now.Before(m.Until) {
				add(m)
			}
		}
	}
	for _, o := range ov {
		if !o.Contains(now) {
			continue
		}
		out = slices.DeleteFunc(out, func(e ActiveEvent) bool { return e.ID == o.ID })
		if _, known := c.Events.Event(o.ID); o.Open && known {
			out = append(out, ActiveEvent{ID: o.ID, From: o.From, Until: o.Until})
		}
	}
	return out
}

func hasEvent(evs []ActiveEvent, id string) bool {
	return slices.ContainsFunc(evs, func(e ActiveEvent) bool { return e.ID == id })
}

// weekendWindow is the week-end window (Friday 12:00 to Monday 12:00, loc) that contains now, if any.
func weekendWindow(now time.Time, loc *time.Location) (from, until time.Time, ok bool) {
	t := now.In(loc)
	m := localMidnight(t, loc)
	back := (int(m.Weekday()) - int(time.Friday) + 7) % 7
	y, mo, d := m.AddDate(0, 0, -back).Date()
	from = time.Date(y, mo, d, 12, 0, 0, 0, loc)
	if t.Before(from) {
		from = time.Date(y, mo, d-7, 12, 0, 0, 0, loc)
	}
	fy, fm, fd := from.Date()
	until = time.Date(fy, fm, fd+3, 12, 0, 0, 0, loc)
	return from, until, t.Before(until)
}

// eventPool lists the catalogue events of a kind, in catalogue order.
func eventPool(c *content.Content, kind string) []string {
	var out []string
	for _, e := range c.Events.Events {
		if e.Kind == kind {
			out = append(out, e.ID)
		}
	}
	return out
}

// weekendDraw draws the event of the week-end that starts at friday (none with probability 1 - WeekendChance).
func weekendDraw(c *content.Content, cfg config.Config, friday time.Time, loc *time.Location) (string, bool) {
	pool := eventPool(c, content.EventWeekend)
	if len(pool) == 0 {
		return "", false
	}
	r := NewRNG(WorldSeed(cfg, "events:weekend:"+dayIn(friday, loc)))
	if r.Float64() >= cfg.World.Events.WeekendChance {
		return "", false
	}
	return pool[r.Intn(len(pool))], true
}

// microDraws draws the micro-events of the day that starts at midnight day (loc).
func microDraws(c *content.Content, cfg config.Config, day time.Time, loc *time.Location) []ActiveEvent {
	ec := cfg.World.Events
	pool := eventPool(c, content.EventMicro)
	if len(pool) == 0 || ec.MicroPerDay <= 0 || ec.MicroUntil <= ec.MicroFrom || ec.MicroMaxMinutes < ec.MicroMinMinutes {
		return nil
	}
	r := NewRNG(WorldSeed(cfg, "events:micro:"+dayIn(day, loc)))
	n := r.Intn(ec.MicroPerDay + 1)
	y, mo, d := day.In(loc).Date()
	var out []ActiveEvent
	for i := 0; i < n; i++ {
		id := pool[r.Intn(len(pool))]
		start := ec.MicroFrom*60 + r.Intn((ec.MicroUntil-ec.MicroFrom)*60)
		length := ec.MicroMinMinutes + r.Intn(ec.MicroMaxMinutes-ec.MicroMinMinutes+1)
		from := time.Date(y, mo, d, 0, start, 0, 0, loc)
		out = append(out, ActiveEvent{ID: id, From: from, Until: from.Add(time.Duration(length) * time.Minute)})
	}
	return out
}

// eventEffects are the effects of the events active at now (calendar and overrides).
func eventEffects(c *content.Content, cfg config.Config, now time.Time) []content.EventEffect {
	if len(c.Events.Events) == 0 {
		return nil
	}
	var out []content.EventEffect
	for _, a := range eventsAt(c, cfg, now, cfg.World.At(now).Events) {
		if ev, ok := c.Events.Event(a.ID); ok {
			out = append(out, ev.Effects...)
		}
	}
	return out
}

// eventGatherMult multiplies the quantity gathered by act (1 = no event); several events multiply.
func eventGatherMult(s *State, c *content.Content, cfg config.Config, now time.Time, act content.Action) float64 {
	m := 1.0
	for _, e := range eventEffects(c, cfg, now) {
		switch {
		case e.Type == content.EffectGatherMult && gatherMatches(e, act):
			m *= e.Mult
		case e.Type == content.EffectCampMult && act.CampOnly:
			m *= e.Mult
		}
	}
	return m
}

// gatherMatches: the effect names the action or its resource; one that names neither applies to every gathering.
func gatherMatches(e content.EventEffect, act content.Action) bool {
	if len(e.Actions) == 0 && len(e.Resources) == 0 {
		return true
	}
	return slices.Contains(e.Actions, act.ID) || slices.Contains(e.Resources, act.Yields)
}

// eventGatherYield is the resource act yields under the events (gather_replace), act.Yields without one.
func eventGatherYield(s *State, c *content.Content, cfg config.Config, now time.Time, act content.Action) string {
	y := act.Yields
	for _, e := range eventEffects(c, cfg, now) {
		if e.Type == content.EffectGatherReplace && slices.Contains(e.Actions, act.ID) {
			y = e.Replace
		}
	}
	return y
}

// eventEnergyMult multiplies the energy cost of act (1 = no event); actionEnergy rounds up.
func eventEnergyMult(s *State, c *content.Content, cfg config.Config, now time.Time, act content.Action) float64 {
	m := 1.0
	for _, e := range eventEffects(c, cfg, now) {
		if e.Type == content.EffectEnergyMult && (len(e.Actions) == 0 || slices.Contains(e.Actions, act.ID)) {
			m *= e.Mult
		}
	}
	return m
}

// eventAptitudeMult multiplies the gathering bonus of an aptitude (Scout x5).
func eventAptitudeMult(s *State, c *content.Content, cfg config.Config, now time.Time, aptitude string) float64 {
	m := 1.0
	for _, e := range eventEffects(c, cfg, now) {
		if e.Type == content.EffectAptitudeMult && e.Aptitude == aptitude {
			m *= e.Mult
		}
	}
	return m
}

// eventLoot is the extra loot of a defeated animal, nil without event.
func eventLoot(s *State, c *content.Content, cfg config.Config, now time.Time, a content.Animal) map[string]int {
	var out map[string]int
	for _, e := range eventEffects(c, cfg, now) {
		if e.Type != content.EffectExtraLoot || e.Animal != a.ID {
			continue
		}
		for id, q := range e.Loot {
			if out == nil {
				out = map[string]int{}
			}
			out[id] += q
		}
	}
	return out
}

// doEvent performs an action of kind event_*: the events have no action of their own.
func doEvent(s *State, c *content.Content, cfg config.Config, r RNG, act content.Action, in Input, now time.Time, res *Result) error {
	return refuse("Action inconnue.")
}
