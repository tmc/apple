//go:build darwin && arm64

package observation_test

import (
	"testing"

	"github.com/tmc/apple/swift/observation"
)

func TestObservationRegistrarLive(t *testing.T) {
	reg := observation.NewObservationRegistrar()
	if reg == nil {
		t.Fatal("NewObservationRegistrar returned nil")
	}
	defer func() {
		if err := reg.Close(); err != nil {
			t.Errorf("reg.Close: %v", err)
		}
	}()

	other := observation.NewObservationRegistrar()
	if other == nil {
		t.Fatal("second NewObservationRegistrar returned nil")
	}
	defer func() {
		if err := other.Close(); err != nil {
			t.Errorf("other.Close: %v", err)
		}
	}()

	eq, err := observation.ObservationRegistrarEqual(reg, reg)
	if err != nil {
		t.Fatalf("ObservationRegistrarEqual(reg, reg): %v", err)
	}
	if !eq {
		t.Error("ObservationRegistrarEqual(reg, reg) = false, want true")
	}
}
