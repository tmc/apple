//go:build darwin

package main

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
)

// CloneMethod describes how the staging overlay was created from the host workspace.
type CloneMethod string

const (
	CloneMethodAPFS CloneMethod = "apfs-clonefile"
	CloneMethodCopy CloneMethod = "copy-fallback"
)

// ChangeKind classifies a filesystem change between host workspace and staging overlay.
type ChangeKind string

const (
	ChangeAdded    ChangeKind = "added"
	ChangeModified ChangeKind = "modified"
	ChangeDeleted  ChangeKind = "deleted"
)

// FileChange describes a single file delta discovered in the staging overlay.
type FileChange struct {
	Path        string      `json:"path"`
	Kind        ChangeKind  `json:"kind"`
	ModeBefore  os.FileMode `json:"mode_before,omitempty"`
	ModeAfter   os.FileMode `json:"mode_after,omitempty"`
	SizeBefore  int64       `json:"size_before,omitempty"`
	SizeAfter   int64       `json:"size_after,omitempty"`
	Binary      bool        `json:"binary,omitempty"`
	UnifiedDiff string      `json:"unified_diff,omitempty"`
}

// DiffReport summarizes all changes between a host workspace and its staging overlay.
type DiffReport struct {
	Workspace     string        `json:"workspace"`
	StagingDir    string        `json:"staging_dir"`
	CloneMethod   CloneMethod   `json:"clone_method"`
	CloneDuration time.Duration `json:"clone_duration_ns"`
	Changes       []FileChange  `json:"changes"`
}

// Empty reports whether the staging overlay has no changes relative to the workspace.
func (r *DiffReport) Empty() bool {
	return len(r.Changes) == 0
}

// Counts returns the number of added, modified, and deleted files.
func (r *DiffReport) Counts() (added, modified, deleted int) {
	for _, c := range r.Changes {
		switch c.Kind {
		case ChangeAdded:
			added++
		case ChangeModified:
			modified++
		case ChangeDeleted:
			deleted++
		}
	}
	return added, modified, deleted
}

// Summary returns a concise one-line summary of the diff report.
func (r *DiffReport) Summary() string {
	added, modified, deleted := r.Counts()
	return fmt.Sprintf("%d added, %d modified, %d deleted (clone: %s in %s)",
		added, modified, deleted, r.CloneMethod, r.CloneDuration.Round(time.Microsecond))
}

// FormatUnified renders all changes as a human-reviewable unified diff.
func (r *DiffReport) FormatUnified() string {
	if len(r.Changes) == 0 {
		return "(no changes)\n"
	}
	var b strings.Builder
	for _, c := range r.Changes {
		if c.Binary {
			fmt.Fprintf(&b, "Binary file %s (%s: %d -> %d bytes)\n", c.Path, c.Kind, c.SizeBefore, c.SizeAfter)
			continue
		}
		if c.UnifiedDiff != "" {
			b.WriteString(c.UnifiedDiff)
			if !strings.HasSuffix(c.UnifiedDiff, "\n") {
				b.WriteByte('\n')
			}
		} else {
			fmt.Fprintf(&b, "%s %s\n", c.Kind, c.Path)
		}
	}
	return b.String()
}

// Overlay manages a copy-on-write (APFS clonefile) or copied staging directory
// for a host workspace. The microVM only ever mounts StagingDir.
type Overlay struct {
	Workspace     string
	StagingDir    string
	stageRoot     string
	CloneMethod   CloneMethod
	CloneDuration time.Duration
}

var (
	clonefileOnce sync.Once
	clonefileFn   func(src, dst *byte, flags uint32) int32
	clonefileErr  error
)

func loadClonefile() error {
	clonefileOnce.Do(func() {
		lib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_LAZY)
		if err != nil {
			clonefileErr = fmt.Errorf("dlopen libSystem: %w", err)
			return
		}
		purego.RegisterLibFunc(&clonefileFn, lib, "clonefile")
	})
	return clonefileErr
}

