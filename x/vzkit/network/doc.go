//go:build darwin

// Package network provides network configuration helpers for Apple
// Virtualization virtual machines.
//
// It covers the common network attachment modes used by vzkit's high-level VM
// builders and exposes lower-level attachment constructors for callers that
// need more control.
package network
