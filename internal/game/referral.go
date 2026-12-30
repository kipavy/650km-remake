package game

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// Le parrainage (parrainage.html of the retro, captured on 2026-12-30): a filleul goes through four stages; each one
// rewards him and his parrain, and gives points to the parrain, who gets titles and boxes of tea. Left out: the
// confirmation of the e-mail address (the remake has none), everything about the patronage in real money, the avatars.

const (
	// ReferralMonthlyCap is the number of new filleuls that count each month (retro).
	ReferralMonthlyCap = 5
	// ReferralNoTrade is how long a parrain and his filleul cannot trade (retro).
	ReferralNoTrade = 14 * 24 * time.Hour

	referralGainsKept = 10 // « Tes derniers gains »
	referralBoxPoints = 10 // a box of tea every 10 points
)

type referralStage struct {
	name                string
	level, days, points int // level: the shown one, State.Level - 1
	filleul, parrain    referralGift
}

type referralGift struct {
	ap, qty int
	item    string
	text    string
}

// referralStages are Arrivé, Installé, Aguerri and Fidèle (retro). guess: a stage needs the ones before, and the
// « artefact rare » is the one the mountain calls so.
var referralStages = []referralStage{
	{"Arrivé", 5, 0, 1, referralGift{item: "sachet_de_the", qty: 10, text: "10 sachets de thé"}, referralGift{}},
	{"Installé", 15, 3, 2, referralGift{ap: 100, text: "100 PA"}, referralGift{ap: 100, text: "100 PA"}},
	{"Aguerri", 25, 10, 5, referralGift{item: "boussole_electronique", qty: 1, text: "un artefact rare"}, referralGift{item: "boussole_electronique", qty: 1, text: "un artefact rare"}},
	{"Fidèle", 0, 30, 10, referralGift{item: "boite_de_the", qty: 1, text: "une boîte de thé"}, referralGift{item: "boite_de_the", qty: 1, text: "une boîte de thé"}},
}

// referralTitles are the titles that come with an object (retro: épée équilibrée at 20 points, épée feu et or at 100).
var referralTitles = []struct {
	points     int
	name, item string
}{{5, "Guide", ""}, {20, "Éclaireur", "epee_equilibree"}, {50, "Esprit", ""}, {100, "Légende", "epee_feu_et_or"}}

// ReferralGain is a line of « Tes derniers gains ».
type ReferralGain struct {
	Day, What string
}

// Referral is what the player already received from the parrainage.
type Referral struct {
	Stage  int            `json:",omitempty"` // stages rewarded as a filleul
	Paid   map[string]int `json:",omitempty"` // stages rewarded as a parrain, by id of the filleul
	Titles int            `json:",omitempty"` // titles rewarded
	Boxes  int            `json:",omitempty"` // boxes of tea of the points received
	Gains  []ReferralGain `json:",omitempty"` // latest first
}

// Filleul is a filleul as RewardReferrals needs it. OverCap: beyond the ReferralMonthlyCap first of its month.
type Filleul struct {
	ID          int64
	Login       string
	Level, Days int
	OverCap     bool
}

// ReferralStage is the number of stages passed at State.Level level with days days on the mountain.
func ReferralStage(level, days int) int {
	for i, st := range referralStages {
		if level-1 < st.level || days < st.days {
			return i
		}
	}
	return len(referralStages)
}

// ReferralPoints are the points of a filleul at a stage.
func ReferralPoints(stage int) int {
	n := 0
	for _, st := range referralStages[:min(max(stage, 0), len(referralStages))] {
		n = st.points // « Chaque filleul vaut les points de son étape »
	}
	return n
}

// PresenceDays is the number of days climbed on the mountain, the « journées validées » of the parrainage.
func PresenceDays(s *State) int {
	if s.Presence == nil {
		return 0
	}
	return s.Presence.Total
}

// RewardReferrals gives s what its own stages (hasParrain) and those of its filleuls bring, once each, and returns the
// points of the parrain. A stage once paid stays, whatever happens to the filleul's level.
func RewardReferrals(s *State, c *content.Content, cfg config.Config, hasParrain bool, filleuls []Filleul, now time.Time) int {
	day := gameDay(cfg, now)
	give := func(g referralGift, why string) {
		if g.text == "" {
			return
		}
		if g.item != "" {
			if _, ok := c.Items[g.item]; !ok {
				return
			}
			if s.Inventory == nil {
				s.Inventory = map[string]int{}
			}
			s.Inventory[g.item] += g.qty
		}
		s.AP += g.ap
		if s.Referral == nil {
			s.Referral = &Referral{}
		}
		s.Referral.Gains = slices.Insert(s.Referral.Gains, 0, ReferralGain{day, strings.ToUpper(g.text[:1]) + g.text[1:] + " (" + why + ")"})
		s.Referral.Gains = s.Referral.Gains[:min(len(s.Referral.Gains), referralGainsKept)]
		appendLog(s, "Parrainage : vous recevez "+g.text+" ("+why+").")
	}
	var was Referral
	if s.Referral != nil {
		was = *s.Referral
	}
	next := Referral{Stage: was.Stage, Titles: was.Titles, Boxes: was.Boxes}
	if hasParrain {
		for next.Stage < ReferralStage(s.Level, PresenceDays(s)) {
			st := referralStages[next.Stage]
			give(st.filleul, "étape "+st.name)
			next.Stage++
		}
	}
	points := 0
	for _, f := range filleuls {
		if f.OverCap {
			continue
		}
		key := fmt.Sprint(f.ID)
		paid := was.Paid[key]
		for ; paid < ReferralStage(f.Level, f.Days); paid++ {
			give(referralStages[paid].parrain, "étape "+referralStages[paid].name+" de "+f.Login)
		}
		if paid > 0 {
			if next.Paid == nil {
				next.Paid = map[string]int{}
			}
			next.Paid[key] = paid // the filleuls who left are forgotten
		}
		points += ReferralPoints(paid)
	}
	for next.Titles < len(referralTitles) && points >= referralTitles[next.Titles].points {
		t := referralTitles[next.Titles]
		if t.item != "" {
			give(referralGift{item: t.item, qty: 1, text: strings.ToLower(Name(c, t.item))}, "titre "+t.name)
		}
		next.Titles++
	}
	for next.Boxes < points/referralBoxPoints {
		next.Boxes++
		give(referralGift{item: "boite_de_the", qty: 1, text: "une boîte de thé"}, fmt.Sprintf("%d points", next.Boxes*referralBoxPoints))
	}
	if s.Referral != nil {
		next.Gains = s.Referral.Gains
	}
	if next.Stage > 0 || next.Titles > 0 || next.Boxes > 0 || len(next.Paid) > 0 || len(next.Gains) > 0 {
		s.Referral = &next
	}
	return points
}
