//go:build darwin

// Package biometric provides experimental biometric device configuration
// helpers.
//
// It is intended to wrap private Touch ID and related biometric device
// configuration APIs for macOS guests. The first version should stay
// configuration-only and avoid promising runtime semantics that are not yet
// well understood.
package biometric
