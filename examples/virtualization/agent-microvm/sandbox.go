//go:build darwin

package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	vz "github.com/tmc/apple/virtualization"
	"github.com/tmc/apple/x/vzkit"
)

const (
	defaultCPUs         = 2
	defaultMemoryMB     = 512
	defaultWorkspaceTag = "workspace"
	defaultVsockPort    = 5000
	defaultCmdLine      = "console=hvc0 panic=-1 quiet"
)

// SandboxConfig configures a network-less Linux tool-execution microVM.
type SandboxConfig struct {
	Workspace         string
	StageParent       string
	WorkspaceTag      string
	CPUs              uint
	MemoryMB          uint64
	KernelPath        string
	InitrdPath        string
	CmdLine           string
	VsockPort         uint32
	ReadOnlyWorkspace bool
	StateDir          string
}

func (c SandboxConfig) withDefaults() SandboxConfig {
	if c.WorkspaceTag == "" {
		c.WorkspaceTag = defaultWorkspaceTag
	}
	if c.CPUs == 0 {
		c.CPUs = defaultCPUs
	}
	if c.MemoryMB == 0 {
		c.MemoryMB = defaultMemoryMB
	}
	if c.CmdLine == "" {
		c.CmdLine = defaultCmdLine
	}
	if c.VsockPort == 0 {
		c.VsockPort = defaultVsockPort
	}
	return c
}

// HostCapabilities captures Apple Virtualization.framework limits on this Mac.
type HostCapabilities struct {
	Supported    bool   `json:"supported"`
	MinCPUs      uint   `json:"min_cpus"`
	MaxCPUs      uint   `json:"max_cpus"`
	MinMemoryMB  uint64 `json:"min_memory_mb"`
	MaxMemoryMB  uint64 `json:"max_memory_mb"`
	NestedVirtOK bool   `json:"nested_virtualization_supported"`
}

// QueryHostCapabilities queries Apple Virtualization.framework host limits.
func QueryHostCapabilities() HostCapabilities {
	vmClass := vz.GetVZVirtualMachineClass()
	cfgClass := vz.GetVZVirtualMachineConfigurationClass()
	return HostCapabilities{
		Supported:    vmClass.IsSupported(),
		MinCPUs:      cfgClass.MinimumAllowedCPUCount(),
		MaxCPUs:      cfgClass.MaximumAllowedCPUCount(),
		MinMemoryMB:  cfgClass.MinimumAllowedMemorySize() / (1024 * 1024),
		MaxMemoryMB:  cfgClass.MaximumAllowedMemorySize() / (1024 * 1024),
		NestedVirtOK: vz.GetVZGenericPlatformConfigurationClass().IsNestedVirtualizationSupported(),
	}
}

// SandboxInfo is a structured inspection view of a configured microVM sandbox.
type SandboxInfo struct {
	Workspace          string            `json:"workspace"`
	StagingDir         string            `json:"staging_dir"`
	CloneMethod        CloneMethod       `json:"clone_method"`
	CloneDuration      time.Duration     `json:"clone_duration_ns"`
	CPUs               uint              `json:"cpus"`
	MemoryMB           uint64            `json:"memory_mb"`
	NetworkDevices     int               `json:"network_devices"`
	VirtioFSDevices    int               `json:"virtiofs_devices"`
	VirtioFSTag        string            `json:"virtiofs_tag"`
	VsockDevices       int               `json:"vsock_devices"`
	VsockPort          uint32            `json:"vsock_port"`
	SerialPorts        int               `json:"serial_ports"`
	KernelPath         string            `json:"kernel_path,omitempty"`
	InitrdPath         string            `json:"initrd_path,omitempty"`
	ConfigValidated    bool              `json:"config_validated"`
	ValidationDetail   string            `json:"validation_detail,omitempty"`
	Host               HostCapabilities  `json:"host"`
	Entitlement        EntitlementStatus `json:"entitlement"`
	Assets             AssetStatus       `json:"assets"`
}

// RunResult holds the output and filesystem diff from executing a command in the sandbox.
type RunResult struct {
	Command      string        `json:"command"`
	SerialOutput string        `json:"serial_output,omitempty"`
	VsockOutput  string        `json:"vsock_output,omitempty"`
	Duration     time.Duration `json:"duration_ns"`
	Diff         *DiffReport   `json:"diff"`
}

