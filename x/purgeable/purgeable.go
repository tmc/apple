//go:build darwin

package purgeable

import (
	"errors"
	"fmt"
	"os"
	"sync"

	"github.com/tmc/apple/kernel"
	"github.com/tmc/apple/x/mach"
)

// Mach VM allocation and purgeable control constants from <mach/vm_statistics.h>
// and <mach/vm_purgable.h>.
const (
	vmFlagsAnywhere int32 = 0x00000001
	vmFlagsPurgable int32 = 0x00000002

	vmPurgableSetState kernel.Vm_purgable_t = 0
	vmPurgableGetState kernel.Vm_purgable_t = 1

	vmPurgableStateMask int32 = 0x3

	vmPurgableOrderingShift    = 5
	vmPurgableOrderingObsolete = 1 << vmPurgableOrderingShift

	vmPurgableBehaviorShift = 6
	vmPurgableBehaviorFIFO  = 0 << vmPurgableBehaviorShift
	vmPurgableBehaviorLIFO  = 1 << vmPurgableBehaviorShift

	vmVolatileGroupShift = 8
	vmVolatileGroupMax   = 7

	vmPurgableNoAgingShift = 16
	vmPurgableNoAging      = 1 << vmPurgableNoAgingShift
)

// State represents the kernel purgeability state of a [Slab].
type State uint8

const (
	// NonVolatile indicates the slab is pinned and cannot be purged by the kernel.
	NonVolatile State = 0
	// Volatile indicates the slab may be discarded by the kernel under memory pressure.
	Volatile State = 1
	// Empty indicates the slab is volatile and its backing pages have been discarded.
	Empty State = 2
	// Deny indicates the underlying VM object is not purgeable.
	Deny State = 3
)

// String returns the human-readable name of s.
func (s State) String() string {
	switch s {
	case NonVolatile:
		return "nonvolatile"
	case Volatile:
		return "volatile"
	case Empty:
		return "empty"
	case Deny:
		return "deny"
	default:
		return fmt.Sprintf("State(%d)", s)
	}
}

// Behavior controls eviction ordering within a volatile priority group.
type Behavior uint8

const (
	// FIFO evicts objects marked volatile earlier before objects marked later.
	// Use FIFO for backward-cached data that has already been used.
	FIFO Behavior = 0
	// LIFO evicts objects marked volatile later before objects marked earlier.
	// Use LIFO for forward-cached data expected to be needed soon.
	LIFO Behavior = 1
)

// String returns the human-readable name of b.
func (b Behavior) String() string {
	switch b {
	case FIFO:
		return "fifo"
	case LIFO:
		return "lifo"
	default:
		return fmt.Sprintf("Behavior(%d)", b)
	}
}

var (
	// ErrPurged is returned by [Slab.Pin] when the kernel discarded the slab's
	// physical pages while it was volatile. The slab has been transitioned back
	// to [NonVolatile] and its backing memory is zero-filled and ready to be
	// repopulated.
	ErrPurged = errors.New("purgeable: slab was purged by kernel")

	// ErrClosed is returned when operating on a [Slab] after [Slab.Close].
	ErrClosed = errors.New("purgeable: slab is closed")
)

// Options configures a purgeable [Slab]. The zero value selects [FIFO]
// eviction in volatile group 0 with normal ordering and aging enabled.
type Options struct {
	// Behavior sets the default eviction order when marking the slab volatile.
	Behavior Behavior
	// Group selects the volatile priority group (0 through 7). Lower-numbered
	// groups are purged before higher-numbered groups under memory pressure.
	Group int
	// Obsolete places the slab in the kernel's obsolete queue when marked
	// volatile, causing it to be purged before all normal volatile groups.
	Obsolete bool
	// NoAging disables kernel volatile-queue aging when marked volatile.
	NoAging bool
}

func (o Options) validate() error {
	if o.Behavior != FIFO && o.Behavior != LIFO {
		return fmt.Errorf("purgeable: invalid behavior %d", o.Behavior)
	}
	if o.Group < 0 || o.Group > vmVolatileGroupMax {
		return fmt.Errorf("purgeable: volatile group %d out of range [0,%d]", o.Group, vmVolatileGroupMax)
	}
	return nil
}

// Slab is a page-aligned Mach VM region allocated with VM_FLAGS_PURGABLE.
// A Slab starts in the [NonVolatile] state and must be released with
// [Slab.Close] when no longer needed.
type Slab struct {
	mu        sync.Mutex
	addr      uintptr
	data      []byte
	size      int
	allocSize int
	opts      Options
	closed    bool
}

// Alloc allocates a purgeable Mach VM region of at least size bytes.
// The underlying allocation is rounded up to the system page size.
// The returned [Slab] starts in the [NonVolatile] state.
func Alloc(size int, opts Options) (*Slab, error) {
	if size <= 0 {
		return nil, fmt.Errorf("purgeable: size must be positive, got %d", size)
	}
	if err := opts.validate(); err != nil {
		return nil, err
	}
	allocSize, err := pageAlign(size)
	if err != nil {
		return nil, err
	}

	var addr kernel.Mach_vm_address_t
	kr := kernel.Mach_vm_allocate(
		kernel.Mach_task_self(),
		&addr,
		kernel.Mach_vm_size_t(allocSize),
		vmFlagsAnywhere|vmFlagsPurgable,
	)
	if kr != kernel.KERN_SUCCESS {
		return nil, fmt.Errorf("purgeable: mach_vm_allocate(%d): kern_return %d", allocSize, kr)
	}
	if addr == 0 {
		return nil, fmt.Errorf("purgeable: mach_vm_allocate(%d): nil address", allocSize)
	}

	return &Slab{
		addr:      uintptr(addr),
		data:      mach.Bytes(uintptr(addr), uintptr(size)),
		size:      size,
		allocSize: allocSize,
		opts:      opts,
	}, nil
}

