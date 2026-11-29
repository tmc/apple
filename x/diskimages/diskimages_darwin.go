//go:build darwin

package diskimages

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/diskarbitration"
	"github.com/tmc/apple/dispatch"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	di2 "github.com/tmc/apple/private/diskimages2"
)

var (
	cfReleaseOnce sync.Once
	cfReleaseFn   func(uintptr)
)

func cfRelease(ref uintptr) {
	if ref == 0 {
		return
	}
	cfReleaseOnce.Do(func() {
		lib, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		purego.RegisterLibFunc(&cfReleaseFn, lib, "CFRelease")
	})
	if cfReleaseFn != nil {
		cfReleaseFn(ref)
	}
}

// Available reports whether DiskImages2.framework is loaded and usable.
func Available() bool {
	return di2.GetDIAttachedDeviceInfoClass().Class() != 0
}

// ListAttached returns information about all currently attached disk images.
func ListAttached() ([]AttachedDevice, error) {
	if !Available() {
		return nil, ErrUnsupported
	}

	items, err := di2.GetDIAttachedDeviceInfoClass().NewDevicesArrayWithError()
	if err != nil {
		return nil, fmt.Errorf("diskimages: list attached: %w", err)
	}
	if len(items) == 0 {
		return nil, nil
	}

	session := diskarbitration.DASessionCreate(0)
	if session != 0 {
		defer cfRelease(uintptr(session))
	}

	devices := make([]AttachedDevice, 0, len(items))
	for _, item := range items {
		if item.ID == 0 {
			continue
		}
		devices = append(devices, attachedDeviceFromInfo(item, session))
	}
	return devices, nil
}

// DeviceByBSDName looks up a single currently attached disk image by its BSD
// device name (such as "disk4" or "/dev/disk4").
func DeviceByBSDName(bsdName string) (*AttachedDevice, error) {
	if !Available() {
		return nil, ErrUnsupported
	}
	norm, err := normalizeBSDName(bsdName)
	if err != nil {
		return nil, err
	}

	info, err := di2.NewDIAttachedDeviceInfoWithBSDNameError(norm)
	if err != nil {
		return nil, fmt.Errorf("diskimages: lookup %s: %w", norm, err)
	}
	if info.ID == 0 {
		return nil, fmt.Errorf("%w: %s", ErrNotFound, norm)
	}

	session := diskarbitration.DASessionCreate(0)
	if session != 0 {
		defer cfRelease(uintptr(session))
	}

	dev := attachedDeviceFromInfo(info, session)
	return &dev, nil
}

func attachedDeviceFromInfo(info di2.DIAttachedDeviceInfo, session diskarbitration.DASessionRef) AttachedDevice {
	dev := AttachedDevice{
		BSDName:      info.BSDName(),
		FrameworkNum: info.FrameworkNum(),
		InstanceID:   info.InstanceId(),
	}
	if u := info.ImageURL(); u.ID != 0 {
		dev.ImagePath = u.Path()
		dev.ImageURL = u.AbsoluteString()
	}
	if u := info.ShadowURL(); u.ID != 0 {
		dev.ShadowPath = u.Path()
	}
	if u := info.CacheURL(); u.ID != 0 {
		dev.CachePath = u.Path()
	}
	if n := info.MediaSize(); n.ID != 0 {
		dev.MediaSize = n.LongLongValue()
	}
	if n := info.BlockSize(); n.ID != 0 {
		dev.BlockSize = n.LongLongValue()
	}
	if n := info.Pid(); n.ID != 0 {
		dev.PID = int(n.IntValue())
	}
	if session != 0 && dev.BSDName != "" {
		if ro, ok := diskReadOnly(session, dev.BSDName); ok {
			dev.ReadOnly = ro
		}
	}
	return dev
}

func diskReadOnly(session diskarbitration.DASessionRef, bsdName string) (bool, bool) {
	disk := diskarbitration.DADiskCreateFromBSDName(0, session, bsdName)
	if disk == 0 {
		return false, false
	}
	defer cfRelease(uintptr(disk))

	desc := diskarbitration.DADiskCopyDescription(disk)
	if desc == 0 {
		return false, false
	}
	defer cfRelease(uintptr(desc))

	dict := foundation.NSDictionaryFromID(objc.ID(desc))
	key := foundation.NewStringWithString(diskarbitration.KDADiskDescriptionMediaWritableKey)
	val := dict.ObjectForKey(key)
	if val == nil || val.GetID() == 0 {
		return false, false
	}
	writable := foundation.NSNumberFromID(val.GetID()).BoolValue()
	return !writable, true
}

// daQueue is a single serial dispatch queue used to receive DiskArbitration
// completion callbacks without requiring the process main run loop.
var (
	daQueueOnce sync.Once
	daQueue     dispatch.Queue
)

func getDAQueue() dispatch.Queue {
	daQueueOnce.Do(func() {
		daQueue = dispatch.QueueCreate("com.tmc.apple.x.diskimages")
	})
	return daQueue
}

type daCallbackResult struct {
	hasDissenter bool
	status       diskarbitration.DAReturn
	message      string
}

var (
	daNextReqID atomic.Uint64
	daPending   sync.Map // uint64 -> chan daCallbackResult
)