// Sandbox encapsulates a network-less Linux microVM configuration and its
// APFS copy-on-write workspace staging overlay.
type Sandbox struct {
	cfg      SandboxConfig
	overlay  *Overlay
	vmConfig vz.VZVirtualMachineConfiguration
	stateDir string
	ownsTemp bool

	// Pipe pair wired to the VirtioSerial console (host reads from consoleOutR,
	// writes to consoleInW; VM reads from consoleInR, writes to consoleOutW).
	consoleInR  *os.File
	consoleInW  *os.File
	consoleOutR *os.File
	consoleOutW *os.File
}

// NewSandbox stages workspace into an isolated APFS clonefile (or copied) overlay
// and constructs a network-less VZVirtualMachineConfiguration backed by x/vzkit.
//
// If cfg.KernelPath is empty, the overlay is still created and inspected, and
// vmConfig is left unbuilt until boot assets are supplied.
func NewSandbox(cfg SandboxConfig) (*Sandbox, error) {
	cfg = cfg.withDefaults()
	if cfg.Workspace == "" {
		return nil, errors.New("sandbox: workspace directory is required")
	}

	overlay, err := NewOverlay(cfg.Workspace, cfg.StageParent)
	if err != nil {
		return nil, fmt.Errorf("sandbox: stage workspace: %w", err)
	}

	stateDir := cfg.StateDir
	ownsTemp := false
	if stateDir == "" {
		stateDir, err = os.MkdirTemp("", "agent-microvm-state-*")
		if err != nil {
			_ = overlay.Close()
			return nil, fmt.Errorf("sandbox: create state dir: %w", err)
		}
		ownsTemp = true
	}

	sb := &Sandbox{
		cfg:      cfg,
		overlay:  overlay,
		stateDir: stateDir,
		ownsTemp: ownsTemp,
	}

	if cfg.KernelPath != "" {
		if err := sb.buildVMConfig(); err != nil {
			_ = sb.Close()
			return nil, err
		}
	}

	return sb, nil
}

// buildVMConfig constructs the network-less Linux microVM configuration using x/vzkit.
func (s *Sandbox) buildVMConfig() error {
	inR, inW, err := os.Pipe()
	if err != nil {
		return fmt.Errorf("sandbox: serial stdin pipe: %w", err)
	}
	outR, outW, err := os.Pipe()
	if err != nil {
		inR.Close()
		inW.Close()
		return fmt.Errorf("sandbox: serial stdout pipe: %w", err)
	}
	s.consoleInR, s.consoleInW = inR, inW
	s.consoleOutR, s.consoleOutW = outR, outW

	disableNested := false
	linuxCfg := vzkit.LinuxVMConfig{
		CPUs:                 s.cfg.CPUs,
		MemoryBytes:          s.cfg.MemoryMB * 1024 * 1024,
		RootfsMode:           vzkit.NoRootfs,
		KernelPath:           s.cfg.KernelPath,
		InitrdPath:           s.cfg.InitrdPath,
		CmdLine:              s.cfg.CmdLine,
		StateDir:             s.stateDir,
		NestedVirtualization: &disableNested,
		Headless:             true,
		// Explicitly omit any network device: safe coding-agent tool jail.
		Network: vzkit.NetworkConfig{Mode: vzkit.NetworkModeNone},
		Volumes: []vzkit.VolumeMount{
			{
				HostPath: s.overlay.StagingDir,
				Tag:      s.cfg.WorkspaceTag,
				ReadOnly: s.cfg.ReadOnlyWorkspace,
			},
		},
	}

	vmCfg, err := vzkit.BuildLinuxVMConfig(linuxCfg)
	if err != nil {
		return fmt.Errorf("sandbox: build linux vm config: %w", err)
	}

	// Replace the default stdio serial port with our dedicated pipe pair so
	// guest console output is captured cleanly without touching the host TTY.
	serialPort, err := vzkit.CreateSerialConsole(int(inR.Fd()), int(outW.Fd()))
	if err != nil {
		return fmt.Errorf("sandbox: create serial console: %w", err)
	}
	vmCfg.SetSerialPorts([]vz.VZSerialPortConfiguration{
		serialPort.VZSerialPortConfiguration,
	})

	// Enforce the network-less invariant defensively.
	if n := len(vmCfg.NetworkDevices()); n != 0 {
		return fmt.Errorf("sandbox: security invariant violated: expected 0 network devices, got %d", n)
	}

	s.vmConfig = vmCfg
	return nil
}

