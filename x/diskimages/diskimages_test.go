package diskimages

import (
	"context"
	"errors"
	"runtime"
	"strings"
	"testing"
)

func TestNormalizeBSDName(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{name: "plain", in: "disk4", want: "disk4"},
		{name: "partition", in: "disk4s1", want: "disk4s1"},
		{name: "apfs volume", in: "disk22s5", want: "disk22s5"},
		{name: "dev prefix", in: "/dev/disk4", want: "disk4"},
		{name: "raw dev prefix", in: "/dev/rdisk4", want: "disk4"},
		{name: "raw prefix", in: "rdisk12s1", want: "disk12s1"},
		{name: "whitespace", in: " /dev/disk7 ", want: "disk7"},
		{name: "empty", in: "", wantErr: true},
		{name: "dev only", in: "/dev/", wantErr: true},
		{name: "disk without number", in: "disk", wantErr: true},
		{name: "non-digit after disk", in: "diskA", wantErr: true},
		{name: "traversal", in: "/dev/disk4/../etc", wantErr: true},
		{name: "non-disk device", in: "/dev/null", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizeBSDName(tc.in)
			if tc.wantErr {
				if !errors.Is(err, ErrInvalidBSDName) {
					t.Fatalf("normalizeBSDName(%q) err = %v, want ErrInvalidBSDName", tc.in, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("normalizeBSDName(%q) unexpected err: %v", tc.in, err)
			}
			if got != tc.want {
				t.Fatalf("normalizeBSDName(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestDissenterError(t *testing.T) {
	e := &DissenterError{
		Operation:  "unmount",
		BSDName:    "disk9",
		Status:     -119930878,
		StatusName: "KDAReturnBusy",
		Message:    "resource busy",
	}
	got := e.Error()
	for _, sub := range []string{"unmount", "disk9", "KDAReturnBusy", "resource busy"} {
		if !strings.Contains(got, sub) {
			t.Errorf("Error() = %q, missing %q", got, sub)
		}
	}

	eNoMsg := &DissenterError{
		Operation: "eject",
		BSDName:   "disk9",
		Status:    -119930879,
	}
	if !strings.Contains(eNoMsg.Error(), "DAReturn(-119930879)") {
		t.Errorf("Error() = %q, expected fallback status formatting", eNoMsg.Error())
	}
}

func TestListAttachedLive(t *testing.T) {
	if runtime.GOOS != "darwin" {
		if Available() {
			t.Fatal("Available() = true on non-darwin")
		}
		if _, err := ListAttached(); !errors.Is(err, ErrUnsupported) {
			t.Fatalf("ListAttached() err = %v, want ErrUnsupported", err)
		}
		return
	}

	if !Available() {
		t.Skip("DiskImages2 framework not available on this host")
	}

	devices, err := ListAttached()
	if err != nil {
		t.Fatalf("ListAttached: %v", err)
	}
	t.Logf("attached disk images: %d", len(devices))
	for _, d := range devices {
		t.Logf("  bsd=%s path=%q size=%d blockSize=%d pid=%d fw=%d ro=%v shadow=%q",
			d.BSDName, d.ImagePath, d.MediaSize, d.BlockSize, d.PID, d.FrameworkNum, d.ReadOnly, d.ShadowPath)
		if d.BSDName == "" {
			t.Errorf("attached device has empty BSDName: %+v", d)
		}
	}
	if len(devices) > 0 {
		first := devices[0]
		got, err := DeviceByBSDName("/dev/" + first.BSDName)
		if err != nil {
			t.Fatalf("DeviceByBSDName(%q): %v", "/dev/"+first.BSDName, err)
		}
		if got.BSDName != first.BSDName || got.ImagePath != first.ImagePath {
			t.Errorf("DeviceByBSDName(%q) = %+v, want BSDName=%q ImagePath=%q",
				first.BSDName, got, first.BSDName, first.ImagePath)
		}
	}
}

func TestInvalidAndMissingDevices(t *testing.T) {
	if runtime.GOOS != "darwin" {
		if err := Unmount(context.Background(), "disk9999", UnmountOptions{}); !errors.Is(err, ErrUnsupported) {
			t.Fatalf("Unmount err = %v, want ErrUnsupported", err)
		}
		if err := Detach(context.Background(), "disk9999", DetachOptions{}); !errors.Is(err, ErrUnsupported) {
			t.Fatalf("Detach err = %v, want ErrUnsupported", err)
		}
		return
	}

	ctx := context.Background()
	if err := Unmount(ctx, "not-a-disk", UnmountOptions{}); !errors.Is(err, ErrInvalidBSDName) {
		t.Fatalf("Unmount(invalid) err = %v, want ErrInvalidBSDName", err)
	}
	if err := Detach(ctx, "", DetachOptions{}); !errors.Is(err, ErrInvalidBSDName) {
		t.Fatalf("Detach(empty) err = %v, want ErrInvalidBSDName", err)
	}
	if err := Eject(ctx, "/dev/null"); !errors.Is(err, ErrInvalidBSDName) {
		t.Fatalf("Eject(invalid) err = %v, want ErrInvalidBSDName", err)
	}
	if err := Unmount(ctx, "disk999999", UnmountOptions{}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Unmount(missing) err = %v, want ErrNotFound", err)
	}
	if err := Detach(ctx, "disk999999", DetachOptions{}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Detach(missing) err = %v, want ErrNotFound", err)
	}
	if _, err := DeviceByBSDName("not-a-disk"); !errors.Is(err, ErrInvalidBSDName) {
		t.Fatalf("DeviceByBSDName(invalid) err = %v, want ErrInvalidBSDName", err)
	}
}
