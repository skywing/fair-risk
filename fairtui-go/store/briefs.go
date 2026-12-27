package store

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"

	"fairtui/data"
)

// Settings apply to every scenario.
type Settings struct {
	RiskLimit float64 `yaml:"risk_limit"` // average yearly loss accepted for one scenario; 0 when not set
}

const settingsFile = "settings.yaml"

// HomeDir is the app's own folder. The first save creates it.
func HomeDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".fairtui"), nil
}

// LoadSettings reads the settings in dir. A missing file is the zero Settings.
func LoadSettings(dir string) (Settings, error) {
	s, err := readSettings(filepath.Join(dir, settingsFile))
	if err != nil {
		return Settings{}, fmt.Errorf("%s: %w", settingsFile, err)
	}
	return s, nil
}

func readSettings(path string) (Settings, error) {
	var s Settings
	b, err := readFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	d := yaml.NewDecoder(bytes.NewReader(b))
	d.KnownFields(true) // a setting the app does not know would be lost on the next save
	if err := d.Decode(&s); err != nil && !errors.Is(err, io.EOF) {
		return s, err
	}
	return s, data.ValidLimit(s.RiskLimit)
}

// SaveSettings replaces the settings in dir. It leaves a file it cannot read alone.
func SaveSettings(dir string, s Settings) error {
	if err := data.ValidLimit(s.RiskLimit); err != nil {
		return err
	}
	if _, err := LoadSettings(dir); err != nil {
		return err
	}
	b, err := yaml.Marshal(s)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return replaceFile(filepath.Join(dir, settingsFile), b)
}

// SaveBrief writes text to a new file in dir and returns its path. It never
// replaces a file, because the user may have edited it: a taken name gets a number.
func SaveBrief(dir, name, text string) (string, error) {
	if name == "" || strings.HasPrefix(name, ".") || name != filepath.Base(name) {
		return "", fmt.Errorf("invalid file name %q", name)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, name+".md")
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	for n := 2; errors.Is(err, fs.ErrExist); n++ {
		path = filepath.Join(dir, fmt.Sprintf("%s-%d.md", name, n))
		f, err = os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	}
	if err != nil {
		return "", err
	}
	_, err = f.WriteString(text)
	return path, errors.Join(err, f.Close())
}
