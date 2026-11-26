//go:build darwin

package workgroup

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"
)

// ErrClosed is returned when an operation is attempted on a closed [Group].
var ErrClosed = errors.New("workgroup: group closed")

// osWorkgroupJoinToken matches struct os_workgroup_join_token_opaque_s
// from <os/workgroup_base.h> on LP64 Darwin (40 bytes).
type osWorkgroupJoinToken struct {
	sig    uint32
	opaque [36]byte
}

// Group wraps a macOS parallel os_workgroup_t. Threads that join the same
// Group signal to the kernel scheduler that they are collaborating on a
// latency-sensitive parallel workload.
//
// Group is safe for concurrent use by multiple goroutines. The zero value is
// not usable; create one with [New].
type Group struct {
	name string

	mu     sync.RWMutex
	handle uintptr
	closed bool
}

// JoinToken represents an OS thread's active membership in a [Group].
// Pass it to [Group.Leave] (or call [JoinToken.Leave]) on the same OS thread
// that called [Group.Join], in reverse order of nested joins.
type JoinToken struct {
	group  *Group
	handle uintptr
	raw    osWorkgroupJoinToken
	left   atomic.Bool
}

// New creates a new parallel os_workgroup with the given label.
// Call [Group.Close] when the group is no longer needed.
func New(name string) (*Group, error) {
	if err := loadSymbols(); err != nil {
		return nil, err
	}
	if fnWorkgroupParallelCreate == nil || fnWorkgroupJoin == nil || fnWorkgroupLeave == nil || fnOSRelease == nil {
		return nil, ErrUnsupported
	}

	var namePtr *byte
	var buf []byte
	if name != "" {
		buf = cstring(name)
		namePtr = &buf[0]
	}
	h := fnWorkgroupParallelCreate(namePtr, nil)
	runtime.KeepAlive(buf)
	if h == 0 {
		return nil, fmt.Errorf("workgroup: os_workgroup_parallel_create(%q) returned nil", name)
	}

	return &Group{
		name:   name,
		handle: h,
	}, nil
}

// Name returns the label passed to [New].
func (g *Group) Name() string {
	if g == nil {
		return ""
	}
	return g.name
}

// Join adds the calling OS thread to the workgroup and returns a [JoinToken]
// that must be released with [Group.Leave] or [JoinToken.Leave] on the same OS
// thread. Callers must hold [runtime.LockOSThread] across Join and Leave.
func (g *Group) Join() (*JoinToken, error) {
	if g == nil {
		return nil, ErrClosed
	}
	g.mu.RLock()
	defer g.mu.RUnlock()

	if g.closed || g.handle == 0 {
		return nil, ErrClosed
	}

	tok := &JoinToken{
		group:  g,
		handle: g.handle,
	}
	if rc := fnWorkgroupJoin(g.handle, unsafe.Pointer(&tok.raw)); rc != 0 {
		return nil, fmt.Errorf("workgroup: join %q: %w", g.name, syscall.Errno(rc))
	}
	if fnOSRetain != nil {
		fnOSRetain(g.handle)
	}
	return tok, nil
}

// Leave removes the calling OS thread from the workgroup using a token
// previously returned by [Group.Join]. Leave is idempotent for a given token.
func (g *Group) Leave(token *JoinToken) error {
	if token == nil {
		return errors.New("workgroup: nil join token")
	}
	if g != nil && token.group != g {
		return errors.New("workgroup: token belongs to a different group")
	}
	if !token.left.CompareAndSwap(false, true) {
		return nil
	}
	fnWorkgroupLeave(token.handle, unsafe.Pointer(&token.raw))
	runtime.KeepAlive(token)
	if fnOSRetain != nil && fnOSRelease != nil {
		fnOSRelease(token.handle)
	}
	return nil
}

// Leave removes the calling OS thread from the workgroup that issued t.
// Leave is idempotent.
func (t *JoinToken) Leave() error {
	if t == nil {
		return errors.New("workgroup: nil join token")
	}
	return t.group.Leave(t)
}

// MaxParallelThreads returns the system's recommended maximum number of
// parallel threads for this workgroup, or 0 if the group is closed or the
// query is unsupported.
func (g *Group) MaxParallelThreads() int {
	if g == nil || fnWorkgroupMaxParallelThreads == nil {
		return 0
	}
	g.mu.RLock()
	defer g.mu.RUnlock()
	if g.closed || g.handle == 0 {
		return 0
	}
	n := fnWorkgroupMaxParallelThreads(g.handle, nil)
	if n < 0 {
		return 0
	}
	return int(n)
}

// Cancel marks the workgroup as canceled. Already-joined threads may still
// call [Group.Leave], but subsequent [Group.Join] calls fail. Cancel is
// idempotent.
func (g *Group) Cancel() {
	if g == nil || fnWorkgroupCancel == nil {
		return
	}
	g.mu.RLock()
	defer g.mu.RUnlock()
	if g.closed || g.handle == 0 {
		return
	}
	fnWorkgroupCancel(g.handle)
}

// Canceled reports whether the workgroup has been canceled or closed.
func (g *Group) Canceled() bool {
	if g == nil {
		return true
	}
	g.mu.RLock()
	defer g.mu.RUnlock()
	if g.closed || g.handle == 0 {
		return true
	}
	if fnWorkgroupTestcancel == nil {
		return false
	}
	return fnWorkgroupTestcancel(g.handle)
}

// Close cancels and releases the underlying os_workgroup_t. Close is
// idempotent. Threads already joined via [Group.Join] may still safely call
// [Group.Leave] after Close.
func (g *Group) Close() error {
	if g == nil {
		return nil
	}
	g.mu.Lock()
	if g.closed {
		g.mu.Unlock()
		return nil
	}
	g.closed = true
	h := g.handle
	g.handle = 0
	g.mu.Unlock()

	if h != 0 {
		if fnWorkgroupCancel != nil {
			fnWorkgroupCancel(h)
		}
		if fnOSRelease != nil {
			fnOSRelease(h)
		}
	}
	return nil
}
