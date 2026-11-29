//go:build darwin

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// CleanupAction is the planned action for a worktree during Cleanup.
type CleanupAction string

const (
	CleanupRemove CleanupAction = "remove"
	CleanupKeep   CleanupAction = "keep"
)

// CleanupOptions configures PlanCleanup and ExecuteCleanup.
type CleanupOptions struct {
	BaseBranch   string
	DryRun       bool
	Force        bool
	WorktreeOpts Options
}

// CleanupItem records the judgment and result for one worktree.
type CleanupItem struct {
	Path      string
	Branch    string
	Action    CleanupAction
	Reason    string
	BackupRef string
}

// CleanupPlan describes which worktrees and merged local branches are safe to remove.
type CleanupPlan struct {
	BaseBranch string
	Items      []CleanupItem
}

// PlanCleanup inspects all worktrees and determines which ones are safely
// merged into the base branch without making any modifications.
func PlanCleanup(repoDir string, opts CleanupOptions) (*CleanupPlan, error) {
	topLevel, err := gitTopLevel(repoDir)
	if err != nil {
		return nil, err
	}
	base := opts.BaseBranch
	if base == "" {
		base, err = resolveBaseBranch(topLevel)
		if err != nil {
			return nil, err
		}
	}

	cwd, _ := os.Getwd()
	realCWD, _ := filepath.EvalSymlinks(cwd)

	wts, err := List(topLevel, opts.WorktreeOpts)
	if err != nil {
		return nil, err
	}

	plan := &CleanupPlan{BaseBranch: base}
	for _, wt := range wts {
		item := CleanupItem{Path: wt.Path, Branch: wt.Branch, Action: CleanupKeep}
		if wt.Main {
			item.Reason = "main checkout"
			plan.Items = append(plan.Items, item)
			continue
		}
		realWT, _ := filepath.EvalSymlinks(wt.Path)
		if realCWD != "" && realWT != "" && (realCWD == realWT || strings.HasPrefix(realCWD, realWT+string(filepath.Separator))) {
			item.Reason = "current working directory"
			plan.Items = append(plan.Items, item)
			continue
		}
		if wt.Branch == "" {
			item.Reason = "detached HEAD"
			plan.Items = append(plan.Items, item)
			continue
		}
		if wt.Branch == base || "origin/"+wt.Branch == base {
			item.Reason = "base branch"
			plan.Items = append(plan.Items, item)
			continue
		}
		if _, err := os.Stat(wt.Path); err != nil {
			item.Reason = "missing directory"
			plan.Items = append(plan.Items, item)
			continue
		}
		if !isBranchMerged(topLevel, wt.Branch, base) {
			item.Reason = "unmerged"
			plan.Items = append(plan.Items, item)
			continue
		}
		if !opts.Force && isWorktreeDirty(wt.Path) {
			item.Reason = "uncommitted changes (use -f to force)"
			plan.Items = append(plan.Items, item)
			continue
		}

		item.Action = CleanupRemove
		item.Reason = "merged into " + base
		plan.Items = append(plan.Items, item)
	}
	return plan, nil
}

// ExecuteCleanup removes worktrees marked CleanupRemove in plan, saving each
// deleted branch under refs/git-cow/deleted/<timestamp>/branch/<name> first.
func ExecuteCleanup(repoDir string, plan *CleanupPlan, opts CleanupOptions) ([]CleanupItem, error) {
	topLevel, err := gitTopLevel(repoDir)
	if err != nil {
		return nil, err
	}
	stamp := time.Now().UTC().Format("20060102-150405")
	done := make([]CleanupItem, 0, len(plan.Items))

	for _, item := range plan.Items {
		if item.Action != CleanupRemove || opts.DryRun {
			done = append(done, item)
			continue
		}

		// Save a backup ref before deleting the branch so commits are never lost.
		if item.Branch != "" {
			sha, err := runGitOutput(topLevel, "rev-parse", "refs/heads/"+item.Branch)
			if err == nil {
				backupRef := fmt.Sprintf("refs/git-cow/deleted/%s/branch/%s", stamp, item.Branch)
				if err := runGit(topLevel, "update-ref", backupRef, strings.TrimSpace(sha)); err != nil {
					return done, fmt.Errorf("backup ref %s: %w", backupRef, err)
				}
				item.BackupRef = backupRef
			}
		}

		if err := Remove(topLevel, item.Path, false, opts.Force, opts.WorktreeOpts); err != nil {
			return done, err
		}
		if item.Branch != "" {
			if err := runGit(topLevel, "branch", "-D", item.Branch); err != nil {
				return done, fmt.Errorf("delete branch %s: %w", item.Branch, err)
			}
		}
		done = append(done, item)
	}
	return done, nil
}

func resolveBaseBranch(repoDir string) (string, error) {
	if ref, err := runGitOutput(repoDir, "symbolic-ref", "--short", "refs/remotes/origin/HEAD"); err == nil {
		if s := strings.TrimSpace(ref); s != "" {
			return s, nil
		}
	}
	for _, cand := range []string{"origin/main", "origin/master", "main", "master"} {
		if err := runGit(repoDir, "rev-parse", "--verify", "--quiet", cand); err == nil {
			return cand, nil
		}
	}
	return "", fmt.Errorf("cannot determine base branch; pass <branch> explicitly")
}

func isBranchMerged(repoDir, branch, base string) bool {
	return runGit(repoDir, "merge-base", "--is-ancestor", "refs/heads/"+branch, base) == nil
}

func isWorktreeDirty(wtPath string) bool {
	out, err := runGitOutput(wtPath, "status", "--porcelain")
	if err != nil {
		return true
	}
	return strings.TrimSpace(out) != ""
}
