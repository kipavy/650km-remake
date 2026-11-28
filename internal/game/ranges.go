package game

import (
	"km650/internal/config"
	"km650/internal/content"
)

// QuantityRange is the range of quantities a gathering action yields at zero aptitude, without bonus nor camp
// equipment (the fidelity report compares it to the quantities seen on the retro). ok is false for an action that
// yields nothing.
func QuantityRange(cfg config.Config, act content.Action) (lo, hi int, ok bool) {
	if act.Yields == "" {
		return 0, 0, false
	}
	var r [2]int
	switch act.Quantity {
	case "high":
		r = cfg.GatherHigh
	case "small":
		r = cfg.GatherSmall
	default:
		r = cfg.GatherBase
		if act.Min > 0 && act.Max >= act.Min {
			r = [2]int{act.Min, act.Max}
		}
	}
	return r[0], r[1], r[1] >= r[0]
}
