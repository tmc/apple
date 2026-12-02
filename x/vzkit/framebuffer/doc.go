//go:build darwin

// Package framebuffer provides framebuffer view and capture helpers.
//
// It is intended to wrap private framebuffer view and graphics
// scanout APIs so callers can capture images, inspect framebuffer geometry, and
// manage headless or off-screen presentation without relying on window server
// screenshots.
//
// The package should cover:
//
//	Framebuffer view wrappers
//	Screenshot helpers for headed and headless VMs
//	Scanout enumeration and reconfiguration
//
// This package is the low-level display primitive for higher-level packages
// such as vnc and remote automation tooling.
package framebuffer