// Bytes returns a byte slice covering the requested length of the slab.
// It returns nil if the slab has been closed.
//
// Callers must only read or write the returned slice while the slab is
// [NonVolatile] and before [Slab.Close] is called.
func (s *Slab) Bytes() []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	return s.data
}

// Addr returns the page-aligned base address of the Mach VM mapping, or 0 if
// the slab is closed.
func (s *Slab) Addr() uintptr {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return 0
	}
	return s.addr
}

// Len returns the requested size of the slab in bytes.
func (s *Slab) Len() int {
	return s.size
}

// AllocSize returns the page-aligned Mach VM allocation size in bytes.
func (s *Slab) AllocSize() int {
	return s.allocSize
}

// MarkVolatile transitions the slab to [Volatile] with the given eviction
// behavior and the slab's configured group, obsolete, and aging options.
// While volatile, the kernel may discard the slab's physical pages at any time
// under memory pressure.
func (s *Slab) MarkVolatile(behavior Behavior) error {
	if behavior != FIFO && behavior != LIFO {
		return fmt.Errorf("purgeable: invalid behavior %d", behavior)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrClosed
	}

	state := int32(Volatile) | int32(s.opts.Group)<<vmVolatileGroupShift
	if behavior == LIFO {
		state |= vmPurgableBehaviorLIFO
	} else {
		state |= vmPurgableBehaviorFIFO
	}
	if s.opts.Obsolete {
		state |= vmPurgableOrderingObsolete
	}
	if s.opts.NoAging {
		state |= vmPurgableNoAging
	}

	kr := kernel.Mach_vm_purgable_control(
		kernel.Mach_task_self(),
		kernel.Mach_vm_address_t(s.addr),
		vmPurgableSetState,
		&state,
	)
	if kr != kernel.KERN_SUCCESS {
		return fmt.Errorf("purgeable: mark volatile: kern_return %d", kr)
	}
	return nil
}

// MarkNonVolatile transitions the slab back to [NonVolatile].
// If the kernel discarded the slab's pages while it was volatile (its previous
// state was [Empty]), purged is true and the slab's contents have been zeroed.
func (s *Slab) MarkNonVolatile() (purged bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return false, ErrClosed
	}

	state := int32(NonVolatile)
	kr := kernel.Mach_vm_purgable_control(
		kernel.Mach_task_self(),
		kernel.Mach_vm_address_t(s.addr),
		vmPurgableSetState,
		&state,
	)
	if kr != kernel.KERN_SUCCESS {
		return false, fmt.Errorf("purgeable: mark nonvolatile: kern_return %d", kr)
	}
	prev := State(state & vmPurgableStateMask)
	return prev == Empty, nil
}

// Pin transitions the slab to [NonVolatile] and returns [ErrPurged] if the
// kernel had discarded its contents while volatile. Even when [ErrPurged] is
// returned, the slab is now [NonVolatile] and ready to be repopulated.
func (s *Slab) Pin() error {
	purged, err := s.MarkNonVolatile()
	if err != nil {
		return err
	}
	if purged {
		return ErrPurged
	}
	return nil
}

// MarkEmpty transitions the slab to [Empty], immediately discarding its
// physical pages. A subsequent [Slab.MarkNonVolatile] call will report
// purged == true and [Slab.Pin] will return [ErrPurged].
func (s *Slab) MarkEmpty() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrClosed
	}

	state := int32(Empty)
	kr := kernel.Mach_vm_purgable_control(
		kernel.Mach_task_self(),
		kernel.Mach_vm_address_t(s.addr),
		vmPurgableSetState,
		&state,
	)
	if kr != kernel.KERN_SUCCESS {
		return fmt.Errorf("purgeable: mark empty: kern_return %d", kr)
	}
	return nil
}

// State queries the kernel for the slab's current purgeability state.
func (s *Slab) State() (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return 0, ErrClosed
	}

	var state int32
	kr := kernel.Mach_vm_purgable_control(
		kernel.Mach_task_self(),
		kernel.Mach_vm_address_t(s.addr),
		vmPurgableGetState,
		&state,
	)
	if kr != kernel.KERN_SUCCESS {
		return 0, fmt.Errorf("purgeable: get state: kern_return %d", kr)
	}
	return State(state & vmPurgableStateMask), nil
}

// Close deallocates the underlying Mach VM region. Calling Close more than once
// is a no-op and returns nil.
func (s *Slab) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	addr := s.addr
	allocSize := s.allocSize
	s.closed = true
	s.addr = 0
	s.data = nil

	kr := kernel.Mach_vm_deallocate(
		kernel.Mach_task_self(),
		kernel.Mach_vm_address_t(addr),
		kernel.Mach_vm_size_t(allocSize),
	)
	if kr != kernel.KERN_SUCCESS {
		return fmt.Errorf("purgeable: mach_vm_deallocate: kern_return %d", kr)
	}
	return nil
}

func pageAlign(size int) (int, error) {
	page := os.Getpagesize()
	if page <= 0 {
		page = 16384
	}
	rem := size % page
	if rem == 0 {
		return size, nil
	}
	add := page - rem
	if size > int(^uint(0)>>1)-add {
		return 0, fmt.Errorf("purgeable: size %d overflows page alignment", size)
	}
	return size + add, nil
}
