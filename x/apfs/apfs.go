//go:build darwin

package apfs

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"github.com/ebitengine/purego"
)

// ErrUnsupported reports that the filesystem or kernel does not support
// the requested APFS operation (for example, clonefile(2) on a non-APFS
// volume or across mount points).
var ErrUnsupported = errors.New("apfs: operation not supported")

// Darwin clonefile(2) flags from <sys/clonefile.h>.
const (
	cloneNoFollow       uint32 = 0x0001 // CLONE_NOFOLLOW
	cloneNoOwnerCopy    uint32 = 0x0002 // CLONE_NOOWNERCOPY
	cloneACL            uint32 = 0x0004 // CLONE_ACL
	cloneNoFollowAny    uint32 = 0x0008 // CLONE_NOFOLLOW_ANY
	cloneResolveBeneath uint32 = 0x0010 // CLONE_RESOLVE_BENEATH
)

// Darwin fcntl(2) commands from <sys/fcntl.h>.
const (
	fReadAhead    uintptr = 45 // F_RDAHEAD
	fNoCache      uintptr = 48 // F_NOCACHE
	fFullFsync    uintptr = 51 // F_FULLFSYNC
	fLog2PhysExt  uintptr = 65 // F_LOG2PHYS_EXT
	fBarrierFsync uintptr = 85 // F_BARRIERFSYNC
	fPunchHole    uintptr = 99 // F_PUNCHHOLE
)

// Advice is a Darwin madvise(2) memory-usage hint from <sys/mman.h>.
type Advice int

const (
	Normal       Advice = 0 // MADV_NORMAL
	Random       Advice = 1 // MADV_RANDOM
	Sequential   Advice = 2 // MADV_SEQUENTIAL
	WillNeed     Advice = 3 // MADV_WILLNEED
	DontNeed     Advice = 4 // MADV_DONTNEED
	Free         Advice = 5 // MADV_FREE
	FreeReusable Advice = 7 // MADV_FREE_REUSABLE
	FreeReuse    Advice = 8 // MADV_FREE_REUSE
)

// String returns the Darwin MADV_* constant name for a.
func (a Advice) String() string {
	switch a {
	case Normal:
		return "MADV_NORMAL"
	case Random:
		return "MADV_RANDOM"
	case Sequential:
		return "MADV_SEQUENTIAL"
	case WillNeed:
		return "MADV_WILLNEED"
	case DontNeed:
		return "MADV_DONTNEED"
	case Free:
		return "MADV_FREE"
	case FreeReusable:
		return "MADV_FREE_REUSABLE"
	case FreeReuse:
		return "MADV_FREE_REUSE"
	default:
		return fmt.Sprintf("Advice(%d)", int(a))
	}
}

var (
	libOnce             sync.Once
	libErr              error
	symClonefile        uintptr
	symFcntl            uintptr
	symMadvise          uintptr
	symFSSnapshotList   uintptr
	symFSSnapshotCreate uintptr
	symFSSnapshotDelete uintptr
	libcErrno           func() *int32
)

func loadSymbols() error {
	libOnce.Do(func() {
		lib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			libErr = fmt.Errorf("apfs: dlopen libSystem.B.dylib: %w", err)
			return
		}
		if symClonefile, err = purego.Dlsym(lib, "clonefile"); err != nil {
			libErr = fmt.Errorf("apfs: dlsym clonefile: %w", err)
			return
		}
		// Prefer non-variadic __fcntl on darwin/arm64 so the third argument is
		// always passed in a register rather than via variadic stack slots.
		if sym, err := purego.Dlsym(lib, "__fcntl"); err == nil {
			symFcntl = sym
		} else if sym, err := purego.Dlsym(lib, "fcntl"); err == nil {
			symFcntl = sym
		} else {
			libErr = fmt.Errorf("apfs: dlsym fcntl: %w", err)
			return
		}
		if symMadvise, err = purego.Dlsym(lib, "madvise"); err != nil {
			libErr = fmt.Errorf("apfs: dlsym madvise: %w", err)
			return
		}
		if symFSSnapshotList, err = purego.Dlsym(lib, "fs_snapshot_list"); err != nil {
			libErr = fmt.Errorf("apfs: dlsym fs_snapshot_list: %w", err)
			return
		}
		if symFSSnapshotCreate, err = purego.Dlsym(lib, "fs_snapshot_create"); err != nil {
			libErr = fmt.Errorf("apfs: dlsym fs_snapshot_create: %w", err)
			return
		}
		if symFSSnapshotDelete, err = purego.Dlsym(lib, "fs_snapshot_delete"); err != nil {
			libErr = fmt.Errorf("apfs: dlsym fs_snapshot_delete: %w", err)
			return
		}
		symErrno, err := purego.Dlsym(lib, "__error")
		if err != nil {
			libErr = fmt.Errorf("apfs: dlsym __error: %w", err)
			return
		}
		purego.RegisterFunc(&libcErrno, symErrno)
	})
	return libErr
}

