//go:build darwin

package storagehotplug

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/tmc/apple/foundation"
	vz "github.com/tmc/apple/virtualization"
	"github.com/tmc/apple/x/vzkit/vm"
)

func TestListDevicesValidation(t *testing.T) {
	queue := vm.NewQueue("com.tmc.apple.vzkit.storagehotplug.test")

	tests := []struct {
		name    string
		queue   *vm.Queue
		machine vz.VZVirtualMachine
	}{
		{
			name:  "nil machine",
			queue: queue,
		},
		{
			name:    "nil queue",
			machine: vz.VZVirtualMachineFromID(1),
		},
		{
			name:    "zero queue",
			queue:   &vm.Queue{},
			machine: vz.VZVirtualMachineFromID(1),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ListDevices(tc.queue, tc.machine); err == nil {
				t.Fatalf("ListDevices(%s) = nil, want error", tc.name)
			}
		})
	}
}

func TestDiskImageAttachmentFromObject(t *testing.T) {
	if _, ok := DiskImageAttachmentFromObject(nil); ok {
		t.Fatal("DiskImageAttachmentFromObject(nil) = ok, want false")
	}
	if _, ok := DiskImageAttachmentFromObject(foundation.NewURLFileURLWithPath("/tmp/not-a-disk")); ok {
		t.Fatal("DiskImageAttachmentFromObject(NSURL) = ok, want false")
	}

	imgPath := filepath.Join(t.TempDir(), "test.img")
	f, err := os.Create(imgPath)
	if err != nil {
		t.Fatalf("create temp disk image: %v", err)
	}
	if err := f.Truncate(4 * 1024 * 1024); err != nil {
		f.Close()
		t.Fatalf("truncate temp disk image: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close temp disk image: %v", err)
	}

	att, err := NewDiskImageAttachment(imgPath, true)
	if err != nil {
		t.Fatalf("NewDiskImageAttachment: %v", err)
	}
	got, ok := DiskImageAttachmentFromObject(att)
	if !ok {
		t.Fatal("DiskImageAttachmentFromObject(disk attachment) = false, want true")
	}
	if !got.IsReadOnly() {
		t.Fatal("IsReadOnly() = false, want true")
	}
	if gotPath := got.URL().Path(); gotPath != imgPath {
		t.Fatalf("URL().Path() = %q, want %q", gotPath, imgPath)
	}
}

func TestZeroDeviceHelpers(t *testing.T) {
	var d Device
	if d.Description() != "" {
		t.Fatalf("zero Device.Description() = %q, want empty", d.Description())
	}
	if _, ok := d.DiskImageAttachment(); ok {
		t.Fatal("zero Device.DiskImageAttachment() = ok, want false")
	}
	info := d.Inspect(2)
	if info.Index != 2 || info.Kind != "storage-device" || info.Path != "" {
		t.Fatalf("zero Device.Inspect(2) = %+v, want Index=2 Kind=storage-device Path=''", info)
	}
	if err := d.SwapAttachment(context.Background(), nil, nil); err == nil {
		t.Fatal("SwapAttachment(nil) = nil, want error")
	}
	if err := d.UpdateDiskSize(1024); err == nil {
		t.Fatal("zero Device.UpdateDiskSize() = nil, want error")
	}
	if err := UpdateDiskImageSize(vz.VZDiskImageStorageDeviceAttachment{}, 1024); err == nil {
		t.Fatal("UpdateDiskImageSize(zero) = nil, want error")
	}
}
