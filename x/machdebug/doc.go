//go:build darwin

// Package machdebug attaches to a Mach task and controls it: reading and
// writing its memory and registers, setting breakpoints and watchpoints, and
// restoring everything it changed on detach.
//
// It is a debugger, not a bypass. It knows nothing about what it is attached
// to — no code-signing, no entitlements, no policy, no knowledge of any
// particular target binary. Consumers own their own preconditions.
//
// Attaching to an ordinary process requires only that the target be signed
// with com.apple.security.get-task-allow, the standard debugger path: no root
// and no SIP change. Attaching to a platform binary additionally requires root
// and "csrutil enable --without debug"; that requirement belongs to the
// consumer, which must check for it at startup.
//
// # Suspension
//
// A [Process] does not suspend the target on [Attach]. Threads stop only when
// they hit a breakpoint or watchpoint. [Process.Wait] returns an [Event] for
// one such stop, and the thread that reported it stays suspended until that
// Event is released — by the next call to Wait, or by [Process.Detach].
// Other threads keep running throughout. A caller that holds an Event is
// holding exactly one thread, and holding it forever wedges only that thread.
//
// # A dead debugger wedges the target
//
// A stopped thread is blocked in the kernel waiting for a reply on our
// exception port. If this process exits without detaching, every thread
// stopped at a breakpoint stays stopped, and every breakpoint still written
// into the target's text stops the next thread to reach it — forever. Always
// defer [Process.Detach]; Attach installs a SIGINT and SIGTERM handler that
// detaches for you, but nothing can save a target from a SIGKILL.
//
// # arm64e
//
// Targets may be arm64e. Register writes go through a read-modify-write of the
// whole thread state so the pointer-authentication bits in Flags survive; see
// [Thread.SetRegs]. Setting PC to an address that did not come out of the same
// [Regs] is not supported — that needs the signed-pointer convention, and
// getting it subtly wrong faults the target on resume.
//
// # Scope
//
// arm64 only. Rosetta and x86_64 targets are out of scope, as are
// symbolication beyond what debug/macho gives for free, DWARF, and any notion
// of what the target process is.
package machdebug
