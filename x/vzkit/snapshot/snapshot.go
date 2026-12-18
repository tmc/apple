//go:build darwin

package snapshot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	pvz "github.com/tmc/apple/private/virtualization"
	vz "github.com/tmc/apple/virtualization"
	"github.com/tmc/apple/x/vzkit/vm"
)

var (
	// ErrSaveOptionsUnavailable reports that the private
	// _VZVirtualMachineSaveOptions class is not available on this OS.
	ErrSaveOptionsUnavailable = errors.New("private save options class unavailable")
	// ErrSaveWithOptionsUnsupported reports that the VM does not respond to
	// _saveMachineStateToURL:options:completionHandler:.
	ErrSaveWithOptionsUnsupported = errors.New("private save with options selector unavailable")
)

// SaveOptions configures private VM state saving via
// _saveMachineStateToURL:options:completionHandler:.
type SaveOptions struct {
	Compress bool
	Encrypt  bool
}

// CanSaveWithOptions reports whether machine supports saving state with
// private SaveOptions on this host.
func CanSaveWithOptions(machine vz.VZVirtualMachine) bool {
	if machine.ID == 0 {
		return false
	}
	if pvz.GetVZVirtualMachineSaveOptionsClass().Class() == 0 {
		return false
	}
	return pvz.VZVirtualMachine{VZVirtualMachine: machine}.CanSaveMachineStateToURLOptionsCompletionHandler()
}

// SaveMachineStateWithOptions saves machine state to url using the private
// _saveMachineStateToURL:options:completionHandler: selector.
//
// If the private class or selector is unavailable, it returns
// ErrSaveOptionsUnavailable or ErrSaveWithOptionsUnsupported without hanging.
// If ctx expires before completion, it returns ctx.Err(); callers must not
// retry to the same URL or resume the VM while the save may still be running.
func SaveMachineStateWithOptions(ctx context.Context, machine vz.VZVirtualMachine, queue *vm.Queue, url foundation.NSURL, opts SaveOptions) error {
	if machine.ID == 0 {
		return errors.New("virtual machine is nil")
	}
	if queue == nil || queue.Queue().Handle() == 0 {
		return errors.New("queue is nil")
	}
	if url.ID == 0 {
		return errors.New("save url is nil")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	rawOpts := pvz.NewVZVirtualMachineSaveOptions()
	if rawOpts.ID == 0 {
		return ErrSaveOptionsUnavailable
	}
	defer rawOpts.Release()
	if opts.Compress {
		rawOpts.SetCompress(true)
	}
	if opts.Encrypt {
		rawOpts.SetEncrypt(true)
	}

	done := newCompletion()
	var callErr error
	queue.Sync(func() {
		pvm := pvz.VZVirtualMachine{VZVirtualMachine: machine}
		if !pvm.CanSaveMachineStateToURLOptionsCompletionHandler() {
			callErr = ErrSaveWithOptionsUnsupported
			return
		}
		callErr = pvm.SaveMachineStateToURLOptionsCompletionHandler(url, rawOpts, func(err error) {
			done.Deliver(&err)
		})
	})
	if callErr != nil {
		callErr = fmt.Errorf("save machine state with options: %w", callErr)
	}
	result, err := done.Wait(ctx, callErr)
	if err != nil {
		return err
	}
	if *result != nil {
		return fmt.Errorf("save machine state with options: %w", *result)
	}
	return nil
}

// The generated block retains an NSError for the caller. Release it if the
// caller has already stopped waiting when the callback arrives.
func newCompletion() *objcresult.Result[error] {
	return objcresult.New(func(err *error) {
		if e, ok := (*err).(*foundation.NSError); ok {
			e.Release()
		}
	})
}

// Meta is the on-disk metadata format for VM state snapshots.
type Meta struct {
	Name     string    `json:"name"`
	Created  time.Time `json:"created"`
	Size     int64     `json:"size"`
	VMState  string    `json:"vmState"`
	FilePath string    `json:"filePath"`
}

// Manager handles VM state snapshot operations.
type Manager struct {
	vmDir string
}

// NewManager creates a snapshot manager for vmDir.
func NewManager(vmDir string) *Manager {
	return &Manager{vmDir: vmDir}
}

func (m *Manager) snapshotsDir() string {
	return filepath.Join(m.vmDir, "snapshots")
}

func (m *Manager) snapshotPath(name string) string {
	return filepath.Join(m.snapshotsDir(), name+".vmstate")
}

func (m *Manager) metadataPath(name string) string {
	return filepath.Join(m.snapshotsDir(), name+".json")
}

func (m *Manager) ensureDir() error {
	return os.MkdirAll(m.snapshotsDir(), 0755)
}

// Save saves the current VM state to a named snapshot. If Save pauses the VM,
// it resumes it after the save completes, even on failure. A timeout leaves
// the VM paused because the save may still be writing the snapshot.
func (m *Manager) Save(machine vz.VZVirtualMachine, queue *vm.Queue, name string) error {
	return m.save(machine, queue, name, time.Minute)
}

func (m *Manager) save(machine vz.VZVirtualMachine, queue *vm.Queue, name string, timeout time.Duration) error {
	if err := m.ensureDir(); err != nil {
		return fmt.Errorf("create snapshots directory: %w", err)
	}
	state := vm.State(queue, machine)
	wasPaused := state == vz.VZVirtualMachineStatePaused
	if state == vz.VZVirtualMachineStateRunning {
		errCh := make(chan error, 1)
		queue.Sync(func() {
			machine.PauseWithCompletionHandler(func(err error) {
				errCh <- err
			})
		})
		if err := <-errCh; err != nil {
			return fmt.Errorf("pause VM: %w", err)
		}
	} else if state != vz.VZVirtualMachineStatePaused {
		return fmt.Errorf("VM must be running or paused to save snapshot (current state: %s)", state.String())
	}

	saveURL := foundation.NewNSURLFileURLWithPath(m.snapshotPath(name))
	defer saveURL.Release()
	done := newCompletion()
	queue.Sync(func() {
		machine.SaveMachineStateToURLCompletionHandler(saveURL, func(err error) {
			done.Deliver(&err)
		})
	})
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	result, err := done.Wait(ctx, nil)
	if err != nil {
		return fmt.Errorf("save snapshot timed out: %w", err)
	}

	var saveErr error
	if *result != nil {
		saveErr = fmt.Errorf("save snapshot: %w", *result)
	} else {
		saveErr = m.writeMetadata(name)
	}
	if !wasPaused {
		resumeErrCh := make(chan error, 1)
		queue.Sync(func() {
			machine.ResumeWithCompletionHandler(func(err error) {
				resumeErrCh <- err
			})
		})
		if err := <-resumeErrCh; err != nil {
			return errors.Join(saveErr, fmt.Errorf("resume VM after snapshot: %w", err))
		}
	}
	return saveErr
}

func (m *Manager) writeMetadata(name string) error {
	path := m.snapshotPath(name)
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("stat snapshot: %w", err)
	}
	meta := Meta{
		Name:     name,
		Created:  time.Now(),
		Size:     info.Size(),
		VMState:  "paused",
		FilePath: path,
	}
	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return fmt.Errorf("encode snapshot metadata: %w", err)
	}
	if err := os.WriteFile(m.metadataPath(name), data, 0644); err != nil {
		return fmt.Errorf("write snapshot metadata: %w", err)
	}
	return nil
}

