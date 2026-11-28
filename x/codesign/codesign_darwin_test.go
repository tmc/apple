//go:build darwin

package codesign

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func copyTestMachOBinary(t *testing.T, name string) string {
	t.Helper()
	src := "/usr/bin/true"
	if _, err := os.Stat(src); err != nil {
		var exeErr error
		src, exeErr = os.Executable()
		if exeErr != nil {
			t.Fatalf("locate sample binary: %v", exeErr)
		}
	}
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatalf("read sample binary %s: %v", src, err)
	}
	dst := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(dst, data, 0o755); err != nil {
		t.Fatalf("write temp binary %s: %v", dst, err)
	}
	return dst
}

func TestSignBinaryLive(t *testing.T) {
	if _, err := exec.LookPath("codesign"); err != nil {
		t.Skipf("codesign not available: %v", err)
	}

	t.Run("ad-hoc with identifier and force", func(t *testing.T) {
		bin := copyTestMachOBinary(t, "test-adhoc")
		const wantID = "com.tmc.apple.codesign.test"

		if err := SignBinary(bin, SignOptions{
			Identifier: wantID,
			Force:      true,
		}); err != nil {
			t.Fatalf("SignBinary() = %v", err)
		}

		if out, err := exec.Command("codesign", "--verify", "--strict", bin).CombinedOutput(); err != nil {
			t.Fatalf("codesign --verify failed: %v\n%s", err, out)
		}

		out, err := exec.Command("codesign", "-dv", bin).CombinedOutput()
		if err != nil {
			t.Fatalf("codesign -dv failed: %v\n%s", err, out)
		}
		if !strings.Contains(string(out), "Identifier="+wantID) {
			t.Errorf("codesign -dv output missing Identifier=%s:\n%s", wantID, out)
		}
	})

	t.Run("ad-hoc with entitlements", func(t *testing.T) {
		bin := copyTestMachOBinary(t, "test-entitled")
		const entKey = "com.apple.security.virtualization"
		entPlist := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>` + entKey + `</key>
	<true/>
</dict>
</plist>
`
		if err := SignBinary(bin, SignOptions{
			Entitlements: []byte(entPlist),
			Force:        true,
		}); err != nil {
			t.Fatalf("SignBinary() = %v", err)
		}

		if out, err := exec.Command("codesign", "--verify", "--strict", bin).CombinedOutput(); err != nil {
			t.Fatalf("codesign --verify failed: %v\n%s", err, out)
		}

		out, err := exec.Command("codesign", "-d", "--entitlements", ":-", bin).CombinedOutput()
		if err != nil {
			t.Fatalf("codesign -d --entitlements failed: %v\n%s", err, out)
		}
		if !strings.Contains(string(out), entKey) {
			t.Errorf("entitlements output missing %q:\n%s", entKey, out)
		}
	})

	t.Run("dash-prefixed filename", func(t *testing.T) {
		bin := copyTestMachOBinary(t, "-dashbin")
		t.Chdir(filepath.Dir(bin))

		if err := SignBinary("-dashbin", SignOptions{Force: true}); err != nil {
			t.Fatalf("SignBinary(\"-dashbin\") = %v", err)
		}
		if out, err := exec.Command("codesign", "--verify", "--strict", "--", "-dashbin").CombinedOutput(); err != nil {
			t.Fatalf("codesign --verify failed: %v\n%s", err, out)
		}
	})

	t.Run("rejects replacing existing signature without force", func(t *testing.T) {
		bin := copyTestMachOBinary(t, "test-noforce")
		if err := SignBinary(bin, SignOptions{Force: true}); err != nil {
			t.Fatalf("initial SignBinary() = %v", err)
		}
		if err := SignBinary(bin, SignOptions{Force: false}); err == nil {
			t.Fatal("SignBinary(Force: false) on already-signed binary = nil, want error")
		}
	})
}