func daCompletionCallback(_ diskarbitration.DADiskRef, dissenter diskarbitration.DADissenterRef, ctx unsafe.Pointer) {
	if ctx == nil {
		return
	}
	reqID := *(*uint64)(ctx)
	chVal, ok := daPending.LoadAndDelete(reqID)
	if !ok {
		return
	}
	var res daCallbackResult
	if dissenter != 0 {
		res.hasDissenter = true
		res.status = diskarbitration.DADissenterGetStatus(dissenter)
		if cfMsg := diskarbitration.DADissenterGetStatusString(dissenter); cfMsg != 0 {
			res.message = foundation.NSStringFromID(objc.ID(cfMsg)).String()
		}
	}
	chVal.(chan daCallbackResult) <- res
}

// Unmount unmounts the volume (or all volumes on the whole disk when
// opts.Whole is set) identified by bsdName using DiskArbitration.
func Unmount(ctx context.Context, bsdName string, opts UnmountOptions) error {
	if ctx == nil {
		ctx = context.Background()
	}
	norm, err := normalizeBSDName(bsdName)
	if err != nil {
		return err
	}
	return runDAOperation(ctx, "unmount", norm, false, func(disk diskarbitration.DADiskRef, token unsafe.Pointer) {
		var daOpts diskarbitration.DADiskUnmountOptions
		if opts.Whole {
			daOpts |= uint32(diskarbitration.KDADiskUnmountOptionWhole)
		}
		if opts.Force {
			daOpts |= uint32(diskarbitration.KDADiskUnmountOptionForce)
		}
		diskarbitration.DADiskUnmount(disk, daOpts, daCompletionCallback, token)
	})
}

// Eject ejects the whole disk identified by bsdName using DiskArbitration.
func Eject(ctx context.Context, bsdName string) error {
	if ctx == nil {
		ctx = context.Background()
	}
	norm, err := normalizeBSDName(bsdName)
	if err != nil {
		return err
	}
	return runDAOperation(ctx, "eject", norm, true, func(disk diskarbitration.DADiskRef, token unsafe.Pointer) {
		diskarbitration.DADiskEject(disk, uint32(diskarbitration.KDADiskEjectOptionDefault), daCompletionCallback, token)
	})
}

// Detach unmounts all volumes on the whole disk identified by bsdName and then
// ejects it using DiskArbitration. If no volumes are currently mounted on the
// disk, Detach proceeds directly to ejecting the whole disk.
func Detach(ctx context.Context, bsdName string, opts DetachOptions) error {
	if ctx == nil {
		ctx = context.Background()
	}
	norm, err := normalizeBSDName(bsdName)
	if err != nil {
		return err
	}
	err = runDAOperation(ctx, "unmount", norm, true, func(disk diskarbitration.DADiskRef, token unsafe.Pointer) {
		daOpts := uint32(diskarbitration.KDADiskUnmountOptionWhole)
		if opts.Force {
			daOpts |= uint32(diskarbitration.KDADiskUnmountOptionForce)
		}
		diskarbitration.DADiskUnmount(disk, daOpts, daCompletionCallback, token)
	})
	if err != nil {
		var dErr *DissenterError
		if !errors.As(err, &dErr) || dErr.Status != int32(diskarbitration.KDAReturnNotMounted) {
			return err
		}
	}
	return Eject(ctx, norm)
}

func runDAOperation(
	ctx context.Context,
	op string,
	bsdName string,
	wholeDisk bool,
	invoke func(disk diskarbitration.DADiskRef, token unsafe.Pointer),
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	session := diskarbitration.DASessionCreate(0)
	if session == 0 {
		return fmt.Errorf("diskimages: %s %s: DASessionCreate failed", op, bsdName)
	}
	defer cfRelease(uintptr(session))

	q := getDAQueue()
	diskarbitration.DASessionSetDispatchQueue(session, q)
	unschedule := func() {
		diskarbitration.DASessionSetDispatchQueue(session, dispatch.Queue{})
		// Drain the serial queue so no in-flight callback can access token after return.
		q.Sync(func() {})
	}

	disk := diskarbitration.DADiskCreateFromBSDName(0, session, bsdName)
	if disk == 0 {
		unschedule()
		return fmt.Errorf("%w: %s", ErrNotFound, bsdName)
	}
	defer cfRelease(uintptr(disk))

	target := disk
	if wholeDisk {
		whole := diskarbitration.DADiskCopyWholeDisk(disk)
		if whole != 0 {
			defer cfRelease(uintptr(whole))
			target = whole
		}
	}

	// Verify the disk exists in DiskArbitration before issuing an async request.
	desc := diskarbitration.DADiskCopyDescription(target)
	if desc == 0 {
		unschedule()
		return fmt.Errorf("%w: %s", ErrNotFound, bsdName)
	}
	cfRelease(uintptr(desc))

	reqID := new(uint64)
	*reqID = daNextReqID.Add(1)
	ch := make(chan daCallbackResult, 1)
	daPending.Store(*reqID, ch)

	var pinner runtime.Pinner
	pinner.Pin(reqID)
	defer func() {
		unschedule()
		daPending.Delete(*reqID)
		pinner.Unpin()
	}()

	invoke(target, unsafe.Pointer(reqID))

	select {
	case res := <-ch:
		if res.hasDissenter {
			return &DissenterError{
				Operation:  op,
				BSDName:    bsdName,
				Status:     int32(res.status),
				StatusName: diskarbitration.KDAReturn(res.status).String(),
				Message:    res.message,
			}
		}
		return nil
	case <-ctx.Done():
		return fmt.Errorf("diskimages: %s %s: %w", op, bsdName, ctx.Err())
	}
}
