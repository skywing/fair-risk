package engine

import (
	"math"
	"sort"
	"testing"
	"time"

	"fairtui/data"
)

// fixedRate has exactly rate expected loss events a year.
func fixedRate(rate, pse float64) data.Inputs {
	in := data.DefaultInputs()
	in.TEF = data.Factor{Min: rate, Mode: rate, Max: rate}
	in.Vuln = data.Factor{Min: 1, Mode: 1, Max: 1}
	in.PSE = pse
	return in
}

func TestMonteCarlo_HighFrequencyFinishes(t *testing.T) {
	for _, rate := range []float64{1e6, 1e15} {
		in := fixedRate(rate, 0.3)
		done := make(chan RunResult, 1)
		go func() { done <- RunMonteCarlo(in, 20000) }()
		select {
		case r := <-done:
			if want := ExactALE(in); math.Abs(r.Stats.Mean/want-1) > 0.01 {
				t.Errorf("rate %g: mean %g; want about %g", rate, r.Stats.Mean, want)
			}
		case <-time.After(10 * time.Second):
			t.Fatalf("rate %g: still running after 10s", rate)
		}
	}
}

// secondMoment is E[X²] of a PERT distribution, from its beta parameters.
func secondMoment(f data.Factor, lam float64) float64 {
	rng := f.Max - f.Min
	a, b := 1+lam*(f.Mode-f.Min)/rng, 1+lam*(f.Max-f.Mode)/rng
	mean := f.Min + rng*a/(a+b)
	return mean*mean + rng*rng*a*b/((a+b)*(a+b)*(a+b+1))
}

// A year's total is a compound Poisson sum: mean n·E[X], variance n·E[X²].
// The rates cover years simulated loss by loss, mixed years, and totals only;
// the low PSE keeps secondary losses rare while primary losses are many.
func TestMonteCarlo_MeanAndSpreadMatchTheory(t *testing.T) {
	for _, rate := range []float64{2, 200, 1000} {
		for _, pse := range []float64{0.005, 0.3} {
			in := fixedRate(rate, pse)
			s := RunMonteCarlo(in, 20000).Stats
			mp, ms := PertMean(in.Primary, in.Lambda), PertMean(in.Secondary, in.Lambda)
			x2 := secondMoment(in.Primary, in.Lambda) + pse*(2*mp*ms+secondMoment(in.Secondary, in.Lambda))
			sd := math.Sqrt(rate * x2)
			if math.Abs(s.Mean-ExactALE(in)) > 5*sd/math.Sqrt(20000) {
				t.Errorf("rate %g pse %g: mean %g; want %g", rate, pse, s.Mean, ExactALE(in))
			}
			if math.Abs(s.Stddev/sd-1) > 0.08 {
				t.Errorf("rate %g pse %g: stddev %g; want %g", rate, pse, s.Stddev, sd)
			}
		}
	}
}

func TestLossTotal_TailsMatchDrawingEachLoss(t *testing.T) {
	f, n, years := data.DefaultInputs().Secondary, maxDraws+1, 5000
	each, total := make([]float64, years), make([]float64, years)
	for i := range each {
		for j := 0; j < n; j++ {
			each[i] += PertSample(f.Min, f.Mode, f.Max, 4)
		}
		total[i] = lossTotal(f, n, 4)
	}
	sort.Float64s(each)
	sort.Float64s(total)
	for _, p := range []float64{5, 50, 95, 99} {
		if a, b := Percentile(each, p), Percentile(total, p); math.Abs(a/b-1) > 0.03 {
			t.Errorf("P%g: each loss %g, total %g", p, a, b)
		}
	}
}

func TestLossTotal_FixedLossIsExact(t *testing.T) {
	for i := 1; i <= 5000; i++ {
		v := float64(i) * 1000.1
		f := data.Factor{Min: v, Mode: v, Max: v}
		if got := lossTotal(f, 1000, 4); !(math.Abs(got/(1000*v)-1) < 1e-9) {
			t.Fatalf("1000 losses of %v = %v", v, got)
		}
	}
}
