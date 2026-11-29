//go:build darwin

package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/tmc/apple/x/apfs"
)

// defaultSharedHiddenDirs mirrors git-cow's default hidden build/cache folders
// cloned alongside non-hidden ignored directories (like target/ or node_modules/).
var defaultSharedHiddenDirs = []string{
	".next",
	".turbo",
	".nuxt",
	".svelte-kit",
	".parcel-cache",
	".gradle",
	".mypy_cache",
	".ruff_cache",
	".pytest_cache",
}

// Options configures git-cow operations.
type Options struct {
	// Root is where worktrees are placed when Add is given no explicit path.
	// Defaults to ~/.worktrees.
	Root string

	// TemplatePath overrides the per-repo template checkout location.
	// Defaults to <worktree-parent>/.git-cow/<repo>.
	TemplatePath string

	// Share lists additional hidden directories to CoW-clone between checkouts.
	Share []string

	// WarmInterval controls how often Add refreshes the template checkout from
	// the source checkout. Zero always refreshes; negative disables auto-warm.
	WarmInterval time.Duration

	// Force passes --force to git worktree add/remove.
	Force bool

	// DisableClone forces a plain git worktree add (same as GIT_COW=0).
	DisableClone bool
}

// AddResult reports how Add created the worktree.
type AddResult struct {
	Path           string
	Branch         string
	TemplatePath   string
	Cloned         bool
	ClonedEntries  int
	FallbackReason string
	Elapsed        time.Duration
}

// WarmResult reports how many entries were cloned into the template checkout.
type WarmResult struct {
	TemplatePath  string
	ClonedEntries int
	Elapsed       time.Duration
}

// Worktree describes a git worktree returned by List.
type Worktree struct {
	Path   string
	Head   string
	Branch string
	Bare   bool
	Main   bool
}

// Add creates a git worktree whose tracked and ignored build files are
// copy-on-write cloned via APFS clonefile(2) from a per-repo template checkout.
// If the volume does not support APFS cloning (apfs.ErrUnsupported) or
// DisableClone is set, it falls back cleanly to plain `git worktree add`.
func Add(repoDir, worktreePath, branch, commitish string, opts Options) (*AddResult, error) {
	start := time.Now()
	if os.Getenv("GIT_COW") == "0" {
		opts.DisableClone = true
	}

	topLevel, err := gitTopLevel(repoDir)
	if err != nil {
		return nil, err
	}
	repoName := filepath.Base(topLevel)

	if worktreePath == "" {
		if branch == "" && commitish == "" {
			return nil, errors.New("git-cow add: specify a worktree path, -b <branch>, or <commit-ish>")
		}
		root := opts.Root
		if root == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return nil, fmt.Errorf("git-cow add: home dir: %w", err)
			}
			root = filepath.Join(home, ".worktrees")
		}
		name := branch
		if name == "" {
			name = commitish
		}
		name = filepath.Base(strings.TrimSuffix(name, "/"))
		worktreePath = filepath.Join(root, repoName, name)
	}
	absWT, err := filepath.Abs(worktreePath)
	if err != nil {
		return nil, fmt.Errorf("git-cow add: abs path: %w", err)
	}

	if opts.DisableClone {
		if err := plainWorktreeAdd(topLevel, absWT, branch, commitish, opts.Force); err != nil {
			return nil, err
		}
		return &AddResult{
			Path:           absWT,
			Branch:         branch,
			Cloned:         false,
			FallbackReason: "cloning disabled (GIT_COW=0)",
			Elapsed:        time.Since(start),
		}, nil
	}

	tplPath := resolveTemplatePath(absWT, repoName, opts)
	if err := os.MkdirAll(filepath.Dir(tplPath), 0o755); err != nil {
		return nil, fmt.Errorf("git-cow add: mkdir template parent: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(absWT), 0o755); err != nil {
		return nil, fmt.Errorf("git-cow add: mkdir worktree parent: %w", err)
	}

	unlock, err := acquireLock(tplPath + ".lock")
	if err != nil {
		return nil, err
	}
	defer unlock()

	// Ensure template checkout exists and is warm.
	if err := ensureTemplate(topLevel, tplPath, opts); err != nil {
		if errors.Is(err, apfs.ErrUnsupported) {
			if plainErr := plainWorktreeAdd(topLevel, absWT, branch, commitish, opts.Force); plainErr != nil {
				return nil, plainErr
			}
			return &AddResult{
				Path:           absWT,
				Branch:         branch,
				TemplatePath:   tplPath,
				Cloned:         false,
				FallbackReason: err.Error(),
				Elapsed:        time.Since(start),
			}, nil
		}
		return nil, err
	}

	// Create the worktree git metadata with --no-checkout so we can populate
	// it via instant APFS clonefile(2) from the template checkout.
	if err := gitWorktreeAddNoCheckout(topLevel, absWT, branch, commitish, opts.Force); err != nil {
		return nil, err
	}

	// Clone all entries (except .git) from template into the new worktree.
	n, err := cloneDirectoryEntries(tplPath, absWT, nil)
	if err != nil {
		// Clean up the half-created worktree on error.
		_ = runGit(topLevel, "worktree", "remove", "--force", absWT)
		if errors.Is(err, apfs.ErrUnsupported) {
			if plainErr := plainWorktreeAdd(topLevel, absWT, branch, commitish, opts.Force); plainErr != nil {
				return nil, plainErr
			}
			return &AddResult{
				Path:           absWT,
				Branch:         branch,
				TemplatePath:   tplPath,
				Cloned:         false,
				FallbackReason: err.Error(),
				Elapsed:        time.Since(start),
			}, nil
		}
		return nil, fmt.Errorf("git-cow add: clone entries: %w", err)
	}

	// Align tracked files to the requested HEAD without disturbing ignored
	// build/cache directories (target/, node_modules/, .next/, etc.).
	if err := runGit(absWT, "reset", "--hard", "HEAD"); err != nil {
		return nil, fmt.Errorf("git-cow add: checkout tracked files: %w", err)
	}

	return &AddResult{
		Path:          absWT,
		Branch:        branch,
		TemplatePath:  tplPath,
		Cloned:        true,
		ClonedEntries: n,
		Elapsed:       time.Since(start),
	}, nil
}

