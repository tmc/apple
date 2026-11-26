//go:build darwin

package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	vz "github.com/tmc/apple/virtualization"
	"github.com/tmc/apple/x/codesign"
)

const (
	virtualizationEntitlementKey = "com.apple.security.virtualization"
	codesignGuardEnv             = "AGENT_MICROVM_CODESIGN_DONE"
)

var virtualizationEntitlementsPlist = []byte(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>com.apple.security.virtualization</key>
	<true/>
</dict>
</plist>
`)

// EntitlementStatus reports host virtualization support and whether the binary
// carries com.apple.security.virtualization.
type EntitlementStatus struct {
	Executable                   string `json:"executable"`
	VirtualizationSupported      bool   `json:"virtualization_supported"`
	HasVirtualizationEntitlement bool   `json:"has_virtualization_entitlement"`
	Detail                       string `json:"detail"`
	SignCommand                  string `json:"sign_command,omitempty"`
}

// CheckEntitlement inspects the current executable and host virtualization support.
func CheckEntitlement() EntitlementStatus {
	exe, err := os.Executable()
	if err != nil {
		return EntitlementStatus{
			VirtualizationSupported: vz.GetVZVirtualMachineClass().IsSupported(),
			Detail:                  fmt.Sprintf("resolve executable: %v", err),
		}
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return CheckEntitlementForPath(exe)
}

// CheckEntitlementForPath inspects the binary at exe for com.apple.security.virtualization.
func CheckEntitlementForPath(exe string) EntitlementStatus {
	supported := vz.GetVZVirtualMachineClass().IsSupported()
	status := EntitlementStatus{
		Executable:              exe,
		VirtualizationSupported: supported,
		SignCommand:             fmt.Sprintf("codesign -s - -f --entitlements entitlements.plist %q", exe),
	}

	cmd := exec.Command("codesign", "-d", "--entitlements", "-", "--xml", exe)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		status.Detail = fmt.Sprintf("codesign query failed (%v): %s", err, strings.TrimSpace(stderr.String()))
		return status
	}

	if parseEntitlementsPlist(out, virtualizationEntitlementKey) {
		status.HasVirtualizationEntitlement = true
		status.Detail = "signed with com.apple.security.virtualization"
		status.SignCommand = ""
		return status
	}

	status.Detail = "missing com.apple.security.virtualization entitlement"
	return status
}

// parseEntitlementsPlist reports whether plistXML contains <key>entitlement</key>
// immediately followed by <true/>.
func parseEntitlementsPlist(plistXML []byte, entitlement string) bool {
	s := string(plistXML)
	needle := "<key>" + entitlement + "</key>"
	idx := strings.Index(s, needle)
	if idx < 0 {
		return false
	}
	rest := strings.TrimSpace(s[idx+len(needle):])
	return strings.HasPrefix(rest, "<true/>")
}

// EnsureVirtualizationSigned ad-hoc signs the current executable with
// com.apple.security.virtualization via x/codesign and re-execs once.
func EnsureVirtualizationSigned() error {
	return codesign.EnsureSigned(codesign.Options{
		Entitlements: virtualizationEntitlementsPlist,
		RequireKeys:  []string{virtualizationEntitlementKey},
		GuardEnv:     codesignGuardEnv,
		VerifyHash:   true,
	})
}

// AssetStatus describes discovered Linux kernel and initrd boot assets.
type AssetStatus struct {
	KernelPath   string   `json:"kernel_path,omitempty"`
	InitrdPath   string   `json:"initrd_path,omitempty"`
	KernelSource string   `json:"kernel_source,omitempty"`
	InitrdSource string   `json:"initrd_source,omitempty"`
	Ready        bool     `json:"ready"`
	Missing      []string `json:"missing,omitempty"`
	Searched     []string `json:"searched,omitempty"`
}

// DiscoverAssets resolves kernel and initrd paths from explicit flags,
// environment variables (VZ_KERNEL_PATH / VZ_INITRD_PATH), or local cache dirs.
func DiscoverAssets(kernelFlag, initrdFlag string) AssetStatus {
	var status AssetStatus

	home, _ := os.UserHomeDir()
	cacheDirs := []string{}
	if home != "" {
		cacheDirs = append(cacheDirs,
			filepath.Join(home, ".cache", "agent-microvm"),
			filepath.Join(home, ".cache", "vzkit"),
		)
	}
	status.Searched = cacheDirs

	status.KernelPath, status.KernelSource = resolveAsset(
		kernelFlag,
		"VZ_KERNEL_PATH",
		cacheDirs,
		[]string{"vmlinux", "Image", "vmlinuz"},
	)
	status.InitrdPath, status.InitrdSource = resolveAsset(
		initrdFlag,
		"VZ_INITRD_PATH",
		cacheDirs,
		[]string{"initrd.img", "initramfs.cpio.gz", "initramfs.cpio"},
	)

	if status.KernelPath == "" {
		status.Missing = append(status.Missing, "kernel (-kernel or VZ_KERNEL_PATH)")
	}
	if status.InitrdPath == "" {
		status.Missing = append(status.Missing, "initrd (-initrd or VZ_INITRD_PATH; optional if booting a root disk, required for initrd-only microVM)")
	}
	status.Ready = status.KernelPath != "" && status.InitrdPath != ""
	return status
}

func resolveAsset(flagVal, envKey string, cacheDirs, filenames []string) (path, source string) {
	if flagVal != "" {
		if info, err := os.Stat(flagVal); err == nil && !info.IsDir() {
			abs, err := filepath.Abs(flagVal)
			if err == nil {
				return abs, "flag"
			}
			return flagVal, "flag"
		}
		return "", ""
	}
	if envVal := os.Getenv(envKey); envVal != "" {
		if info, err := os.Stat(envVal); err == nil && !info.IsDir() {
			abs, err := filepath.Abs(envVal)
			if err == nil {
				return abs, "env:" + envKey
			}
			return envVal, "env:" + envKey
		}
	}
	for _, dir := range cacheDirs {
		for _, name := range filenames {
			candidate := filepath.Join(dir, name)
			if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
				return candidate, "cache:" + dir
			}
		}
	}
	return "", ""
}
