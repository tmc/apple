//go:build darwin

package storagehotplug

import (
	"context"
	"fmt"
	"strings"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	pvz "github.com/tmc/apple/private/virtualization"
	vz "github.com/tmc/apple/virtualization"
	"github.com/tmc/apple/x/vzkit/vm"
)

// DeviceInfo describes a live storage device attached to a virtual machine.
type DeviceInfo struct {
	Index       int
	Kind        string
	Description string
	Path        string
	ReadOnly    bool
}

// Entry pairs a live storage device with its index and inspected metadata.
type Entry struct {
	Index  int
	Device Device
	Info   DeviceInfo
}

// Device wraps a live VZStorageDevice.
type Device struct {
	raw pvz.VZStorageDevice
}

// ListDevices enumerates the live storage devices attached to machine on queue.
// It returns nil without error if the host VM does not expose _storageDevices.
func ListDevices(queue *vm.Queue, machine vz.VZVirtualMachine) ([]Entry, error) {
	if machine.ID == 0 {
		return nil, fmt.Errorf("virtual machine is nil")
	}
	if queue == nil || queue.Queue().Handle() == 0 {
		return nil, fmt.Errorf("queue is nil")
	}

	var entries []Entry
	queue.Sync(func() {
		if !objc.RespondsToSelector(machine.ID, objc.Sel("_storageDevices")) {
			return
		}
		devices := objc.Send[[]objc.ID](machine.ID, objc.Sel("_storageDevices"))
		if len(devices) == 0 {
			return
		}
		entries = make([]Entry, 0, len(devices))
		for i, id := range devices {
			if id == 0 {
				continue
			}
			dev := Device{raw: pvz.VZStorageDevice{VZStorageDevice: vz.VZStorageDeviceFromID(id)}}
			entries = append(entries, Entry{
				Index:  i,
				Device: dev,
				Info:   dev.Inspect(i),
			})
		}
	})
	return entries, nil
}

// NewDiskImageAttachment opens path as a disk image attachment.
func NewDiskImageAttachment(path string, readOnly bool) (pvz.VZDiskImageStorageDeviceAttachment, error) {
	url := foundation.NewURLFileURLWithPath(path)
	if url.ID == 0 {
		return pvz.VZDiskImageStorageDeviceAttachment{}, fmt.Errorf("create file url")
	}
	attachment, err := vz.NewDiskImageStorageDeviceAttachmentWithURLReadOnlyError(url, readOnly)
	if err != nil {
		return pvz.VZDiskImageStorageDeviceAttachment{}, fmt.Errorf("create disk image attachment: %w", err)
	}
	return pvz.VZDiskImageStorageDeviceAttachment{VZDiskImageStorageDeviceAttachment: attachment}, nil
}

// NewDevice creates a live storage device for attachment.
func NewDevice(attachment vz.IVZStorageDeviceAttachment) (Device, error) {
	raw, err := pvz.VZStorageDevice{VZStorageDevice: vz.NewVZStorageDevice()}.InitWithAttachment(attachment)
	if err != nil {
		return Device{}, fmt.Errorf("create storage device: %w", err)
	}
	if raw == nil || raw.GetID() == 0 {
		return Device{}, fmt.Errorf("create storage device")
	}
	return Device{raw: pvz.VZStorageDevice{VZStorageDevice: vz.VZStorageDeviceFromID(raw.GetID())}}, nil
}

// NewDiskImageDevice opens path and creates a live storage device.
func NewDiskImageDevice(path string, readOnly bool) (Device, pvz.VZDiskImageStorageDeviceAttachment, error) {
	attachment, err := NewDiskImageAttachment(path, readOnly)
	if err != nil {
		return Device{}, pvz.VZDiskImageStorageDeviceAttachment{}, err
	}
	device, err := NewDevice(attachment)
	if err != nil {
		return Device{}, pvz.VZDiskImageStorageDeviceAttachment{}, err
	}
	return device, attachment, nil
}

// FromID wraps an existing storage device ID.
func FromID(id objectivec.IObject) Device {
	if id == nil || id.GetID() == 0 {
		return Device{}
	}
	return Device{raw: pvz.VZStorageDevice{VZStorageDevice: vz.VZStorageDeviceFromID(id.GetID())}}
}

// Raw returns the underlying Objective-C wrapper.
func (d Device) Raw() pvz.VZStorageDevice {
	return d.raw
}

// Attachment returns the current attachment.
func (d Device) Attachment() objectivec.IObject {
	if d.raw.ID == 0 {
		return nil
	}
	v, _ := d.raw.Attachment()
	return v
}

// SetVirtualMachine associates the device with a VM.
func (d Device) SetVirtualMachine(machine objectivec.IObject) {
	if d.raw.ID == 0 {
		return
	}
	d.raw.SetVirtualMachine(machine)
}

// Description returns the trimmed Objective-C description of the device.
func (d Device) Description() string {
	if d.raw.ID == 0 {
		return ""
	}
	return strings.TrimSpace(d.raw.Description())
}