// callInt invokes a C function returning int (-1 on error) with errno captured
// on the same OS thread.
func callInt(sym uintptr, args ...uintptr) (int32, syscall.Errno) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	r1, _, _ := purego.SyscallN(sym, args...)
	ret := int32(r1)
	if ret == -1 {
		if p := libcErrno(); p != nil {
			return ret, syscall.Errno(*p)
		}
		return ret, syscall.EINVAL
	}
	return ret, 0
}

type cloneConfig struct {
	flags uint32
}

// CloneOption configures [CloneFile].
type CloneOption func(*cloneConfig)

// WithNoFollow sets CLONE_NOFOLLOW so that if src is a symbolic link, the link
// itself is cloned rather than its target.
func WithNoFollow() CloneOption {
	return func(c *cloneConfig) { c.flags |= cloneNoFollow }
}

// WithNoOwnerCopy sets CLONE_NOOWNERCOPY so that ownership information is not
// copied from src.
func WithNoOwnerCopy() CloneOption {
	return func(c *cloneConfig) { c.flags |= cloneNoOwnerCopy }
}

// WithACL sets CLONE_ACL to copy access control lists from src.
func WithACL() CloneOption {
	return func(c *cloneConfig) { c.flags |= cloneACL }
}

// WithNoFollowAny sets CLONE_NOFOLLOW_ANY to reject symbolic links anywhere in
// the source path.
func WithNoFollowAny() CloneOption {
	return func(c *cloneConfig) { c.flags |= cloneNoFollowAny }
}

// CloneFile creates a copy-on-write clone of src at dst using Darwin's
// clonefile(2) system call. dst must not already exist.
//
// When src is a directory, clonefile(2) natively clones the entire directory
// tree atomically with copy-on-write sharing for every file beneath it.
//
// If the filesystem does not support cloning or src and dst reside on
// different volumes, the returned error wraps [ErrUnsupported].
func CloneFile(src, dst string, opts ...CloneOption) error {
	if err := loadSymbols(); err != nil {
		return err
	}
	var cfg cloneConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	srcPtr, err := syscall.BytePtrFromString(src)
	if err != nil {
		return fmt.Errorf("apfs: clonefile src %q: %w", src, err)
	}
	dstPtr, err := syscall.BytePtrFromString(dst)
	if err != nil {
		return fmt.Errorf("apfs: clonefile dst %q: %w", dst, err)
	}

	ret, errno := callInt(
		symClonefile,
		uintptr(unsafe.Pointer(srcPtr)),
		uintptr(unsafe.Pointer(dstPtr)),
		uintptr(cfg.flags),
	)
	runtime.KeepAlive(srcPtr)
	runtime.KeepAlive(dstPtr)

	if ret != 0 {
		switch errno {
		case syscall.ENOTSUP, syscall.EXDEV, syscall.ENOSYS:
			return fmt.Errorf("apfs: clonefile %q -> %q: %w: %w", src, dst, ErrUnsupported, errno)
		default:
			return fmt.Errorf("apfs: clonefile %q -> %q: %w", src, dst, errno)
		}
	}
	return nil
}

// SetNoCache toggles Darwin's F_NOCACHE fcntl on fd. When enabled, reads and
// writes bypass the unified buffer cache, preventing large sequential scans
// from evicting working memory.
func SetNoCache(fd uintptr, enable bool) error {
	if err := loadSymbols(); err != nil {
		return err
	}
	var arg uintptr
	if enable {
		arg = 1
	}
	if ret, errno := callInt(symFcntl, fd, fNoCache, arg); ret == -1 {
		return fmt.Errorf("apfs: fcntl(F_NOCACHE): %w", errno)
	}
	return nil
}

