//go:build darwin

// Package snapshot provides VM state snapshot helpers, including both the
// public Virtualization save/restore APIs and the private save-with-options
// selector for compressed or encrypted state files.
package snapshot
