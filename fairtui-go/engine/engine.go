// Package engine implements PERT/Beta sampling and Monte Carlo for FAIR risk
// quantification. Depends only on the standard library + the data types.
package engine

import (
	"fmt"
	"math"
	"math/rand"
	"slices"
	"sort"
	"strconv"

	"fairtui/data"
)

// ── result types ─────────────────────────────────────────────────────────────

type Stats struct {
	N                                         int
	Mean, Stddev, Min                         float64
	P10, P25, Median, P75, P90, P95, P99, Max float64
	Zeros                                     int
}

// RunResult is one Monte Carlo run.
type RunResult struct {
	Losses  []float64 // one yearly total per iteration, sorted ascending
	Sample  []float64 // the first few totals, in simulation order
	Running []float64 // the mean so far at even steps, in simulation order
	Stats   Stats
}

type SensRow struct {
	Name string
	Corr float64
}

type Point struct {
	X, P float64
}

// ── distributions ────────────────────────────────────────────────────────────

func randn() float64 {
	u := 1.0 - rand.Float64()
	v := rand.Float64()
	return math.Sqrt(-2.0*math.Log(u)) * math.Cos(2.0*math.Pi*v)
}

func gammaSample(shape float64) float64 {
	if shape < 1 {
		u := rand.Float64()
		return gammaSample(shape+1) * math.Pow(u, 1.0/shape)
	}
	d := shape - 1.0/3.0
	c := 1.0 / math.Sqrt(9.0*d)
	for {
		var x, v float64
		for {
			x = randn()
			v = 1.0 + c*x
			if v > 0 {
				break
			}
		}
		v = v * v * v
		u := rand.Float64()
		if u < 1.0-0.0331*x*x*x*x {
			return d * v
		}
		if math.Log(u) < 0.5*x*x+d*(1.0-v+math.Log(v)) {
			return d * v
		}
	}
}

func betaSample(a, b float64) float64 {
	x := gammaSample(a)
	y := gammaSample(b)
	return x / (x + y)
}

// PertSample draws from a modified-Beta PERT distribution.
func PertSample(mn, mode, mx, lam float64) float64 {
	if mx <= mn {
		return mn
	}
	if mode < mn {
		mode = mn
	}
	if mode > mx {
		mode = mx
	}
	rng := mx - mn
	alpha := 1.0 + lam*(mode-mn)/rng
	beta := 1.0 + lam*(mx-mode)/rng
	return mn + betaSample(alpha, beta)*rng
}

// PertMean is the exact mean of the distribution PertSample draws from.
func PertMean(f data.Factor, lam float64) float64 {
	return (f.Min + lam*f.Mode + f.Max) / (lam + 2)
}

// LossEventFrequency is the mean number of loss events a year. It relies on
// Vuln staying within [0,1], which the engine also clamps.
func LossEventFrequency(in data.Inputs) float64 {
	return PertMean(in.TEF, in.Lambda) * PertMean(in.Vuln, in.Lambda)
}

// LossPerEvent is the mean loss from one loss event.
func LossPerEvent(in data.Inputs) float64 {
	return PertMean(in.Primary, in.Lambda) + in.PSE*PertMean(in.Secondary, in.Lambda)
}

// ExactALE is the mean annual loss implied by the inputs, without sampling
// noise.
func ExactALE(in data.Inputs) float64 {
	return LossEventFrequency(in) * LossPerEvent(in)
}

func poisson(lam float64) int {
	if lam <= 0 {
		return 0
	}
	if lam < 30 {
		L := math.Exp(-lam)
		k := 0
		p := 1.0
		for p > L {
			k++
			p *= rand.Float64()
		}
		return k - 1
	}
	r := int(math.Round(lam + math.Sqrt(lam)*randn()))
	if r < 0 {
		return 0
	}
	return r
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// ── stats helpers ────────────────────────────────────────────────────────────

func Percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := int((p / 100.0) * float64(len(sorted)))
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	if idx < 0 {
		idx = 0
	}
	return sorted[idx]
}

func Mean(arr []float64) float64 {
	if len(arr) == 0 {
		return 0
	}
	s := 0.0
	for _, v := range arr {
		s += v
	}
	return s / float64(len(arr))
}

func Stddev(arr []float64, m float64) float64 {
	if len(arr) == 0 {
		return 0
	}
	s := 0.0
	for _, v := range arr {
		d := v - m
		s += d * d
	}
	return math.Sqrt(s / float64(len(arr)))
}

