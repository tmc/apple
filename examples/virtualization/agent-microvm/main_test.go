//go:build darwin

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	vz "github.com/tmc/apple/virtualization"
)

func TestSandboxVMConfigValidation(t *testing.T) {
	root := t.TempDir()
	workspace := filepath.Join(root, "workspace")
	if err := os.MkdirAll(workspace, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workspace, "hello.txt"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Create placeholder kernel and initrd files so VZLinuxBootLoader URLs resolve.
	kernelPath := filepath.Join(root, "vmlinux")
	initrdPath := filepath.Join(root, "initrd.img")
	if err := os.WriteFile(kernelPath, []byte("dummy-kernel"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(initrdPath, []byte("dummy-initrd"), 0o644); err != nil {
		t.Fatal(err)
	}

	sb, err := NewSandbox(SandboxConfig{
		Workspace:    workspace,
		StageParent:  root,
		WorkspaceTag: "agentwork",
		CPUs:         2,
		MemoryMB:     512,
		KernelPath:   kernelPath,
		InitrdPath:   initrdPath,
		VsockPort:    5150,
	})
	if err != nil {
		t.Fatalf("NewSandbox: %v", err)
	}
	defer sb.Close()

	cfg := sb.VMConfig()
	if cfg.ID == 0 {
		t.Fatal("VMConfig().ID == 0")
	}

	// Security invariant: zero network devices.
	if got := len(cfg.NetworkDevices()); got != 0 {
		t.Fatalf("NetworkDevices() count = %d, want 0", got)
	}

	// VirtioFS workspace share configured with expected tag.
	fsDevs := cfg.DirectorySharingDevices()
	if len(fsDevs) != 1 {
		t.Fatalf("DirectorySharingDevices() count = %d, want 1", len(fsDevs))
	}
	virtioFS := vz.VZVirtioFileSystemDeviceConfigurationFromID(fsDevs[0].GetID())
	if gotTag := virtioFS.Tag(); gotTag != "agentwork" {
		t.Errorf("VirtioFS tag = %q, want %q", gotTag, "agentwork")
	}

	// VirtioSocket (vsock) and VirtioSerial devices present.
	if got := len(cfg.SocketDevices()); got != 1 {
		t.Errorf("SocketDevices() count = %d, want 1", got)
	}
	if got := len(cfg.SerialPorts()); got != 1 {
		t.Errorf("SerialPorts() count = %d, want 1", got)
	}

	// CPU and memory match requested values.
	if got := cfg.CPUCount(); got != 2 {
		t.Errorf("CPUCount() = %d, want 2", got)
	}
	if got := cfg.MemorySize(); got != 512*1024*1024 {
		t.Errorf("MemorySize() = %d, want %d", got, 512*1024*1024)
	}

	// Exercise Apple Virtualization.framework ValidateWithError().
	// On macOS, ValidateWithError checks com.apple.security.virtualization on
	// the running process. When entitled it must succeed; when unentitled
	// (e.g. default `go test`), verify it only fails due to the missing
	// entitlement rather than a configuration error.
	ent := CheckEntitlement()
	validateErr := sb.Validate()
	if ent.HasVirtualizationEntitlement {
		if validateErr != nil {
			t.Fatalf("ValidateWithError() failed despite entitlement: %v", validateErr)
		}
	} else {
		if validateErr != nil && !strings.Contains(validateErr.Error(), virtualizationEntitlementKey) {
			t.Fatalf("ValidateWithError() failed for non-entitlement reason: %v", validateErr)
		}
		t.Logf("ValidateWithError() (unentitled test binary): %v", validateErr)
	}

	info := sb.Inspect()
	if info.NetworkDevices != 0 {
		t.Errorf("Inspect().NetworkDevices = %d, want 0", info.NetworkDevices)
	}
	if ent.HasVirtualizationEntitlement && !info.ConfigValidated {
		t.Errorf("Inspect().ConfigValidated = false (%s), want true", info.ValidationDetail)
	}
}

func TestOverlayCloneDiffAndApply(t *testing.T) {
	root := t.TempDir()
	workspace := filepath.Join(root, "workspace")
	if err := os.MkdirAll(filepath.Join(workspace, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}

	origMain := "line1\nline2\nline3\n"
	origBin := []byte{0x00, 0x01, 0x02, 0x03}
	if err := os.WriteFile(filepath.Join(workspace, "main.txt"), []byte(origMain), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workspace, "sub", "delete_me.txt"), []byte("bye\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workspace, "data.bin"), origBin, 0o644); err != nil {
		t.Fatal(err)
	}

	// Staging in the same TempDir volume should use APFS clonefile on macOS.
	ov, err := NewOverlay(workspace, root)
	if err != nil {
		t.Fatalf("NewOverlay: %v", err)
	}
	defer ov.Close()

	t.Logf("overlay clone method=%s duration=%s", ov.CloneMethod, ov.CloneDuration)
	if ov.CloneMethod != CloneMethodAPFS && ov.CloneMethod != CloneMethodCopy {
		t.Fatalf("unexpected CloneMethod %q", ov.CloneMethod)
	}

	// Before any edits, diff must be empty.
	emptyReport, err := ov.Diff()
	if err != nil {
		t.Fatalf("Diff (initial): %v", err)
	}
	if !emptyReport.Empty() {
		t.Fatalf("expected empty initial diff, got %d changes", len(emptyReport.Changes))
	}

	// Mutate only the staging overlay: modify, add, delete, and mutate binary.
	updatedMain := "line1\nline2-edited\nline3\nline4\n"
	if err := os.WriteFile(filepath.Join(ov.StagingDir, "main.txt"), []byte(updatedMain), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ov.StagingDir, "added.txt"), []byte("new file\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(ov.StagingDir, "sub", "delete_me.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ov.StagingDir, "data.bin"), []byte{0x00, 0xff, 0xfe}, 0o644); err != nil {
		t.Fatal(err)
	}

	// Dry-run guarantee: host workspace must remain completely untouched.
	hostMain, err := os.ReadFile(filepath.Join(workspace, "main.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(hostMain) != origMain {
		t.Fatalf("host workspace mutated before Apply: got %q, want %q", string(hostMain), origMain)
	}
	if _, err := os.Stat(filepath.Join(workspace, "added.txt")); !os.IsNotExist(err) {
		t.Fatalf("added.txt should not exist in host workspace before Apply")
	}
	if _, err := os.Stat(filepath.Join(workspace, "sub", "delete_me.txt")); err != nil {
		t.Fatalf("delete_me.txt should still exist in host workspace before Apply: %v", err)
	}

	report, err := ov.Diff()
	if err != nil {
		t.Fatalf("Diff: %v", err)
	}
	added, modified, deleted := report.Counts()
	if added != 1 || modified != 2 || deleted != 1 {
		t.Fatalf("Counts() = (%d, %d, %d), want (1, 2, 1); changes=%+v", added, modified, deleted, report.Changes)
	}

	unified := report.FormatUnified()
	for _, want := range []string{"--- a/main.txt", "+++ b/main.txt", "-line2", "+line2-edited", "+++ b/added.txt", "--- a/sub/delete_me.txt", "Binary file data.bin"} {
		if !strings.Contains(unified, want) {
			t.Errorf("FormatUnified() missing %q:\n%s", want, unified)
		}
	}

	// Explicitly apply the reviewed diff.
	if err := ov.Apply(report); err != nil {
		t.Fatalf("Apply: %v", err)
	}

	// Verify host workspace now reflects every staged change.
	gotMain, err := os.ReadFile(filepath.Join(workspace, "main.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(gotMain) != updatedMain {
		t.Errorf("after Apply main.txt = %q, want %q", string(gotMain), updatedMain)
	}
	gotAdded, err := os.ReadFile(filepath.Join(workspace, "added.txt"))
	if err != nil {
		t.Fatalf("after Apply added.txt missing: %v", err)
	}
	if string(gotAdded) != "new file\n" {
		t.Errorf("after Apply added.txt = %q, want %q", string(gotAdded), "new file\n")
	}
	if _, err := os.Stat(filepath.Join(workspace, "sub", "delete_me.txt")); !os.IsNotExist(err) {
		t.Errorf("after Apply sub/delete_me.txt should be removed")
	}

	// After Apply, re-diffing should report zero changes.
	afterReport, err := ov.Diff()
	if err != nil {
		t.Fatalf("Diff after Apply: %v", err)
	}
	if !afterReport.Empty() {
		t.Errorf("expected empty diff after Apply, got %d changes: %+v", len(afterReport.Changes), afterReport.Changes)
	}
}

func TestCopyDirFallback(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "src")
	dst := filepath.Join(root, "dst")
	if err := os.MkdirAll(filepath.Join(src, "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "nested", "a.txt"), []byte("copy-test\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := copyDir(src, dst); err != nil {
		t.Fatalf("copyDir: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(dst, "nested", "a.txt"))
	if err != nil {
		t.Fatalf("read copied file: %v", err)
	}
	if string(data) != "copy-test\n" {
		t.Errorf("copied content = %q, want %q", string(data), "copy-test\n")
	}
}

func TestEntitlementDetection(t *testing.T) {
	status := CheckEntitlement()
	if status.Executable == "" {
		t.Error("Executable path should be non-empty")
	}
	if status.Detail == "" {
		t.Error("Detail should be non-empty")
	}
	t.Logf("entitlement status: supported=%v entitled=%v detail=%q",
		status.VirtualizationSupported, status.HasVirtualizationEntitlement, status.Detail)

	tests := []struct {
		name  string
		plist string
		want  bool
	}{
		{
			name:  "entitlement present and true",
			plist: `<dict><key>com.apple.security.virtualization</key><true/></dict>`,
			want:  true,
		},
		{
			name:  "entitlement present with whitespace",
			plist: "<dict>\n\t<key>com.apple.security.virtualization</key>\n\t<true/>\n</dict>",
			want:  true,
		},
		{
			name:  "entitlement present but false",
			plist: `<dict><key>com.apple.security.virtualization</key><false/></dict>`,
			want:  false,
		},
		{
			name:  "entitlement absent",
			plist: `<dict><key>com.apple.security.get-task-allow</key><true/></dict>`,
			want:  false,
		},
		{
			name:  "empty plist",
			plist: "",
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseEntitlementsPlist([]byte(tt.plist), virtualizationEntitlementKey)
			if got != tt.want {
				t.Errorf("parseEntitlementsPlist() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDiscoverAssets(t *testing.T) {
	root := t.TempDir()
	k := filepath.Join(root, "vmlinux")
	r := filepath.Join(root, "initrd.img")
	if err := os.WriteFile(k, []byte("k"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(r, []byte("r"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Explicit flags.
	a := DiscoverAssets(k, r)
	if !a.Ready || a.KernelSource != "flag" || a.InitrdSource != "flag" {
		t.Errorf("DiscoverAssets(flags) = %+v", a)
	}

	// Environment variables.
	t.Setenv("VZ_KERNEL_PATH", k)
	t.Setenv("VZ_INITRD_PATH", r)
	envAssets := DiscoverAssets("", "")
	if !envAssets.Ready || envAssets.KernelSource != "env:VZ_KERNEL_PATH" || envAssets.InitrdSource != "env:VZ_INITRD_PATH" {
		t.Errorf("DiscoverAssets(env) = %+v", envAssets)
	}

	// Missing paths should report Ready=false.
	t.Setenv("VZ_KERNEL_PATH", "")
	t.Setenv("VZ_INITRD_PATH", "")
	missing := DiscoverAssets(filepath.Join(root, "nope"), filepath.Join(root, "nope2"))
	if missing.Ready || len(missing.Missing) == 0 {
		t.Errorf("DiscoverAssets(missing) = %+v, want Ready=false and Missing non-empty", missing)
	}
}
