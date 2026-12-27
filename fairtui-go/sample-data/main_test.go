package main

import (
	"testing"
	"time"

	"fairtui/engine"
)

func TestRecords(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	recs, err := records(time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 100 {
		t.Errorf("got %d scenarios, want 100", len(recs))
	}
	ids := map[string]bool{}
	for _, r := range recs {
		if ids[r.ID] {
			t.Errorf("%s: ID used twice", r.ID)
		}
		ids[r.ID] = true
		if r.Future != nil && engine.ExactALE(r.Future.Inputs) >= engine.ExactALE(r.Inputs) {
			t.Errorf("%s: the planned control does not lower the loss", r.ID)
		}
	}
}
