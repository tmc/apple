// Copyright 2026 The tmc/apple Authors. All rights reserved.

package signaturegate

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// gitRepo creates a repository holding files and commits them.
func gitRepo(t *testing.T, files map[string][]byte) string {
	t.Helper()
	dir := t.TempDir()
	for name, data := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{
		{"init", "-q"},
		{"add", "."},
		{"-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "-q", "-m", "files"},
	} {
		if _, err := git(dir, args...); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestGitBlobs(t *testing.T) {
	dir := gitRepo(t, map[string][]byte{
		"a.go":     []byte("package a\n"),
		"empty.go": nil,
		"d/b.go":   []byte("package d\n\nno trailing newline"),
	})
	blobs, err := gitBlobs(dir, "HEAD", []string{"a.go", "missing.go", "empty.go", "d/b.go"})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"a.go":     "package a\n",
		"empty.go": "",
		"d/b.go":   "package d\n\nno trailing newline",
	}
	if len(blobs) != len(want) {
		t.Errorf("got %d blobs, want %d", len(blobs), len(want))
	}
	for name, w := range want {
		got, ok := blobs[name]
		if !ok {
			t.Errorf("%s: missing", name)
			continue
		}
		if string(got) != w {
			t.Errorf("%s = %q, want %q", name, got, w)
		}
	}
	if _, ok := blobs["missing.go"]; ok {
		t.Error("missing.go: present, want absent")
	}
}

// TestGitBlobsNonBlobDoesNotHang requests a tree followed by far more
// blob output than a pipe holds. gitBlobs must refuse the tree and stop
// git; reaping it without stopping it blocks forever, because git is
// still writing the blobs nobody reads.
func TestGitBlobsNonBlobDoesNotHang(t *testing.T) {
	big := bytes.Repeat([]byte("x"), 256<<10)
	dir := gitRepo(t, map[string][]byte{
		"d/a.go":  []byte("package d\n"),
		"big.bin": big,
	})
	names := []string{"d"}
	for range 64 {
		names = append(names, "big.bin")
	}

	done := make(chan error, 1)
	go func() {
		_, err := gitBlobs(dir, "HEAD", names)
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "not a blob") {
			t.Fatalf("gitBlobs = %v, want a not-a-blob error", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("gitBlobs did not return after refusing a tree")
	}
}
