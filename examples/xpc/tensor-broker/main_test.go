//go:build darwin

package main

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	// Support os.Args[0] re-exec when running under `go test`.
	for i, arg := range os.Args {
		if arg == "-role=client" {
			var sock string
			for _, a := range os.Args[i+1:] {
				if len(a) > len("-sock=") && a[:len("-sock=")] == "-sock=" {
					sock = a[len("-sock="):]
				}
			}
			if err := runClient(sock); err != nil {
				os.Exit(2)
			}
			os.Exit(0)
		}
	}
	os.Exit(m.Run())
}

func TestTensorBrokerEndToEnd(t *testing.T) {
	res, err := runDemo(64<<20, 3)
	if err != nil {
		t.Fatalf("runDemo(64 MiB): %v", err)
	}
	if !res.XPCAliased {
		t.Error("expected XPC broker zero-copy aliasing")
	}
	if !res.XPCDisconnectClean {
		t.Error("expected XPC broker disconnect lease cleanup")
	}
	if !res.CrossProcAliased {
		t.Error("expected cross-process parent->child memory aliasing")
	}
	if !res.ChildWriteObserved {
		t.Error("expected cross-process child->parent sentinel visibility")
	}
	if res.UseCountBeforeKill < 1 {
		t.Errorf("UseCountBeforeKill = %d, want >= 1", res.UseCountBeforeKill)
	}
	if res.UseCountAfterKill != 0 || res.InUseAfterKill {
		t.Errorf("after SIGKILL: useCount=%d inUse=%v, want 0 / false",
			res.UseCountAfterKill, res.InUseAfterKill)
	}
	if res.SpeedupVsUDS <= 1.0 {
		t.Errorf("expected zero-copy handoff faster than UDS 64 MiB copy, got speedup %.2fx", res.SpeedupVsUDS)
	}

	t.Logf("XPC Fetch median=%dµs min=%dµs | Cross-proc attach median=%dµs (lookup=%dµs wrap=%dµs) | UDS 64MiB copy=%.2fms (%.1f MiB/s) | Speedup=%.1fx | SIGKILL cleanup=%dµs",
		res.XPCFetchMedian.Microseconds(),
		res.XPCFetchMin.Microseconds(),
		res.CrossProcAttachMedian.Microseconds(),
		res.CrossProcLookupMedian.Microseconds(),
		res.CrossProcWrapMedian.Microseconds(),
		float64(res.UDSCopyMedian.Microseconds())/1000.0,
		res.UDSCopyMiBPerSec,
		res.SpeedupVsUDS,
		res.KillCleanupLatency.Microseconds(),
	)
}
