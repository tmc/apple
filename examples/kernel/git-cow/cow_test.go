//go:build darwin

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func initTestRepo(t *testing.T) string {
	t.Helper()
	repo := filepath.Join(t.TempDir(), "myrepo")
	if err := os.MkdirAll(filepath.Join(repo, "target"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo, ".next"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := runGit(repo, "init", "-q"); err != nil {
		t.Fatal(err)
	}
	if err := runGit(repo, "config", "user.email", "test@example.com"); err != nil {
		t.Fatal(err)
	}
	if err := runGit(repo, "config", "user.name", "Test"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, ".gitignore"), []byte("target/\n.next/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "README.md"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := runGit(repo, "add", ".gitignore", "README.md"); err != nil {
		t.Fatal(err)
	}
	if err := runGit(repo, "commit", "-q", "-m", "initial"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "target", "app.o"), []byte("compiled-v1"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, ".next", "cache.bin"), []byte("next-v1"), 0o644); err != nil {
		t.Fatal(err)
	}
	return repo
}

func TestAddListWarmRemove(t *testing.T) {
	repo := initTestRepo(t)
	wtRoot := filepath.Join(t.TempDir(), "worktrees")
	wt1 := filepath.Join(wtRoot, "feat-a")

	res, err := Add(repo, wt1, "feat/a", "", Options{WarmInterval: 0})
	if err != nil {
		t.Fatalf("Add(feat/a): %v", err)
	}
	if !res.Cloned {
		t.Fatalf("expected APFS clone on Darwin temp dir, got fallback: %s", res.FallbackReason)
	}

	// Verify both tracked and ignored build artifacts were cloned into wt1.
	gotObj, err := os.ReadFile(filepath.Join(wt1, "target", "app.o"))
	if err != nil || string(gotObj) != "compiled-v1" {
		t.Fatalf("wt1 target/app.o = %q, err=%v; want compiled-v1", gotObj, err)
	}
	gotNext, err := os.ReadFile(filepath.Join(wt1, ".next", "cache.bin"))
	if err != nil || string(gotNext) != "next-v1" {
		t.Fatalf("wt1 .next/cache.bin = %q, err=%v; want next-v1", gotNext, err)
	}

	// Verify CoW isolation: mutating wt1's target/app.o does not mutate main or template.
	if err := os.WriteFile(filepath.Join(wt1, "target", "app.o"), []byte("compiled-v2"), 0o644); err != nil {
		t.Fatal(err)
	}
	if mainObj, _ := os.ReadFile(filepath.Join(repo, "target", "app.o")); string(mainObj) != "compiled-v1" {
		t.Fatalf("main target/app.o mutated to %q; want compiled-v1", mainObj)
	}
	if tplObj, _ := os.ReadFile(filepath.Join(res.TemplatePath, "target", "app.o")); string(tplObj) != "compiled-v1" {
		t.Fatalf("template target/app.o mutated to %q; want compiled-v1", tplObj)
	}

	// List must include main + wt1, and hide the .git-cow template checkout.
	wts, err := List(repo, Options{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(wts) != 2 {
		t.Fatalf("List returned %d worktrees (%+v), want 2", len(wts), wts)
	}
	for _, w := range wts {
		if strings.Contains(w.Path, ".git-cow") {
			t.Errorf("List leaked internal template checkout: %s", w.Path)
		}
	}

	// Warm wt1's updated target/app.o back to template, then create wt2 with
	// auto-warm disabled (-1) so wt2 inherits compiled-v2 from template.
	wres, err := Warm(repo, wt1, Options{})
	if err != nil {
		t.Fatalf("Warm: %v", err)
	}
	if wres.ClonedEntries < 2 {
		t.Fatalf("Warm cloned %d entries, want >= 2 (target + .next)", wres.ClonedEntries)
	}

	wt2 := filepath.Join(wtRoot, "feat-b")
	res2, err := Add(repo, wt2, "feat/b", "", Options{WarmInterval: -1})
	if err != nil {
		t.Fatalf("Add(feat/b): %v", err)
	}
	if !res2.Cloned {
		t.Fatalf("Add(feat/b) fell back: %s", res2.FallbackReason)
	}
	if got2, err := os.ReadFile(filepath.Join(wt2, "target", "app.o")); err != nil || string(got2) != "compiled-v2" {
		t.Fatalf("wt2 target/app.o = %q, err=%v; want compiled-v2 from warmed template", got2, err)
	}

	// Remove must refuse main and template checkouts.
	if err := Remove(repo, repo, false, false, Options{}); err == nil {
		t.Error("Remove(main) succeeded, want refusal")
	}
	if err := Remove(repo, res.TemplatePath, false, false, Options{}); err == nil {
		t.Error("Remove(template) succeeded, want refusal")
	}

	// Remove wt1 and wt2 cleanly.
	if err := Remove(repo, wt1, false, false, Options{}); err != nil {
		t.Fatalf("Remove(wt1): %v", err)
	}
	if err := Remove(repo, wt2, false, false, Options{}); err != nil {
		t.Fatalf("Remove(wt2): %v", err)
	}
}

func TestAddDisableCloneFallback(t *testing.T) {
	repo := initTestRepo(t)
	wt := filepath.Join(t.TempDir(), "plain-wt")

	res, err := Add(repo, wt, "feat/plain", "", Options{DisableClone: true})
	if err != nil {
		t.Fatalf("Add(DisableClone): %v", err)
	}
	if res.Cloned {
		t.Fatal("Cloned = true, want false when DisableClone is set")
	}
	if _, err := os.Stat(filepath.Join(wt, "README.md")); err != nil {
		t.Fatalf("expected tracked README.md in plain worktree: %v", err)
	}
	if _, err := os.Stat(filepath.Join(wt, "target", "app.o")); err == nil {
		t.Fatal("expected ignored target/app.o to be absent in plain worktree")
	}
}

func TestDemoMode(t *testing.T) {
	var buf bytes.Buffer
	if err := run([]string{"demo"}, &buf); err != nil {
		t.Fatalf("run(demo): %v\n%s", err, buf.String())
	}
	out := buf.String()
	if !strings.Contains(out, "cloned=true") || !strings.Contains(out, "CoW isolation verified") {
		t.Fatalf("unexpected demo output:\n%s", out)
	}
}
