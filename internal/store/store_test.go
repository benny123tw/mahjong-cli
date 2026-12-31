package store

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

type value struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
	Tiles []int  `json:"tiles"`
}

func (v value) equal(w value) bool {
	return v.Name == w.Name && v.Count == w.Count && slices.Equal(v.Tiles, w.Tiles)
}

// files gives the tests that hold for both files one name for each method.
var files = []struct {
	name string
	load func(Store, any) error
	save func(Store, any) error
}{
	{settingsFile, Store.LoadSettings, Store.SaveSettings},
	{matchFile, Store.LoadMatch, Store.SaveMatch},
}

func TestRoundTrip(t *testing.T) {
	// The directory does not exist yet.
	dir := filepath.Join(t.TempDir(), "config", "mahjong-cli")
	s := New(dir)
	for _, f := range files {
		for _, want := range []value{
			{Name: "first " + f.name, Count: 1, Tiles: []int{1, 2, 3}},
			{Name: "second " + f.name},
		} {
			if err := f.save(s, want); err != nil {
				t.Fatal(err)
			}
			var got value
			if err := f.load(s, &got); err != nil {
				t.Fatal(err)
			}
			if !got.equal(want) {
				t.Errorf("%s: loaded %+v, want %+v", f.name, got, want)
			}
		}
	}
	for _, f := range files {
		var got value
		if err := f.load(s, &got); err != nil || got.Name != "second "+f.name {
			t.Errorf("%s: loaded %+v, %v after the other file was saved", f.name, got, err)
		}
	}
	checkFiles(t, dir, matchFile, settingsFile)
}

func TestFilesArePrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no permission bits")
	}
	dir := filepath.Join(t.TempDir(), "mahjong-cli")
	if err := New(dir).SaveMatch(value{}); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]fs.FileMode{
		dir:                           0o700,
		filepath.Join(dir, matchFile): 0o600,
	} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != want {
			t.Errorf("%s has mode %o, want %o", path, got, want)
		}
	}
}

func TestLoadMissing(t *testing.T) {
	dir := t.TempDir()
	for name, s := range map[string]Store{
		"file":      New(dir),
		"directory": New(filepath.Join(dir, "missing")),
	} {
		for _, f := range files {
			t.Run(name+"/"+f.name, func(t *testing.T) {
				got := value{Name: "default"}
				err := f.load(s, &got)
				if !errors.Is(err, fs.ErrNotExist) || errors.Is(err, ErrDamaged) {
					t.Errorf("error = %v, want only fs.ErrNotExist", err)
				}
				if got.Name != "default" {
					t.Errorf("the value changed to %+v", got)
				}
			})
		}
	}
	checkFiles(t, dir)
}

func TestLoadDamaged(t *testing.T) {
	for name, content := range map[string]string{
		"empty":           "",
		"cut off":         `{"name": "x", "count": 1`,
		"not JSON":        "name = x",
		"more data after": `{"name": "x"} {"name": "y"}`,
		"another type":    `["x"]`,
		"null":            " null\n", // json.Unmarshal takes it for any value
		// The other fields are fine, and must not reach the caller.
		"field of another type": `{"name": "x", "count": "one", "tiles": [9, 9]}`,
	} {
		for _, f := range files {
			t.Run(name+"/"+f.name, func(t *testing.T) {
				dir := t.TempDir()
				path := filepath.Join(dir, f.name)
				if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
				want := value{Name: "default", Count: 7, Tiles: []int{1, 2}}
				got := value{Name: "default", Count: 7, Tiles: []int{1, 2}}
				err := f.load(New(dir), &got)
				if !errors.Is(err, ErrDamaged) || errors.Is(err, fs.ErrNotExist) {
					t.Fatalf("error = %v, want only ErrDamaged", err)
				}
				if !strings.Contains(err.Error(), path) {
					t.Errorf("error %q does not name %s", err, path)
				}
				if !got.equal(want) {
					t.Errorf("the value changed to %+v", got)
				}
				if after, err := os.ReadFile(path); err != nil || string(after) != content {
					t.Errorf("the file changed to %q, %v", after, err)
				}
			})
		}
	}
}

func TestLoadKeepsDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, settingsFile)
	if err := os.WriteFile(path, []byte(`{"name": "x"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	got := value{Name: "default", Count: 7}
	if err := New(dir).LoadSettings(&got); err != nil {
		t.Fatal(err)
	}
	if want := (value{Name: "x", Count: 7}); !got.equal(want) {
		t.Errorf("loaded %+v, want %+v", got, want)
	}
}

func TestDeleteMatch(t *testing.T) {
	dir := t.TempDir()
	s := New(dir)
	for _, f := range files {
		if err := f.save(s, value{}); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		if err := s.DeleteMatch(); err != nil {
			t.Fatal(err)
		}
		checkFiles(t, dir, settingsFile)
	}
	if err := New(filepath.Join(dir, "missing")).DeleteMatch(); err != nil {
		t.Errorf("delete in a missing directory: %v", err)
	}
}

func TestFailedSaveKeepsTheOldFile(t *testing.T) {
	old := value{Name: "old"}
	check := func(t *testing.T, dir string, v any) {
		t.Helper()
		err := New(dir).SaveMatch(v)
		if err == nil {
			t.Fatal("the save did not fail")
		}
		if !strings.Contains(err.Error(), matchFile) {
			t.Errorf("error %q does not name the file", err)
		}
		var got value
		if err := New(dir).LoadMatch(&got); err != nil || !got.equal(old) {
			t.Errorf("loaded %+v, %v, want the old value", got, err)
		}
		checkFiles(t, dir, matchFile)
	}

	t.Run("not a JSON value", func(t *testing.T) {
		dir := t.TempDir()
		if err := New(dir).SaveMatch(old); err != nil {
			t.Fatal(err)
		}
		check(t, dir, make(chan int))
	})

	t.Run("read-only directory", func(t *testing.T) {
		if runtime.GOOS == "windows" || os.Geteuid() == 0 {
			t.Skip("this user can write to a read-only directory")
		}
		dir := t.TempDir()
		if err := New(dir).SaveMatch(old); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(dir, 0o500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.Chmod(dir, 0o700) }) // so that TempDir can remove it
		check(t, dir, value{Name: "new"})
	})
}

// A directory in the place of the file makes the last step fail, after the
// temporary file was written.
func TestFailedRenameRemovesTheTemporaryFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, matchFile), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := New(dir).SaveMatch(value{}); err == nil {
		t.Error("the save did not fail")
	}
	checkFiles(t, dir, matchFile)
}

func TestDefault(t *testing.T) {
	// The variables that os.UserConfigDir reads on the systems of a release.
	setenv := func(dir string) {
		for _, key := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} {
			t.Setenv(key, dir)
		}
	}

	setenv(t.TempDir())
	base, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	s, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(base, "mahjong-cli"); s.dir != want {
		t.Errorf("directory = %s, want %s", s.dir, want)
	}

	setenv("")
	if s, err := Default(); err == nil || s != (Store{}) {
		t.Errorf("got %+v, %v without a config directory, want the zero Store and an error", s, err)
	}
}

func TestZeroStoreHasNoFiles(t *testing.T) {
	dir := t.TempDir()
	for _, f := range files {
		if err := f.save(New(dir), value{Name: "of another program"}); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	for _, f := range files {
		var got value
		if err := f.load(Store{}, &got); !errors.Is(err, fs.ErrNotExist) || got.Name != "" {
			t.Errorf("%s: loaded %+v, %v, want fs.ErrNotExist", f.name, got, err)
		}
		if err := f.save(Store{}, value{}); err == nil {
			t.Errorf("%s: the save did not fail", f.name)
		}
	}
	if err := (Store{}).DeleteMatch(); err != nil {
		t.Errorf("delete: %v", err)
	}
	checkFiles(t, dir, matchFile, settingsFile)
}

func checkFiles(t *testing.T, dir string, want ...string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		got = append(got, e.Name())
	}
	if !slices.Equal(got, want) {
		t.Errorf("files in %s = %v, want %v", dir, got, want)
	}
}