// SetReadAhead toggles Darwin's F_RDAHEAD fcntl on fd. Disabling read-ahead
// avoids speculative prefetching during random or explicitly prefetched reads.
func SetReadAhead(fd uintptr, enable bool) error {
	if err := loadSymbols(); err != nil {
		return err
	}
	var arg uintptr
	if enable {
		arg = 1
	}
	if ret, errno := callInt(symFcntl, fd, fReadAhead, arg); ret == -1 {
		return fmt.Errorf("apfs: fcntl(F_RDAHEAD): %w", errno)
	}
	return nil
}

// FullSync flushes all buffered data for fd to permanent storage using
// Darwin's F_FULLFSYNC fcntl, issuing a drive flush barrier beyond fsync(2).
func FullSync(fd uintptr) error {
	if err := loadSymbols(); err != nil {
		return err
	}
	if ret, errno := callInt(symFcntl, fd, fFullFsync, 0); ret == -1 {
		return fmt.Errorf("apfs: fcntl(F_FULLFSYNC): %w", errno)
	}
	return nil
}

// BarrierSync flushes buffered data for f and issues an ordering barrier to
// the underlying storage device using Darwin's F_BARRIERFSYNC fcntl. It is
// lighter-weight than [FullSync] while still guaranteeing write ordering.
func BarrierSync(f *os.File) error {
	if f == nil {
		return errors.New("apfs: nil file")
	}
	if err := loadSymbols(); err != nil {
		return err
	}
	ret, errno := callInt(symFcntl, f.Fd(), fBarrierFsync, 0)
	runtime.KeepAlive(f)
	if ret == -1 {
		switch errno {
		case syscall.ENOTSUP, syscall.EOPNOTSUPP, syscall.ENOSYS:
			return fmt.Errorf("apfs: fcntl(F_BARRIERFSYNC): %w: %w", ErrUnsupported, errno)
		default:
			return fmt.Errorf("apfs: fcntl(F_BARRIERFSYNC): %w", errno)
		}
	}
	return nil
}

// fpunchhole matches Darwin's struct fpunchhole from <sys/fcntl.h> (24 bytes).
type fpunchhole struct {
	flags    uint32
	reserved uint32
	offset   int64
	length   int64
}

// PunchHole deallocates the byte range [offset, offset+length) within f using
// Darwin's F_PUNCHHOLE fcntl, turning it into a sparse hole without changing
// the file's logical size. On APFS, offset and length are typically aligned to
// the filesystem block size.
//
// If the filesystem does not support hole punching, the returned error wraps
// [ErrUnsupported].
func PunchHole(f *os.File, offset, length int64) error {
	if f == nil {
		return errors.New("apfs: nil file")
	}
	if offset < 0 || length < 0 {
		return fmt.Errorf("apfs: punch hole invalid range [%d, +%d): %w", offset, length, syscall.EINVAL)
	}
	if length == 0 {
		return nil
	}
	if err := loadSymbols(); err != nil {
		return err
	}
	fp := fpunchhole{
		offset: offset,
		length: length,
	}
	ret, errno := callInt(symFcntl, f.Fd(), fPunchHole, uintptr(unsafe.Pointer(&fp)))
	runtime.KeepAlive(&fp)
	runtime.KeepAlive(f)
	if ret == -1 {
		switch errno {
		case syscall.ENOTSUP, syscall.EOPNOTSUPP, syscall.ENOSYS:
			return fmt.Errorf("apfs: fcntl(F_PUNCHHOLE): %w: %w", ErrUnsupported, errno)
		default:
			return fmt.Errorf("apfs: fcntl(F_PUNCHHOLE): %w", errno)
		}
	}
	return nil
}

// Madvise advises the Darwin VM system about expected access patterns for b
// using madvise(2). Passing an empty slice is a no-op. Note that XNU restricts
// [FreeReusable] and [FreeReuse] to writable anonymous mappings; use [DontNeed]
// to release clean pages from read-only file-backed mappings.
func Madvise(b []byte, advice Advice) error {
	if len(b) == 0 {
		return nil
	}
	if err := loadSymbols(); err != nil {
		return err
	}
	ret, errno := callInt(
		symMadvise,
		uintptr(unsafe.Pointer(&b[0])),
		uintptr(len(b)),
		uintptr(advice),
	)
	runtime.KeepAlive(b)
	if ret != 0 {
		return fmt.Errorf("apfs: madvise(%s): %w", advice, errno)
	}
	return nil
}

