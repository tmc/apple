//go:build darwin

// Command agent-microvm demonstrates a network-less Linux microVM tool-execution
// sandbox built on Apple Virtualization.framework (x/vzkit) with VirtioFS
// workspace sharing and an APFS copy-on-write staging overlay with reviewable
// unified diffs and an explicit --apply gate.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

func init() {
	runtime.LockOSThread()
}

func main() {
	var (
		workspace   = flag.String("workspace", ".", "host workspace directory to stage for the microVM")
		stageParent = flag.String("stage-parent", "", "parent directory for the staging overlay (defaults to os.TempDir(); same APFS volume enables O(1) clonefile)")
		kernelPath  = flag.String("kernel", "", "path to Linux kernel image (or set VZ_KERNEL_PATH)")
		initrdPath  = flag.String("initrd", "", "path to Linux initramfs image (or set VZ_INITRD_PATH)")
		cmdLine     = flag.String("cmdline", defaultCmdLine, "Linux kernel command line")
		cpus        = flag.Uint("cpus", defaultCPUs, "number of virtual CPUs")
		memoryMB    = flag.Uint64("memory", defaultMemoryMB, "guest memory in MiB")
		tag         = flag.String("tag", defaultWorkspaceTag, "VirtioFS mount tag for the staged workspace")
		vsockPort   = flag.Uint("vsock-port", defaultVsockPort, "VirtioSocket port for host-guest command pipe")
		command     = flag.String("cmd", "", "command to run inside the microVM")
		timeout     = flag.Duration("timeout", 30*time.Second, "maximum execution time for the microVM command")
		apply       = flag.Bool("apply", false, "apply reviewed overlay changes back to the host workspace (default: dry-run review only)")
		demoOverlay = flag.Bool("demo-overlay", false, "run a self-contained live demo of APFS staging, VM config validation, unified diff review, and dry-run/apply semantics")
		autoSign    = flag.Bool("auto-sign", false, "ad-hoc sign this binary with com.apple.security.virtualization via x/codesign and re-exec")
		jsonOut     = flag.Bool("json", false, "emit structured JSON output")
	)
	flag.Parse()

	if *autoSign {
		if err := EnsureVirtualizationSigned(); err != nil {
			fmt.Fprintf(os.Stderr, "auto-sign failed: %v\n", err)
			os.Exit(1)
		}
	}

	if *demoOverlay {
		if err := runOverlayDemo(*apply, *jsonOut); err != nil {
			fmt.Fprintf(os.Stderr, "demo-overlay error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	assets := DiscoverAssets(*kernelPath, *initrdPath)
	cfg := SandboxConfig{
		Workspace:    *workspace,
		StageParent:  *stageParent,
		WorkspaceTag: *tag,
		CPUs:         *cpus,
		MemoryMB:     *memoryMB,
		KernelPath:   assets.KernelPath,
		InitrdPath:   assets.InitrdPath,
		CmdLine:      *cmdLine,
		VsockPort:    uint32(*vsockPort),
	}

	sb, err := NewSandbox(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create sandbox: %v\n", err)
		os.Exit(1)
	}
	defer sb.Close()

	info := sb.Inspect()

	// If no command was requested, print the inspection report and requirements.
	if *command == "" {
		if *jsonOut {
			encodeJSON(os.Stdout, info)
			return
		}
		printSandboxInfo(info)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	res, err := sb.Run(ctx, *command)
	if err != nil {
		if *jsonOut {
			encodeJSON(os.Stdout, map[string]any{
				"error": err.Error(),
				"info":  info,
			})
		} else {
			printSandboxInfo(info)
			fmt.Fprintf(os.Stderr, "\nrun blocked: %v\n", err)
		}
		os.Exit(1)
	}

	if *apply && !res.Diff.Empty() {
		if err := sb.Apply(res.Diff); err != nil {
			fmt.Fprintf(os.Stderr, "apply diff: %v\n", err)
			os.Exit(1)
		}
	}

	if *jsonOut {
		encodeJSON(os.Stdout, map[string]any{
			"applied": *apply,
			"result":  res,
		})
		return
	}

	fmt.Printf("Command:  %s (%s)\n", res.Command, res.Duration.Round(time.Millisecond))
	if res.VsockOutput != "" {
		fmt.Printf("Vsock:\n%s\n", res.VsockOutput)
	}
	if res.SerialOutput != "" {
		fmt.Printf("Serial:\n%s\n", res.SerialOutput)
	}
	fmt.Printf("Diff:     %s\n", res.Diff.Summary())
	fmt.Print(res.Diff.FormatUnified())
	if *apply {
		fmt.Println("Status:   APPLIED to host workspace")
	} else {
		fmt.Println("Status:   DRY-RUN (host workspace untouched; re-run with --apply to commit)")
	}
}

func runOverlayDemo(apply, jsonOut bool) error {
	demoRoot, err := os.MkdirTemp("", "agent-microvm-demo-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(demoRoot)

	workspace := filepath.Join(demoRoot, "host-workspace")
	if err := os.MkdirAll(filepath.Join(workspace, "pkg"), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(workspace, "README.md"), []byte("# Demo Repo\nstatus: clean\n"), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(workspace, "pkg", "calc.go"), []byte("package pkg\n\nfunc Add(a, b int) int {\n\treturn a - b // bug\n}\n"), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(workspace, "obsolete.txt"), []byte("remove me\n"), 0o644); err != nil {
		return err
	}

	// Create a placeholder kernel file inside demoRoot so VZLinuxBootLoader
	// and VZVirtualMachineConfiguration validation can be exercised live.
	dummyKernel := filepath.Join(demoRoot, "vmlinux.placeholder")
	if err := os.WriteFile(dummyKernel, []byte("placeholder-kernel-for-config-validation"), 0o644); err != nil {
		return err
	}

	sb, err := NewSandbox(SandboxConfig{
		Workspace:   workspace,
		StageParent: demoRoot, // Same APFS volume -> O(1) clonefile
		KernelPath:  dummyKernel,
		CPUs:        2,
		MemoryMB:    512,
	})
	if err != nil {
		return err
	}
	defer sb.Close()

	info := sb.Inspect()

	// Simulate an agent tool executing inside the VirtioFS-mounted staging overlay.
	stage := sb.Overlay().StagingDir
	if err := os.WriteFile(filepath.Join(stage, "pkg", "calc.go"),
		[]byte("package pkg\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n"), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(stage, "pkg", "calc_test.go"),
		[]byte("package pkg\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"bad sum\")\n\t}\n}\n"), 0o644); err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(stage, "obsolete.txt")); err != nil {
		return err
	}

	diff, err := sb.Diff()
	if err != nil {
		return err
	}

	if apply {
		if err := sb.Apply(diff); err != nil {
			return err
		}
	}

	hostAfter, _ := os.ReadFile(filepath.Join(workspace, "pkg", "calc.go"))

	if jsonOut {
		encodeJSON(os.Stdout, map[string]any{
			"info":            info,
			"diff":            diff,
			"applied":         apply,
			"host_calc_after": string(hostAfter),
		})
		return nil
	}

	printSandboxInfo(info)
	fmt.Printf("\nOverlay Diff: %s\n", diff.Summary())
	fmt.Print(diff.FormatUnified())
	if apply {
		fmt.Println("Apply Gate:   --apply set; changes committed to host workspace.")
	} else {
		fmt.Println("Apply Gate:   dry-run (default); host workspace untouched.")
	}
	fmt.Printf("Host calc.go: %q\n", string(hostAfter))
	return nil
}

func printSandboxInfo(info SandboxInfo) {
	fmt.Println("=== agent-microvm sandbox ===")
	fmt.Printf("Host Virt:    supported=%v cpus=%d..%d memory=%d..%d MiB nested=%v\n",
		info.Host.Supported, info.Host.MinCPUs, info.Host.MaxCPUs,
		info.Host.MinMemoryMB, info.Host.MaxMemoryMB, info.Host.NestedVirtOK)
	fmt.Printf("Entitlement:  %s (%v)\n", info.Entitlement.Detail, info.Entitlement.HasVirtualizationEntitlement)
	if !info.Entitlement.HasVirtualizationEntitlement && info.Entitlement.SignCommand != "" {
		fmt.Printf("Sign With:    %s\n", info.Entitlement.SignCommand)
	}
	fmt.Printf("Workspace:    %s\n", info.Workspace)
	fmt.Printf("Staging Dir:  %s (%s in %s)\n", info.StagingDir, info.CloneMethod, info.CloneDuration.Round(time.Microsecond))
	fmt.Printf("VM Shape:     cpus=%d mem=%dMiB network=%d virtiofs=%d(tag=%s) vsock=%d(port=%d) serial=%d\n",
		info.CPUs, info.MemoryMB, info.NetworkDevices, info.VirtioFSDevices,
		info.VirtioFSTag, info.VsockDevices, info.VsockPort, info.SerialPorts)
	fmt.Printf("VM Config:    validated=%v (%s)\n", info.ConfigValidated, info.ValidationDetail)
	if info.Assets.Ready {
		fmt.Printf("Boot Assets:  kernel=%s (%s), initrd=%s (%s)\n",
			info.Assets.KernelPath, info.Assets.KernelSource, info.Assets.InitrdPath, info.Assets.InitrdSource)
	} else {
		fmt.Printf("Boot Assets:  missing %v\n", info.Assets.Missing)
		fmt.Println("              provide -kernel /path/to/vmlinux -initrd /path/to/initrd.img (or set VZ_KERNEL_PATH / VZ_INITRD_PATH)")
	}
}

func encodeJSON(w *os.File, v any) {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}
