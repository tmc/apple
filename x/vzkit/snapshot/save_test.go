//go:build darwin

package snapshot

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	vz "github.com/tmc/apple/virtualization"
	"github.com/tmc/apple/x/vzkit/vm"
)

// A local receiver runs the generated completion handlers without a guest.
type saveMachine struct {
	paused, failPause, failSave, failResume bool
	restore, failRestore                    bool
	pauses, saves, resumes                  atomic.Int32
	pending                                 chan objc.Block
	cancel                                  context.CancelFunc
}

// Objective-C method implementations live for the life of the process.
// Share one class and remove each receiver's test state at cleanup.
var machines sync.Map // objc.ID -> *saveMachine

var machineClass = sync.OnceValues(func() (objc.Class, error) {
	machine := func(id objc.ID) *saveMachine {
		m, _ := machines.Load(id)
		return m.(*saveMachine)
	}
	complete := func(block objc.ID, fail bool) {
		var errID objc.ID
		if fail {
			err := foundation.NewNSErrorWithDomainCodeUserInfo("snapshot.test", 1, foundation.NSDictionary{})
			defer err.Release()
			errID = err.ID
		}
		objc.Block(block).Invoke(errID)
	}
	return objc.RegisterClass("VZKitTestSnapshot", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: objc.Sel("state"), Fn: func(self objc.ID, _ objc.SEL) int {
			m := machine(self)
			if m.restore {
				return int(vz.VZVirtualMachineStateStopped)
			}
			if m.paused {
				return int(vz.VZVirtualMachineStatePaused)
			}
			return int(vz.VZVirtualMachineStateRunning)
		}},
		{Cmd: objc.Sel("pauseWithCompletionHandler:"), Fn: func(self objc.ID, _ objc.SEL, block objc.ID) {
			m := machine(self)
			m.pauses.Add(1)
			complete(block, m.failPause)
		}},
		{Cmd: objc.Sel("saveMachineStateToURL:completionHandler:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID, block objc.ID) {
			m := machine(self)
			m.saves.Add(1)
			if m.pending != nil {
				m.pending <- objc.Block(block).Copy()
				return
			}
			complete(block, m.failSave)
		}},
		{Cmd: objc.Sel("_saveMachineStateToURL:options:completionHandler:"), Fn: func(self objc.ID, _ objc.SEL, _, _, block objc.ID) {
			m := machine(self)
			m.pending <- objc.Block(block).Copy()
			m.cancel()
		}},
		{Cmd: objc.Sel("resumeWithCompletionHandler:"), Fn: func(self objc.ID, _ objc.SEL, block objc.ID) {
			m := machine(self)
			m.resumes.Add(1)
			complete(block, m.failResume)
		}},
		{Cmd: objc.Sel("restoreMachineStateFromURL:completionHandler:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID, block objc.ID) {
			complete(block, machine(self).failRestore)
		}},
	})
})

func (m *saveMachine) receiver(t *testing.T) vz.VZVirtualMachine {
	t.Helper()
	class, err := machineClass()
	if err != nil {
		t.Fatal(err)
	}
	id := objc.Send[objc.ID](objc.ID(class), objc.Sel("new"))
	if id == 0 {
		t.Fatal("could not create VM receiver")
	}
	machines.Store(id, m)
	t.Cleanup(func() {
		machines.Delete(id)
		objc.Send[struct{}](id, objc.Sel("release"))
	})
	return vz.VZVirtualMachineFromID(id)
}

