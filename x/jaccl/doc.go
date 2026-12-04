// Package jaccl implements RDMA collective communication in Go.
//
// It uses the Apple RDMA bindings directly. It does not call libjaccl or use
// cgo. The initial implementation targets Apple Thunderbolt RDMA on darwin/
// arm64; unsupported platforms return ErrUnsupported.
//
// # Thread QoS on darwin/arm64
//
// On darwin/arm64, after the first collective on an OS thread, jaccl raises
// that OS thread's QoS class to UserInteractive and leaves it there so
// subsequent collectives avoid per-operation QoS syscalls and P-core demotion.
// Because pthread QoS is an OS-thread attribute, other goroutines later
// scheduled on that OS thread inherit UserInteractive QoS.
//
// Configure thread QoS per group with [Config.WireQoS] ([WireQoSSticky],
// [WireQoSPerOp], or [WireQoSNone]). Leaving [Config.WireQoS] at its zero value
// ([WireQoSDefault]) defers to the JACCL_WIRE_QOS environment variable
// ("sticky", "per_op", or "none") and defaults to [WireQoSSticky].
package jaccl