// Histogram returns linear-bin counts and edges.
func Histogram(values []float64, bins int) (counts []int, edges []float64) {
	counts = make([]int, bins)
	if len(values) == 0 {
		return counts, nil
	}
	mn, mx := values[0], values[0]
	for _, v := range values {
		if v < mn {
			mn = v
		}
		if v > mx {
			mx = v
		}
	}
	w := (mx - mn) / float64(bins)
	if w == 0 {
		w = 1
	}
	for _, v := range values {
		b := int((v - mn) / w)
		if b >= bins {
			b = bins - 1
		}
		if b < 0 {
			b = 0
		}
		counts[b]++
	}
	edges = make([]float64, bins+1)
	for i := 0; i <= bins; i++ {
		edges[i] = mn + float64(i)*w
	}
	return counts, edges
}

// Exceedance returns the loss-exceedance curve P(loss > x).
func Exceedance(sorted []float64, points int) []Point {
	if len(sorted) == 0 {
		return nil
	}
	mn := sorted[0]
	mx := sorted[len(sorted)-1]
	n := len(sorted)
	out := make([]Point, 0, points)
	for i := 0; i < points; i++ {
		x := mn + (mx-mn)*float64(i)/float64(points-1)
		lo, hi := 0, n
		for lo < hi {
			m := (lo + hi) >> 1
			if sorted[m] <= x {
				lo = m + 1
			} else {
				hi = m
			}
		}
		out = append(out, Point{X: x, P: 1.0 - float64(lo)/float64(n)})
	}
	return out
}

// ── FAIR iteration + Monte Carlo ─────────────────────────────────────────────

// maxDraws is how many losses of one kind are drawn one by one in a year.
const maxDraws = 200

// lossTotal is the sum of n losses drawn from f. Above maxDraws the sum is close
// to normal, so it is drawn directly; otherwise frequent events take minutes.
func lossTotal(f data.Factor, n int, lam float64) float64 {
	if n > maxDraws {
		mean, count := PertMean(f, lam), float64(n)
		// PERT variance: (mean-min)(max-mean)/(λ+3)
		sd := math.Sqrt(max(0, (mean-f.Min)*(f.Max-mean)/(lam+3))) // rounding can dip below 0
		return clamp(count*mean+math.Sqrt(count)*sd*randn(), count*f.Min, count*f.Max)
	}
	total := 0.0
	for i := 0; i < n; i++ {
		total += PertSample(f.Min, f.Mode, f.Max, lam)
	}
	return total
}

func fairIteration(in data.Inputs) float64 {
	lam := in.Lambda
	tef := PertSample(in.TEF.Min, in.TEF.Mode, in.TEF.Max, lam)
	vuln := clamp(PertSample(in.Vuln.Min, in.Vuln.Mode, in.Vuln.Max, lam), 0, 1)
	// Splitting a Poisson count by PSE gives two independent Poisson counts.
	lef := tef * vuln
	withSecondary := poisson(lef * in.PSE)
	events := poisson(lef*(1-in.PSE)) + withSecondary
	return lossTotal(in.Primary, events, lam) + lossTotal(in.Secondary, withSecondary, lam)
}

func computeStats(arr []float64, n int) Stats {
	m := Mean(arr)
	zeros := 0
	for _, v := range arr {
		if v == 0 {
			zeros++
		}
	}
	return Stats{
		N: n, Mean: m, Stddev: Stddev(arr, m), Min: arr[0],
		P10: Percentile(arr, 10), P25: Percentile(arr, 25), Median: Percentile(arr, 50),
		P75: Percentile(arr, 75), P90: Percentile(arr, 90), P95: Percentile(arr, 95),
		P99: Percentile(arr, 99), Max: arr[len(arr)-1], Zeros: zeros,
	}
}

const (
	sampleSize    = 12
	runningPoints = 48
)

// RunMonteCarlo runs the full simulation and returns sorted losses + stats.
func RunMonteCarlo(in data.Inputs, iterations int) RunResult {
	losses := make([]float64, iterations)
	points := min(runningPoints, iterations)
	running := make([]float64, 0, points)
	total := 0.0
	for i := range losses {
		losses[i] = fairIteration(in)
		total += losses[i]
		if i+1 == (len(running)+1)*iterations/points {
			running = append(running, total/float64(i+1))
		}
	}
	sample := slices.Clone(losses[:min(sampleSize, iterations)])
	sort.Float64s(losses)
	return RunResult{Losses: losses, Sample: sample, Running: running, Stats: computeStats(losses, iterations)}
}

