package config

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

const appConfigDirName = "tui-atcoder-problems"

// Config holds persisted user preferences.
type Config struct {
	User                string `toml:"user"`
	ShowDifficulty      bool   `toml:"show_difficulty"`
	ExcludeExperimental bool   `toml:"exclude_experimental"`
	HideSolvedContests  bool   `toml:"hide_solved_contests"`
	HideADT             bool   `toml:"hide_adt"`
}

// Default returns sensible default preferences.
func Default() Config {
	return Config{
		ShowDifficulty:      true,
		ExcludeExperimental: true,
		HideSolvedContests:  false,
		HideADT:             true,
	}
}

// Path returns the path to config.toml under os.UserConfigDir().
func Path() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, appConfigDirName, "config.toml"), nil
}

// Load reads config.toml, returning Default() if the file does not exist yet.
func Load() (Config, error) {
	cfg := Default()
	path, err := Path()
	if err != nil {
		return cfg, err
	}
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		return Default(), err
	}
	return cfg, nil
}

// Save writes config.toml to disk.
func Save(cfg Config) error {
	path, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	var buf bytes.Buffer
	if err := toml.NewEncoder(&buf).Encode(cfg); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}
