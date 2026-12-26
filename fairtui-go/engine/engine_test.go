package engine

import (
	"math"
	"sort"
	"testing"

	"fairtui/data"
)

// ── stats helpers ─────────────────────────────────────────────────────────────

func TestMean(t *testing.T) {
	tests := []struct {
		arr  []float64
		want float64
	}{
		{nil, 0},
		{[]float64{}, 0},
		{[]float64{5}, 5},
		{[]float64{1, 2, 3, 4, 5}, 3},
		{[]float64{-1, 1}, 0},
	}
	for _, tc := range tests {
		if got := Mean(tc.arr); got != tc.want {
			t.Errorf("Mean(%v) = %v; want %v", tc.arr, got, tc.want)
		}
	}
}

func TestStddev(t *testing.T) {
	if got := Stddev(nil, 0); got != 0 {
		t.Errorf("Stddev(nil) = %v; want 0", got)
	}
	arr := []float64{2, 4, 4, 4, 5, 5, 7, 9}
	m := Mean(arr)
	got := Stddev(arr, m)
	// Population stddev of this set is exactly 2.
	if math.Abs(got-2) > 1e-10 {
		t.Errorf("Stddev = %v; want 2", got)
	}
}

func TestPercentile(t *testing.T) {
	if got := Percentile(nil, 50); got != 0 {
		t.Error("Percentile(nil) should be 0")
	}
	sorted := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	if p := Percentile(sorted, 0); p != 1 {
		t.Errorf("p0 = %v; want 1", p)
	}
	if p := Percentile(sorted, 100); p != 10 {
		t.Errorf("p100 = %v; want 10", p)
	}
	if p := Percentile(sorted, 50); p < 5 || p > 6 {
		t.Errorf("p50 = %v; want 5 or 6", p)
	}
}

func TestHistogram(t *testing.T) {
	counts, edges := Histogram(nil, 5)
	if len(counts) != 5 {
		t.Errorf("empty histogram counts len = %d; want 5", len(counts))
	}
	if len(edges) != 0 {
		t.Errorf("empty histogram edges len = %d; want 0", len(edges))
	}

	vals := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	counts, edges = Histogram(vals, 5)
	if len(counts) != 5 {
		t.Errorf("counts len = %d; want 5", len(counts))
	}
	if len(edges) != 6 {
		t.Errorf("edges len = %d; want 6", len(edges))
	}
	total := 0
	for _, c := range counts {
		total += c
	}
	if total != len(vals) {
		t.Errorf("histogram total = %d; want %d", total, len(vals))
	}
}

func TestExceedance(t *testing.T) {
	if got := Exceedance(nil, 10); got != nil {
		t.Error("Exceedance(nil) should be nil")
	}
	sorted := []float64{1, 2, 3, 4, 5}
	pts := Exceedance(sorted, 5)
	if len(pts) != 5 {
		t.Errorf("len(pts) = %d; want 5", len(pts))
	}
	// P(loss > min) should be close to 1, P(loss > max) should be 0.
	if pts[0].P < 0.8 {
		t.Errorf("exceedance at min = %v; want ~1", pts[0].P)
	}
	if pts[len(pts)-1].P != 0 {
		t.Errorf("exceedance at max = %v; want 0", pts[len(pts)-1].P)
	}
}

// ── money formatting ──────────────────────────────────────────────────────────

func TestFmtMoney(t *testing.T) {
	tests := []struct {
		v    float64
		want string
	}{
		{0, "$0"},
		{500, "$500"},
		{1000, "$1.0k"},
		{1500, "$1.5k"},
		{999999, "$1000.0k"},
		{1_000_000, "$1.00M"},
		{2_500_000, "$2.50M"},
		{1_000_000_000, "$1.00B"},
		{-1000, "-$1.0k"},
		{-500_000, "-$500.0k"},
	}
	for _, tc := range tests {
		if got := FmtMoney(tc.v); got != tc.want {
			t.Errorf("FmtMoney(%v) = %q; want %q", tc.v, got, tc.want)
		}
	}
}

func TestCommaInt(t *testing.T) {
	tests := []struct {
		n    int
		want string
	}{
		{0, "0"},
		{999, "999"},
		{1000, "1,000"},
		{1000000, "1,000,000"},
		{4200000, "4,200,000"},
	}
	for _, tc := range tests {
		if got := CommaInt(tc.n); got != tc.want {
			t.Errorf("CommaInt(%d) = %q; want %q", tc.n, got, tc.want)
		}
	}
}

// ── PERT sampling ─────────────────────────────────────────────────────────────

func TestPertSample_Bounds(t *testing.T) {
	for i := 0; i < 1000; i++ {
		v := PertSample(10, 50, 100, 4)
		if v < 10 || v > 100 {
			t.Fatalf("PertSample out of [min,max]: %v", v)
		}
	}
}

func TestPertSample_DegenerateCases(t *testing.T) {
	// max == min → should return min
	if v := PertSample(5, 5, 5, 4); v != 5 {
		t.Errorf("PertSample(5,5,5,4) = %v; want 5", v)
	}
	// max < min → return min
	if v := PertSample(10, 5, 5, 4); v != 10 {
		t.Errorf("PertSample(10,5,5,4) = %v; want 10", v)
	}
}

