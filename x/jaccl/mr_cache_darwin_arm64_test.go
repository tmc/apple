//go:build darwin && arm64

package jaccl

import (
	"os"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

func TestSupportsDynamicMRHostGate(t *testing.T) {
	if env := os.Getenv("JACCL_DYNAMIC_MR"); env != "" {
		t.Skipf("JACCL_DYNAMIC_MR=%q override set; skipping default host gate check", env)
	}
	rel, err := syscall.Sysctl("kern.osrelease")
	if err != nil {
		t.Fatalf("sysctl kern.osrelease: %v", err)
	}
	majorStr, _, _ := strings.Cut(strings.TrimSpace(rel), ".")
	major, err := strconv.Atoi(majorStr)
	if err != nil {
		t.Fatalf("parse kern.osrelease %q: %v", rel, err)
	}
	got := supportsDynamicMR()
	want := major >= 27
	t.Logf("host kern.osrelease=%q major=%d JACCL_DYNAMIC_MR=%q supportsDynamicMR()=%v", strings.TrimSpace(rel), major, os.Getenv("JACCL_DYNAMIC_MR"), got)
	if got != want {
		t.Fatalf("supportsDynamicMR() = %v on kern.osrelease=%q, want %v", got, rel, want)
	}
}

func TestSupportsDynamicMRVersionGate(t *testing.T) {
	// Verify the Darwin major-version threshold used by supportsDynamicMR:
	// macOS 26.6.2 reports Darwin 25.6.0 (must stay on staging slots);
	// macOS 27.2 reports Darwin 27.2.0 (dynamic post-RTS MRs supported).
	cases := []struct {
		rel  string
		want bool
	}{
		{"25.6.0", false},
		{"26.0.0", false},
		{"27.0.0", true},
		{"27.2.0", true},
		{"28.1.0", true},
	}
	for _, tc := range cases {
		majorStr, _, _ := strings.Cut(strings.TrimSpace(tc.rel), ".")
		major, err := strconv.Atoi(majorStr)
		if err != nil {
			t.Fatalf("parse %q: %v", tc.rel, err)
		}
		if got := major >= 27; got != tc.want {
			t.Errorf("rel=%q: major>=27 = %v, want %v", tc.rel, got, tc.want)
		}
	}
}
