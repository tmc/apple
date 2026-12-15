//go:build darwin

// Package eventtap provides an idiomatic wrapper around CoreGraphics
// CGEventTap with OS-thread-locked CFRunLoop management and automatic
// re-enabling on kCGEventTapDisabledByTimeout.
package eventtap
