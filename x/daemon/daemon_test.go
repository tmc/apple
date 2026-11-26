//go:build darwin

package daemon_test

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"testing"

	"github.com/tmc/apple/x/daemon"
)

func TestBeginActivityAndEndIdempotent(t *testing.T) {
	if _, err := daemon.BeginActivity(daemon.UserInitiated, ""); err == nil {
		t.Fatal("BeginActivity with empty reason succeeded, want error")
	}

	opts := daemon.UserInitiated | daemon.LatencyCritical | daemon.IdleSystemSleepDisabled | daemon.AutomaticTerminationDisabled
	act, err := daemon.BeginActivity(opts, "daemon_test activity")
	if err != nil {
		t.Fatalf("BeginActivity: %v", err)
	}
	if act.Options() != opts {
		t.Errorf("Options() = %#x, want %#x", act.Options(), opts)
	}
	if act.Reason() != "daemon_test activity" {
		t.Errorf("Reason() = %q, want %q", act.Reason(), "daemon_test activity")
	}

	// Concurrent and repeated End must be safe and idempotent.
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := act.End(); err != nil {
				t.Errorf("End() error = %v", err)
			}
		}()
	}
	wg.Wait()

	var nilAct *daemon.Activity
	if err := nilAct.End(); err != nil {
		t.Errorf("nil Activity.End() = %v, want nil", err)
	}
}

func TestAcquireSleepAssertionAndRelease(t *testing.T) {
	if _, err := daemon.AcquireSleepAssertion("BogusKind", "test"); err == nil {
		t.Fatal("AcquireSleepAssertion with invalid kind succeeded, want error")
	}
	if _, err := daemon.AcquireSleepAssertion(daemon.PreventUserIdleSystemSleep, ""); err == nil {
		t.Fatal("AcquireSleepAssertion with empty name succeeded, want error")
	}

	for _, kind := range []daemon.SleepAssertionKind{
		daemon.PreventUserIdleSystemSleep,
		daemon.PreventSystemSleep,
	} {
		t.Run(string(kind), func(t *testing.T) {
			name := fmt.Sprintf("daemon_test %s pid=%d", kind, os.Getpid())
			assn, err := daemon.AcquireSleepAssertion(kind, name)
			if err != nil {
				t.Fatalf("AcquireSleepAssertion(%s): %v", kind, err)
			}
			if assn.ID() == 0 {
				t.Fatalf("Assertion.ID() = 0, want non-zero")
			}
			if assn.Kind() != kind {
				t.Errorf("Kind() = %q, want %q", assn.Kind(), kind)
			}
			if assn.Name() != name {
				t.Errorf("Name() = %q, want %q", assn.Name(), name)
			}

			// Concurrent and repeated Release must be safe and idempotent.
			var wg sync.WaitGroup
			for range 8 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					if err := assn.Release(); err != nil {
						t.Errorf("Release() error = %v", err)
					}
				}()
			}
			wg.Wait()
		})
	}

	var nilAssn *daemon.Assertion
	if err := nilAssn.Release(); err != nil {
		t.Errorf("nil Assertion.Release() = %v, want nil", err)
	}
}

func TestGuardLifecycleAndPMSet(t *testing.T) {
	reason := fmt.Sprintf("daemon_test guard pid=%d", os.Getpid())
	g, err := daemon.AcquireLatencyCritical(reason)
	if err != nil {
		t.Fatalf("AcquireLatencyCritical: %v", err)
	}
	defer g.Close()

	if g.Activity() == nil {
		t.Fatal("Guard.Activity() is nil")
	}
	if g.Assertion() == nil {
		t.Fatal("Guard.Assertion() is nil")
	}
	id := g.AssertionID()
	if id == 0 {
		t.Fatal("Guard.AssertionID() = 0, want non-zero")
	}

	stop := g.CloseOnSignal(syscall.SIGUSR1)
	defer stop()

	// Verify the assertion is visible in pmset -g assertions.
	out, err := exec.Command("pmset", "-g", "assertions").Output()
	if err != nil {
		t.Fatalf("pmset -g assertions: %v", err)
	}
	pidTag := fmt.Sprintf("pid %d(", os.Getpid())
	if !strings.Contains(string(out), reason) || !strings.Contains(string(out), pidTag) {
		t.Errorf("pmset -g assertions while held did not contain %q for %s\noutput:\n%s", reason, pidTag, out)
	}

	// Close concurrently from multiple goroutines.
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := g.Close(); err != nil {
				t.Errorf("Guard.Close() = %v", err)
			}
		}()
	}
	wg.Wait()

	// Verify the assertion disappeared from pmset -g assertions.
	after, err := exec.Command("pmset", "-g", "assertions").Output()
	if err != nil {
		t.Fatalf("pmset -g assertions after Close: %v", err)
	}
	if strings.Contains(string(after), reason) {
		t.Errorf("pmset -g assertions still contains %q after Close()\noutput:\n%s", reason, after)
	}

	var nilGuard *daemon.Guard
	if err := nilGuard.Close(); err != nil {
		t.Errorf("nil Guard.Close() = %v, want nil", err)
	}
}

func TestServiceStatus(t *testing.T) {
	st := daemon.ServiceStatus()
	if st.String() == "" {
		t.Fatalf("ServiceStatus().String() is empty (status=%d)", st)
	}
	t.Logf("ServiceStatus() = %s (%d)", st, st)

	if got := daemon.AgentStatus(""); got != daemon.StatusNotFound {
		t.Errorf("AgentStatus(\"\") = %s, want not-found", got)
	}
	if got := daemon.DaemonStatus(""); got != daemon.StatusNotFound {
		t.Errorf("DaemonStatus(\"\") = %s, want not-found", got)
	}
	if got := daemon.AgentStatus("com.example.nonexistent.agent.plist"); got != daemon.StatusNotFound {
		t.Errorf("AgentStatus(nonexistent) = %s, want not-found", got)
	}
	if got := daemon.DaemonStatus("com.example.nonexistent.daemon.plist"); got != daemon.StatusNotFound {
		t.Errorf("DaemonStatus(nonexistent) = %s, want not-found", got)
	}
}