// Restore restores a VM from a previously saved snapshot.
func (m *Manager) Restore(machine vz.VZVirtualMachine, queue *vm.Queue, name string) error {
	snapshotFile := m.snapshotPath(name)
	if _, err := os.Stat(snapshotFile); os.IsNotExist(err) {
		return fmt.Errorf("snapshot '%s' not found", name)
	}
	state := vm.State(queue, machine)
	if state != vz.VZVirtualMachineStateStopped {
		return fmt.Errorf("VM must be stopped to restore snapshot (current state: %s)", state.String())
	}

	restoreURL := foundation.NewNSURLFileURLWithPath(snapshotFile)
	defer restoreURL.Release()
	done := newCompletion()
	queue.Sync(func() {
		machine.RestoreMachineStateFromURLCompletionHandler(restoreURL, func(err error) {
			done.Deliver(&err)
		})
	})
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	result, err := done.Wait(ctx, nil)
	if err != nil {
		return fmt.Errorf("restore snapshot timed out: %w", err)
	}
	if *result != nil {
		return fmt.Errorf("restore snapshot: %w", *result)
	}
	return nil
}

// List returns all available snapshots sorted by creation time.
func (m *Manager) List() ([]Meta, error) {
	dir := m.snapshotsDir()
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return nil, nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read snapshots directory: %w", err)
	}
	var snapshots []Meta
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) != ".vmstate" {
			continue
		}
		name := entry.Name()[:len(entry.Name())-8]
		var info Meta
		metaPath := m.metadataPath(name)
		if metaBytes, err := os.ReadFile(metaPath); err == nil {
			json.Unmarshal(metaBytes, &info)
		}
		if info.Name == "" {
			info.Name = name
		}
		if fileInfo, err := entry.Info(); err == nil {
			info.Size = fileInfo.Size()
			if info.Created.IsZero() {
				info.Created = fileInfo.ModTime()
			}
		}
		info.FilePath = filepath.Join(dir, entry.Name())
		snapshots = append(snapshots, info)
	}
	sort.Slice(snapshots, func(i, j int) bool {
		return snapshots[i].Created.After(snapshots[j].Created)
	})
	return snapshots, nil
}

// Delete removes a named snapshot.
func (m *Manager) Delete(name string) error {
	snapshotFile := m.snapshotPath(name)
	if _, err := os.Stat(snapshotFile); os.IsNotExist(err) {
		return fmt.Errorf("snapshot '%s' not found", name)
	}
	if err := os.Remove(snapshotFile); err != nil {
		return fmt.Errorf("remove snapshot file: %w", err)
	}
	os.Remove(m.metadataPath(name))
	return nil
}
