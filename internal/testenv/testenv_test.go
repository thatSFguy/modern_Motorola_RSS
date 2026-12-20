package testenv

import (
	"os"
	"path/filepath"
	"testing"
)

// fakeT records what Lookup does instead of stopping the test.
type fakeT struct {
	testing.TB
	failed bool
}

func (f *fakeT) Helper()                       {}
func (f *fakeT) Fatalf(string, ...any)         { f.failed = true; panic(f) }
func (f *fakeT) Skipf(format string, a ...any) { panic(f) }

func lookup(name string) (dir string, failed bool) {
	f := &fakeT{}
	defer func() {
		if r := recover(); r != nil {
			failed = f.failed
		}
	}()
	return Lookup(f, name), false
}

func TestLookup(t *testing.T) {
	const v = "MRSS_TESTENV_TEST"
	t.Setenv(v, "")
	if d, failed := lookup(v); d != "" || failed {
		t.Errorf("unset: %q %v", d, failed)
	}

	// Relative to the repo root, not this package's folder.
	t.Setenv(v, "internal/testenv")
	d, failed := lookup(v)
	wd, _ := os.Getwd()
	if failed || d != wd {
		t.Errorf("relative: %q %v, want %q", d, failed, wd)
	}

	abs := t.TempDir()
	t.Setenv(v, abs)
	if _, failed := lookup(v); !failed {
		t.Error("an empty folder was accepted")
	}
	os.WriteFile(filepath.Join(abs, "f"), nil, 0o644)
	if d, failed := lookup(v); failed || d != abs {
		t.Errorf("absolute: %q %v", d, failed)
	}
	t.Setenv(v, filepath.Join(abs, "missing"))
	if _, failed := lookup(v); !failed {
		t.Error("a missing folder was accepted")
	}
}
