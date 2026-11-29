//go:build darwin

// Package workgroup provides zero-cgo bindings for macOS os_workgroup
// parallel workloads and pthread QoS class pinning on Apple Silicon.
//
// On Apple Silicon, macOS schedules threads onto performance (P) or efficiency
// (E) cores based on their requested [QoSClass] and [Group] membership.
// Because Go multiplexes goroutines onto OS threads, callers that use
// [SetThreadQoS] or [Group.Join] directly must pin the goroutine with
// [runtime.LockOSThread] and undo the change before calling
// [runtime.UnlockOSThread]. [RunPinned] handles locking, QoS set/restore,
// workgroup join/leave, and panic-safe cleanup automatically.
//
// The zero value of [Group] is not usable; create one with [New].
//
// Basic usage:
//
//	g, err := workgroup.New("decode")
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer g.Close()
//
//	err = workgroup.RunPinned(ctx, workgroup.UserInteractive, g, func(ctx context.Context) error {
//		// Runs on a locked OS thread at UserInteractive QoS in g.
//		return nil
//	})
package workgroup
