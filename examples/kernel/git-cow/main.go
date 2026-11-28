//go:build darwin

// Command git-cow creates git worktrees backed by APFS copy-on-write clones
// using github.com/tmc/apple/x/apfs (zero-cgo clonefile(2) and F_LOG2PHYS_EXT).
//
// Like gabrielkoerich/git-cow, it maintains one hidden template checkout per
// repository (.git-cow/<repo>) and clones both tracked files and ignored build
// directories (target/, node_modules/, .next/, etc.) into each new worktree so
// gigabyte build trees start instantaneously with near-zero extra disk usage.
//
// Usage:
//
//	git-cow add [-f] [-b <branch>] [<path>] [<commit-ish>]
//	git-cow list [--shared]
//	git-cow warm <worktree>
//	git-cow remove [--warm] [-f] <worktree>
//	git-cow cleanup [-n] [-f] [<branch>]
//	git-cow demo
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "git-cow: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		printUsage(out)
		return nil
	}

	if args[0] == "demo" {
		return runDemo(out)
	}

	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	opts, err := OptionsFromRepo(cwd)
	if err != nil {
		return err
	}

	switch args[0] {
	case "add":
		fs := flag.NewFlagSet("add", flag.ContinueOnError)
		fs.SetOutput(out)
		branch := fs.String("b", "", "create and checkout a new branch")
		force := fs.Bool("f", false, "force worktree creation")
		root := fs.String("root", "", "worktree root when no path is given")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		opts.Force = *force
		if *root != "" {
			opts.Root = *root
		}
		rest := fs.Args()
		var wtPath, commitish string
		if len(rest) >= 1 {
			wtPath = rest[0]
		}
		if len(rest) >= 2 {
			commitish = rest[1]
		}
		res, err := Add(cwd, wtPath, *branch, commitish, opts)
		if err != nil {
			return err
		}
		mode := "apfs-clone"
		if !res.Cloned {
			mode = "plain (" + res.FallbackReason + ")"
		}
		fmt.Fprintf(out, "created %s [%s, %d entries, %s]\n", res.Path, mode, res.ClonedEntries, res.Elapsed.Round(time.Millisecond))
		return nil

	case "list", "ls":
		fs := flag.NewFlagSet("list", flag.ContinueOnError)
		fs.SetOutput(out)
		showShared := fs.Bool("shared", false, "measure physical APFS extent sharing vs template")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		topLevel, err := gitTopLevel(cwd)
		if err != nil {
			return err
		}
		repoName := filepath.Base(topLevel)
		wts, err := List(cwd, opts)
		if err != nil {
			return err
		}
		for _, wt := range wts {
			br := wt.Branch
			if br == "" {
				br = "(detached)"
			}
			short := wt.Head
			if len(short) > 7 {
				short = short[:7]
			}
			extra := ""
			if *showShared && !wt.Main {
				tpl := resolveTemplatePath(wt.Path, repoName, opts)
				if _, err := os.Stat(tpl); err == nil {
					if st, err := MeasureSharedFiles(tpl, wt.Path); err == nil && st.LogicalBytes > 0 {
						extra = fmt.Sprintf("  (%.1f%% shared: %s / %s)", st.Percent(), formatBytes(st.SharedBytes), formatBytes(st.LogicalBytes))
					}
				}
			}
			fmt.Fprintf(out, "%-50s %s [%s]%s\n", wt.Path, short, br, extra)
		}
		return nil

	case "warm":
		if len(args) < 2 {
			return fmt.Errorf("usage: git-cow warm <worktree>")
		}
		res, err := Warm(cwd, args[1], opts)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "warmed %s (%d shared dirs, %s)\n", res.TemplatePath, res.ClonedEntries, res.Elapsed.Round(time.Millisecond))
		return nil

	case "remove", "rm":
		fs := flag.NewFlagSet("remove", flag.ContinueOnError)
		fs.SetOutput(out)
		warm := fs.Bool("warm", false, "copy build outputs to template before removing")
		force := fs.Bool("f", false, "force removal with uncommitted changes")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if fs.NArg() != 1 {
			return fmt.Errorf("usage: git-cow remove [--warm] [-f] <worktree>")
		}
		if err := Remove(cwd, fs.Arg(0), *warm, *force, opts); err != nil {
			return err
		}
		fmt.Fprintf(out, "removed %s\n", fs.Arg(0))
		return nil

	case "cleanup":
		fs := flag.NewFlagSet("cleanup", flag.ContinueOnError)
		fs.SetOutput(out)
		dryRun := fs.Bool("n", false, "show cleanup plan without removing anything")
		force := fs.Bool("f", false, "remove merged worktrees even with uncommitted changes")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		copts := CleanupOptions{
			DryRun:       *dryRun,
			Force:        *force,
			WorktreeOpts: opts,
		}
		if fs.NArg() >= 1 {
			copts.BaseBranch = fs.Arg(0)
		}
		plan, err := PlanCleanup(cwd, copts)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "cleanup base: %s\n", plan.BaseBranch)
		items, err := ExecuteCleanup(cwd, plan, copts)
		if err != nil {
			return err
		}
		for _, it := range items {
			verb := string(it.Action)
			if *dryRun && it.Action == CleanupRemove {
				verb = "would-remove"
			}
			extra := ""
			if it.BackupRef != "" {
				extra = " backup=" + it.BackupRef
			}
			fmt.Fprintf(out, "  %-12s %-40s [%s] (%s)%s\n", verb, it.Path, it.Branch, it.Reason, extra)
		}
		return nil

	default:
		return fmt.Errorf("unknown subcommand %q (run 'git-cow --help')", args[0])
	}
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, `git-cow — APFS copy-on-write git worktrees powered by tmc/apple/x/apfs

Usage:
  git-cow add [-f] [-b <branch>] [<path>] [<commit-ish>]
  git-cow list [--shared]
  git-cow warm <worktree>
  git-cow remove [--warm] [-f] <worktree>
  git-cow cleanup [-n] [-f] [<branch>]
  git-cow demo`)
}

