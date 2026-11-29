//go:build darwin

package apfs

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"syscall"
	"unsafe"
)

// Darwin <sys/attr.h> constants for fs_snapshot_list.
const (
	attrBitMapCount      uint16 = 5
	attrCmnName          uint32 = 0x00000001
	attrCmnError         uint32 = 0x20000000
	attrCmnReturnedAttrs uint32 = 0x80000000
)

// attrList matches Darwin's struct attrlist from <sys/attr.h> (24 bytes).
type attrList struct {
	bitmapCount uint16
	reserved    uint16
	commonAttr  uint32
	volAttr     uint32
	dirAttr     uint32
	fileAttr    uint32
	forkAttr    uint32
}

// ListSnapshots returns the names of all APFS snapshots on the volume mounted
// at mountPath using Darwin's fs_snapshot_list(2) system call.
//
// If the volume does not support snapshots, the returned error wraps
// [ErrUnsupported].
func ListSnapshots(mountPath string) ([]string, error) {
	if err := loadSymbols(); err != nil {
		return nil, err
	}
	dir, err := os.Open(mountPath)
	if err != nil {
		return nil, fmt.Errorf("apfs: open %q: %w", mountPath, err)
	}
	defer dir.Close()

	al := attrList{
		bitmapCount: attrBitMapCount,
		commonAttr:  attrCmnName | attrCmnReturnedAttrs,
	}
	buf := make([]byte, 8192)
	fd := dir.Fd()
	var names []string

	for {
		count, errno := callInt(
			symFSSnapshotList,
			fd,
			uintptr(unsafe.Pointer(&al)),
			uintptr(unsafe.Pointer(&buf[0])),
			uintptr(len(buf)),
			0,
		)
		runtime.KeepAlive(&al)
		runtime.KeepAlive(buf)
		runtime.KeepAlive(dir)

		if count == -1 {
			switch errno {
			case syscall.ENOTSUP, syscall.EOPNOTSUPP, syscall.ENOSYS:
				return nil, fmt.Errorf("apfs: fs_snapshot_list %q: %w: %w", mountPath, ErrUnsupported, errno)
			default:
				return nil, fmt.Errorf("apfs: fs_snapshot_list %q: %w", mountPath, errno)
			}
		}
		if count == 0 {
			break
		}

		pos := 0
		for i := int32(0); i < count; i++ {
			if pos+4 > len(buf) {
				return nil, fmt.Errorf("apfs: fs_snapshot_list %q: truncated entry header", mountPath)
			}
			entryLen := int(binary.NativeEndian.Uint32(buf[pos : pos+4]))
			if entryLen < 4 || pos+entryLen > len(buf) {
				return nil, fmt.Errorf("apfs: fs_snapshot_list %q: invalid entry length %d", mountPath, entryLen)
			}
			entry := buf[pos : pos+entryLen]
			off := 4

			// ATTR_CMN_RETURNED_ATTRS is always first (attribute_set_t: 5 * uint32 = 20 bytes).
			if off+20 > len(entry) {
				return nil, fmt.Errorf("apfs: fs_snapshot_list %q: truncated returned attrs", mountPath)
			}
			retCommon := binary.NativeEndian.Uint32(entry[off : off+4])
			off += 20

			if retCommon&attrCmnError != 0 {
				if off+4 > len(entry) {
					return nil, fmt.Errorf("apfs: fs_snapshot_list %q: truncated error attr", mountPath)
				}
				off += 4
			}

			if retCommon&attrCmnName != 0 {
				if off+8 > len(entry) {
					return nil, fmt.Errorf("apfs: fs_snapshot_list %q: truncated name attrreference", mountPath)
				}
				dataOff := int(int32(binary.NativeEndian.Uint32(entry[off : off+4])))
				dataLen := int(binary.NativeEndian.Uint32(entry[off+4 : off+8]))
				nameStart := off + dataOff
				nameEnd := nameStart + dataLen
				if nameStart < 0 || nameEnd < nameStart || nameEnd > len(entry) {
					return nil, fmt.Errorf("apfs: fs_snapshot_list %q: name bounds out of range", mountPath)
				}
				nameBytes := bytes.TrimRight(entry[nameStart:nameEnd], "\x00")
				names = append(names, string(nameBytes))
			}

			pos += entryLen
		}
	}
	return names, nil
}

// CreateSnapshot creates a read-only APFS snapshot named name on the volume
// mounted at mountPath using Darwin's fs_snapshot_create(2) system call.
//
// Creating snapshots requires superuser privileges and the appropriate
// entitlement; unprivileged callers receive an error wrapping [syscall.EPERM].
// If the volume does not support snapshots, the returned error wraps
// [ErrUnsupported].
func CreateSnapshot(mountPath, name string) error {
	if err := loadSymbols(); err != nil {
		return err
	}
	dir, err := os.Open(mountPath)
	if err != nil {
		return fmt.Errorf("apfs: open %q: %w", mountPath, err)
	}
	defer dir.Close()

	namePtr, err := syscall.BytePtrFromString(name)
	if err != nil {
		return fmt.Errorf("apfs: fs_snapshot_create name %q: %w", name, err)
	}
	ret, errno := callInt(
		symFSSnapshotCreate,
		dir.Fd(),
		uintptr(unsafe.Pointer(namePtr)),
		0,
	)
	runtime.KeepAlive(namePtr)
	runtime.KeepAlive(dir)
	if ret != 0 {
		switch errno {
		case syscall.ENOTSUP, syscall.EOPNOTSUPP, syscall.ENOSYS:
			return fmt.Errorf("apfs: fs_snapshot_create %q on %q: %w: %w", name, mountPath, ErrUnsupported, errno)
		default:
			return fmt.Errorf("apfs: fs_snapshot_create %q on %q: %w", name, mountPath, errno)
		}
	}
	return nil
}

// DeleteSnapshot deletes the APFS snapshot named name from the volume mounted
// at mountPath using Darwin's fs_snapshot_delete(2) system call.
//
// Deleting snapshots requires superuser privileges and the appropriate
// entitlement; unprivileged callers receive an error wrapping [syscall.EPERM].
// If the volume does not support snapshots, the returned error wraps
// [ErrUnsupported].
func DeleteSnapshot(mountPath, name string) error {
	if err := loadSymbols(); err != nil {
		return err
	}
	dir, err := os.Open(mountPath)
	if err != nil {
		return fmt.Errorf("apfs: open %q: %w", mountPath, err)
	}
	defer dir.Close()

	namePtr, err := syscall.BytePtrFromString(name)
	if err != nil {
		return fmt.Errorf("apfs: fs_snapshot_delete name %q: %w", name, err)
	}
	ret, errno := callInt(
		symFSSnapshotDelete,
		dir.Fd(),
		uintptr(unsafe.Pointer(namePtr)),
		0,
	)
	runtime.KeepAlive(namePtr)
	runtime.KeepAlive(dir)
	if ret != 0 {
		switch errno {
		case syscall.ENOTSUP, syscall.EOPNOTSUPP, syscall.ENOSYS:
			return fmt.Errorf("apfs: fs_snapshot_delete %q on %q: %w: %w", name, mountPath, ErrUnsupported, errno)
		default:
			return fmt.Errorf("apfs: fs_snapshot_delete %q on %q: %w", name, mountPath, errno)
		}
	}
	return nil
}