// Overlay returns the sandbox's staged filesystem overlay.
func (s *Sandbox) Overlay() *Overlay {
	return s.overlay
}

// VMConfig returns the underlying VZVirtualMachineConfiguration.
func (s *Sandbox) VMConfig() vz.VZVirtualMachineConfiguration {
	return s.vmConfig
}

// Validate checks both security invariants (zero network devices, VirtioFS
// workspace share, vsock and serial present) and Virtualization.framework's
// ValidateWithError.
func (s *Sandbox) Validate() error {
	if s.vmConfig.ID == 0 {
		return errors.New("sandbox: VM configuration not built (provide -kernel)")
	}
	if n := len(s.vmConfig.NetworkDevices()); n != 0 {
		return fmt.Errorf("sandbox: expected 0 network devices, got %d", n)
	}
	if n := len(s.vmConfig.DirectorySharingDevices()); n == 0 {
		return errors.New("sandbox: missing VirtioFS workspace share")
	}
	if n := len(s.vmConfig.SocketDevices()); n == 0 {
		return errors.New("sandbox: missing VirtioSocket (vsock) device")
	}
	if n := len(s.vmConfig.SerialPorts()); n == 0 {
		return errors.New("sandbox: missing VirtioSerial console device")
	}
	return vzkit.ValidateConfig(s.vmConfig)
}

// Inspect returns a structured snapshot of the sandbox configuration, host
// capabilities, entitlement status, and boot asset discovery.
func (s *Sandbox) Inspect() SandboxInfo {
	info := SandboxInfo{
		Workspace:     s.overlay.Workspace,
		StagingDir:    s.overlay.StagingDir,
		CloneMethod:   s.overlay.CloneMethod,
		CloneDuration: s.overlay.CloneDuration,
		CPUs:          s.cfg.CPUs,
		MemoryMB:      s.cfg.MemoryMB,
		VirtioFSTag:   s.cfg.WorkspaceTag,
		VsockPort:     s.cfg.VsockPort,
		KernelPath:    s.cfg.KernelPath,
		InitrdPath:    s.cfg.InitrdPath,
		Host:          QueryHostCapabilities(),
		Entitlement:   CheckEntitlement(),
		Assets:        DiscoverAssets(s.cfg.KernelPath, s.cfg.InitrdPath),
	}
	if s.vmConfig.ID != 0 {
		info.NetworkDevices = len(s.vmConfig.NetworkDevices())
		info.VirtioFSDevices = len(s.vmConfig.DirectorySharingDevices())
		info.VsockDevices = len(s.vmConfig.SocketDevices())
		info.SerialPorts = len(s.vmConfig.SerialPorts())
		if err := s.Validate(); err != nil {
			info.ValidationDetail = err.Error()
		} else {
			info.ConfigValidated = true
			info.ValidationDetail = "valid"
		}
	} else {
		info.ValidationDetail = "skipped (no kernel provided)"
	}
	return info
}

