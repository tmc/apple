//go:build darwin

package main

import (
	"crypto/sha256"
	"os"
	"strings"
	"testing"

	"github.com/tmc/apple/x/enclave"
)

func TestMain(m *testing.M) {
	// Support os.Args[0] -role=worker re-exec under `go test`.
	for i, arg := range os.Args {
		if arg == "-role=worker" {
			var cfgPath string
			for _, a := range os.Args[i+1:] {
				if v, ok := strings.CutPrefix(a, "-config="); ok {
					cfgPath = v
				}
			}
			if err := runWorker(cfgPath); err != nil {
				os.Exit(2)
			}
			os.Exit(0)
		}
	}
	os.Exit(m.Run())
}

func TestSharedWeightClusterEndToEnd(t *testing.T) {
	rep, err := runCluster(ClusterOptions{
		Workers:     3,
		WeightBytes: 64 << 20,
		Jobs:        18,
		KVSlabs:     8,
		KVSlabBytes: 4 << 20,
	})
	if err != nil {
		t.Fatalf("runCluster: %v", err)
	}

	if rep.DaemonAssertionID == 0 {
		t.Error("expected non-zero daemon IOKit assertion ID")
	}
	if !rep.EnclaveDEKRoundTrip || !rep.EnclaveEnvelopeRoundTrip {
		t.Errorf("enclave round-trip failed: dek=%v envelope=%v",
			rep.EnclaveDEKRoundTrip, rep.EnclaveEnvelopeRoundTrip)
	}
	if !rep.XPCBrokerAliased || !rep.XPCBrokerLeaseReclaimed {
		t.Errorf("xpctensor broker checks failed: aliased=%v reclaimed=%v",
			rep.XPCBrokerAliased, rep.XPCBrokerLeaseReclaimed)
	}
	if !rep.AllWorkersAttested {
		t.Error("expected all workers to verify x/enclave tenant attestation")
	}
	if !rep.AllWorkersPinnedPCore {
		t.Error("expected all workers to run pinned at UserInteractive QoS")
	}
	if !rep.AllWorkersAliased || !rep.ReverseAliasObserved {
		t.Errorf("zero-copy aliasing failed: all_workers=%v reverse=%v",
			rep.AllWorkersAliased, rep.ReverseAliasObserved)
	}
	if rep.JobsCompleted != rep.JobsDispatched {
		t.Errorf("JobsCompleted = %d, want %d", rep.JobsCompleted, rep.JobsDispatched)
	}
	if rep.UseCountBeforeKill != 3 {
		t.Errorf("UseCountBeforeKill = %d, want 3", rep.UseCountBeforeKill)
	}
	if rep.UseCountAfterKill != 2 {
		t.Errorf("UseCountAfterKill = %d, want 2", rep.UseCountAfterKill)
	}
	if rep.PostKillJobsCompleted != rep.PostKillJobsDispatched {
		t.Errorf("PostKillJobsCompleted = %d, want %d",
			rep.PostKillJobsCompleted, rep.PostKillJobsDispatched)
	}
	if rep.FinalUseCount != 0 || rep.FinalInUse {
		t.Errorf("final IOSurface state: useCount=%d inUse=%v, want 0 / false",
			rep.FinalUseCount, rep.FinalInUse)
	}
	if rep.PressureShedFreed == 0 || !rep.KVSlabPurgedDetected || rep.KVPoolPurgedCount == 0 {
		t.Errorf("KV pressure shedding failed: freed=%d purged=%v count=%d",
			rep.PressureShedFreed, rep.KVSlabPurgedDetected, rep.KVPoolPurgedCount)
	}

	t.Logf("daemon_assertion=%d | xpc_fetch=%dµs | worker_attach=%dµs | ring_wake=%dµs (min %dµs) | rtt=%dµs | sigkill_reclaim=%dµs | kv_shed=%.1fMiB",
		rep.DaemonAssertionID,
		rep.XPCFetchMedian.Microseconds(),
		rep.WorkerAttachMedian.Microseconds(),
		rep.RingWakeMedian.Microseconds(),
		rep.RingWakeMin.Microseconds(),
		rep.JobRTTMedian.Microseconds(),
		rep.KillReclaimLatency.Microseconds(),
		float64(rep.PressureShedFreed)/(1024*1024),
	)
}

func TestAttestationRejectsTampering(t *testing.T) {
	key, err := enclave.Generate(enclave.Options{})
	if err != nil {
		t.Fatalf("enclave.Generate: %v", err)
	}
	defer key.Close()

	att := formatAttestation("tenant-test", 42, 64<<20, [32]byte{1}, [32]byte{2})
	digest := sha256.Sum256(att)
	sig, err := key.Sign(digest[:])
	if err != nil {
		t.Fatalf("key.Sign: %v", err)
	}

	if err := verifyAttestation(key.PublicKeyBytes(), att, sig); err != nil {
		t.Fatalf("verifyAttestation(valid) = %v", err)
	}

	badAtt := append([]byte(nil), att...)
	badAtt[0] ^= 0x01
	if err := verifyAttestation(key.PublicKeyBytes(), badAtt, sig); err == nil {
		t.Fatal("verifyAttestation accepted tampered attestation")
	}

	badSig := append([]byte(nil), sig...)
	badSig[len(badSig)-1] ^= 0x01
	if err := verifyAttestation(key.PublicKeyBytes(), att, badSig); err == nil {
		t.Fatal("verifyAttestation accepted tampered signature")
	}
}
