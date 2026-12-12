// Package config reads and writes dockboard's settings file.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v3"
)

type Config struct {
	// Theme is one of theme.Names(); empty means the default.
	Theme string `yaml:"theme,omitempty"`
}

// Path is where settings are saved: $XDG_CONFIG_HOME/dockboard/config.yaml,
// usually ~/.config/dockboard/config.yaml.
func Path() (string, error) { return pathFor("dockboard") }

// ReadPath is the file to load settings from. It is Path, except that while
// Path does not exist yet it is the file written under the app's earlier
// name, dashy, if there is one. The next save then lands at Path.
func ReadPath() (string, error) {
	path, err := Path()
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		if legacy, lerr := pathFor("dashy"); lerr == nil {
			if _, err := os.Stat(legacy); err == nil {
				return legacy, nil
			}
		}
	}
	return path, nil
}

func pathFor(app string) (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find config directory: %w", err)
	}
	return filepath.Join(dir, app, "config.yaml"), nil
}

// Load reads the file at path. A missing file is not an error: it gives the
// zero Config.
func Load(path string) (Config, error) {
	var c Config
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	// Reject unknown keys so typos like "them: dark" surface. An empty file
	// decodes as io.EOF, which is fine.
	dec.KnownFields(true)
	if err := dec.Decode(&c); err != nil && !errors.Is(err, io.EOF) {
		return c, fmt.Errorf("%s: %w", path, err)
	}
	return c, nil
}

// Save writes c to path, creating the directory if needed. It writes a temp
// file and renames it, so a crash never leaves a half-written config.
func Save(path string, c Config) error {
	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".config-*.yaml")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
