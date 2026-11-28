//go:build darwin && arm64

package applearchive_test

import (
	"testing"

	"github.com/tmc/apple/swift/applearchive"
)

func TestArchiveMessageStatusRoundTrip(t *testing.T) {
	status := applearchive.ArchiveHeaderEntryMessageStatusOk()
	if status == nil {
		t.Fatal("ArchiveHeaderEntryMessageStatusOk returned nil")
	}
	defer status.Close()
	if got := status.RawValue(); got != 0 {
		t.Fatalf("ok status raw value = %d, want 0", got)
	}

	copy := applearchive.NewArchiveHeaderEntryMessageStatusRawValue(status.RawValue())
	if copy == nil {
		t.Fatal("NewArchiveHeaderEntryMessageStatusRawValue returned nil")
	}
	defer copy.Close()
	if got := copy.RawValue(); got != status.RawValue() {
		t.Fatalf("round-trip raw value = %d, want %d", got, status.RawValue())
	}
}

func TestArchiveFieldKey(t *testing.T) {
	key := applearchive.NewArchiveHeaderFieldKey("PAT")
	if key == nil {
		t.Fatal("NewArchiveHeaderFieldKey returned nil")
	}
	defer key.Close()
	if got := key.Description(); got != "PAT" {
		t.Fatalf("Description() = %q, want PAT", got)
	}

	other := applearchive.NewArchiveHeaderFieldKey("TYP")
	if other == nil {
		t.Fatal("NewArchiveHeaderFieldKey returned nil")
	}
	defer other.Close()
	if equal, err := key.Equal(other); err != nil || equal {
		t.Fatalf("Equal(TYP) = %t, %v, want false, nil", equal, err)
	}
}
