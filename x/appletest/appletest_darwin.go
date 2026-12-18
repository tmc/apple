//go:build darwin

package appletest

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"

	"github.com/tmc/apple/x/codesign"
)

const (
	resignedEnv = "APPLETEST_RESIGNED"
	noResignEnv = "APPLETEST_NO_RESIGN"
)

var (
	macOSVersionOnce  sync.Once
	macOSMajor        int
	macOSMinor        int
	macOSPatch        int
	guiManagerOnce    sync.Once
	guiManagerIsAqua  bool
)

// MacOSVersion returns the running macOS product version (major, minor, patch)
// from the kern.osproductversion sysctl. The result is cached after the first
// call. On failure it returns 0, 0, 0.
func MacOSVersion() (major, minor, patch int) {
	macOSVersionOnce.Do(func() {
		v, err := syscall.Sysctl("kern.osproductversion")
		if err != nil {
			return
		}
		macOSMajor, macOSMinor, macOSPatch = parseOSVersion(v)
	})
	return macOSMajor, macOSMinor, macOSPatch
}

// HasGUISession reports whether the current process is attached to an
// interactive macOS Aqua GUI session rather than a headless SSH or background
// session.
func HasGUISession() bool {
	if os.Getenv("SSH_CONNECTION") != "" || os.Getenv("SSH_CLIENT") != "" || os.Getenv("SSH_TTY") != "" {
		return false
	}
	guiManagerOnce.Do(func() {
		out, err := exec.Command("launchctl", "managername").Output()
		if err != nil {
			return
		}
		guiManagerIsAqua = strings.TrimSpace(string(out)) == "Aqua"
	})
	return guiManagerIsAqua
}

// HasEntitlement reports whether the current executable is signed with key.
func HasEntitlement(key string) bool {
	if key == "" {
		return false
	}
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	return hasAllEntitlements(exe, []string{key})
}

// RunWithEntitlements ensures the current test binary is signed with
// entitlements on macOS by signing a temporary copy and re-executing it once,
// then exits with the test status code.
//
// If APPLETEST_NO_RESIGN=1 is set or ad-hoc signing fails, RunWithEntitlements
// falls back to running m.Run directly so tests that skip on missing
// entitlements continue to skip cleanly.
func RunWithEntitlements(m *testing.M, entitlements ...string) {
	if len(entitlements) == 0 || os.Getenv(resignedEnv) == "1" || os.Getenv(noResignEnv) == "1" {
		os.Exit(m.Run())
	}
	exe, err := os.Executable()
	if err != nil || hasAllEntitlements(exe, entitlements) {
		os.Exit(m.Run())
	}
	code, ok := reexecSigned(exe, entitlements)
	if !ok {
		os.Exit(m.Run())
	}
	os.Exit(code)
}

func hasAllEntitlements(exe string, keys []string) bool {
	out, err := exec.Command("codesign", "-d", "--entitlements", ":-", exe).CombinedOutput()
	if err != nil {
		return false
	}
	for _, key := range keys {
		if key == "" {
			continue
		}
		needle := append(append([]byte("<key>"), []byte(key)...), []byte("</key>")...)
		if !bytes.Contains(out, needle) {
			return false
		}
	}
	return true
}

func reexecSigned(exe string, entitlements []string) (int, bool) {
	dir, err := os.MkdirTemp("", "appletest-*")
	if err != nil {
		return 0, false
	}
	defer os.RemoveAll(dir)

	dst := filepath.Join(dir, filepath.Base(exe))
	if err := copyExecutable(dst, exe); err != nil {
		return 0, false
	}
	if err := codesign.SignBinary(dst, codesign.SignOptions{
		Entitlements: Plist(entitlements...),
		Force:        true,
	}); err != nil {
		return 0, false
	}

	cmd := exec.Command(dst, os.Args[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(), resignedEnv+"=1")
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.ExitCode(), true
		}
		return 1, true
	}
	return 0, true
}

func copyExecutable(dst, src string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
