//go:build darwin

package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/tmc/apple/x/apfs"
)

// ShareStats summarizes physical APFS extent sharing between two directory trees.
type ShareStats struct {
	Files        int
	LogicalBytes int64
	SharedBytes  int64
}

// Percent returns the percentage of LogicalBytes backed by shared physical
// APFS extents (clamped to [0, 100]).
func (s ShareStats) Percent() float64 {
	if s.LogicalBytes <= 0 {
		return 0
	}
	pct := float64(s.SharedBytes) * 100.0 / float64(s.LogicalBytes)
	if pct > 100 {
		return 100
	}
	return pct
}

// MeasureSharedFiles compares regular files (excluding .git) present at the
// same relative path in dirA and dirB and sums their logical size and shared
// physical APFS extent bytes via apfs.Extents and apfs.SharedExtentBytes.
func MeasureSharedFiles(dirA, dirB string) (ShareStats, error) {
	var stats ShareStats
	err := filepath.WalkDir(dirB, func(pathB string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		rel, err := filepath.Rel(dirB, pathB)
		if err != nil || rel == "." {
			return nil
		}
		if d.Name() == ".git" || strings.HasPrefix(d.Name(), ".git-cow-tmp-") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		infoB, err := d.Info()
		if err != nil || infoB.Size() <= 0 {
			return nil
		}
		stats.Files++
		stats.LogicalBytes += infoB.Size()

		pathA := filepath.Join(dirA, rel)
		infoA, err := os.Lstat(pathA)
		if err != nil || !infoA.Mode().IsRegular() || infoA.Size() <= 0 {
			return nil
		}
		shared, err := sharedFileBytes(pathA, pathB)
		if err != nil {
			return nil
		}
		if shared > infoB.Size() {
			shared = infoB.Size()
		}
		stats.SharedBytes += shared
		return nil
	})
	if err != nil {
		return stats, fmt.Errorf("measure shared files: %w", err)
	}
	return stats, nil
}

func sharedFileBytes(pathA, pathB string) (int64, error) {
	fa, err := os.Open(pathA)
	if err != nil {
		return 0, err
	}
	defer fa.Close()
	ea, err := apfs.Extents(fa)
	if err != nil {
		return 0, err
	}

	fb, err := os.Open(pathB)
	if err != nil {
		return 0, err
	}
	defer fb.Close()
	eb, err := apfs.Extents(fb)
	if err != nil {
		return 0, err
	}

	return apfs.SharedExtentBytes(ea, eb), nil
}
