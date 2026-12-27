package refdata

import (
	"strings"
	"testing"
)

func TestAssetKinds(t *testing.T) {
	if n := len(AssetKinds.Items); n != 100 {
		t.Errorf("%d asset kinds; the VERIS list has 100", n)
	}
	seen, last := map[string]bool{}, ""
	for _, it := range AssetKinds.Items {
		if it.Type != last && seen[it.Type] {
			t.Errorf("items of type %q are not together", it.Type)
		}
		seen[it.Type], last = true, it.Type
	}
	if got := AssetKinds.Items[0].Label(); got != "Disk drive / Media" {
		t.Errorf("label = %q; want category / type", got)
	}
}

// Scenarios store only the category from these lists, so it must be unique.
func TestCategoryLists(t *testing.T) {
	for name, tc := range map[string]struct {
		table Table
		want  int
		mark  string
	}{
		"regulations":        {Regulations, 30, ""},
		"threat communities": {ThreatCommunities, 13, ""},
		"motives":            {Motives, 10, "·"},
		"controls":           {Controls, 20, ","},
	} {
		seen, last, categories := map[string]bool{}, "", map[string]bool{}
		for _, it := range tc.table.Items {
			if it.Type != last && seen[it.Type] {
				t.Errorf("%s: items of type %q are not together", name, it.Type)
			}
			seen[it.Type], last = true, it.Type
			categories[strings.ToLower(it.Category)] = true
			if tc.mark != "" && strings.Contains(it.Category, tc.mark) {
				t.Errorf("%s: %q contains the mark that separates saved tags", name, it.Category)
			}
		}
		if n := len(tc.table.Items); n != tc.want || len(categories) != n {
			t.Errorf("%s: %d items, %d different; want %d", name, n, len(categories), tc.want)
		}
	}
}

func TestRegulations_ReferencesAreLinks(t *testing.T) {
	for _, it := range Regulations.Items {
		if !strings.HasPrefix(it.Reference, "http") {
			t.Errorf("%s: reference %q is not a link", it.Category, it.Reference)
		}
	}
}

func TestParse_RejectsBadFiles(t *testing.T) {
	const good = "title: T\nitems:\n  - {type: A, category: B, description: C, reference: D}\n"
	if _, err := parse([]byte(good)); err != nil {
		t.Fatalf("a good file was rejected: %v", err)
	}
	for name, file := range map[string]string{
		"not yaml":         "items: [",
		"no items":         "title: T\n",
		"no title":         strings.Replace(good, "title: T\n", "", 1),
		"missing category": strings.Replace(good, "category: B, ", "", 1),
		"misspelled field": strings.Replace(good, "reference", "referense", 1),
		"duplicate":        good + "  - {type: A, category: B, description: X, reference: Y}\n",
	} {
		if _, err := parse([]byte(file)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
