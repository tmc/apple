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
	if !strings.Contains(out, "cloned=true") || !strings.Contains(out, "CoW isolation verified") || !strings.Contains(out, "APFS extents before write") {
		t.Fatalf("unexpected demo output:\n%s", out)
	}
}

func TestSharedExtentBytesMeasurement(t *testing.T) {
	repo := initTestRepo(t)
	// Write a 2 MB artifact so APFS allocates real physical extents (not inline small files).
	big := bytes.Repeat([]byte("EXTENT!!"), 256<<10) // 2 MB
	if err := os.WriteFile(filepath.Join(repo, "target", "big.bin"), big, 0o644); err != nil {
		t.Fatal(err)
	}

	wt := filepath.Join(t.TempDir(), "worktrees", "ext-test")
	res, err := Add(repo, wt, "feat/ext", "", Options{WarmInterval: 0})
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	defer Remove(repo, wt, false, true, Options{})

	before, err := MeasureSharedFiles(res.TemplatePath, wt)
	if err != nil {
		t.Fatalf("MeasureSharedFiles(before): %v", err)
	}
	if before.Percent() < 90 {
		t.Fatalf("before write shared = %.1f%% (%d / %d), want >= 90%%", before.Percent(), before.SharedBytes, before.LogicalBytes)
	}

	// Overwrite the first 1 MB in place; roughly half should remain shared.
	f, err := os.OpenFile(filepath.Join(wt, "target", "big.bin"), os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteAt(bytes.Repeat([]byte("CHANGED!"), 128<<10), 0); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	after, err := MeasureSharedFiles(res.TemplatePath, wt)
	if err != nil {
		t.Fatalf("MeasureSharedFiles(after): %v", err)
	}
	if after.SharedBytes >= before.SharedBytes {
		t.Fatalf("expected shared bytes to drop after 1 MB write: before=%d after=%d", before.SharedBytes, after.SharedBytes)
	}
	if after.Percent() < 30 || after.Percent() > 75 {
		t.Fatalf("after 50%% overwrite shared = %.1f%% (%d / %d), want between 30%% and 75%%", after.Percent(), after.SharedBytes, after.LogicalBytes)
	}
}

func TestOptionsFromRepo(t *testing.T) {
	repo := initTestRepo(t)
	if err := runGit(repo, "config", "cow.root", "/tmp/wt-root/{repo}"); err != nil {
		t.Fatal(err)
	}
	if err := runGit(repo, "config", "cow.base", "/tmp/tpl/{repo}"); err != nil {
		t.Fatal(err)
	}
	if err := runGit(repo, "config", "--add", "cow.share", ".venv"); err != nil {
		t.Fatal(err)
	}
	if err := runGit(repo, "config", "--add", "cow.share", ".cache"); err != nil {
		t.Fatal(err)
	}
	if err := runGit(repo, "config", "cow.warmInterval", "30m"); err != nil {
		t.Fatal(err)
	}

	opts, err := OptionsFromRepo(repo)
	if err != nil {
		t.Fatalf("OptionsFromRepo: %v", err)
	}
	if opts.Root != "/tmp/wt-root/myrepo" {
		t.Errorf("Root = %q, want /tmp/wt-root/myrepo", opts.Root)
	}
	if opts.TemplatePath != "/tmp/tpl/myrepo" {
		t.Errorf("TemplatePath = %q, want /tmp/tpl/myrepo", opts.TemplatePath)
	}
	if len(opts.Share) != 2 || opts.Share[0] != ".venv" || opts.Share[1] != ".cache" {
		t.Errorf("Share = %v, want [.venv .cache]", opts.Share)
	}
	if opts.WarmInterval.Minutes() != 30 {
		t.Errorf("WarmInterval = %v, want 30m", opts.WarmInterval)
	}
}

func TestCleanupMergedAndBackupRef(t *testing.T) {
	repo := initTestRepo(t)
	baseBranch, err := runGitOutput(repo, "symbolic-ref", "--short", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	base := strings.TrimSpace(baseBranch)

	wtRoot := filepath.Join(t.TempDir(), "worktrees")
	mergedWT := filepath.Join(wtRoot, "feat-merged")
	unmergedWT := filepath.Join(wtRoot, "feat-unmerged")

	if _, err := Add(repo, mergedWT, "feat/merged", "", Options{WarmInterval: 0}); err != nil {
		t.Fatal(err)
	}
	if _, err := Add(repo, unmergedWT, "feat/unmerged", "", Options{WarmInterval: -1}); err != nil {
		t.Fatal(err)
	}
	defer Remove(repo, unmergedWT, false, true, Options{})

	// Add an unmerged commit in feat/unmerged.
	if err := os.WriteFile(filepath.Join(unmergedWT, "wip.txt"), []byte("wip\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := runGit(unmergedWT, "add", "wip.txt"); err != nil {
		t.Fatal(err)
	}
	if err := runGit(unmergedWT, "commit", "-q", "-m", "wip"); err != nil {
		t.Fatal(err)
	}

	plan, err := PlanCleanup(repo, CleanupOptions{BaseBranch: base})
	if err != nil {
		t.Fatalf("PlanCleanup: %v", err)
	}
	var gotMerged, gotUnmerged CleanupAction
	for _, it := range plan.Items {
		switch it.Branch {
		case "feat/merged":
			gotMerged = it.Action
		case "feat/unmerged":
			gotUnmerged = it.Action
		}
	}
	if gotMerged != CleanupRemove {
		t.Fatalf("feat/merged action = %q, want remove", gotMerged)
	}
	if gotUnmerged != CleanupKeep {
		t.Fatalf("feat/unmerged action = %q, want keep", gotUnmerged)
	}

	done, err := ExecuteCleanup(repo, plan, CleanupOptions{BaseBranch: base})
	if err != nil {
		t.Fatalf("ExecuteCleanup: %v", err)
	}
	var backupRef string
	for _, it := range done {
		if it.Branch == "feat/merged" {
			backupRef = it.BackupRef
		}
	}
	if !strings.HasPrefix(backupRef, "refs/git-cow/deleted/") {
		t.Fatalf("expected backup ref under refs/git-cow/deleted/, got %q", backupRef)
	}
	if err := runGit(repo, "rev-parse", "--verify", backupRef); err != nil {
		t.Fatalf("backup ref %s not found in git: %v", backupRef, err)
	}
	if _, err := os.Stat(mergedWT); !os.IsNotExist(err) {
		t.Fatalf("expected merged worktree %s to be removed", mergedWT)
	}
}
