// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

// Package gttimeline provides Go bindings for the gttimeline framework.
//
// # Key Types
//
//   - [GTTimelineDTGraphKitBridgeView]
//   - [GTTimelineTrack]
//   - [FlippedDocumentView]
//   - [GTTimelineSingleRunner]
//   - [GTTimelineView]
//   - [GTTimelinePalette]
//   - [GTTimelineStackedRuler]
//   - [ScrollWheelCapturedScrollView]
//   - [GTTimelineStackedGroupRunner]
//   - [GTTimelineOverlayedGroupRunner]
package gttimeline

import (
	"fmt"
	"os"

	"github.com/ebitengine/purego"
)

// frameworkPaths lists paths to try when loading the gttimeline library,
// in order. Frameworks whose symbols live in a known dylib resolve to that
// dylib alone; the rest try the framework bundle first and then a /usr/lib
// dylib fallback, which covers C-API frameworks that are not in the dyld
// shared cache as bundles.
var frameworkPaths = []string{
	"/Applications/Xcode.app/Contents/PlugIns/GPUDebugger.ideplugin/Contents/Frameworks/GTTimeline.framework/Versions/A/GTTimeline",
}

// frameworkHandle is the handle to the loaded framework.
var frameworkHandle uintptr

func init() {
	for _, path := range frameworkPaths {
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
		fmt.Fprintf(os.Stderr, "warning: gttimeline: failed to load framework from any known path\n")
	}
}
