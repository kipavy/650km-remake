package config

import "testing"

func TestShopConfig(t *testing.T) {
	if d := Default().Shop; d != (ShopConfig{Daily: 50, Cap: 500, GrantMax: 10000}) {
		t.Errorf("defaults = %+v", d)
	}
	c, err := Load(writeCfg(t, "shop:\n  daily: 10\n  cap: 99\n  grant_max: 5\n"))
	if err != nil || c.Shop != (ShopConfig{Daily: 10, Cap: 99, GrantMax: 5}) {
		t.Errorf("loaded %+v, %v", c.Shop, err)
	}
	for _, body := range []string{"shop:\n  daily: -1\n", "shop:\n  cap: -1\n", "shop:\n  grant_max: 0\n", "shop:\n  bonus: 1\n"} {
		if _, err := Load(writeCfg(t, body)); err == nil {
			t.Errorf("Load(%q) = nil error", body)
		}
	}
}
