// Package diskimages provides zero-cgo Darwin wrappers for inspecting
// attached disk images via DiskImages2 and unmounting or detaching them
// via DiskArbitration.
//
// [ListAttached] enumerates currently attached disk image devices using
// DiskImages2's DIAttachedDeviceInfo and enriches each entry with read-only
// state from DiskArbitration when available. [DeviceByBSDName] looks up a
// single attached disk image by BSD device name (such as "disk4" or
// "/dev/disk4").
//
// [Unmount], [Eject], and [Detach] perform DiskArbitration unmount and eject
// operations without shelling out to hdiutil or diskutil. [Detach] unmounts
// all volumes on the whole disk (treating already-unmounted disks as ready)
// and then ejects the whole disk.
//
// On non-Darwin platforms, [Available] returns false and all operations
// return [ErrUnsupported].
//
// Basic usage:
//
//	devices, err := diskimages.ListAttached()
//	if err != nil {
//		log.Fatal(err)
//	}
//	for _, d := range devices {
//		fmt.Printf("%s -> %s (%d bytes, readonly=%v)\n",
//			d.BSDName, d.ImagePath, d.MediaSize, d.ReadOnly)
//	}
//
//	if err := diskimages.Detach(ctx, "disk4", diskimages.DetachOptions{Force: true}); err != nil {
//		log.Fatal(err)
//	}
package diskimages
