// Package store persists FAIR risk scenarios as JSON files in a local folder
// (~/.fairtui/scenarios), one reloadable file per scenario, each carrying
// created/modified timestamps. It depends only on the standard library plus the
// data and engine packages.
package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"fairtui/data"
	"fairtui/engine"
)

const schemaVersion = 1

// Summary is the persisted headline of the last Monte Carlo run for a scenario.
type Summary struct {
	N      int     `json:"n"`
	Mean   float64 `json:"mean"`
	Median float64 `json:"median"`
	P90    float64 `json:"p90"`
	P95    float64 `json:"p95"`
	P99    float64 `json:"p99"`
	Stddev float64 `json:"stddev"`
}

// Record is one risk scenario on disk. The filename stem equals ID, which is
// immutable for the life of the record so renames (which change Name) never
// orphan a file.
type Record struct {
	SchemaVersion int           `json:"schema_version"`
	ID            string        `json:"id"`
	Name          string        `json:"name"`
	Scenario      data.Scenario `json:"scenario"`
	Inputs        data.Inputs   `json:"inputs"`
	Drivers       data.Drivers  `json:"drivers"`
	Future        *data.FutureState `json:"future,omitempty"`
	Results       *Summary      `json:"results,omitempty"`
	CreatedAt     time.Time     `json:"created_at"`
	ModifiedAt    time.Time     `json:"modified_at"`
}

// Dir returns the scenario folder (~/.fairtui/scenarios), creating it if needed.
func Dir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, ".fairtui", "scenarios")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

// List reads every *.json record, newest-modified first.
func List() ([]Record, error) {
	dir, err := Dir()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var recs []Record
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue // skip unreadable files rather than fail the whole list
		}
		var r Record
		if err := json.Unmarshal(b, &r); err != nil {
			continue // skip malformed files
		}
		if r.ID == "" { // fall back to the filename stem
			r.ID = strings.TrimSuffix(e.Name(), ".json")
		}
		recs = append(recs, r)
	}
	sort.Slice(recs, func(a, b int) bool { return recs[a].ModifiedAt.After(recs[b].ModifiedAt) })
	return recs, nil
}

// Load reads a single record by ID.
func Load(id string) (Record, error) {
	dir, err := Dir()
	if err != nil {
		return Record{}, err
	}
	b, err := os.ReadFile(filepath.Join(dir, id+".json"))
	if err != nil {
		return Record{}, err
	}
	var r Record
	if err := json.Unmarshal(b, &r); err != nil {
		return Record{}, err
	}
	return r, nil
}

// Save writes a record to <id>.json. It stamps CreatedAt on first save and
// always advances ModifiedAt, returning the updated record.
func Save(r Record) (Record, error) {
	dir, err := Dir()
	if err != nil {
		return r, err
	}
	now := time.Now()
	if r.CreatedAt.IsZero() {
		r.CreatedAt = now
	}
	r.ModifiedAt = now
	r.SchemaVersion = schemaVersion
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return r, err
	}
	if err := os.WriteFile(filepath.Join(dir, r.ID+".json"), b, 0o644); err != nil {
		return r, err
	}
	return r, nil
}

// Delete removes a record's file. A missing file is treated as success.
func Delete(id string) error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	err = os.Remove(filepath.Join(dir, id+".json"))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// NewRecord builds a blank scenario with example inputs, giving it a unique
// slug ID derived from name (deduped against the existing records).
func NewRecord(name string, existing []Record) Record {
	if strings.TrimSpace(name) == "" {
		name = "New scenario"
	}
	id := uniqueSlug(name, existing)
	return Record{
		SchemaVersion: schemaVersion,
		ID:            id,
		Name:          name,
		Scenario:      data.NewScenario(id, name),
		Inputs:        data.DefaultInputs(),
		Drivers:       data.DefaultDrivers(),
	}
}

// SeedFromDefault returns the bundled default scenario as a record, used to
// populate an empty store on first run.
func SeedFromDefault() Record {
	sc := data.DefaultScenario()
	return Record{
		SchemaVersion: schemaVersion,
		ID:            sc.ID,
		Name:          sc.Name,
		Scenario:      sc,
		Inputs:        data.DefaultInputs(),
		Drivers:       data.DefaultDrivers(),
	}
}

// SummarizeStats folds engine stats into a persisted Summary.
func SummarizeStats(s engine.Stats) *Summary {
	return &Summary{
		N: s.N, Mean: s.Mean, Median: s.Median,
		P90: s.P90, P95: s.P95, P99: s.P99, Stddev: s.Stddev,
	}
}

var slugStrip = regexp.MustCompile(`[^a-z0-9]+`)

func slug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = slugStrip.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		s = "scenario"
	}
	return s
}

func uniqueSlug(name string, existing []Record) string {
	base := slug(name)
	taken := map[string]bool{}
	for _, r := range existing {
		taken[r.ID] = true
	}
	if !taken[base] {
		return base
	}
	for i := 2; ; i++ {
		cand := base + "-" + strconv.Itoa(i)
		if !taken[cand] {
			return cand
		}
	}
}
