package data

import "fmt"

// MaxNumber is the largest estimate or cost accepted. Far larger ones overflow
// the simulation's sums and squares.
const MaxNumber = 1e15

// Validate reports the first value the simulation cannot run.
func (in Inputs) Validate() error {
	for _, f := range []struct {
		name string
		Factor
		limit float64
	}{
		{"threat event frequency", in.TEF, MaxNumber},
		{"vulnerability", in.Vuln, 1},
		{"primary loss", in.Primary, MaxNumber},
		{"secondary loss", in.Secondary, MaxNumber},
	} {
		// Written so that NaN fails too.
		if !(0 <= f.Min && f.Min <= f.Mode && f.Mode <= f.Max && f.Max <= f.limit) {
			return fmt.Errorf("%s must be min ≤ mode ≤ max, from 0 to %g", f.name, f.limit)
		}
	}
	if !(0 <= in.PSE && in.PSE <= 1) {
		return fmt.Errorf("P(secondary | loss) must be from 0 to 1")
	}
	if !(1 <= in.Lambda && in.Lambda <= 10) {
		return fmt.Errorf("PERT concentration λ must be from 1 to 10")
	}
	return nil
}

// Validate reports the first value that cannot be used in a comparison.
func (f FutureState) Validate() error {
	if !(0 <= f.AnnualCost && f.AnnualCost <= MaxNumber) {
		return fmt.Errorf("yearly cost must be from 0 to %g", MaxNumber)
	}
	return f.Inputs.Validate()
}

// ValidLimit reports whether v can be used as a risk limit; 0 is not set.
func ValidLimit(v float64) error {
	if !(0 <= v && v <= MaxNumber) {
		return fmt.Errorf("risk limit must be from 0 to %g", MaxNumber)
	}
	return nil
}