// Warm refreshes the per-repo template checkout's shared ignored/build
// directories from srcWorktree using atomic APFS clonefile(2) swaps.
func Warm(repoDir, srcWorktree string, opts Options) (*WarmResult, error) {
	start := time.Now()
	topLevel, err := gitTopLevel(repoDir)
	if err != nil {
		return nil, err
	}
	repoName := filepath.Base(topLevel)

	absSrc, err := filepath.Abs(srcWorktree)
	if err != nil {
		return nil, fmt.Errorf("git-cow warm: abs path: %w", err)
	}
	tplPath := resolveTemplatePath(absSrc, repoName, opts)
	if err := os.MkdirAll(filepath.Dir(tplPath), 0o755); err != nil {
		return nil, fmt.Errorf("git-cow warm: mkdir template parent: %w", err)
	}

	unlock, err := acquireLock(tplPath + ".lock")
	if err != nil {
		return nil, err
	}
	defer unlock()

	if err := ensureTemplateWorktree(topLevel, tplPath); err != nil {
		return nil, err
	}
	n, err := warmIgnoredIntoTemplate(absSrc, tplPath, opts)
	if err != nil {
		return nil, err
	}
	_ = touchStamp(tplPath + ".warm")
	return &WarmResult{
		TemplatePath:  tplPath,
		ClonedEntries: n,
		Elapsed:       time.Since(start),
	}, nil
}

// List returns the repository's worktrees excluding the internal .git-cow
// template checkout.
func List(repoDir string, opts Options) ([]Worktree, error) {
	topLevel, err := gitTopLevel(repoDir)
	if err != nil {
		return nil, err
	}
	out, err := runGitOutput(topLevel, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}
	all := parseWorktreeList(out)
	var visible []Worktree
	for i, wt := range all {
		wt.Main = i == 0
		if isTemplateWorktree(wt.Path, opts.TemplatePath) {
			continue
		}
		visible = append(visible, wt)
	}
	return visible, nil
}

