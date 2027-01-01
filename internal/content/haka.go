package content

// Plan 4a owns this file.

import "strings"

// Haka is the Pirogue de Haka catalogue, read from data/haka.yaml when it exists.
type Haka struct {
	Offers []HakaOffer `yaml:"offers"`
	// Items are the objects Haka trades that no other data file defines (artefacts without a modelled use); they join
	// Content.Items.
	Items []Item `yaml:"items,omitempty"`
}

// HakaTerrain is the terrain of the Pirogue de Haka, one cell per island.
const HakaTerrain = "pirogue_de_haka"

// HakaBait is what the seasonal offers cost (HakaOffer.Bait).
const HakaBait = "boite_d_asticots"

// Retro ids of the Haka offers (action.html?id=), guessed in the range of plan 4a.
const HakaRetroIDMin, HakaRetroIDMax = 2000, 2099

// HakaOffer is one trade of Haka: Qty x Item for Price adventure points. Each offer is an action of the pirogue.
type HakaOffer struct {
	ID   string `yaml:"id"` // action id: haka_<item>
	Item string `yaml:"item"`
	Qty  int    `yaml:"qty"`
	// Price in adventure points; PricePerLevel adds this many points per level of the player (avis de recherche).
	Price         int `yaml:"price"`
	PricePerLevel int `yaml:"price_per_level,omitempty"`
	// Quest: offered only while this quest is under way (game.QuestAt), never in the weekly stock.
	Quest string `yaml:"quest,omitempty"`
	// Bait, when set, is the price in boîtes d'asticots, asked instead of adventure points; From and Until (« 03-14 ») are
	// the days of the year of the offer, which is then out of the weekly stock.
	Bait          int    `yaml:"bait,omitempty"`
	From          string `yaml:"from,omitempty"`
	Until         string `yaml:"until,omitempty"`
	Image         string `yaml:"image"` // action icon of the wiki; the object's icon when the wiki has none (guess)
	RetroID       int    `yaml:"retro_id"`
	RetroIDSource string `yaml:"retro_id_source"`
	// ShopID is the number of the article in the shop of the pirogue (haka.jsp of the retro, 2027-01-01), 0 when unknown.
	// Always: on board every week; the other offers without a quest or a season are the rare pieces, drawn each Monday, one
	// per player and per week.
	ShopID int    `yaml:"shop_id,omitempty"`
	Always bool   `yaml:"always,omitempty"`
	Note   string `yaml:"note,omitempty"` // remark of the wiki (former price)
	Source string `yaml:"source"`
}

// Rare reports whether o is one of the rare pieces Haka changes every week.
func (o HakaOffer) Rare() bool { return o.Quest == "" && o.From == "" && !o.Always }

// Offer returns the offer whose action id is id.
func (h Haka) Offer(id string) (HakaOffer, bool) {
	for _, o := range h.Offers {
		if o.ID == id {
			return o, true
		}
	}
	return HakaOffer{}, false
}

func loadHaka(dir string, c *Content) error {
	if err := readOptional(dir, "haka.yaml", &c.Haka); err != nil {
		return err
	}
	return addWorldItems("haka.yaml", c, c.Haka.Items)
}

func (v *validator) validateHaka() {
	const file = "haka.yaml"
	actionIDs := map[int]string{}
	for id, a := range v.c.Actions {
		actionIDs[a.RetroID] = id
	}
	ids, retro := map[string]bool{}, map[int]string{}
	for _, o := range v.c.Haka.Offers {
		id := o.ID
		v.source(file, id, o.Source)
		switch {
		case ids[id] || !strings.HasPrefix(id, "haka_"):
			v.add(file, id, "duplicate id or id without the prefix haka_")
		case !v.isItem(o.Item) && !v.isResource(o.Item):
			v.add(file, id, "unknown object %q", o.Item)
		case o.Qty < 1 || o.Price < 0 || o.PricePerLevel < 0 || o.Bait < 0 || o.Price+o.PricePerLevel+o.Bait == 0:
			v.add(file, id, "qty %d, price %d, price_per_level %d", o.Qty, o.Price, o.PricePerLevel)
		}
		ids[id] = true
		if o.From != "" || o.Until != "" {
			v.season(file, id, o.From, o.Until)
		}
		switch {
		case o.RetroID < HakaRetroIDMin || o.RetroID > HakaRetroIDMax:
			v.add(file, id, "retro_id %d outside %d-%d", o.RetroID, HakaRetroIDMin, HakaRetroIDMax)
		case retro[o.RetroID] != "":
			v.add(file, id, "retro_id %d already used by %s", o.RetroID, retro[o.RetroID])
		case actionIDs[o.RetroID] != "":
			v.add(file, id, "retro_id %d already used by the action %s", o.RetroID, actionIDs[o.RetroID])
		}
		retro[o.RetroID] = id
		if o.RetroIDSource != "guess" && o.RetroIDSource != "retro" {
			v.add(file, id, "invalid retro_id_source %q", o.RetroIDSource)
		}
	}
	if len(v.c.Haka.Offers) > 0 {
		if _, ok := v.c.Terrains[HakaTerrain]; !ok {
			v.add(file, "-", "no terrain %s", HakaTerrain)
		}
	}
}