// apfsClonefile invokes Darwin's clonefile(2) syscall via purego (zero cgo).
// dst must not already exist.
func apfsClonefile(src, dst string) error {
	if err := loadClonefile(); err != nil {
		return err
	}
	srcBytes, err := syscall.BytePtrFromString(src)
	if err != nil {
		return fmt.Errorf("clonefile src: %w", err)
	}
	dstBytes, err := syscall.BytePtrFromString(dst)
	if err != nil {
		return fmt.Errorf("clonefile dst: %w", err)
	}
	rc := clonefileFn(srcBytes, dstBytes, 0)
	if rc != 0 {
		return fmt.Errorf("clonefile(%q, %q): returned %d", src, dst, rc)
	}
	return nil
}

// NewOverlay creates an isolated staging copy of workspace.
// If stageParent is empty, it prefers os.TempDir(), or when stageParent is
// on the same APFS volume as workspace, APFS clonefile succeeds in O(1) CoW time.
func NewOverlay(workspace, stageParent string) (*Overlay, error) {
	absWorkspace, err := filepath.Abs(workspace)
	if err != nil {
		return nil, fmt.Errorf("resolve workspace: %w", err)
	}
	info, err := os.Stat(absWorkspace)
	if err != nil {
		return nil, fmt.Errorf("stat workspace: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("workspace is not a directory: %s", absWorkspace)
	}

	parent := stageParent
	if parent == "" {
		parent = os.TempDir()
	}
	stageRoot, err := os.MkdirTemp(parent, "agent-microvm-stage-*")
	if err != nil {
		return nil, fmt.Errorf("create staging parent: %w", err)
	}
	stagingDir := filepath.Join(stageRoot, "workspace")

	start := time.Now()
	method := CloneMethodAPFS
	if err := apfsClonefile(absWorkspace, stagingDir); err != nil {
		// Fallback to recursive copy (e.g., cross-volume EXDEV or non-APFS filesystem).
		method = CloneMethodCopy
		if copyErr := copyDir(absWorkspace, stagingDir); copyErr != nil {
			_ = os.RemoveAll(stageRoot)
			return nil, fmt.Errorf("stage workspace (clonefile: %v; copy: %w)", err, copyErr)
		}
	}
	dur := time.Since(start)

	return &Overlay{
		Workspace:     absWorkspace,
		StagingDir:    stagingDir,
		stageRoot:     stageRoot,
		CloneMethod:   method,
		CloneDuration: dur,
	}, nil
}

// Close deletes the staging directory. It never modifies Workspace.
func (o *Overlay) Close() error {
	if o == nil || o.stageRoot == "" {
		return nil
	}
	err := os.RemoveAll(o.stageRoot)
	o.stageRoot = ""
	return err
}

// Diff computes a structured diff between the host workspace and staging overlay.
func (o *Overlay) Diff() (*DiffReport, error) {
	hostFiles, err := scanTree(o.Workspace)
	if err != nil {
		return nil, fmt.Errorf("scan workspace: %w", err)
	}
	stageFiles, err := scanTree(o.StagingDir)
	if err != nil {
		return nil, fmt.Errorf("scan staging: %w", err)
	}

	pathSet := make(map[string]struct{}, len(hostFiles)+len(stageFiles))
	for p := range hostFiles {
		pathSet[p] = struct{}{}
	}
	for p := range stageFiles {
		pathSet[p] = struct{}{}
	}
	paths := make([]string, 0, len(pathSet))
	for p := range pathSet {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	report := &DiffReport{
		Workspace:     o.Workspace,
		StagingDir:    o.StagingDir,
		CloneMethod:   o.CloneMethod,
		CloneDuration: o.CloneDuration,
	}

	for _, rel := range paths {
		before, inHost := hostFiles[rel]
		after, inStage := stageFiles[rel]

		switch {
		case !inHost && inStage:
			data, err := readEntryBytes(filepath.Join(o.StagingDir, filepath.FromSlash(rel)), after)
			if err != nil {
				return nil, err
			}
			bin := isBinary(data)
			ch := FileChange{
				Path:      rel,
				Kind:      ChangeAdded,
				ModeAfter: after.mode,
				SizeAfter: int64(len(data)),
				Binary:    bin,
			}
			if !bin {
				ch.UnifiedDiff = unifiedDiff("/dev/null", "b/"+rel, nil, splitLines(string(data)))
			}
			report.Changes = append(report.Changes, ch)

		case inHost && !inStage:
			data, err := readEntryBytes(filepath.Join(o.Workspace, filepath.FromSlash(rel)), before)
			if err != nil {
				return nil, err
			}
			bin := isBinary(data)
			ch := FileChange{
				Path:       rel,
				Kind:       ChangeDeleted,
				ModeBefore: before.mode,
				SizeBefore: int64(len(data)),
				Binary:     bin,
			}
			if !bin {
				ch.UnifiedDiff = unifiedDiff("a/"+rel, "/dev/null", splitLines(string(data)), nil)
			}
			report.Changes = append(report.Changes, ch)

		case inHost && inStage:
			beforeData, err := readEntryBytes(filepath.Join(o.Workspace, filepath.FromSlash(rel)), before)
			if err != nil {
				return nil, err
			}
			afterData, err := readEntryBytes(filepath.Join(o.StagingDir, filepath.FromSlash(rel)), after)
			if err != nil {
				return nil, err
			}
			if before.mode == after.mode && bytes.Equal(beforeData, afterData) {
				continue
			}
			bin := isBinary(beforeData) || isBinary(afterData)
			ch := FileChange{
				Path:       rel,
				Kind:       ChangeModified,
				ModeBefore: before.mode,
				ModeAfter:  after.mode,
				SizeBefore: int64(len(beforeData)),
				SizeAfter:  int64(len(afterData)),
				Binary:     bin,
			}
			if !bin {
				ch.UnifiedDiff = unifiedDiff("a/"+rel, "b/"+rel, splitLines(string(beforeData)), splitLines(string(afterData)))
			}
			report.Changes = append(report.Changes, ch)
		}
	}

	return report, nil
}

// Apply writes the reviewed changes from StagingDir into Workspace.
// Callers should gate this behind an explicit --apply flag.
func (o *Overlay) Apply(report *DiffReport) error {
	if report == nil || len(report.Changes) == 0 {
		return nil
	}
	for _, ch := range report.Changes {
		relOS := filepath.FromSlash(ch.Path)
		hostPath := filepath.Join(o.Workspace, relOS)
		stagePath := filepath.Join(o.StagingDir, relOS)

		switch ch.Kind {
		case ChangeAdded, ChangeModified:
			if err := os.MkdirAll(filepath.Dir(hostPath), 0o755); err != nil {
				return fmt.Errorf("apply %s: mkdir: %w", ch.Path, err)
			}
			info, err := os.Lstat(stagePath)
			if err != nil {
				return fmt.Errorf("apply %s: stat staged: %w", ch.Path, err)
			}
			if info.Mode()&os.ModeSymlink != 0 {
				target, err := os.Readlink(stagePath)
				if err != nil {
					return fmt.Errorf("apply %s: readlink: %w", ch.Path, err)
				}
				_ = os.Remove(hostPath)
				if err := os.Symlink(target, hostPath); err != nil {
					return fmt.Errorf("apply %s: symlink: %w", ch.Path, err)
				}
				continue
			}
			if err := atomicCopyFile(stagePath, hostPath, info.Mode().Perm()); err != nil {
				return fmt.Errorf("apply %s: %w", ch.Path, err)
			}

		case ChangeDeleted:
			if err := os.Remove(hostPath); err != nil && !os.IsNotExist(err) {
				return fmt.Errorf("apply delete %s: %w", ch.Path, err)
			}
			pruneEmptyParents(filepath.Dir(hostPath), o.Workspace)
		}
	}
	return nil
}

type fileEntry struct {
	mode      os.FileMode
	isSymlink bool
}

func scanTree(root string) (map[string]fileEntry, error) {
	entries := make(map[string]fileEntry)
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == root {
			return nil
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		entries[filepath.ToSlash(rel)] = fileEntry{
			mode:      info.Mode(),
			isSymlink: info.Mode()&os.ModeSymlink != 0,
		}
		return nil
	})
	return entries, err
}

func readEntryBytes(fullPath string, ent fileEntry) ([]byte, error) {
	if ent.isSymlink {
		target, err := os.Readlink(fullPath)
		if err != nil {
			return nil, fmt.Errorf("readlink %s: %w", fullPath, err)
		}
		return []byte("symlink -> " + target + "\n"), nil
	}
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", fullPath, err)
	}
	return data, nil
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(target, info.Mode().Perm())
		}
		if info.Mode()&os.ModeSymlink != 0 {
			linkTarget, err := os.Readlink(p)
			if err != nil {
				return err
			}
			return os.Symlink(linkTarget, target)
		}
		return copyFile(p, target, info.Mode().Perm())
	})
}

