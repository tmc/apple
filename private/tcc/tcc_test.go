//go:build darwin

package tcc_test

import (
	"testing"

	"github.com/tmc/apple/private/tcc"
)

func TestTCCPreflightAndRestricted(t *testing.T) {
	services := []struct {
		name string
		ref  uintptr
	}{
		{"Accessibility", uintptr(tcc.KTCCServiceAccessibility)},
		{"ScreenCapture", uintptr(tcc.KTCCServiceScreenCapture)},
		{"SystemPolicyAllFiles", uintptr(tcc.KTCCServiceSystemPolicyAllFiles)},
		{"Microphone", uintptr(tcc.KTCCServiceMicrophone)},
		{"ListenEvent", uintptr(tcc.KTCCServiceListenEvent)},
		{"PostEvent", uintptr(tcc.KTCCServicePostEvent)},
	}
	for _, s := range services {
		if s.ref == 0 {
			t.Errorf("kTCCService%s is 0", s.name)
		}
	}

	res, err := tcc.AccessPreflight(tcc.KTCCServiceSystemPolicyAllFiles, 0)
	if err != nil {
		t.Fatalf("AccessPreflight(SystemPolicyAllFiles): %v", err)
	}
	t.Logf("FullDiskAccess preflight = %d", res)

	restricted, err := tcc.AccessRestricted(tcc.KTCCServiceAccessibility, 0)
	if err != nil {
		t.Fatalf("AccessRestricted(Accessibility): %v", err)
	}
	t.Logf("Accessibility restricted = %v", restricted)
}