func TestPertSample_Mean(t *testing.T) {
	// For a symmetric PERT (min=0, mode=0.5, max=1) the mean should be near 0.5.
	n := 100_000
	sum := 0.0
	for i := 0; i < n; i++ {
		sum += PertSample(0, 0.5, 1, 4)
	}
	mean := sum / float64(n)
	if math.Abs(mean-0.5) > 0.01 {
		t.Errorf("PERT symmetric mean = %v; want ~0.5", mean)
	}
}

// ── Monte Carlo ───────────────────────────────────────────────────────────────

func TestRunMonteCarlo_Smoke(t *testing.T) {
	res := RunMonteCarlo(data.DefaultInputs(), 1000)
	if res.Stats.N != 1000 {
		t.Errorf("N = %d; want 1000", res.Stats.N)
	}
	if len(res.Losses) != 1000 {
		t.Errorf("len(Losses) = %d; want 1000", len(res.Losses))
	}
	if !sort.Float64sAreSorted(res.Losses) {
		t.Error("Losses are not sorted")
	}
	if res.Stats.Min < 0 {
		t.Errorf("Min = %v; expected non-negative", res.Stats.Min)
	}
	if res.Stats.Mean <= 0 {
		t.Errorf("Mean = %v; expected positive with default inputs", res.Stats.Mean)
	}
	if res.Stats.P90 < res.Stats.P10 {
		t.Error("P90 < P10: percentile ordering violated")
	}
}

func TestRunMonteCarlo_ZeroVuln(t *testing.T) {
	// If vulnerability is 0, no loss events fire — all losses should be 0.
	in := data.DefaultInputs()
	in.Vuln = data.Factor{Min: 0, Mode: 0, Max: 0}
	res := RunMonteCarlo(in, 500)
	if res.Stats.Mean != 0 {
		t.Errorf("zero-vuln mean = %v; want 0", res.Stats.Mean)
	}
	if res.Stats.Zeros != 500 {
		t.Errorf("zero-vuln zeros = %d; want 500", res.Stats.Zeros)
	}
}

// ── Sensitivity ───────────────────────────────────────────────────────────────

func TestRunSensitivity(t *testing.T) {
	rows := RunSensitivity(data.DefaultInputs(), 2000)
	if len(rows) != 4 {
		t.Fatalf("len(rows) = %d; want 4", len(rows))
	}
	// Ordered by descending |correlation|.
	for i := 1; i < len(rows); i++ {
		if math.Abs(rows[i-1].Corr) < math.Abs(rows[i].Corr) {
			t.Errorf("sensitivity rows not sorted by |corr| at index %d", i)
		}
	}
	for _, r := range rows {
		if r.Corr < -1 || r.Corr > 1 {
			t.Errorf("correlation %v out of [-1,1] for %s", r.Corr, r.Name)
		}
	}
}

// ── ranks / spearman with ties ───────────────────────────────────────────────

func TestRanks_TiesShareAverage(t *testing.T) {
	got := ranks([]float64{0, 5, 0, 7, 0, 5})
	want := []float64{2, 4.5, 2, 6, 2, 4.5}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("ranks = %v, want %v", got, want)
		}
	}
}

// Most simulated years have zero loss, so tied losses must not depend on the
// order in which the samples happen to arrive.
func TestSpearman_TiesIgnoreSampleOrder(t *testing.T) {
	const n = 1000
	a, b := make([]float64, n), make([]float64, n)
	ra, rb := make([]float64, n), make([]float64, n)
	for i := 0; i < n; i++ {
		a[i] = float64(i)
		if i >= 900 {
			b[i] = float64(i)
		}
		ra[n-1-i], rb[n-1-i] = a[i], b[i]
	}
	x, y := spearman(a, b), spearman(ra, rb)
	if math.Abs(x-y) > 1e-12 {
		t.Errorf("spearman depends on sample order: %v vs %v", x, y)
	}
}

func TestSpearman_ConstantIsZero(t *testing.T) {
	if got := spearman([]float64{1, 2, 3, 4}, []float64{0, 0, 0, 0}); got != 0 {
		t.Errorf("spearman against a constant = %v, want 0", got)
	}
}

func TestPertMean_MatchesSampler(t *testing.T) {
	f := data.Factor{Min: 0.3, Mode: 0.55, Max: 0.85}
	x := make([]float64, 200_000)
	for i := range x {
		x[i] = PertSample(f.Min, f.Mode, f.Max, 4)
	}
	if got, want := PertMean(f, 4), Mean(x); math.Abs(got-want) > 0.002 {
		t.Errorf("PertMean = %v, sampled mean = %v", got, want)
	}
}

// ── ExactALE ─────────────────────────────────────────────────────────────────

func TestExactALE_Default(t *testing.T) {
	if got := ExactALE(data.DefaultInputs()); math.Abs(got-342938.80) > 1 {
		t.Errorf("ExactALE = %.2f, want 342938.80", got)
	}
}

func TestExactALE_MatchesSimulation(t *testing.T) {
	in := data.DefaultInputs()
	exact, sim := ExactALE(in), RunMonteCarlo(in, 200_000).Stats.Mean
	if math.Abs(exact-sim)/exact > 0.03 {
		t.Errorf("ExactALE = %.0f, simulated %.0f", exact, sim)
	}
}
