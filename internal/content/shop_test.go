package content

import (
	"os"
	"path/filepath"
	"testing"
)

const miniShop = `- {id: lot_bois, name: Lot de bois, section: Artefacts, price: 10, items: {bois: 5}, source: guess, note: test}
- {id: ficelle_seule, name: Ficelle, section: Artefacts, price: 3, items: {ficelle: 1}, source: forum}
`

func loadShop(t *testing.T, shop string) (*Content, error) {
	t.Helper()
	dir := copyMini(t)
	if shop != "" {
		if err := os.WriteFile(filepath.Join(dir, "shop.yaml"), []byte(shop), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return Load(dir)
}

func TestLoadShop(t *testing.T) {
	c, err := loadShop(t, miniShop)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Shop) != 2 || c.Shop[0].ID != "lot_bois" || c.Shop[0].Items["bois"] != 5 || c.Shop[1].Price != 3 {
		t.Fatalf("unexpected shop: %+v", c.Shop)
	}
}

func TestLoadShopAbsentIsFine(t *testing.T) {
	c, err := loadShop(t, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Shop) != 0 {
		t.Fatalf("want empty shop, got %+v", c.Shop)
	}
}

func TestValidateShop(t *testing.T) {
	cases := []struct{ name, yaml, want string }{
		{"unknown item", "- {id: a, name: A, section: S, price: 1, items: {ghost: 1}, source: guess}\n", `"ghost"`},
		{"zero price", "- {id: a, name: A, section: S, price: 0, items: {bois: 1}, source: guess}\n", "price"},
		{"duplicate id", miniShop + "- {id: lot_bois, name: B, section: S, price: 1, items: {bois: 1}, source: guess}\n", "duplicate id"},
		{"missing source", "- {id: a, name: A, section: S, price: 1, items: {bois: 1}}\n", "source"},
		{"empty items", "- {id: a, name: A, section: S, price: 1, source: guess}\n", "items"},
		{"zero quantity", "- {id: a, name: A, section: S, price: 1, items: {bois: 0}, source: guess}\n", "quantity"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := loadShop(t, tc.yaml)
			mustContain(t, err, "shop.yaml", tc.want)
		})
	}
}

func TestLoadShopUnknownKey(t *testing.T) {
	_, err := loadShop(t, "- {id: a, name: A, price: 1, items: {bois: 1}, source: guess, prix: 2}\n")
	mustContain(t, err, "shop.yaml", "prix")
}

func TestRealShop(t *testing.T) {
	c, err := Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]ShopEntry{}
	for _, e := range c.Shop {
		byID[e.ID] = e
	}
	g := byID["graines_de_guarana"]
	if g.Price != 200 || g.Items["graines_de_guarana"] != 5 {
		t.Fatalf("graines: %+v", g)
	}
	if byID["arbuste_a_guarana"].Price != 6000 {
		t.Fatalf("arbuste: %+v", byID["arbuste_a_guarana"])
	}
	if _, ok := byID["journal_des_anciens"]; ok {
		t.Fatal("journal des anciens must not be sold")
	}
	if len(c.Shop) != 15 {
		t.Fatalf("want 15 entries, got %d", len(c.Shop))
	}
	if p := byID["pet_de_lapin"]; p.Price != 200 || p.Items["pet_de_lapin"] != 5 || p.Section != "Pets de lapin" {
		t.Fatalf("pets: %+v", p)
	}
	if byID["graines_de_guarana_15"].Price != 500 || byID["pet_de_lapin_15"].Items["pet_de_lapin"] != 15 {
		t.Fatal("15-unit packs missing")
	}
	if m := byID["malle_de_rosiesite"]; len(m.Items) != 6 || m.Price != 2000 {
		t.Fatalf("malle: %+v", m)
	}
}
