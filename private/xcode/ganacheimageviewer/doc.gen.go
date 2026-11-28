// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

// Package ganacheimageviewer provides Go bindings for the ganacheimageviewer framework.
//
// # Key Types
//
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController]
//   - [GanacheImageViewerGanacheImageViewerControlBarView]
//   - [GanacheImageViewerGanacheImageViewerExportView]
//   - [GanacheImageViewerGanacheImageViewerTitleBarView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramView]
//   - [GanacheImageViewerGanacheImageViewerIssuesViewController]
//   - [GanacheImageViewerGanacheImageViewerInfoViewController]
//   - [GanacheImageViewerGanacheImageUpdateTask]
//   - [GanacheImageViewerGanacheImageViewerExportViewController]
//   - [GanacheImageViewerGanacheImageViewerNotSoVisualEffectView]
package ganacheimageviewer

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ebitengine/purego"
)

// defaultFrameworkPaths lists the paths recorded when the ganacheimageviewer
// package was generated. They are inside /Applications/Xcode.app;
// frameworkLoadPaths also tries them inside other Xcode installations.
var defaultFrameworkPaths = []string{
	"/Applications/Xcode.app/Contents/PlugIns/GPUDebugger.ideplugin/Contents/Frameworks/GanacheImageViewer.framework/Versions/A/GanacheImageViewer",
}

// frameworkHandle is the handle to the loaded framework.
var frameworkHandle uintptr

func init() {
	for _, path := range frameworkLoadPaths() {
		h, err := purego.Dlopen(path, purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err == nil {
			frameworkHandle = h
			return
		}
	}
	// Loading is best-effort: the warning is silent by default because a missing
	// framework is harmless unless one of its symbols is actually called. Set
	// APPLE_FRAMEWORK_LOAD_DEBUG to surface load failures while diagnosing.
	if os.Getenv("APPLE_FRAMEWORK_LOAD_DEBUG") != "" {
		fmt.Fprintf(os.Stderr, "warning: ganacheimageviewer: failed to load framework from any known path\n")
	}
}

// frameworkLoadPaths returns the paths to try when loading the framework, in
// order: the entries of APPLE_GANACHEIMAGEVIEWER_FRAMEWORK_PATH, the Xcode named by
// DEVELOPER_DIR or else by xcode-select, /Applications/Xcode.app, and
// /Applications/Xcode-beta.app.
func frameworkLoadPaths() []string {
	var paths []string
	for _, path := range filepath.SplitList(os.Getenv("APPLE_GANACHEIMAGEVIEWER_FRAMEWORK_PATH")) {
		paths = appendFrameworkLoadPath(paths, path)
	}
	developerDir := strings.TrimSpace(os.Getenv("DEVELOPER_DIR"))
	if developerDir == "" {
		developerDir = findActiveDeveloperDir()
	}
	if contents, ok := xcodeContentsDir(developerDir); ok {
		paths = appendXcodePaths(paths, contents)
	}
	paths = appendXcodePaths(paths, "/Applications/Xcode.app/Contents")
	return appendXcodePaths(paths, "/Applications/Xcode-beta.app/Contents")
}

// appendXcodePaths appends defaultFrameworkPaths with their Xcode Contents
// directory replaced by contents, skipping paths already present.
func appendXcodePaths(paths []string, contents string) []string {
	const prefix = "/Applications/Xcode.app/Contents/"
	for _, path := range defaultFrameworkPaths {
		if rest, ok := strings.CutPrefix(path, prefix); ok {
			path = filepath.Join(contents, rest)
		}
		if !slices.Contains(paths, path) {
			paths = append(paths, path)
		}
	}
	return paths
}

// xcodeContentsDir returns the Contents directory of the Xcode whose developer
// directory is dir. It reports false unless dir has the form
// <name>.app/Contents/Developer, which excludes the Command Line Tools.
func xcodeContentsDir(dir string) (string, bool) {
	if dir == "" {
		return "", false
	}
	dir = filepath.Clean(dir)
	contents := filepath.Dir(dir)
	if filepath.Base(dir) != "Developer" || filepath.Base(contents) != "Contents" || !strings.HasSuffix(filepath.Dir(contents), ".app") {
		return "", false
	}
	return contents, true
}

// appendFrameworkLoadPath appends the load paths named by one entry of
// APPLE_GANACHEIMAGEVIEWER_FRAMEWORK_PATH: a binary, a .framework bundle, or a directory
// containing the bundle.
func appendFrameworkLoadPath(paths []string, path string) []string {
	path = strings.TrimSpace(path)
	if path == "" {
		return paths
	}
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return append(paths, path)
	}
	name := filepath.Base(defaultFrameworkPaths[0])
	if !strings.HasSuffix(path, ".framework") {
		path = filepath.Join(path, name+".framework")
	}
	return append(paths,
		filepath.Join(path, "Versions", "A", name),
		filepath.Join(path, name),
	)
}

// findActiveDeveloperDir returns the developer directory xcode-select reports,
// or "" if it cannot be run.
var findActiveDeveloperDir = func() string {
	out, err := exec.Command("xcode-select", "--print-path").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
