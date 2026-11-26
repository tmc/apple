//go:build darwin

package fswatch

import (
	"path"
	"path/filepath"
	"strings"
)

type ignoreRule struct {
	pattern  string
	negated  bool
	dirOnly  bool
	anchored bool
}

type ignoreMatcher struct {
	roots        []string
	ignoreDotGit bool
	rules        []ignoreRule
}

func newIgnoreMatcher(roots []string, patterns []string, ignoreDotGit bool) *ignoreMatcher {
	cleanRoots := make([]string, 0, len(roots))
	for _, r := range roots {
		cleanRoots = append(cleanRoots, filepath.ToSlash(filepath.Clean(r)))
	}
	rules := make([]ignoreRule, 0, len(patterns))
	for _, raw := range patterns {
		r, ok := parseIgnoreRule(raw)
		if ok {
			rules = append(rules, r)
		}
	}
	return &ignoreMatcher{
		roots:        cleanRoots,
		ignoreDotGit: ignoreDotGit,
		rules:        rules,
	}
}

func parseIgnoreRule(raw string) (ignoreRule, bool) {
	line := strings.TrimSpace(raw)
	if line == "" || strings.HasPrefix(line, "#") {
		return ignoreRule{}, false
	}

	var r ignoreRule
	if strings.HasPrefix(line, "!") {
		r.negated = true
		line = line[1:]
		if line == "" {
			return ignoreRule{}, false
		}
	}

	line = filepath.ToSlash(line)
	if strings.HasSuffix(line, "/") {
		r.dirOnly = true
		line = strings.TrimRight(line, "/")
		if line == "" {
			return ignoreRule{}, false
		}
	}

	if strings.HasPrefix(line, "/") {
		r.anchored = true
		line = strings.TrimLeft(line, "/")
	} else if strings.Contains(line, "/") {
		r.anchored = true
	}

	if line == "" {
		return ignoreRule{}, false
	}
	r.pattern = line
	return r, true
}

func (m *ignoreMatcher) shouldIgnore(absPath string) bool {
	if m == nil {
		return false
	}
	slashPath := filepath.ToSlash(filepath.Clean(absPath))
	rel := m.relativePath(slashPath)

	if m.ignoreDotGit && hasPathSegment(rel, ".git") {
		return true
	}
	if len(m.rules) == 0 || rel == "" {
		return false
	}

	ignored := false
	for _, r := range m.rules {
		if r.matches(rel) {
			ignored = !r.negated
		}
	}
	return ignored
}

func (m *ignoreMatcher) relativePath(slashPath string) string {
	for _, root := range m.roots {
		if slashPath == root {
			return ""
		}
		prefix := root
		if !strings.HasSuffix(prefix, "/") {
			prefix += "/"
		}
		if strings.HasPrefix(slashPath, prefix) {
			return strings.TrimPrefix(slashPath, prefix)
		}
	}
	return strings.TrimPrefix(slashPath, "/")
}

func hasPathSegment(rel, seg string) bool {
	if rel == "" {
		return false
	}
	for _, part := range strings.Split(rel, "/") {
		if part == seg {
			return true
		}
	}
	return false
}

func (r ignoreRule) matches(rel string) bool {
	if r.anchored {
		if matchGlob(r.pattern, rel) {
			return true
		}
		if r.dirOnly {
			// A directory rule like "/build/" matches "build" and any descendant "build/...".
			return matchAncestor(r.pattern, rel)
		}
		return false
	}

	// Unanchored rule: matches any path component (or descendant for dirOnly/prefix).
	if strings.Contains(r.pattern, "**") {
		if matchGlob(r.pattern, rel) {
			return true
		}
		if r.dirOnly {
			return matchAncestor(r.pattern, rel)
		}
		return false
	}

	parts := strings.Split(rel, "/")
	if r.dirOnly {
		for _, part := range parts {
			if matched, _ := path.Match(r.pattern, part); matched {
				return true
			}
		}
		return false
	}

	// Non-dirOnly unanchored rule matches basename or any ancestor directory name
	// so e.g. "node_modules" ignores "node_modules/pkg/index.js".
	for _, part := range parts {
		if matched, _ := path.Match(r.pattern, part); matched {
			return true
		}
	}
	return false
}

func matchAncestor(pattern, rel string) bool {
	parts := strings.Split(rel, "/")
	for i := 1; i <= len(parts); i++ {
		if matchGlob(pattern, strings.Join(parts[:i], "/")) {
			return true
		}
	}
	return false
}

// matchGlob matches a slash-separated path against a pattern that may contain
// "**" to match zero or more path segments, as well as path.Match wildcards.
func matchGlob(pattern, name string) bool {
	if !strings.Contains(pattern, "**") {
		matched, err := path.Match(pattern, name)
		return err == nil && matched
	}
	pSegs := strings.Split(pattern, "/")
	nSegs := strings.Split(name, "/")
	return matchSegments(pSegs, nSegs)
}

func matchSegments(pSegs, nSegs []string) bool {
	for len(pSegs) > 0 {
		if pSegs[0] == "**" {
			// Collapse consecutive "**" segments.
			for len(pSegs) > 1 && pSegs[1] == "**" {
				pSegs = pSegs[1:]
			}
			if len(pSegs) == 1 {
				return true
			}
			for i := 0; i <= len(nSegs); i++ {
				if matchSegments(pSegs[1:], nSegs[i:]) {
					return true
				}
			}
			return false
		}
		if len(nSegs) == 0 {
			return false
		}
		matched, err := path.Match(pSegs[0], nSegs[0])
		if err != nil || !matched {
			return false
		}
		pSegs = pSegs[1:]
		nSegs = nSegs[1:]
	}
	return len(nSegs) == 0
}
