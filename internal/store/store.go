// Package store keeps the settings and the saved match on disk, each as one
// JSON file. It does not know what the settings or the match contain.
package store

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
)

const (
	settingsFile = "settings.json"
	matchFile    = "match.json"
)

// ErrDamaged is returned when a file is there but does not hold one JSON value
// of the expected type. The file itself is left as it is.
var ErrDamaged = errors.New("file is damaged")

// Store reads and writes the files in one directory. The zero Store has none: it
// finds no file, and a save fails.
type Store struct {
	dir string
}

// New returns a Store that uses dir. The first save creates the directory.
func New(dir string) Store {
	return Store{dir: dir}
}

// Default returns the Store in the user's config directory. When the system has
// no such directory, for example because HOME is not set, it returns an error and
// the zero Store.
func Default() (Store, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return Store{}, fmt.Errorf("find the config directory: %w", err)
	}
	return New(filepath.Join(dir, "mahjong-cli")), nil
}

// LoadSettings reads the settings into v, which must be a non-nil pointer.
//
// The error is fs.ErrNotExist when there is no file, and ErrDamaged when the
// file cannot be used. After any error v is unchanged. A field that is not in
// the file also keeps its value, so v can hold the defaults before the call. The
// defaults must not hide a pointer in an interface field, because the check of
// the file does not see its type.
func (s Store) LoadSettings(v any) error {
	return s.load(settingsFile, v)
}

// SaveSettings replaces the settings with v. After an error the old file is
// still there.
func (s Store) SaveSettings(v any) error {
	return s.save(settingsFile, v)
}

// LoadMatch reads the saved match into v. It works like LoadSettings.
func (s Store) LoadMatch(v any) error {
	return s.load(matchFile, v)
}

// SaveMatch replaces the saved match with v. It works like SaveSettings.
func (s Store) SaveMatch(v any) error {
	return s.save(matchFile, v)
}

// DeleteMatch removes the saved match. It is not an error when there is none.
func (s Store) DeleteMatch() error {
	if s.dir == "" {
		return nil
	}
	err := os.Remove(filepath.Join(s.dir, matchFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func (s Store) load(name string, v any) error {
	if s.dir == "" {
		return fs.ErrNotExist // the name alone is a file in the working directory
	}
	path := filepath.Join(s.dir, name)
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	// json.Unmarshal accepts null for every type and leaves v as it was.
	if string(bytes.TrimSpace(data)) == "null" {
		return fmt.Errorf("%s: %w: it holds only null", path, ErrDamaged)
	}
	// json.Unmarshal goes on after a field of the wrong type and fills the
	// rest, so try the file on an empty value before touching v.
	trial := reflect.New(reflect.TypeOf(v).Elem()).Interface()
	if err := json.Unmarshal(data, trial); err != nil {
		return fmt.Errorf("%s: %w: %w", path, ErrDamaged, err)
	}
	return json.Unmarshal(data, v)
}

func (s Store) save(name string, v any) error {
	if err := s.replace(name, v); err != nil {
		return fmt.Errorf("save %s: %w", name, err)
	}
	return nil
}

// replace writes v to a temporary file and renames it, so that a crash at any
// point leaves either the old file or the new one.
func (s Store) replace(name string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return err
	}
	// CreateTemp gives the file mode 0600. Its random name keeps two running
	// games from writing to the same temporary file.
	f, err := os.CreateTemp(s.dir, name+".*.tmp")
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	// Without Sync, a power cut after the rename can leave an empty file.
	err = cmp.Or(err, f.Sync(), f.Close())
	if err == nil {
		err = os.Rename(f.Name(), filepath.Join(s.dir, name))
	}
	if err != nil {
		os.Remove(f.Name())
	}
	return err
}