func formatBytes(b int64) string {
	switch {
	case b >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(b)/float64(1<<20))
	case b >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(b)/float64(1<<10))
	default:
		return fmt.Sprintf("%d B", b)
	}
}

// runDemo creates a temporary git repository with a 16 MB ignored build
// artifact, creates an APFS CoW worktree, measures exact physical APFS block
// sharing via apfs.Extents/SharedExtentBytes before and after a partial 4 MB
// in-place write, warms a new artifact back to the template, and cleans up.
func runDemo(out io.Writer) error {
	tmp, err := os.MkdirTemp("", "git-cow-demo-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	repo := filepath.Join(tmp, "repo")
	if err := os.MkdirAll(filepath.Join(repo, "target"), 0o755); err != nil {
		return err
	}
	if err := runGit(repo, "init", "-q"); err != nil {
		return err
	}
	_ = runGit(repo, "config", "user.email", "demo@example.com")
	_ = runGit(repo, "config", "user.name", "Demo")

	if err := os.WriteFile(filepath.Join(repo, ".gitignore"), []byte("target/\n"), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(repo, "main.go"), []byte("package main\n"), 0o644); err != nil {
		return err
	}
	if err := runGit(repo, "add", ".gitignore", "main.go"); err != nil {
		return err
	}
	if err := runGit(repo, "commit", "-q", "-m", "init"); err != nil {
		return err
	}

	// Simulate a 16 MB compiled build artifact inside ignored target/.
	blob := bytes.Repeat([]byte("APFS-COW"), 2<<20) // 16 MB
	artifact := filepath.Join(repo, "target", "build.bin")
	if err := os.WriteFile(artifact, blob, 0o644); err != nil {
		return err
	}

	wt := filepath.Join(tmp, "worktrees", "feat-login")
	res, err := Add(repo, wt, "feat/login", "", Options{WarmInterval: 0})
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "1. add feat/login: cloned=%v entries=%d elapsed=%s\n", res.Cloned, res.ClonedEntries, res.Elapsed.Round(time.Microsecond))

	before, err := MeasureSharedFiles(res.TemplatePath, wt)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "2. APFS extents before write: %.1f%% shared (%s / %s across %d files)\n",
		before.Percent(), formatBytes(before.SharedBytes), formatBytes(before.LogicalBytes), before.Files)

	// Overwrite the first 4 MB of the 16 MB cloned artifact in place to show
	// block-level APFS copy-on-write (~75% remains physically shared) while
	// leaving main and template untouched.
	wtArtifact := filepath.Join(wt, "target", "build.bin")
	f, err := os.OpenFile(wtArtifact, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	patch := bytes.Repeat([]byte("MODIFIED"), 512<<10) // 4 MB
	if _, err := f.WriteAt(patch, 0); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}

	after, err := MeasureSharedFiles(res.TemplatePath, wt)
	if err != nil {
		return err
	}
	origHead := make([]byte, 8)
	origFile, err := os.Open(artifact)
	if err != nil {
		return err
	}
	_, _ = origFile.Read(origHead)
	origFile.Close()
	if string(origHead) != "APFS-COW" {
		return fmt.Errorf("CoW isolation failed: main artifact prefix mutated to %q", origHead)
	}
	fmt.Fprintf(out, "3. CoW isolation verified after 4 MB in-place write: %.1f%% still shared (%s / %s), main untouched\n",
		after.Percent(), formatBytes(after.SharedBytes), formatBytes(after.LogicalBytes))

	// Write a fresh incremental artifact in the worktree and warm it back to template.
	if err := os.WriteFile(filepath.Join(wt, "target", "incremental.o"), []byte("obj-v2"), 0o644); err != nil {
		return err
	}
	wres, err := Warm(repo, wt, Options{})
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "4. warm template: %d shared dir(s) refreshed in %s\n", wres.ClonedEntries, wres.Elapsed.Round(time.Microsecond))

	if err := Remove(repo, wt, false, false, Options{}); err != nil {
		return err
	}
	fmt.Fprintf(out, "5. removed %s cleanly\n", wt)
	return nil
}
