// Copyright 2026 The tmc/apple Authors. All rights reserved.

package signaturegate

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// repoRoot returns the module root: the nearest ancestor holding go.mod.
//
// It used to be filepath.Dir(wd), which encoded the assumption that this
// package sits exactly one level below the root. That is not a portable fact
// about the tree, it is a fact about where the directory happens to live, and
// moving this package one level deeper would have silently made the root
// internal/ — collapsing the population from 5821 files to zero and turning
// every gate in this package GREEN. A gate that reads the tree by path is
// exactly the thing a path change can silently narrow.
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("no go.mod in any parent of %s; the gate cannot locate the tree", dir)
		}
		dir = parent
	}
}

// generatedFiles returns every .gen.go in the root module, at any depth,
// stopping at nested module boundaries (subdirectories containing their own
// go.mod).
//
// It used to glob exactly <root>/<dir>/*.gen.go, one level deep, and its
// comment claimed it returned every generated file. Everything nested deeper
// was outside every gate built on it: all of private/, all of x/, and
// private/xcode/gtshaderprofiler below that. The 2026-08-18 regeneration
// dropped eight accessors from three files under private/ and no gate could
// have seen it, because those files were never in the population.
//
// Walking without module boundaries has the opposite failure: nested Go
// modules (such as swift/, which targets a newer Go language version and uses
// generic methods, or worktrees checked out inside the tree) are outside the
// root module and must not be parsed as part of github.com/tmc/apple.
func generatedFiles(t *testing.T, root string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if path != root {
				// Skip dotted directories (.git, .build), testdata trees, and
				// nested Go modules (directories with their own go.mod).
				if strings.HasPrefix(name, ".") || name == "testdata" {
					return filepath.SkipDir
				}
				if _, err := os.Stat(filepath.Join(path, "go.mod")); err == nil {
					return filepath.SkipDir
				}
			}
			return nil
		}
		if strings.HasSuffix(name, ".gen.go") {
			out = append(out, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(out)
	return out
}

// inNestedModule reports whether relPath (relative to root) lies inside a
// subdirectory that owns its own go.mod.
func inNestedModule(root, relPath string) bool {
	dir := filepath.Dir(filepath.Clean(relPath))
	for dir != "." && dir != string(filepath.Separator) && dir != "" {
		if _, err := os.Stat(filepath.Join(root, dir, "go.mod")); err == nil {
			return true
		}
		next := filepath.Dir(dir)
		if next == dir {
			break
		}
		dir = next
	}
	return false
}

func rel(root, path string) string {
	if r, err := filepath.Rel(root, path); err == nil {
		return r
	}
	return path
}

func TestGeneratedFilesSkipsNestedModules(t *testing.T) {
	root := t.TempDir()
	write := func(relPath, content string) {
		t.Helper()
		full := filepath.Join(root, relPath)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	write("go.mod", "module example.com/root\n\ngo 1.26.0\n")
	write("foundation/a.gen.go", "package foundation\n")
	write("private/xcode/sub/b.gen.go", "package sub\n")
	write("testdata/ignored.gen.go", "package ignored\n")
	write(".hidden/ignored.gen.go", "package ignored\n")
	write("swift/go.mod", "module example.com/root/swift\n\ngo 1.27.0\n")
	write("swift/cryptokit/aes_key_wrap.gen.go", "package cryptokit\nfunc (t T) Unwrap[K any](k K) {}\n")

	got := generatedFiles(t, root)
	want := []string{
		filepath.Join(root, "foundation", "a.gen.go"),
		filepath.Join(root, "private", "xcode", "sub", "b.gen.go"),
	}
	if len(got) != len(want) {
		t.Fatalf("generatedFiles = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("generatedFiles[%d] = %q, want %q", i, got[i], want[i])
		}
	}

	if inNestedModule(root, "foundation/a.gen.go") {
		t.Error("inNestedModule(foundation/a.gen.go) = true, want false")
	}
	if inNestedModule(root, "private/xcode/sub/b.gen.go") {
		t.Error("inNestedModule(private/xcode/sub/b.gen.go) = true, want false")
	}
	if !inNestedModule(root, "swift/cryptokit/aes_key_wrap.gen.go") {
		t.Error("inNestedModule(swift/cryptokit/aes_key_wrap.gen.go) = false, want true")
	}
}