func TestSave(t *testing.T) {
	queue := vm.NewQueue("com.tmc.apple.vzkit.snapshot.save")
	defer queue.Queue().Release()
	for _, tt := range []struct {
		name                               string
		machine                            *saveMachine
		badMetadata                        bool
		wantErr                            string
		wantPauses, wantSaves, wantResumes int32
	}{
		{"running", &saveMachine{}, false, "", 1, 1, 1},
		{"paused", &saveMachine{paused: true}, false, "", 0, 1, 0},
		{"pause error", &saveMachine{failPause: true}, false, "pause VM", 1, 0, 0},
		{"save error", &saveMachine{failSave: true}, false, "save snapshot", 1, 1, 1},
		{"paused save error", &saveMachine{paused: true, failSave: true}, false, "save snapshot", 0, 1, 0},
		{"metadata error", &saveMachine{}, true, "write snapshot metadata", 1, 1, 1},
		{"resume error", &saveMachine{failResume: true}, false, "resume VM", 1, 1, 1},
		{"metadata and resume errors", &saveMachine{failResume: true}, true, "write snapshot metadata", 1, 1, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m := NewManager(t.TempDir())
			if err := m.ensureDir(); err != nil {
				t.Fatal(err)
			}
			if tt.badMetadata {
				if err := os.Mkdir(m.metadataPath("one"), 0700); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(m.snapshotPath("one"), []byte("state"), 0600); err != nil {
				t.Fatal(err)
			}
			s := tt.machine
			err := m.Save(s.receiver(t), queue, "one")
			var native *foundation.NSError
			if errors.As(err, &native) {
				defer native.Release()
			}
			if tt.wantErr == "" {
				if err != nil {
					t.Errorf("Save: %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Save = %v, want error containing %q", err, tt.wantErr)
			}
			if s.failResume && (native == nil || !strings.Contains(err.Error(), "resume VM")) {
				t.Errorf("missing resume failure in %v", err)
			}
			if tt.badMetadata {
				var pathErr *os.PathError
				if !errors.As(err, &pathErr) || pathErr.Path != m.metadataPath("one") {
					t.Errorf("missing metadata path error in %v", err)
				}
			}
			p, n, r := s.pauses.Load(), s.saves.Load(), s.resumes.Load()
			if p != tt.wantPauses || n != tt.wantSaves || r != tt.wantResumes {
				t.Errorf("pause/save/resume = %d/%d/%d, want %d/%d/%d", p, n, r, tt.wantPauses, tt.wantSaves, tt.wantResumes)
			}
			if !tt.badMetadata {
				data, err := os.ReadFile(m.metadataPath("one"))
				if s.failPause || s.failSave {
					if !errors.Is(err, os.ErrNotExist) {
						t.Errorf("metadata after failed save: %v", err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				var meta Meta
				if err := json.Unmarshal(data, &meta); err != nil {
					t.Fatal(err)
				}
				if meta.Name != "one" || meta.Size != 5 || meta.FilePath != m.snapshotPath("one") {
					t.Errorf("metadata = %+v", meta)
				}
			}
		})
	}
}

func TestSaveMissingStateFile(t *testing.T) {
	queue := vm.NewQueue("com.tmc.apple.vzkit.snapshot.missing")
	defer queue.Queue().Release()
	s := new(saveMachine)
	m := NewManager(t.TempDir())
	err := m.Save(s.receiver(t), queue, "one")
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Save without a state file = %v, want file not found", err)
	}
	if s.resumes.Load() != 1 {
		t.Fatal("VM did not resume after stat failure")
	}
}

func TestSaveTimeout(t *testing.T) {
	queue := vm.NewQueue("com.tmc.apple.vzkit.snapshot.timeout")
	defer queue.Queue().Release()
	s := &saveMachine{pending: make(chan objc.Block, 1)}
	m := NewManager(t.TempDir())
	err := m.save(s.receiver(t), queue, "one", 0)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Save = %v, want deadline exceeded", err)
	}
	if s.pauses.Load() != 1 || s.resumes.Load() != 0 {
		t.Fatal("VM must remain paused while the save is pending")
	}

	s.completeLate(t)
	if s.resumes.Load() != 0 {
		t.Fatal("late callback resumed the VM after Save returned")
	}
}

func TestSaveWithOptionsCanceled(t *testing.T) {
	queue := vm.NewQueue("com.tmc.apple.vzkit.snapshot.cancel")
	defer queue.Queue().Release()
	url := foundation.NewNSURLFileURLWithPath(t.TempDir() + "/state.vmstate")
	defer url.Release()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	s := &saveMachine{pending: make(chan objc.Block, 1), cancel: cancel}
	err := SaveMachineStateWithOptions(ctx, s.receiver(t), queue, url, SaveOptions{})
	if errors.Is(err, ErrSaveOptionsUnavailable) {
		t.Skip(err)
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("SaveMachineStateWithOptions = %v, want context canceled", err)
	}
	s.completeLate(t)
}

// There is no longer a waiting caller to release the error retained by
// the generated block.
func (s *saveMachine) completeLate(t *testing.T) {
	t.Helper()
	var block objc.Block
	select {
	case block = <-s.pending:
	default:
		t.Fatal("save was never submitted")
	}
	defer block.Release()
	late := foundation.NewNSErrorWithDomainCodeUserInfo("snapshot.test", 2, foundation.NSDictionary{})
	defer late.Release()
	refs := func() int { return objc.Send[int](late.ID, objc.Sel("retainCount")) }
	before := refs()
	block.Invoke(late.ID)
	if n := refs() - before; n != 0 {
		t.Errorf("late error gained %d references, want 0", n)
	}
}

func TestRestore(t *testing.T) {
	queue := vm.NewQueue("com.tmc.apple.vzkit.snapshot.restore")
	defer queue.Queue().Release()
	m := NewManager(t.TempDir())
	if err := m.ensureDir(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(m.snapshotPath("one"), []byte("state"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, fail := range []bool{false, true} {
		s := &saveMachine{restore: true, failRestore: fail}
		err := m.Restore(s.receiver(t), queue, "one")
		var native *foundation.NSError
		if errors.As(err, &native) {
			defer native.Release()
		}
		if fail && native == nil || !fail && err != nil {
			t.Errorf("Restore with fail=%t returned %v", fail, err)
		}
	}
}
