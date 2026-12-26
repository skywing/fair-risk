package engine

import (
	"math"
	"slices"
	"testing"

	"fairtui/data"
)

func TestMonteCarlo_KeepsSimulationOrder(t *testing.T) {
	r := RunMonteCarlo(fixedRate(5, 0.3), 20000)
	if len(r.Sample) != 12 || slices.IsSorted(r.Sample) {
		t.Errorf("sample %v looks sorted", r.Sample)
	}
	last := r.Running[len(r.Running)-1]
	if len(r.Running) != 48 || math.Abs(last/r.Stats.Mean-1) > 1e-9 {
		t.Errorf("%d running means ending at %v; mean %v", len(r.Running), last, r.Stats.Mean)
	}
	// A running mean settles: halfway through it is already near the final mean.
	if mid := r.Running[24]; math.Abs(mid/last-1) > 0.05 {
		t.Errorf("running mean halfway is %v; final %v", mid, last)
	}
	if few := RunMonteCarlo(data.DefaultInputs(), 5); len(few.Sample) != 5 || len(few.Running) != 5 {
		t.Errorf("5 iterations gave %d samples and %d means", len(few.Sample), len(few.Running))
	}
}