// LossYearPercentile is a percentile over only the years that had a loss.
// ok is false when no simulated year had one.
func (r RunResult) LossYearPercentile(p float64) (v float64, ok bool) {
	years := r.Losses[sort.Search(len(r.Losses), func(i int) bool { return r.Losses[i] > 0 }):]
	return Percentile(years, p), len(years) > 0
}

// ── sensitivity via Spearman rank correlation ────────────────────────────────

func RunSensitivity(in data.Inputs, iterations int) []SensRow {
	lam := in.Lambda
	n := iterations
	losses := make([]float64, n)
	names := []string{"TEF", "Vulnerability", "Primary Loss", "Secondary Loss"}
	cols := map[string][]float64{}
	for _, k := range names {
		cols[k] = make([]float64, n)
	}
	for i := 0; i < n; i++ {
		tef := PertSample(in.TEF.Min, in.TEF.Mode, in.TEF.Max, lam)
		vuln := clamp(PertSample(in.Vuln.Min, in.Vuln.Mode, in.Vuln.Max, lam), 0, 1)
		primary := PertSample(in.Primary.Min, in.Primary.Mode, in.Primary.Max, lam)
		secondary := PertSample(in.Secondary.Min, in.Secondary.Mode, in.Secondary.Max, lam)
		events := poisson(tef * vuln)
		losses[i] = float64(events) * (primary + in.PSE*secondary)
		cols["TEF"][i] = tef
		cols["Vulnerability"][i] = vuln
		cols["Primary Loss"][i] = primary
		cols["Secondary Loss"][i] = secondary
	}
	out := make([]SensRow, 0, len(names))
	for _, k := range names {
		out = append(out, SensRow{Name: k, Corr: spearman(cols[k], losses)})
	}
	sort.Slice(out, func(a, b int) bool { return math.Abs(out[a].Corr) > math.Abs(out[b].Corr) })
	return out
}

// ranks returns 1-based ranks, giving tied values the average of their ranks.
// Ties are the norm here: most simulated years have zero loss.
func ranks(a []float64) []float64 {
	idx := make([]int, len(a))
	for i := range idx {
		idx[i] = i
	}
	sort.Slice(idx, func(x, y int) bool { return a[idx[x]] < a[idx[y]] })
	r := make([]float64, len(a))
	for lo := 0; lo < len(idx); {
		hi := lo + 1
		for hi < len(idx) && a[idx[hi]] == a[idx[lo]] {
			hi++
		}
		avg := float64(lo+1+hi) / 2 // mean of 1-based ranks lo+1..hi
		for _, i := range idx[lo:hi] {
			r[i] = avg
		}
		lo = hi
	}
	return r
}

func spearman(a, b []float64) float64 {
	ra, rb := ranks(a), ranks(b)
	n := float64(len(ra))
	var sma, smb float64
	for i := range ra {
		sma += ra[i]
		smb += rb[i]
	}
	sma /= n
	smb /= n
	var num, da, db float64
	for i := range ra {
		xa := ra[i] - sma
		xb := rb[i] - smb
		num += xa * xb
		da += xa * xa
		db += xb * xb
	}
	denom := math.Sqrt(da * db)
	if denom == 0 {
		return 0
	}
	return num / denom
}

// ── money formatting ─────────────────────────────────────────────────────────

func FmtMoney(v float64) string {
	sign := ""
	if v < 0 {
		sign = "-"
		v = -v
	}
	switch {
	case v >= 1e9:
		return fmt.Sprintf("%s$%.2fB", sign, v/1e9)
	case v >= 1e6:
		return fmt.Sprintf("%s$%.2fM", sign, v/1e6)
	case v >= 1e3:
		return fmt.Sprintf("%s$%.1fk", sign, v/1e3)
	default:
		return fmt.Sprintf("%s$%s", sign, commaInt(int64(math.Round(v))))
	}
}

// CommaInt formats an integer with thousands separators.
func CommaInt(n int) string { return commaInt(int64(n)) }

func commaInt(n int64) string {
	s := strconv.FormatInt(n, 10)
	neg := false
	if len(s) > 0 && s[0] == '-' {
		neg = true
		s = s[1:]
	}
	out := ""
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out += ","
		}
		out += string(c)
	}
	if neg {
		out = "-" + out
	}
	return out
}
