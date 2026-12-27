// Package refdata holds the lookup lists the app offers. Each list is a YAML
// file in this folder and is built into the program.
package refdata

import (
	"bytes"
	"embed"
	"errors"
	"fmt"

	"go.yaml.in/yaml/v3"
)

//go:embed *.yaml
var files embed.FS

// Table is one lookup list.
type Table struct {
	Title   string `yaml:"title"`
	Source  string `yaml:"source"`
	License string `yaml:"license"`
	Items   []Item `yaml:"items"`
}

// Item is one row of a lookup list.
type Item struct {
	Type        string `yaml:"type"`
	Category    string `yaml:"category"`
	Description string `yaml:"description"`
	Reference   string `yaml:"reference"`
}

// Label is the text stored in a scenario when the item is picked.
func (i Item) Label() string { return i.Category + " / " + i.Type }

// AssetKinds are the choices for a scenario's asset kind.
var AssetKinds = mustLoad("asset-kind.yaml")

// Regulations are the suggested tags for the rules an asset falls under. A tag
// is the category alone.
var Regulations = mustLoad("regulation.yaml")

// ThreatCommunities are the suggested threat communities. A scenario stores the
// category alone.
var ThreatCommunities = mustLoad("threat-community.yaml")

// Motives are the suggested tags for a threat's motive. A tag is the category
// alone.
var Motives = mustLoad("motive.yaml")

// Controls are the suggested tags for the controls in place. A tag is the
// category alone.
var Controls = mustLoad("control.yaml")

// mustLoad panics on a bad file, which only a change to this folder can cause.
func mustLoad(name string) Table {
	b, err := files.ReadFile(name)
	if err != nil {
		panic(err)
	}
	t, err := parse(b)
	if err != nil {
		panic(fmt.Errorf("reference-data/%s: %w", name, err))
	}
	return t
}

func parse(b []byte) (Table, error) {
	var t Table
	d := yaml.NewDecoder(bytes.NewReader(b))
	d.KnownFields(true) // a misspelled field is an error
	if err := d.Decode(&t); err != nil {
		return Table{}, err
	}
	if t.Title == "" || len(t.Items) == 0 {
		return Table{}, errors.New("title and items are required")
	}
	seen := map[string]bool{}
	for n, it := range t.Items {
		if it.Type == "" || it.Category == "" || it.Description == "" || it.Reference == "" {
			return Table{}, fmt.Errorf("item %d needs a type, category, description and reference", n+1)
		}
		if seen[it.Label()] {
			return Table{}, fmt.Errorf("item %d repeats %q", n+1, it.Label())
		}
		seen[it.Label()] = true
	}
	return t, nil
}