// MapOptions configures [OpenMapped]. The zero value maps the file read-only
// with default kernel caching and no initial madvise hint.
type MapOptions struct {
	// Writable opens the file read-write and maps it with PROT_READ|PROT_WRITE.
	Writable bool
	// NoCache applies F_NOCACHE to the file descriptor before mapping.
	NoCache bool
	// DisableReadAhead applies F_RDAHEAD=0 to the file descriptor before mapping.
	DisableReadAhead bool
	// Advice, if non-zero, is applied to the full mapping via Madvise.
	Advice Advice
}

// MappedFile holds a memory-mapped file along with its underlying descriptor.
// The zero value is not usable; create one with [OpenMapped].
type MappedFile struct {
	f    *os.File
	data []byte
}

// OpenMapped opens path, applies any requested fcntl cache controls, maps the
// file into memory with mmap(2), and applies any initial madvise hint.
// Call [MappedFile.Close] to unmap and close the file.
func OpenMapped(path string, opts MapOptions) (*MappedFile, error) {
	flag := os.O_RDONLY
	prot := syscall.PROT_READ
	if opts.Writable {
		flag = os.O_RDWR
		prot |= syscall.PROT_WRITE
	}

	f, err := os.OpenFile(path, flag, 0)
	if err != nil {
		return nil, fmt.Errorf("apfs: open %q: %w", path, err)
	}

	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("apfs: stat %q: %w", path, err)
	}
	if opts.NoCache {
		if err := SetNoCache(f.Fd(), true); err != nil {
			f.Close()
			return nil, err
		}
	}
	if opts.DisableReadAhead {
		if err := SetReadAhead(f.Fd(), false); err != nil {
			f.Close()
			return nil, err
		}
	}

	size := info.Size()
	if size == 0 {
		return &MappedFile{f: f}, nil
	}
	if size > int64(int(^uint(0)>>1)) {
		f.Close()
		return nil, fmt.Errorf("apfs: file %q too large to map: %d bytes", path, size)
	}

	data, err := syscall.Mmap(int(f.Fd()), 0, int(size), prot, syscall.MAP_SHARED)
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("apfs: mmap %q: %w", path, err)
	}

	if opts.Advice != Normal {
		if err := Madvise(data, opts.Advice); err != nil {
			_ = syscall.Munmap(data)
			f.Close()
			return nil, err
		}
	}
	return &MappedFile{f: f, data: data}, nil
}

// Bytes returns the mapped byte slice. The returned slice must not be used after
// [MappedFile.Close] is called.
func (m *MappedFile) Bytes() []byte {
	return m.data
}

// Len returns the number of mapped bytes.
func (m *MappedFile) Len() int {
	return len(m.data)
}

// Fd returns the underlying file descriptor, or ^uintptr(0) if closed.
func (m *MappedFile) Fd() uintptr {
	if m.f == nil {
		return ^uintptr(0)
	}
	return m.f.Fd()
}

// Madvise applies advice to the entire mapped region.
func (m *MappedFile) Madvise(advice Advice) error {
	if m.f == nil {
		return fmt.Errorf("apfs: mapped file closed")
	}
	return Madvise(m.data, advice)
}

// MadviseRange applies advice to the subrange [offset, offset+length).
func (m *MappedFile) MadviseRange(offset, length int, advice Advice) error {
	if m.f == nil {
		return fmt.Errorf("apfs: mapped file closed")
	}
	if offset < 0 || length < 0 || offset > len(m.data) || length > len(m.data)-offset {
		return fmt.Errorf("apfs: madvise range [%d:%d] out of bounds (len %d)", offset, offset+length, len(m.data))
	}
	return Madvise(m.data[offset:offset+length], advice)
}

// FullSync flushes the underlying file to permanent storage via F_FULLFSYNC.
func (m *MappedFile) FullSync() error {
	if m.f == nil {
		return fmt.Errorf("apfs: mapped file closed")
	}
	return FullSync(m.f.Fd())
}

// Close unmaps the file and closes the underlying descriptor. Calling Close
// more than once is a no-op.
func (m *MappedFile) Close() error {
	var unmapErr, closeErr error
	if m.data != nil {
		unmapErr = syscall.Munmap(m.data)
		m.data = nil
	}
	if m.f != nil {
		closeErr = m.f.Close()
		m.f = nil
	}
	if unmapErr != nil {
		return fmt.Errorf("apfs: munmap: %w", unmapErr)
	}
	if closeErr != nil {
		return fmt.Errorf("apfs: close: %w", closeErr)
	}
	return nil
}