// Run boots the network-less microVM, dispatches command over vsock/serial,
// stops the VM, and returns the resulting staged overlay diff.
//
// It checks virtualization entitlement and boot assets first, returning an
// actionable error when either is missing.
func (s *Sandbox) Run(ctx context.Context, command string) (*RunResult, error) {
	ent := CheckEntitlement()
	if !ent.VirtualizationSupported {
		return nil, errors.New("sandbox: Apple Virtualization.framework is not supported on this host")
	}
	if !ent.HasVirtualizationEntitlement {
		return nil, fmt.Errorf("sandbox: binary lacks %s entitlement; sign with:\n  %s\n(or pass -auto-sign)",
			virtualizationEntitlementKey, ent.SignCommand)
	}
	if s.vmConfig.ID == 0 {
		return nil, errors.New("sandbox: cannot boot microVM without -kernel (and -initrd)")
	}
	if err := s.Validate(); err != nil {
		return nil, fmt.Errorf("sandbox: validate config: %w", err)
	}

	start := time.Now()
	queue := vzkit.NewQueue("com.tmc.apple.agent-microvm")
	machine := vzkit.CreateVM(s.vmConfig, queue)
	if machine.ID == 0 {
		return nil, errors.New("sandbox: VZVirtualMachine allocation failed")
	}

	startErrCh := make(chan error, 1)
	vzkit.StartVM(queue, machine, func(err error) {
		startErrCh <- err
	})

	select {
	case err := <-startErrCh:
		if err != nil {
			return nil, fmt.Errorf("sandbox: start VM: %w", err)
		}
	case <-ctx.Done():
		return nil, fmt.Errorf("sandbox: start VM cancelled: %w", ctx.Err())
	}

	// Capture serial output in background while the guest runs.
	var serialBuf bytes.Buffer
	serialDone := make(chan struct{})
	go func() {
		defer close(serialDone)
		if s.consoleOutR != nil {
			_, _ = io.Copy(&serialBuf, s.consoleOutR)
		}
	}()

	// Wire vsock listener on s.cfg.VsockPort so a guest init agent can connect
	// back, receive the command, execute it against /workspace, and return output.
	var vsockBuf bytes.Buffer
	if mgr, err := vzkit.NewVsockManager(machine); err == nil {
		mgr.DispatchFunc = queue.Sync
		if ln, err := mgr.Listen(s.cfg.VsockPort); err == nil {
			defer ln.Close()
			go func() {
				conn, err := ln.Accept()
				if err != nil {
					return
				}
				defer conn.Close()
				if command != "" {
					_, _ = io.WriteString(conn, command+"\n")
				}
				_, _ = io.Copy(&vsockBuf, conn)
			}()
		}
	}

	// Wait for VM to exit or context cancellation.
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
waitLoop:
	for {
		select {
		case <-ctx.Done():
			break waitLoop
		case <-ticker.C:
			st := vzkit.VMState(queue, machine)
			if st == vz.VZVirtualMachineStateStopped || st == vz.VZVirtualMachineStateError {
				break waitLoop
			}
		}
	}

	if vzkit.CanStop(queue, machine) {
		stopCh := make(chan error, 1)
		vzkit.StopVM(queue, machine, func(err error) { stopCh <- err })
		select {
		case <-stopCh:
		case <-time.After(2 * time.Second):
		}
	}

	if s.consoleOutW != nil {
		_ = s.consoleOutW.Close()
		s.consoleOutW = nil
	}
	<-serialDone

	diff, err := s.overlay.Diff()
	if err != nil {
		return nil, fmt.Errorf("sandbox: compute overlay diff: %w", err)
	}

	return &RunResult{
		Command:      command,
		SerialOutput: serialBuf.String(),
		VsockOutput:  vsockBuf.String(),
		Duration:     time.Since(start),
		Diff:         diff,
	}, nil
}

// Diff computes the current filesystem delta between host workspace and staging overlay.
func (s *Sandbox) Diff() (*DiffReport, error) {
	return s.overlay.Diff()
}

// Apply commits the reviewed diff report into the host workspace.
func (s *Sandbox) Apply(report *DiffReport) error {
	return s.overlay.Apply(report)
}

// Close releases pipes, temporary state, and the staging overlay.
func (s *Sandbox) Close() error {
	var errs []error
	for _, f := range []*os.File{s.consoleInR, s.consoleInW, s.consoleOutR, s.consoleOutW} {
		if f != nil {
			if err := f.Close(); err != nil && !errors.Is(err, os.ErrClosed) {
				errs = append(errs, err)
			}
		}
	}
	s.consoleInR, s.consoleInW, s.consoleOutR, s.consoleOutW = nil, nil, nil, nil
	if s.overlay != nil {
		if err := s.overlay.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if s.ownsTemp && s.stateDir != "" {
		if err := os.RemoveAll(s.stateDir); err != nil {
			errs = append(errs, err)
		}
		s.stateDir = ""
	}
	return errors.Join(errs...)
}

// Ensure filepath is used cleanly if needed.
var _ = filepath.Clean
