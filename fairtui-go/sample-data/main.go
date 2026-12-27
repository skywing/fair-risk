// Command sample-data writes the scenarios in financial.txt as FAIR TUI records.
// It writes them under the given folder, never to the user's own register.
package main

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"fairtui/data"
	"fairtui/engine"
	refdata "fairtui/reference-data"
	"fairtui/store"
)

//go:embed financial.txt
var table string

const (
	fields     = 17
	iterations = 20_000
)

func main() {
	if len(os.Args) != 2 {
		fail(fmt.Errorf("usage: go run ./sample-data <folder>"))
	}
	home, err := filepath.Abs(os.Args[1])
	fail(err)
	if _, err := os.Stat(filepath.Join(home, ".fairtui")); err == nil {
		fail(fmt.Errorf("%s already has FAIR TUI data; choose another folder", home))
	}
	// The store saves under HOME.
	fail(os.Setenv("HOME", home))
	recs, err := records(time.Now())
	fail(err)
	for _, r := range recs {
		r.Results = store.SummarizeStats(engine.RunMonteCarlo(r.Inputs, iterations).Stats)
		_, err := store.Save(r)
		fail(err)
	}
	fmt.Printf("wrote %d scenarios to %s\n", len(recs), home)
}

func fail(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "sample-data:", err)
		os.Exit(1)
	}
}

// records reads the table. Dates are set relative to now so that they stay recent.
func records(now time.Time) ([]store.Record, error) {
	var recs []store.Record
	for i, line := range strings.Split(strings.TrimSpace(table), "\n") {
		if strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "|")
		if len(f) != fields {
			return nil, fmt.Errorf("line %d has %d fields, want %d", i+1, len(f), fields)
		}
		r, err := record(f, len(recs), now, recs)
		if err != nil {
			return nil, fmt.Errorf("line %d, %s: %w", i+1, f[0], err)
		}
		recs = append(recs, r)
	}
	return recs, nil
}

func record(f []string, n int, now time.Time, existing []store.Record) (store.Record, error) {
	r := store.NewRecord(f[0], existing)
	sc := &r.Scenario
	count, err := strconv.Atoi(f[3])
	if err != nil {
		return r, err
	}
	sc.Asset = data.Asset{Name: f[1], Kind: f[2], Records: count, Regulated: list(f[4], ",")}
	motives := list(f[6], " + ")
	sc.Threat = data.Threat{
		Community: f[5],
		Motive:    strings.Join(motives, " · "),
		Access:    f[7],
		Controls:  strings.Join(list(f[8], ","), ", "),
	}
	if !slices.ContainsFunc(refdata.AssetKinds.Items, func(i refdata.Item) bool { return i.Label() == f[2] }) {
		return r, fmt.Errorf("unknown asset kind %q", f[2])
	}
	for _, c := range []struct {
		list   refdata.Table
		values []string
	}{
		{refdata.Regulations, sc.Asset.Regulated},
		{refdata.ThreatCommunities, []string{f[5]}},
		{refdata.Motives, motives},
	} {
		for _, v := range c.values {
			if !slices.ContainsFunc(c.list.Items, func(i refdata.Item) bool { return i.Category == v }) {
				return r, fmt.Errorf("%q is not in the list %q", v, c.list.Title)
			}
		}
	}
	sc.Owner, sc.Narrative = f[9], f[15]
	sc.Reviewed = now.AddDate(0, 0, -(n*37)%330).Format(time.DateOnly)
	for i := range sc.Readiness {
		sc.Readiness[i].OK = (n*3+i*5)%7 != 0
	}

	in := &r.Inputs
	for _, e := range []struct {
		text  string
		into  *data.Factor
		scale float64
	}{{f[10], &in.TEF, 1}, {f[11], &in.Vuln, 100}, {f[12], &in.Primary, 1}, {f[13], &in.Secondary, 1}} {
		if err := estimate(e.text, e.into, e.scale); err != nil {
			return r, err
		}
	}
	pse, err := strconv.ParseFloat(f[14], 64)
	if err != nil {
		return r, err
	}
	in.PSE = pse / 100
	if err := in.Validate(); err != nil {
		return r, err
	}
	if f[16] == "-" {
		return r, nil
	}
	if r.Future, err = future(f[16], *in); err != nil {
		return r, err
	}
	sc.Decision = data.Decision{
		Needed: "Approve funding for: " + r.Future.Control,
		Owner:  sc.Owner,
		Due:    now.AddDate(0, 0, 30+(n*11)%150).Format(time.DateOnly),
	}
	return r, nil
}

// future applies a planned control to the current estimates.
func future(text string, in data.Inputs) (*data.FutureState, error) {
	p := strings.Split(text, " @ ")
	if len(p) != 3 {
		return nil, fmt.Errorf("planned control %q needs a name, a cost and changes", text)
	}
	cost, err := number(p[1])
	if err != nil {
		return nil, err
	}
	fs := &data.FutureState{Control: p[0], AnnualCost: cost, Inputs: in}
	for _, change := range strings.Split(p[2], ";") {
		key, value, _ := strings.Cut(change, "=")
		var into *data.Factor
		scale := 1.0
		switch key {
		case "f":
			into = &fs.Inputs.TEF
		case "v":
			into, scale = &fs.Inputs.Vuln, 100
		case "p":
			into = &fs.Inputs.Primary
		case "s":
			into = &fs.Inputs.Secondary
		default:
			return nil, fmt.Errorf("unknown change %q", change)
		}
		if err := estimate(value, into, scale); err != nil {
			return nil, err
		}
	}
	return fs, fs.Validate()
}

// estimate reads "min/mode/max" into f, divided by scale. It keeps the label and unit.
func estimate(text string, f *data.Factor, scale float64) error {
	p := strings.Split(text, "/")
	if len(p) != 3 {
		return fmt.Errorf("estimate %q needs min/mode/max", text)
	}
	for i, into := range []*float64{&f.Min, &f.Mode, &f.Max} {
		v, err := number(p[i])
		if err != nil {
			return err
		}
		*into = v / scale
	}
	return nil
}

func number(s string) (float64, error) {
	scale := 1.0
	if t, ok := strings.CutSuffix(s, "k"); ok {
		s, scale = t, 1e3
	} else if t, ok := strings.CutSuffix(s, "m"); ok {
		s, scale = t, 1e6
	}
	v, err := strconv.ParseFloat(s, 64)
	return v * scale, err
}

// list splits a field; "-" and an empty field are an empty list.
func list(s, sep string) []string {
	if s == "" || s == "-" {
		return nil
	}
	return strings.Split(s, sep)
}
