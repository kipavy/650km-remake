package config

import (
	"strings"
	"testing"
)

func TestEventsHakaExampleIsDefault(t *testing.T) {
	c, err := Load("../../config.example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if c.World.Events != DefaultEvents() || c.World.Haka != DefaultHaka() {
		t.Errorf("example %+v %+v, defaults %+v %+v", c.World.Events, c.World.Haka, DefaultEvents(), DefaultHaka())
	}
}

func TestEventsHakaChecked(t *testing.T) {
	_, err := Load(writeCfg(t, "events:\n  weekend_chance: 2\n  micro_from: 23\n  micro_until: 8\nhaka:\n  offers_per_week: 0\n"))
	for _, k := range []string{"events.weekend_chance", "events.micro_from", "haka.offers_per_week"} {
		if err == nil || !strings.Contains(err.Error(), k) {
			t.Errorf("%s not reported: %v", k, err)
		}
	}
	c, err := Load(writeCfg(t, "events:\n  weekend_chance: 1\n  micro_per_day: 0\nhaka:\n  offers_per_week: 5\n"))
	if err != nil || c.World.Events.WeekendChance != 1 || c.World.Events.MicroPerDay != 0 || c.World.Haka.OffersPerWeek != 5 {
		t.Errorf("%v %+v %+v", err, c.World.Events, c.World.Haka)
	}
}
