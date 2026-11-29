//go:build darwin

// Package spice provides SPICE agent integration helpers.
//
// It is intended to grow the current clipboard-focused support into a broader
// wrapper for SPICE agent capability negotiation, session lifecycle, and
// pasteboard state management for host-guest integration features.
//
// The package should focus on:
//
//	Console port configuration
//	Capability and session state wrappers
//	Clipboard-oriented integration helpers
//
// Higher-level packages may offer narrower convenience APIs built on top of
// this lower-level SPICE surface.
package spice