// Remove deletes a worktree, optionally warming its build outputs back to the
// template checkout first. It refuses to remove the main checkout or the
// internal template checkout.
func Remove(repoDir, worktreePath string, warm, force bool, opts Options) error {
	topLevel, err := gitTopLevel(repoDir)
	if err != nil {
		return err
	}
	absWT, err := filepath.Abs(worktreePath)
	if err != nil {
		return fmt.Errorf("git-cow remove: abs path: %w", err)
	}
	realTop, _ := filepath.EvalSymlinks(topLevel)
	realWT, _ := filepath.EvalSymlinks(absWT)
	if realWT == realTop || absWT == topLevel {
		return errors.New("git-cow remove: refusing to remove the main checkout")
	}
	if isTemplateWorktree(absWT, opts.TemplatePath) {
		return errors.New("git-cow remove: refusing to remove the internal template checkout")
	}

	if warm {
		if _, err := Warm(topLevel, absWT, opts); err != nil {
			return fmt.Errorf("git-cow remove --warm: %w", err)
		}
	}

	args := []string{"worktree", "remove"}
	if force {
		args = append(args, "--force")
	}
	args = append(args, absWT)
	return runGit(topLevel, args...)
}

func resolveTemplatePath(worktreePath, repoName string, opts Options) string {
	if opts.TemplatePath != "" {
		return opts.TemplatePath
	}
	return filepath.Join(filepath.Dir(worktreePath), ".git-cow", repoName)
}

func isTemplateWorktree(path, explicitTemplate string) bool {
	if explicitTemplate != "" {
		a, _ := filepath.EvalSymlinks(path)
		b, _ := filepath.EvalSymlinks(explicitTemplate)
		if (a != "" && a == b) || filepath.Clean(path) == filepath.Clean(explicitTemplate) {
			return true
		}
	}
	return filepath.Base(filepath.Dir(filepath.Clean(path))) == ".git-cow"
}

func ensureTemplate(topLevel, tplPath string, opts Options) error {
	created := false
	if _, err := os.Stat(filepath.Join(tplPath, ".git")); err != nil {
		if err := ensureTemplateWorktree(topLevel, tplPath); err != nil {
			return err
		}
		created = true
	}

	needsWarm := created
	if !needsWarm && opts.WarmInterval >= 0 {
		info, err := os.Stat(tplPath + ".warm")
		if err != nil || opts.WarmInterval == 0 || time.Since(info.ModTime()) >= opts.WarmInterval {
			needsWarm = true
		}
	}
	if needsWarm {
		if _, err := warmIgnoredIntoTemplate(topLevel, tplPath, opts); err != nil {
			return err
		}
		_ = touchStamp(tplPath + ".warm")
	}
	return nil
}

func ensureTemplateWorktree(topLevel, tplPath string) error {
	if _, err := os.Stat(filepath.Join(tplPath, ".git")); err == nil {
		return nil
	}
	return runGit(topLevel, "worktree", "add", "--detach", tplPath, "HEAD")
}

// warmIgnoredIntoTemplate CoW-clones top-level ignored build/cache entries
// from srcDir into tplPath using atomic temp-clone + rename swaps.
func warmIgnoredIntoTemplate(srcDir, tplPath string, opts Options) (int, error) {
	shared, err := discoverSharableEntries(srcDir, opts.Share)
	if err != nil {
		return 0, err
	}
	cloned := 0
	for _, name := range shared {
		src := filepath.Join(srcDir, name)
		dst := filepath.Join(tplPath, name)
		tmp := filepath.Join(tplPath, fmt.Sprintf(".git-cow-tmp-%s-%d", name, time.Now().UnixNano()))
		if err := apfs.CloneFile(src, tmp, apfs.WithNoFollow()); err != nil {
			_ = os.RemoveAll(tmp)
			return cloned, err
		}
		if err := os.RemoveAll(dst); err != nil {
			_ = os.RemoveAll(tmp)
			return cloned, fmt.Errorf("replace %s: %w", dst, err)
		}
		if err := os.Rename(tmp, dst); err != nil {
			_ = os.RemoveAll(tmp)
			return cloned, fmt.Errorf("rename %s -> %s: %w", tmp, dst, err)
		}
		cloned++
	}
	return cloned, nil
}