func copyFile(src, dst string, perm os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func atomicCopyFile(src, dst string, perm os.FileMode) error {
	dir := filepath.Dir(dst)
	tmp, err := os.CreateTemp(dir, ".agent-microvm-apply-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	in, err := os.Open(src)
	if err != nil {
		tmp.Close()
		return err
	}
	_, copyErr := io.Copy(tmp, in)
	in.Close()
	if copyErr != nil {
		tmp.Close()
		return copyErr
	}
	if err := tmp.Chmod(perm); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, dst); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func pruneEmptyParents(dir, stopAt string) {
	for dir != stopAt && strings.HasPrefix(dir, stopAt+string(os.PathSeparator)) {
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) > 0 {
			return
		}
		_ = os.Remove(dir)
		dir = filepath.Dir(dir)
	}
}

func isBinary(data []byte) bool {
	limit := len(data)
	if limit > 8192 {
		limit = 8192
	}
	return bytes.IndexByte(data[:limit], 0) >= 0
}

func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	s = strings.TrimSuffix(s, "\n")
	return strings.Split(s, "\n")
}

// unifiedDiff produces a standard unified diff between oldLines and newLines.
func unifiedDiff(oldName, newName string, oldLines, newLines []string) string {
	type diffOp struct {
		kind byte // ' ', '-', '+'
		line string
	}

	// Compute LCS table for clean, deterministic unified diffs.
	n, m := len(oldLines), len(newLines)
	// Guard against huge files by falling back to a summary header.
	if n*m > 4_000_000 {
		return fmt.Sprintf("--- %s\n+++ %s\n@@ -1,%d +1,%d @@\n (diff truncated: %d -> %d lines)\n",
			oldName, newName, n, m, n, m)
	}

	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if oldLines[i] == newLines[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else if lcs[i+1][j] >= lcs[i][j+1] {
				lcs[i][j] = lcs[i+1][j]
			} else {
				lcs[i][j] = lcs[i][j+1]
			}
		}
	}

	var ops []diffOp
	i, j := 0, 0
	for i < n && j < m {
		if oldLines[i] == newLines[j] {
			ops = append(ops, diffOp{' ', oldLines[i]})
			i++
			j++
		} else if lcs[i+1][j] >= lcs[i][j+1] {
			ops = append(ops, diffOp{'-', oldLines[i]})
			i++
		} else {
			ops = append(ops, diffOp{'+', newLines[j]})
			j++
		}
	}
	for ; i < n; i++ {
		ops = append(ops, diffOp{'-', oldLines[i]})
	}
	for ; j < m; j++ {
		ops = append(ops, diffOp{'+', newLines[j]})
	}

	var b strings.Builder
	fmt.Fprintf(&b, "--- %s\n+++ %s\n", oldName, newName)
	fmt.Fprintf(&b, "@@ -%d,%d +%d,%d @@\n", lineStart(n), n, lineStart(m), m)
	for _, op := range ops {
		b.WriteByte(op.kind)
		b.WriteString(op.line)
		b.WriteByte('\n')
	}
	return b.String()
}

func lineStart(count int) int {
	if count == 0 {
		return 0
	}
	return 1
}

// keep unsafe referenced if needed by future extensions; unused check guard.
var _ = unsafe.Sizeof(0)
