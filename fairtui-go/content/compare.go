package content

import (
	"fairtui/data"
	"fairtui/engine"
)

// Side is one state's yearly figures. ALE is exact; P95 and PAny are simulated.
type Side struct {
	ALE  float64 `json:"ale"`
	P95  float64 `json:"p95"`
	PAny float64 `json:"p_any"`
}

// Comparison sets the current state against the planned one.
type Comparison struct {
	Control      string  `json:"control"`
	Current      Side    `json:"current"`
	Future       Side    `json:"future"`
	AnnualCost   float64 `json:"annual_cost"`
	ALEReduction float64 `json:"ale_reduction"`
	NetBenefit   float64 `json:"net_benefit"`
}

// Compare returns nil unless both states exist and have been run.
func Compare(cur data.Inputs, curRun *engine.RunResult, f *data.FutureState, futRun *engine.RunResult) *Comparison {
	if curRun == nil || f == nil || futRun == nil {
		return nil
	}
	c := &Comparison{
		Control:    f.Control,
		Current:    side(cur, curRun.Stats),
		Future:     side(f.Inputs, futRun.Stats),
		AnnualCost: f.AnnualCost,
	}
	c.ALEReduction = c.Current.ALE - c.Future.ALE
	c.NetBenefit = c.ALEReduction - c.AnnualCost
	return c
}

func side(in data.Inputs, s engine.Stats) Side {
	return Side{ALE: engine.ExactALE(in), P95: s.P95, PAny: 1 - float64(s.Zeros)/float64(s.N)}
}

// CutPercent is the ALE reduction as a percentage of the current ALE. ok is
// false when the current ALE is zero.
func (c Comparison) CutPercent() (pct float64, ok bool) {
	if c.Current.ALE == 0 {
		return 0, false
	}
	return 100 * c.ALEReduction / c.Current.ALE, true
}