// discoverSharableEntries returns top-level ignored entries in srcDir that
// should be CoW-shared: any non-hidden ignored entry (e.g. target, node_modules,
// build, dist) plus allowlisted hidden build/cache dirs.
func discoverSharableEntries(srcDir string, extraHidden []string) ([]string, error) {
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return nil, err
	}
	allowedHidden := append(slices.Clone(defaultSharedHiddenDirs), extraHidden...)

	var candidates []string
	for _, e := range entries {
		name := e.Name()
		if name == ".git" || strings.HasPrefix(name, ".git-cow-tmp-") {
			continue
		}
		if strings.HasPrefix(name, ".") {
			if !slices.Contains(allowedHidden, name) {
				continue
			}
		}
		candidates = append(candidates, name)
	}
	if len(candidates) == 0 {
		return nil, nil
	}

	// Ask git check-ignore which of these top-level entries are ignored.
	cmd := exec.Command("git", append([]string{"-C", srcDir, "check-ignore", "--"}, candidates...)...)
	out, err := cmd.Output()
	if err != nil {
		// git check-ignore exits 1 when none of the paths are ignored.
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
			return nil, nil
		}
		return nil, fmt.Errorf("git check-ignore: %w", err)
	}

	var ignored []string
	for line := range strings.SplitSeq(strings.TrimSpace(string(out)), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			ignored = append(ignored, line)
		}
	}
	return ignored, nil
}

// cloneDirectoryEntries CoW-clones every entry in srcDir (except .git and any
// skipped names) into dstDir using apfs.CloneFile(..., apfs.WithNoFollow()).
func cloneDirectoryEntries(srcDir, dstDir string, skip []string) (int, error) {
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return 0, err
	}
	cloned := 0
	for _, e := range entries {
		name := e.Name()
		if name == ".git" || strings.HasPrefix(name, ".git-cow-tmp-") || slices.Contains(skip, name) {
			continue
		}
		src := filepath.Join(srcDir, name)
		dst := filepath.Join(dstDir, name)
		if err := apfs.CloneFile(src, dst, apfs.WithNoFollow()); err != nil {
			return cloned, err
		}
		cloned++
	}
	return cloned, nil
}

func gitWorktreeAddNoCheckout(repoDir, absWT, branch, commitish string, force bool) error {
	args := []string{"worktree", "add", "--no-checkout"}
	if force {
		args = append(args, "--force")
	}
	if branch != "" {
		args = append(args, "-b", branch)
	}
	args = append(args, absWT)
	if commitish != "" {
		args = append(args, commitish)
	}
	return runGit(repoDir, args...)
}

func plainWorktreeAdd(repoDir, absWT, branch, commitish string, force bool) error {
	args := []string{"worktree", "add"}
	if force {
		args = append(args, "--force")
	}
	if branch != "" {
		args = append(args, "-b", branch)
	}
	args = append(args, absWT)
	if commitish != "" {
		args = append(args, commitish)
	}
	return runGit(repoDir, args...)
}

func gitTopLevel(dir string) (string, error) {
	out, err := runGitOutput(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", fmt.Errorf("not inside a git repository: %w", err)
	}
	return strings.TrimSpace(out), nil
}

func runGit(dir string, args ...string) error {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return fmt.Errorf("git %s: %s", strings.Join(args, " "), msg)
		}
		return fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return nil
}

func runGitOutput(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), msg)
		}
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return stdout.String(), nil
}

func parseWorktreeList(porcelain string) []Worktree {
	var list []Worktree
	var cur *Worktree
	for line := range strings.SplitSeq(porcelain, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "worktree "):
			list = append(list, Worktree{Path: strings.TrimPrefix(line, "worktree ")})
			cur = &list[len(list)-1]
		case cur == nil:
		case strings.HasPrefix(line, "HEAD "):
			cur.Head = strings.TrimPrefix(line, "HEAD ")
		case strings.HasPrefix(line, "branch "):
			cur.Branch = strings.TrimPrefix(strings.TrimPrefix(line, "branch "), "refs/heads/")
		case line == "bare":
			cur.Bare = true
		}
	}
	return list
}

func acquireLock(lockPath string) (func(), error) {
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open lock %s: %w", lockPath, err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		f.Close()
		return nil, fmt.Errorf("flock %s: %w", lockPath, err)
	}
	return func() {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		_ = f.Close()
	}, nil
}

func touchStamp(path string) error {
	now := time.Now()
	if err := os.Chtimes(path, now, now); err == nil {
		return nil
	}
	return os.WriteFile(path, []byte(now.UTC().Format(time.RFC3339)+"\n"), 0o644)
}
