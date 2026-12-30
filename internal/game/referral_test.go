package game

import (
	"testing"

	"km650/internal/config"
)

func TestReferralStages(t *testing.T) {
	for _, tc := range []struct{ level, days, want int }{
		{0, 0, 0}, {5, 9, 0}, {6, 0, 1}, {16, 2, 1}, {16, 3, 2}, {26, 9, 2}, {26, 10, 3}, {26, 30, 4}, {16, 30, 2},
	} {
		if got := ReferralStage(tc.level, tc.days); got != tc.want {
			t.Errorf("level %d, %d days: stage %d, want %d", tc.level, tc.days, got, tc.want)
		}
	}
}

func TestRewardReferralsOnce(t *testing.T) {
	c, cfg := loadData(t), config.Default()
	s := NewState(c, cfg, Pos{Island: "shaolan"}, noon)
	s.Inventory = map[string]int{}
	s.Level = 6
	pay := func(f ...Filleul) int { return RewardReferrals(&s, c, cfg, true, f, noon) }
	for range 2 {
		if p := pay(Filleul{ID: 7, Login: "Vendredi", Level: 6}); p != 1 || s.Inventory["sachet_de_the"] != 10 || s.AP != 0 {
			t.Fatalf("arrived: %d points, %v, AP %d", p, s.Inventory, s.AP)
		}
	}
	// two loyal filleuls: 20 points, the title of Éclaireur, two boxes of the points and two of the stages
	loyal := func(id int64) Filleul { return Filleul{ID: id, Login: "Ami", Level: 26, Days: 30} }
	for range 2 {
		if p := pay(loyal(7), loyal(8)); p != 20 {
			t.Fatalf("points %d", p)
		}
	}
	if s.AP != 200 || s.Inventory["epee_equilibree"] != 1 || s.Inventory["boite_de_the"] != 4 || s.Inventory["boussole_electronique"] != 2 {
		t.Errorf("AP %d, %v", s.AP, s.Inventory)
	}
	if n := len(s.Referral.Gains); n != referralGainsKept || s.Referral.Gains[0].What != "Une boîte de thé (20 points)" {
		t.Errorf("gains %+v", s.Referral.Gains)
	}
	// one leaves and comes back: the points follow, the titles and boxes are not given twice
	if p := pay(loyal(7)); p != 10 {
		t.Errorf("points after a departure %d", p)
	}
	pay(loyal(7), Filleul{ID: 9, Login: "Six", Level: 26, Days: 30, OverCap: true})
	if s.Inventory["boite_de_the"] != 4 || s.Inventory["epee_equilibree"] != 1 {
		t.Errorf("paid twice, or beyond the cap: %v", s.Inventory)
	}
}
