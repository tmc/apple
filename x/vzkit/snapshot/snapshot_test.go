//go:build darwin

package snapshot

import (
	"context"
	"testing"

	"github.com/tmc/apple/foundation"
	vz "github.com/tmc/apple/virtualization"
	"github.com/tmc/apple/x/vzkit/vm"
)

func TestCanSaveWithOptionsZeroMachine(t *testing.T) {
	if CanSaveWithOptions(vz.VZVirtualMachine{}) {
		t.Fatal("CanSaveWithOptions(zero) = true, want false")
	}
}

func TestSaveMachineStateWithOptionsValidation(t *testing.T) {
	queue := vm.NewQueue("com.tmc.apple.vzkit.snapshot.test")
	defer queue.Queue().Release()
	url := foundation.NewNSURLFileURLWithPath(t.TempDir() + "/state.vmstate")
	defer url.Release()

	tests := []struct {
		name    string
		machine vz.VZVirtualMachine
		queue   *vm.Queue
		url     foundation.NSURL
	}{
		{
			name:  "nil machine",
			queue: queue,
			url:   url,
		},
		{
			name:    "nil queue",
			machine: vz.VZVirtualMachineFromID(1),
			url:     url,
		},
		{
			name:    "zero queue",
			machine: vz.VZVirtualMachineFromID(1),
			queue:   &vm.Queue{},
			url:     url,
		},
		{
			name:    "nil url",
			machine: vz.VZVirtualMachineFromID(1),
			queue:   queue,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := SaveMachineStateWithOptions(context.Background(), tc.machine, tc.queue, tc.url, SaveOptions{Compress: true})
			if err == nil {
				t.Fatalf("SaveMachineStateWithOptions(%s) = nil, want error", tc.name)
			}
		})
	}
}

func TestManagerListAndDelete(t *testing.T) {
	mgr := NewManager(t.TempDir())
	items, err := mgr.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("List() len = %d, want 0", len(items))
	}
	if err := mgr.Delete("missing"); err == nil {
		t.Fatal("Delete(missing) = nil, want error")
	}
}
