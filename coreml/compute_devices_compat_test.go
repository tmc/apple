//go:build darwin

package coreml_test

import (
	"testing"

	"github.com/tmc/apple/coreml"
)

// Compile-time signature pins for the restored Core ML compute-device APIs.
var (
	_ func() []coreml.MLComputeDeviceProtocolObject          = coreml.MLAllComputeDevices
	_ func() ([]coreml.MLComputeDeviceProtocolObject, error) = coreml.TryMLAllComputeDevices
)

func TestMLAllComputeDevices(t *testing.T) {
	devices, err := coreml.TryMLAllComputeDevices()
	if err != nil {
		t.Fatalf("TryMLAllComputeDevices() error = %v", err)
	}
	if len(devices) == 0 {
		t.Fatal("TryMLAllComputeDevices() returned 0 devices, want at least 1")
	}
	for i, dev := range devices {
		if dev.GetID() == 0 {
			t.Errorf("TryMLAllComputeDevices()[%d].GetID() = 0, want non-zero", i)
		}
	}

	all := coreml.MLAllComputeDevices()
	if len(all) != len(devices) {
		t.Fatalf("MLAllComputeDevices() returned %d devices, TryMLAllComputeDevices() returned %d", len(all), len(devices))
	}
}
