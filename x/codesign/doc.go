// Package codesign signs macOS Mach-O binaries using the system codesign tool.
//
// It provides two entry points:
//
//   - [EnsureSigned] ad-hoc signs the current executable with a set of
//     entitlements and re-execs it once, so a binary built without signing can
//     still acquire entitlements it needs at runtime (notably
//     com.apple.security.virtualization).
//   - [SignBinary] signs an arbitrary binary on disk, either ad-hoc or with a
//     named signing identity, with optional identifier, entitlements, and
//     force-replace flags.
//
// [EnsureSigned] is idempotent and re-exec-guarded: if the executable already
// carries every required entitlement, or the guard environment variable is set
// (indicating a prior re-exec), it is a no-op. Call it once at startup:
//
//	err := codesign.EnsureSigned(codesign.Options{
//		Entitlements: entitlementsPlist, // plist bytes (e.g. go:embed)
//		RequireKeys:  []string{"com.apple.security.virtualization"},
//		GuardEnv:     "MYAPP_CODESIGN_DONE",
//	})
//
// To sign another binary on disk (for example, a guest agent before copying it
// into a VM image), call [SignBinary]:
//
//	err := codesign.SignBinary(path, codesign.SignOptions{
//		Identity:   identity, // "" or "-" for ad-hoc
//		Identifier: "com.example.agent",
//		Force:      true,
//	})
//
// For signing-identity discovery and signature verification, see
// github.com/tmc/macgo/codesign, which is a separate concern.
package codesign
