//go:build darwin

// Package daemon prevents macOS App Nap, timer coalescing, and idle system
// sleep for long-running background services, training jobs, and mesh workers.
//
// It wraps three macOS facilities using purego with zero cgo:
//
//   - Foundation NSProcessInfo activities ([BeginActivity], [Activity]) to opt
//     out of App Nap, timer coalescing, idle sleep, and automatic termination.
//   - IOKit power management assertions ([AcquireSleepAssertion], [Assertion])
//     via IOPMAssertionCreateWithName and IOPMAssertionRelease to register a
//     visible power assertion in pmset.
//   - ServiceManagement SMAppService status queries ([ServiceStatus],
//     [AgentStatus], [DaemonStatus]) to inspect LaunchAgent/LaunchDaemon
//     registration state.
//
// Most callers should use [AcquireLatencyCritical] to hold both an
// NSProcessInfo latency-critical activity and an IOKit sleep assertion under
// a single [Guard]:
//
//	g, err := daemon.AcquireLatencyCritical("lmserve inference loop")
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer g.Close()
//
//	fmt.Printf("assertion id=%d service=%s\n", g.AssertionID(), daemon.ServiceStatus())
package daemon
