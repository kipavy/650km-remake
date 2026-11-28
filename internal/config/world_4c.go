package config

import (
	"fmt"
	"time"
)

// Plan 4c (tickets, Nowel, Réveil des Anciens) owns this file.

// TicketsConfig holds the scratch tickets (tickets: section of config.yaml). Their prizes and weights live in
// data/tickets.yaml, written by hand.
type TicketsConfig struct{}

func DefaultTickets() TicketsConfig { return TicketsConfig{} }

type rawTickets struct{}

func applyTickets(dst *TicketsConfig, r rawTickets, bad func(format string, args ...any)) {}

// MonthDay is a day of the year, "12-15".
type MonthDay struct {
	Month time.Month
	Day   int
}

func (m MonthDay) String() string { return fmt.Sprintf("%02d-%02d", int(m.Month), m.Day) }

func parseMonthDay(s string) (MonthDay, bool) {
	t, err := time.Parse("01-02", s)
	if err != nil {
		return MonthDay{}, false
	}
	return MonthDay{t.Month(), t.Day()}, true
}

// NowelConfig holds the Nowel season (nowel: section of config.yaml): open from From to Until included, every year,
// across the new year when Until is before From (guess: the wiki only gives a first opening on 17/12/2008 « pour une
// quinzaine de jours », at each end of year since).
type NowelConfig struct {
	From, Until MonthDay
}

func DefaultNowel() NowelConfig {
	return NowelConfig{From: MonthDay{time.December, 15}, Until: MonthDay{time.January, 5}}
}

// Open reports whether the date t (already in the game's location) is in the season.
func (n NowelConfig) Open(t time.Time) bool {
	d := MonthDay{t.Month(), t.Day()}
	after := func(a, b MonthDay) bool { return a.Month > b.Month || a.Month == b.Month && a.Day >= b.Day }
	if after(n.Until, n.From) {
		return after(d, n.From) && after(n.Until, d)
	}
	return after(d, n.From) || after(n.Until, d)
}

type rawNowel struct {
	Season *struct {
		From  string `yaml:"from"`
		Until string `yaml:"until"`
	} `yaml:"season"`
}

func applyNowel(dst *NowelConfig, r rawNowel, bad func(format string, args ...any)) {
	if r.Season == nil {
		return
	}
	from, ok1 := parseMonthDay(r.Season.From)
	until, ok2 := parseMonthDay(r.Season.Until)
	if !ok1 || !ok2 {
		bad("nowel.season: want from and until as MM-DD, got %q and %q", r.Season.From, r.Season.Until)
		return
	}
	dst.From, dst.Until = from, until
}

// AncientsConfig holds the Réveil des Anciens (ancients: section of config.yaml). Every value is a guess but the
// offering points (wiki, forum:46409).
type AncientsConfig struct {
	Offering         int     // points to the Ancient of the offering (wiki)
	OfferingMonument int     // with the Ancient's monument (wiki)
	Ally, Enemy      int     // points to its allies (+) and enemies (-) (wiki)
	MonumentNeeds    int     // points to build the monument (forum:46409)
	Prayer           int     // points spent by a prayer for an idol (forum:46409, wiki)
	OfferingShare    float64 // offering = this share of the objectives of the current level (guess)
	BonusPerPoint    float64 // gather or combat bonus per point of an Ancient aptitude (guess, like Scout)
	JournalLevel     int     // the Journal halves the objectives from this level on (wiki)
}

func DefaultAncients() AncientsConfig {
	return AncientsConfig{Offering: 2, OfferingMonument: 5, Ally: 1, Enemy: 2, MonumentNeeds: 40, Prayer: 25,
		OfferingShare: 0.5, BonusPerPoint: 0.02, JournalLevel: 11}
}

type rawAncients struct {
	Offering         *int     `yaml:"offering"`
	OfferingMonument *int     `yaml:"offering_monument"`
	Ally             *int     `yaml:"ally"`
	Enemy            *int     `yaml:"enemy"`
	MonumentNeeds    *int     `yaml:"monument_needs"`
	Prayer           *int     `yaml:"prayer"`
	OfferingShare    *float64 `yaml:"offering_share"`
	BonusPerPoint    *float64 `yaml:"bonus_per_point"`
	JournalLevel     *int     `yaml:"journal_level"`
}

func applyAncients(dst *AncientsConfig, r rawAncients, bad func(format string, args ...any)) {
	set(&dst.Offering, r.Offering)
	set(&dst.OfferingMonument, r.OfferingMonument)
	set(&dst.Ally, r.Ally)
	set(&dst.Enemy, r.Enemy)
	set(&dst.MonumentNeeds, r.MonumentNeeds)
	set(&dst.Prayer, r.Prayer)
	set(&dst.OfferingShare, r.OfferingShare)
	set(&dst.BonusPerPoint, r.BonusPerPoint)
	set(&dst.JournalLevel, r.JournalLevel)
	if dst.Offering < 0 || dst.OfferingMonument < 0 || dst.Ally < 0 || dst.Enemy < 0 || dst.MonumentNeeds < 0 || dst.Prayer < 1 {
		bad("ancients: points must be >= 0 (prayer >= 1)")
	}
	if dst.OfferingShare <= 0 || dst.BonusPerPoint < 0 || dst.JournalLevel < 1 {
		bad("ancients: offering_share > 0, bonus_per_point >= 0 and journal_level >= 1")
	}
}
