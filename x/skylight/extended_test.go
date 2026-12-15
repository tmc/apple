//go:build darwin

package skylight_test

import (
	"os"
	"testing"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/x/skylight"
)

func TestExtendedReadOnlyQueries(t *testing.T) {
	cid, err := skylight.MainConnectionID()
	if err != nil {
		t.Fatalf("MainConnectionID: %v", err)
	}
	if cid == 0 {
		t.Fatal("MainConnectionID returned 0")
	}

	pid, err := skylight.ConnectionPID(cid)
	if err != nil {
		t.Fatalf("ConnectionPID: %v", err)
	}
	if pid != os.Getpid() {
		t.Errorf("ConnectionPID = %d, want %d", pid, os.Getpid())
	}

	frontPID, err := skylight.FrontProcessPID()
	if err != nil {
		t.Fatalf("FrontProcessPID: %v", err)
	}
	if frontPID <= 0 {
		t.Errorf("FrontProcessPID = %d, want > 0", frontPID)
	}

	if _, err := skylight.SpaceManagementMode(); err != nil {
		t.Errorf("SpaceManagementMode: %v", err)
	}

	if disp, err := skylight.ActiveMenuBarDisplayIdentifier(); err != nil {
		t.Errorf("ActiveMenuBarDisplayIdentifier: %v", err)
	} else {
		t.Logf("active menu bar display: %q", disp)
	}

	if arr, err := skylight.ManagedDisplaySpaces(); err != nil {
		t.Errorf("ManagedDisplaySpaces: %v", err)
	} else if arr != 0 {
		n := corefoundation.CFArrayGetCount(arr)
		t.Logf("managed display spaces count: %d", n)
	}

	if _, _, _, err := skylight.SymbolicHotKeyValue(64); err != nil {
		t.Errorf("SymbolicHotKeyValue(64): %v", err)
	}
	if enabled, err := skylight.IsSymbolicHotKeyEnabled(64); err != nil {
		t.Errorf("IsSymbolicHotKeyEnabled(64): %v", err)
	} else {
		t.Logf("Spotlight hotkey (64) enabled: %v", enabled)
	}

	if wins, err := skylight.OnScreenWindowList(); err != nil {
		t.Errorf("OnScreenWindowList: %v", err)
	} else {
		t.Logf("on-screen windows: %d", len(wins))
	}
}
