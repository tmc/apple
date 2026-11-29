//go:build darwin

package vminput

import (
	"testing"
	"unsafe"

	vz "github.com/tmc/apple/virtualization"
)

func TestCanProcessHIDReportsZeroVM(t *testing.T) {
	var nilSender *Sender
	if nilSender.CanProcessHIDReports() {
		t.Fatal("nil Sender.CanProcessHIDReports() = true, want false")
	}
	s := NewSender(nil, vz.VZVirtualMachine{})
	if s.CanProcessHIDReports() {
		t.Fatal("CanProcessHIDReports() = true on zero VM, want false")
	}
}

func TestProcessHIDReportsValidation(t *testing.T) {
	var dummy [8]byte
	var nilSender *Sender
	if err := nilSender.ProcessHIDReports(unsafe.Pointer(&dummy[0]), 0, 0); err == nil {
		t.Fatal("nil Sender.ProcessHIDReports() = nil, want error")
	}

	s := NewSender(nil, vz.VZVirtualMachine{})

	if err := s.ProcessHIDReports(nil, 0, 0); err == nil {
		t.Fatal("ProcessHIDReports(nil, 0, 0) = nil, want error")
	}

	if err := s.ProcessHIDReports(unsafe.Pointer(&dummy[0]), 0, 0); err == nil {
		t.Fatal("ProcessHIDReports(non-nil, 0, 0) with nil queue = nil, want error")
	}
}
