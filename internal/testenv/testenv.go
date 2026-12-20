// Package testenv finds the folders of real archives that some tests read
// from MRSS_* variables. Those archives carry serial numbers, so they are
// never in the repo; without the variable the test is skipped.
package testenv

import (
	"os"
	"path/filepath"
	"testing"
)

// Dir is the folder named by the variable name, or skips the test when the
// variable is unset. See Lookup.
func Dir(t testing.TB, name string) string {
	t.Helper()
	dir := Lookup(t, name)
	if dir == "" {
		t.Skipf("%s not set", name)
	}
	return dir
}

// Lookup is the folder named by the variable name, "" when it is unset. A
// relative path is taken from the repo's root (go test runs in each
// package's folder, where it would find nothing). A folder that does not
// exist or holds no files fails the test, so a wrong path cannot pass by
// comparing nothing.
func Lookup(t testing.TB, name string) string {
	t.Helper()
	dir := os.Getenv(name)
	if dir == "" {
		return ""
	}
	if !filepath.IsAbs(dir) {
		root, err := repoRoot()
		if err != nil {
			t.Fatalf("%s=%s: %v", name, dir, err)
		}
		dir = filepath.Join(root, dir)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if len(entries) == 0 {
		t.Fatalf("%s: %s is empty", name, dir)
	}
	return dir
}

// repoRoot is the nearest folder at or above the working directory that
// holds go.mod.
func repoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		up := filepath.Dir(dir)
		if up == dir {
			return "", os.ErrNotExist
		}
		dir = up
	}
}
