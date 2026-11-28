//go:build darwin

// Package exp contains experimental wrappers for private or unstable
// Virtualization.framework features.
//
// Packages under exp are expected to evolve quickly, may depend on private API
// behavior that changes across macOS releases, and should avoid commitments to
// long-term API stability until the underlying capability is better understood.
package exp
