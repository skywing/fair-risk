package store

import (
	"reflect"
	"strings"
	"unicode"

	"fairtui/data"
)

// cleanRecord removes characters that could control the terminal from every
// text field. Scenario files can come from other people.
func cleanRecord(r *Record) {
	lines := strings.Split(r.Scenario.Narrative, "\n")
	for i := range lines {
		lines[i] = cleanText(lines[i])
	}
	cleanStrings(reflect.ValueOf(r).Elem())
	r.Scenario.Narrative = strings.Join(lines, "\n") // the one field with line breaks
}

func cleanStrings(v reflect.Value) {
	switch v.Kind() {
	case reflect.String:
		if v.CanSet() {
			v.SetString(cleanText(v.String()))
		}
	case reflect.Pointer:
		if !v.IsNil() {
			cleanStrings(v.Elem())
		}
	case reflect.Slice:
		for i := 0; i < v.Len(); i++ {
			cleanStrings(v.Index(i))
		}
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				cleanStrings(v.Field(i))
			}
		}
	}
}

// cleanText drops control characters and the marks that reorder text on screen.
func cleanText(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\n' || r == '\t':
			return ' '
		case unicode.IsControl(r), r >= '\u202a' && r <= '\u202e', r >= '\u2066' && r <= '\u2069':
			return -1
		}
		return r
	}, s)
}

// limitVuln keeps a probability at or below 1. Earlier versions let more be
// typed and saved, so this is corrected instead of refused.
func limitVuln(in *data.Inputs) {
	in.Vuln.Min = min(in.Vuln.Min, 1)
	in.Vuln.Mode = min(in.Vuln.Mode, 1)
	in.Vuln.Max = min(in.Vuln.Max, 1)
}
