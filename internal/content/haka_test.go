package content

import "testing"

func TestValidateHakaAndEvents(t *testing.T) {
	c := loadMini(t)
	c.Terrains[HakaTerrain] = Terrain{ID: HakaTerrain, Name: "Pirogue de Haka", Source: "wiki"}
	item := ""
	for id := range c.Items {
		item = id
		break
	}
	ok := HakaOffer{ID: "haka_x", Item: item, Qty: 1, Price: 10, RetroID: 2000, RetroIDSource: "guess", Source: "wiki"}
	c.Haka.Offers = []HakaOffer{ok}
	if err := c.Validate(); err != nil {
		t.Fatalf("valid offer refused: %v", err)
	}
	bad := ok
	bad.ID, bad.RetroID = "haka_y", 2100
	c.Haka.Offers = []HakaOffer{ok, bad}
	mustContain(t, c.Validate(), "haka.yaml: haka_y", "outside 2000-2099")
	bad.RetroID = 2000
	c.Haka.Offers = []HakaOffer{ok, bad}
	mustContain(t, c.Validate(), "already used by haka_x")
	bad.RetroID, bad.Item = 2001, "nope"
	c.Haka.Offers = []HakaOffer{ok, bad}
	mustContain(t, c.Validate(), `unknown object "nope"`)
	c.Haka.Offers = nil

	c.Events.Events = []Event{{ID: "e", Name: "E", Kind: "weekend", Source: "wiki",
		Effects: []EventEffect{{Type: EffectExtraLoot, Animal: "nope", Loot: map[string]int{"rien": 1}}, {Type: EffectGatherMult}}}}
	mustContain(t, c.Validate(), `unknown animal "nope"`, `loot "rien"`, "mult 0 must be > 0")
}
