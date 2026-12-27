package store

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	refdata "fairtui/reference-data"
)

// The user's own lookup values are kept apart from scenarios, one YAML file per
// list, with the same fields as the built-in lists. Only the category is
// required.

type listFile struct {
	Items []refdata.Item `yaml:"items"`
}

const listHeader = "# Your own lookup values for FAIR TUI. The app rewrites this file when you\n# add, change or delete one, so comments are not kept.\n"

// ListDir is the folder of the user's own lists. The first save creates it.
func ListDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".fairtui", "reference-data"), nil
}

func listPath(dir, list string) string { return filepath.Join(dir, list+".yaml") }

// LoadList reads one list. A missing file is an empty list.
func LoadList(dir, list string) ([]refdata.Item, error) {
	items, err := readList(listPath(dir, list))
	if err != nil {
		return nil, fmt.Errorf("%s.yaml: %w", list, err)
	}
	return items, nil
}

func readList(path string) ([]refdata.Item, error) {
	b, err := readFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var f listFile
	d := yaml.NewDecoder(bytes.NewReader(b))
	d.KnownFields(true) // a field the app does not know would be lost on the next save
	if err := d.Decode(&f); errors.Is(err, io.EOF) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	if err := d.Decode(new(yaml.Node)); !errors.Is(err, io.EOF) {
		return nil, errors.New("more than one YAML document")
	}
	for i := range f.Items {
		f.Items[i] = cleanItem(f.Items[i])
		name := f.Items[i].Category
		if name == "" {
			return nil, fmt.Errorf("item %d has no category", i+1)
		}
		if findItem(f.Items[:i], name) >= 0 {
			return nil, fmt.Errorf("%q is listed twice", name)
		}
	}
	return f.Items, nil
}

func cleanItem(it refdata.Item) refdata.Item {
	for _, s := range []*string{&it.Type, &it.Category, &it.Description, &it.Reference} {
		*s = strings.TrimSpace(cleanText(*s))
	}
	return it
}

func findItem(items []refdata.Item, category string) int {
	return slices.IndexFunc(items, func(it refdata.Item) bool { return strings.EqualFold(it.Category, category) })
}

// SaveItem adds an item to a list, or replaces the one with its category.
func SaveItem(dir, list string, it refdata.Item) error {
	if it = cleanItem(it); it.Category == "" {
		return errors.New("a category is required")
	}
	return changeList(dir, list, func(items []refdata.Item) []refdata.Item {
		if i := findItem(items, it.Category); i >= 0 {
			items[i] = it
			return items
		}
		return append(items, it)
	})
}

// DeleteItem removes an item from a list. A missing item is treated as success.
func DeleteItem(dir, list, category string) error {
	return changeList(dir, list, func(items []refdata.Item) []refdata.Item {
		return slices.DeleteFunc(items, func(it refdata.Item) bool { return strings.EqualFold(it.Category, category) })
	})
}

// changeList starts from the file, not from memory, so it keeps what another
// window or an editor saved. It leaves a file it cannot read alone.
func changeList(dir, list string, change func([]refdata.Item) []refdata.Item) error {
	items, err := LoadList(dir, list)
	if err != nil {
		return err
	}
	b, err := yaml.Marshal(listFile{Items: change(items)})
	if err != nil {
		return err
	}
	if b = append([]byte(listHeader), b...); len(b) > maxFileSize {
		return errTooLarge
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return replaceFile(listPath(dir, list), b)
}
