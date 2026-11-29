//go:build darwin

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// OptionsFromRepo reads cow.* settings from git config (local and global)
// along with GIT_COW=0 from the environment.
//
// Supported git config keys:
//   - cow.root: worktree root directory (supports ~ and {repo})
//   - cow.base: template checkout path (supports ~ and {repo})
//   - cow.share: extra hidden directories to share (multi-valued)
//   - cow.warmInterval: duration (e.g. "0", "30m", "1h", "never")
func OptionsFromRepo(repoDir string) (Options, error) {
	opts := Options{
		WarmInterval: time.Hour,
		DisableClone: os.Getenv("GIT_COW") == "0",
	}
	topLevel, err := gitTopLevel(repoDir)
	if err != nil {
		return opts, err
	}
	repoName := filepath.Base(topLevel)

	if root := gitConfigGet(topLevel, "cow.root"); root != "" {
		opts.Root = expandConfigPath(root, repoName)
	}
	if base := gitConfigGet(topLevel, "cow.base"); base != "" {
		opts.TemplatePath = expandConfigPath(base, repoName)
	}
	if shares := gitConfigGetAll(topLevel, "cow.share"); len(shares) > 0 {
		opts.Share = shares
	}
	if interval := gitConfigGet(topLevel, "cow.warmInterval"); interval != "" {
		d, err := parseWarmInterval(interval)
		if err != nil {
			return opts, fmt.Errorf("cow.warmInterval %q: %w", interval, err)
		}
		opts.WarmInterval = d
	}
	return opts, nil
}

func parseWarmInterval(s string) (time.Duration, error) {
	s = strings.TrimSpace(strings.ToLower(s))
	switch s {
	case "never", "off", "false":
		return -1, nil
	case "0", "always":
		return 0, nil
	default:
		d, err := time.ParseDuration(s)
		if err != nil {
			return 0, err
		}
		if d < 0 {
			return -1, nil
		}
		return d, nil
	}
}

func expandConfigPath(raw, repoName string) string {
	p := strings.ReplaceAll(strings.TrimSpace(raw), "{repo}", repoName)
	if p == "~" || strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			if p == "~" {
				p = home
			} else {
				p = filepath.Join(home, p[2:])
			}
		}
	}
	return filepath.Clean(p)
}

func gitConfigGet(dir, key string) string {
	cmd := exec.Command("git", "-C", dir, "config", "--get", key)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func gitConfigGetAll(dir, key string) []string {
	cmd := exec.Command("git", "-C", dir, "config", "--get-all", key)
	out, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
			return nil
		}
		return nil
	}
	var vals []string
	for line := range strings.SplitSeq(strings.TrimSpace(string(out)), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			vals = append(vals, line)
		}
	}
	return vals
}
