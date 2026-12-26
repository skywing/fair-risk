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
	SchemaVersion int               `json:"schema_version"`
	ID            string            `json:"id"`
	Name          string            `json:"name"`
	Scenario      data.Scenario     `json:"scenario"`
	Inputs        data.Inputs       `json:"inputs"`
	Drivers       data.Drivers      `json:"drivers"`
	Future        *data.FutureState `json:"future,omitempty"`
	Results       *Summary          `json:"results,omitempty"`
	CreatedAt     time.Time         `json:"created_at"`
	ModifiedAt    time.Time         `json:"modified_at"`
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

// List reads every *.json record, newest-modified first. It also returns the
// names of files it could not read, so one damaged file does not hide the rest.
func List() (recs []Record, unreadable []string, err error) {
	dir, err := Dir()
	if err != nil {
		return nil, nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		r, err := readRecord(filepath.Join(dir, e.Name()))
		if err != nil {
			unreadable = append(unreadable, e.Name())
			continue
		}
		if r.ID == "" { // fall back to the filename stem
			r.ID = strings.TrimSuffix(e.Name(), ".json")
		}
		recs = append(recs, r)
	}
	sort.Slice(recs, func(a, b int) bool { return recs[a].ModifiedAt.After(recs[b].ModifiedAt) })
	return recs, unreadable, nil
}

// Load reads a single record by ID.
func Load(id string) (Record, error) {
	dir, err := Dir()
	if err != nil {
		return Record{}, err
	}
	return readRecord(filepath.Join(dir, id+".json"))
}

func readRecord(path string) (Record, error) {
	b, err := os.ReadFile(path)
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
	return r, replaceFile(filepath.Join(dir, r.ID+".json"), b)
}

// replaceFile swaps in the new content in one step, so an interrupted save
// leaves the previous file intact.
func replaceFile(path string, b []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name()) // fails harmlessly once the file has been renamed
	_, err = f.Write(b)
	if err == nil {
		err = f.Chmod(0o644)
	}
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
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
// slug ID derived from name (deduped against the existing records and files).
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
// populate a store with no readable records.
func SeedFromDefault() Record {
	sc := data.DefaultScenario()
	sc.ID = uniqueSlug(sc.ID, nil)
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
	free := func(id string) bool { return !taken[id] && !fileExists(id) }
	if free(base) {
		return base
	}
	for i := 2; ; i++ {
		cand := base + "-" + strconv.Itoa(i)
		if free(cand) {
			return cand
		}
	}
}

// fileExists also finds files that List could not read and ones written by
// another copy of the app.
func fileExists(id string) bool {
	dir, err := Dir()
	if err != nil {
		return false
	}
	_, err = os.Lstat(filepath.Join(dir, id+".json"))
	return err == nil
}
