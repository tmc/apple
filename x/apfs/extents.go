//go:build darwin

package apfs

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"runtime"
	"slices"
	"syscall"
	"unsafe"
)

// Extent describes a contiguous physical disk allocation for a byte range
// within a file.
type Extent struct {
	LogicalOffset  int64 // byte offset within the file
	PhysicalOffset int64 // byte offset on the underlying block device
	Length         int64 // length of the contiguous extent in bytes
}

// log2physBuf matches Darwin's #pragma pack(4) struct log2phys (20 bytes):
//
//	offset  0: uint32 l2p_flags
//	offset  4: int64  l2p_contigbytes (4-byte aligned)
//	offset 12: int64  l2p_devoffset   (4-byte aligned)
type log2physBuf [5]uint32

// Extents returns the allocated physical disk extents of f by walking the file
// from offset 0 to its logical size via Darwin's F_LOG2PHYS_EXT fcntl.
//
// Sparse holes (unallocated regions) are omitted from the returned slice.
// An empty file returns a nil slice and a nil error. If the filesystem does
// not support F_LOG2PHYS_EXT, the returned error wraps [ErrUnsupported].
func Extents(f *os.File) ([]Extent, error) {
	if f == nil {
		return nil, errors.New("apfs: nil file")
	}
	if err := loadSymbols(); err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("apfs: stat: %w", err)
	}
	size := info.Size()
	if size <= 0 {
		return nil, nil
	}

	fd := f.Fd()
	var extents []Extent
	var offset int64
	var buf log2physBuf

	for offset < size {
		remaining := size - offset
		raw := (*[20]byte)(unsafe.Pointer(&buf))
		binary.NativeEndian.PutUint32(raw[0:4], 0)
		binary.NativeEndian.PutUint64(raw[4:12], uint64(remaining))
		binary.NativeEndian.PutUint64(raw[12:20], uint64(offset))

		ret, errno := callInt(symFcntl, fd, fLog2PhysExt, uintptr(unsafe.Pointer(&buf)))
		runtime.KeepAlive(&buf)
		if ret == -1 {
			runtime.KeepAlive(f)
			switch errno {
			case syscall.ENOTSUP, syscall.EOPNOTSUPP, syscall.ENOSYS:
				return nil, fmt.Errorf("apfs: fcntl(F_LOG2PHYS_EXT): %w: %w", ErrUnsupported, errno)
			default:
				return nil, fmt.Errorf("apfs: fcntl(F_LOG2PHYS_EXT) at offset %d: %w", offset, errno)
			}
		}

		contig := int64(binary.NativeEndian.Uint64(raw[4:12]))
		devOff := int64(binary.NativeEndian.Uint64(raw[12:20]))
		if contig <= 0 {
			// Guard against non-advancing kernel replies.
			break
		}

		step := min(contig, remaining)
		if devOff >= 0 {
			if n := len(extents); n > 0 &&
				extents[n-1].LogicalOffset+extents[n-1].Length == offset &&
				extents[n-1].PhysicalOffset+extents[n-1].Length == devOff {
				extents[n-1].Length += step
			} else {
				extents = append(extents, Extent{
					LogicalOffset:  offset,
					PhysicalOffset: devOff,
					Length:         step,
				})
			}
		}
		offset += step
	}
	runtime.KeepAlive(f)
	return extents, nil
}

type physRange struct {
	start int64
	end   int64
}

func normalizePhysRanges(extents []Extent) []physRange {
	if len(extents) == 0 {
		return nil
	}
	ranges := make([]physRange, 0, len(extents))
	for _, e := range extents {
		if e.PhysicalOffset < 0 || e.Length <= 0 {
			continue
		}
		ranges = append(ranges, physRange{
			start: e.PhysicalOffset,
			end:   e.PhysicalOffset + e.Length,
		})
	}
	if len(ranges) <= 1 {
		return ranges
	}
	slices.SortFunc(ranges, func(x, y physRange) int {
		if x.start != y.start {
			if x.start < y.start {
				return -1
			}
			return 1
		}
		if x.end < y.end {
			return -1
		}
		if x.end > y.end {
			return 1
		}
		return 0
	})
	merged := ranges[:1]
	for _, r := range ranges[1:] {
		last := &merged[len(merged)-1]
		if r.start <= last.end {
			if r.end > last.end {
				last.end = r.end
			}
		} else {
			merged = append(merged, r)
		}
	}
	return merged
}

// SharedExtentBytes returns the total number of physical disk bytes shared
// between extent lists a and b. Overlapping physical ranges within either list
// are coalesced so shared bytes are never double-counted.
func SharedExtentBytes(a, b []Extent) int64 {
	ra := normalizePhysRanges(a)
	rb := normalizePhysRanges(b)
	var shared int64
	for i, j := 0, 0; i < len(ra) && j < len(rb); {
		lo := max(ra[i].start, rb[j].start)
		hi := min(ra[i].end, rb[j].end)
		if hi > lo {
			shared += hi - lo
		}
		if ra[i].end < rb[j].end {
			i++
		} else {
			j++
		}
	}
	return shared
}