// DiskImageAttachment returns the device's backing disk image attachment, if any.
func (d Device) DiskImageAttachment() (vz.VZDiskImageStorageDeviceAttachment, bool) {
	if d.raw.ID == 0 {
		return vz.VZDiskImageStorageDeviceAttachment{}, false
	}
	attachment, err := d.raw.Attachment()
	if err != nil {
		return vz.VZDiskImageStorageDeviceAttachment{}, false
	}
	return DiskImageAttachmentFromObject(attachment)
}

// DiskImageAttachmentFromObject unwraps obj as a public
// VZDiskImageStorageDeviceAttachment when its runtime class matches.
func DiskImageAttachmentFromObject(obj objectivec.IObject) (vz.VZDiskImageStorageDeviceAttachment, bool) {
	if obj == nil || obj.GetID() == 0 {
		return vz.VZDiskImageStorageDeviceAttachment{}, false
	}
	switch objcClassName(obj) {
	case "VZDiskImageStorageDeviceAttachment", "_VZDiskImageStorageDeviceAttachment":
	default:
		return vz.VZDiskImageStorageDeviceAttachment{}, false
	}
	if !objc.RespondsToSelector(obj.GetID(), objc.Sel("URL")) {
		return vz.VZDiskImageStorageDeviceAttachment{}, false
	}
	return vz.VZDiskImageStorageDeviceAttachmentFromID(obj.GetID()), true
}

// Inspect returns metadata describing the live storage device at index.
func (d Device) Inspect(index int) DeviceInfo {
	info := DeviceInfo{
		Index:       index,
		Kind:        "storage-device",
		Description: d.Description(),
	}
	if diskAttachment, ok := d.DiskImageAttachment(); ok {
		info.Kind = "disk-image"
		info.ReadOnly = diskAttachment.IsReadOnly()
		if url := diskAttachment.URL(); url.GetID() != 0 {
			info.Path = strings.TrimSpace(url.Path())
		}
	}
	return info
}

// SwapAttachment swaps the device's attachment using a public
// VZStorageDeviceAttachment and waits for completion.
func (d Device) SwapAttachment(ctx context.Context, queue *vm.Queue, attachment vz.IVZStorageDeviceAttachment) error {
	if attachment == nil || attachment.GetID() == 0 {
		return fmt.Errorf("attachment is nil")
	}
	rawAttachment := pvz.VZStorageDeviceAttachment{
		VZStorageDeviceAttachment: vz.VZStorageDeviceAttachmentFromID(attachment.GetID()),
	}
	return SetAttachment(ctx, queue, d.raw, rawAttachment)
}

// UpdateDiskSize updates the backing size of the device's disk image attachment.
func (d Device) UpdateDiskSize(size uint64) error {
	attachment, ok := d.DiskImageAttachment()
	if !ok {
		return fmt.Errorf("storage device is not backed by a disk image")
	}
	return UpdateDiskImageSize(attachment, size)
}

// SetAttachment swaps the device attachment and waits for completion.
func (d Device) SetAttachment(ctx context.Context, queue *vm.Queue, attachment pvz.VZStorageDeviceAttachment) error {
	return SetAttachment(ctx, queue, d.raw, attachment)
}

// SetAttachment swaps the device attachment and waits for completion.
func SetAttachment(ctx context.Context, queue *vm.Queue, device pvz.VZStorageDevice, attachment pvz.VZStorageDeviceAttachment) error {
	if queue == nil || queue.Queue().Handle() == 0 {
		return fmt.Errorf("queue is nil")
	}
	if device.ID == 0 {
		return fmt.Errorf("storage device is nil")
	}
	if attachment.ID == 0 {
		return fmt.Errorf("attachment is nil")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	done := make(chan error, 1)
	var callErr error
	queue.Sync(func() {
		callErr = device.SetAttachmentCompletionHandler(attachment, func(err error) {
			done <- err
		})
	})
	if callErr != nil {
		return fmt.Errorf("set attachment: %w", callErr)
	}

	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("set attachment: %w", err)
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// UpdateDiskSize updates the size of a disk image attachment.
func UpdateDiskSize(attachment pvz.VZDiskImageStorageDeviceAttachment, size uint64) error {
	if attachment.ID == 0 {
		return fmt.Errorf("disk attachment is nil")
	}
	if err := attachment.UpdateDiskSize(size); err != nil {
		return fmt.Errorf("update disk size: %w", err)
	}
	return nil
}

// UpdateDiskImageSize updates the size of a public disk image attachment.
func UpdateDiskImageSize(attachment vz.VZDiskImageStorageDeviceAttachment, size uint64) error {
	if attachment.ID == 0 {
		return fmt.Errorf("disk attachment is nil")
	}
	return UpdateDiskSize(pvz.VZDiskImageStorageDeviceAttachment{
		VZDiskImageStorageDeviceAttachment: attachment,
	}, size)
}

func objcClassName(obj objectivec.IObject) string {
	if obj == nil || obj.GetID() == 0 {
		return ""
	}
	classID := objc.Send[objc.ID](obj.GetID(), objc.Sel("class"))
	if classID == 0 {
		return ""
	}
	nameID := objc.Send[objc.ID](classID, objc.Sel("className"))
	if nameID == 0 {
		return ""
	}
	return strings.TrimSpace(foundation.NSStringFromID(nameID).String())
}
