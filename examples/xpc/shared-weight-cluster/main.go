//go:build darwin

// Command shared-weight-cluster is a multi-process zero-copy local inference
// broker demo composing:
//
//   - x/xpctensor:   single 32-64 MiB IOSurface weight slab shared zero-copy across workers
//   - x/ossync:      Shared mmap descriptor rings waking workers without sockets or pipes
//   - x/purgeable:   volatile KV-cache slab pool with kernel purge detection
//   - x/mempressure: memory-pressure controller, watcher, and jetsam footprint reporting
//   - x/enclave:     P-256 key sealing per-tenant KV DEK and signing tenant attestations
//   - x/daemon:      latency-critical anti-App-Nap guard and IOKit sleep assertion
//   - x/workgroup:   P-core worker pinning via os_workgroup and UserInteractive QoS
package main

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/daemon"
	"github.com/tmc/apple/x/enclave"
	"github.com/tmc/apple/x/mempressure"
	"github.com/tmc/apple/x/ossync"
	"github.com/tmc/apple/x/purgeable"
	"github.com/tmc/apple/x/workgroup"
	"github.com/tmc/apple/x/xpctensor"
	"github.com/tmc/apple/x/zerocopy"
)

// ClusterOptions configures a run of the shared-weight-cluster demo.
type ClusterOptions struct {
	Workers     int
	WeightBytes int64
	Jobs        int
	KVSlabs     int
	KVSlabBytes int
}

// ClusterReport records all measured latencies, resource counts, and verified
// invariants from a cluster run.
type ClusterReport struct {
	Workers     int
	WeightBytes int64

	// x/daemon
	DaemonAssertionID uint32
	ServiceStatus     string

	// x/enclave
	EnclaveAvailable         bool
	EnclaveReason            string
	EnclaveHardwareBacked    bool
	EnclaveDEKRoundTrip      bool
	EnclaveEnvelopeRoundTrip bool
	EnclaveSignLatency       time.Duration

	// x/xpctensor broker
	XPCFetchMedian          time.Duration
	XPCBrokerAliased        bool
	XPCBrokerLeaseReclaimed bool

	// Multi-process workers (x/ossync + x/workgroup + IOSurface zero-copy)
	WorkerAttachMedian    time.Duration
	RingWakeMedian        time.Duration
	RingWakeMin           time.Duration
	JobRTTMedian          time.Duration
	JobRTTMin             time.Duration
	AllWorkersAttested    bool
	AllWorkersPinnedPCore bool
	WorkerMaxThreads      uint32
	AllWorkersAliased     bool
	ReverseAliasObserved  bool
	JobsDispatched        int
	JobsCompleted         int

	// SIGKILL fault tolerance
	UseCountBeforeKill    int32
	UseCountAfterKill     int32
	KillReclaimLatency    time.Duration
	PostKillJobsDispatched int
	PostKillJobsCompleted  int
	FinalUseCount         int32
	FinalInUse            bool

	// x/purgeable + x/mempressure
	KVSlabCount          int
	KVSlabBytes          int
	FootprintBeforeShed  uint64
	FootprintAfterShed   uint64
	PressureShedFreed    uint64
	OldMemoryLimit       int64
	NewMemoryLimit       int64
	KVSlabPurgedDetected bool
	KVPoolPurgedCount    uint64
}

func main() {
	role := flag.String("role", "broker", "role to run: broker (parent) or worker (child subprocess)")
	configPath := flag.String("config", "", "worker config path for -role=worker")
	workers := flag.Int("workers", 3, "number of worker subprocesses (2-4)")
	sizeMiB := flag.Int("size-mib", 64, "shared weight slab size in MiB (32-64)")
	jobs := flag.Int("jobs", 24, "number of inference jobs to dispatch before SIGKILL")
	kvSlabs := flag.Int("kv-slabs", 8, "number of 4 MiB purgeable KV-cache slabs")
	flag.Parse()

	switch *role {
	case "broker":
		if *workers < 2 || *workers > 4 {
			log.Fatalf("shared-weight-cluster: -workers must be in [2, 4], got %d", *workers)
		}
		if *sizeMiB < 1 {
			log.Fatalf("shared-weight-cluster: -size-mib must be positive, got %d", *sizeMiB)
		}
		rep, err := runCluster(ClusterOptions{
			Workers:     *workers,
			WeightBytes: int64(*sizeMiB) << 20,
			Jobs:        *jobs,
			KVSlabs:     *kvSlabs,
			KVSlabBytes: 4 << 20,
		})
		if err != nil {
			log.Fatalf("shared-weight-cluster: %v", err)
		}
		printReport(rep)
	case "worker":
		if *configPath == "" {
			log.Fatal("shared-weight-cluster: -config is required for -role=worker")
		}
		if err := runWorker(*configPath); err != nil {
			log.Fatalf("shared-weight-cluster worker: %v", err)
		}
	default:
		log.Fatalf("shared-weight-cluster: unknown -role %q", *role)
	}
}

func printReport(r *ClusterReport) {
	weightMiB := float64(r.WeightBytes) / (1024 * 1024)
	kvTotalMiB := float64(r.KVSlabCount*r.KVSlabBytes) / (1024 * 1024)
	fmt.Printf("shared-weight-cluster (%.0f MiB shared weights, %d workers, %.0f MiB purgeable KV pool)\n",
		weightMiB, r.Workers, kvTotalMiB)
	fmt.Printf("=====================================================================================\n")
	fmt.Printf("[1] x/daemon + x/workgroup (Anti-App-Nap + P-core Pinning)\n")
	fmt.Printf("    Latency-critical guard:   assertion_id=%d service_status=%s\n", r.DaemonAssertionID, r.ServiceStatus)
	fmt.Printf("    Workers P-core pinned:    %v (UserInteractive, max_parallel_threads=%d)\n",
		r.AllWorkersPinnedPCore, r.WorkerMaxThreads)

	fmt.Printf("\n[2] x/enclave (Tenant KV Key Sealing + Attestation)\n")
	if r.EnclaveAvailable {
		fmt.Printf("    Secure Enclave probe:     available=true hardware_backed=%v\n", r.EnclaveHardwareBacked)
	} else {
		fmt.Printf("    Secure Enclave probe:     available=false (ephemeral SecKey fallback; %s)\n", r.EnclaveReason)
	}
	fmt.Printf("    DEK seal/unseal + AEAD:   dek_ok=%v envelope_ok=%v sign=%d µs\n",
		r.EnclaveDEKRoundTrip, r.EnclaveEnvelopeRoundTrip, r.EnclaveSignLatency.Microseconds())
	fmt.Printf("    All workers attested:     %v\n", r.AllWorkersAttested)

	fmt.Printf("\n[3] x/xpctensor + Zero-Copy IOSurface Aliasing (%.0f MiB)\n", weightMiB)
	fmt.Printf("    XPC broker fetch median:  %d µs (aliased=%v disconnect_reclaim=%v)\n",
		r.XPCFetchMedian.Microseconds(), r.XPCBrokerAliased, r.XPCBrokerLeaseReclaimed)
	fmt.Printf("    Worker attach median:     %d µs (IOSurfaceLookup + MTLBuffer wrap)\n",
		r.WorkerAttachMedian.Microseconds())
	fmt.Printf("    Physical aliasing check:  all_workers=%v reverse_write_seen=%v\n",
		r.AllWorkersAliased, r.ReverseAliasObserved)

	fmt.Printf("\n[4] x/ossync Shared mmap Descriptor Rings (Zero Sockets/Pipes)\n")
	fmt.Printf("    Wake latency (med / min): %d µs / %d µs\n",
		r.RingWakeMedian.Microseconds(), r.RingWakeMin.Microseconds())
	fmt.Printf("    Job RTT (med / min):      %d µs / %d µs (%d/%d jobs verified)\n",
		r.JobRTTMedian.Microseconds(), r.JobRTTMin.Microseconds(), r.JobsCompleted, r.JobsDispatched)

	fmt.Printf("\n[5] SIGKILL Fault Tolerance & Lease Reclamation\n")
	fmt.Printf("    Worker 0 SIGKILL:         useCount %d -> %d (reclaimed in %d µs)\n",
		r.UseCountBeforeKill, r.UseCountAfterKill, r.KillReclaimLatency.Microseconds())
	fmt.Printf("    Surviving workers jobs:   %d/%d verified after kill\n",
		r.PostKillJobsCompleted, r.PostKillJobsDispatched)
	fmt.Printf("    Final IOSurface state:    useCount=%d inUse=%v\n", r.FinalUseCount, r.FinalInUse)

	fmt.Printf("\n[6] x/purgeable + x/mempressure (Volatile KV-Cache Shedding)\n")
	fmt.Printf("    Pressure shed (Critical): freed=%.1f MiB (%d slabs marked empty)\n",
		float64(r.PressureShedFreed)/(1024*1024), r.KVSlabCount)
	fmt.Printf("    Physical footprint:       %.1f MiB -> %.1f MiB\n",
		float64(r.FootprintBeforeShed)/(1024*1024), float64(r.FootprintAfterShed)/(1024*1024))
	fmt.Printf("    Go memory limit:          %.0f MiB -> %.0f MiB\n",
		float64(r.OldMemoryLimit)/(1024*1024), float64(r.NewMemoryLimit)/(1024*1024))
	fmt.Printf("    Re-acquire purge detect:  purged=%v (pool_purged_total=%d)\n",
		r.KVSlabPurgedDetected, r.KVPoolPurgedCount)
}

type workerProc struct {
	id         int
	cmd        *exec.Cmd
	reqRing    *ossync.Ring
	respRing   *ossync.Ring
	reqClose   func()
	respClose  func()
	done       chan error
	reclaimed  chan struct{}
	leaseHeld  atomic.Bool
	alive      atomic.Bool
	attachNS   int64
	maxThreads uint32
}

func runCluster(opts ClusterOptions) (*ClusterReport, error) {
	if opts.Workers < 2 {
		opts.Workers = 2
	}
	if opts.WeightBytes <= 0 {
		opts.WeightBytes = 64 << 20
	}
	if opts.Jobs <= 0 {
		opts.Jobs = 12
	}
	if opts.KVSlabs <= 0 {
		opts.KVSlabs = 8
	}
	if opts.KVSlabBytes <= 0 {
		opts.KVSlabBytes = 4 << 20
	}

	rep := &ClusterReport{
		Workers:     opts.Workers,
		WeightBytes: opts.WeightBytes,
		KVSlabCount: opts.KVSlabs,
		KVSlabBytes: opts.KVSlabBytes,
	}

	// Stage 1: Acquire latency-critical anti-App-Nap guard (x/daemon).
	guard, err := daemon.AcquireLatencyCritical("shared-weight-cluster inference broker")
	if err != nil {
		return nil, fmt.Errorf("daemon.AcquireLatencyCritical: %w", err)
	}
	defer guard.Close()
	stopSig := guard.CloseOnSignal(os.Interrupt, syscall.SIGTERM)
	defer stopSig()
	rep.DaemonAssertionID = guard.AssertionID()
	rep.ServiceStatus = daemon.ServiceStatus().String()

	// Stage 2: Enclave P-256 identity & per-tenant KV DEK sealing (x/enclave).
	const tenantID = "tenant-acme-prod"
	probe := enclave.Probe()
	rep.EnclaveAvailable = probe.Available
	rep.EnclaveReason = probe.Reason

	key, err := enclave.Generate(enclave.Options{
		ApplicationTag: []byte("shared-weight-cluster-kv-key"),
	})
	if err != nil {
		return nil, fmt.Errorf("enclave.Generate: %w", err)
	}
	defer key.Close()
	rep.EnclaveHardwareBacked = key.IsHardwareBacked()

	dek := make([]byte, 32)
	if _, err := rand.Read(dek); err != nil {
		return nil, fmt.Errorf("rand.Read DEK: %w", err)
	}
	wrappedDEK, err := key.SealDEK(dek)
	if err != nil {
		return nil, fmt.Errorf("enclave.SealDEK: %w", err)
	}
	unsealedDEK, err := key.UnsealDEK(wrappedDEK)
	if err != nil {
		return nil, fmt.Errorf("enclave.UnsealDEK: %w", err)
	}
	rep.EnclaveDEKRoundTrip = bytes.Equal(dek, unsealedDEK)
	if !rep.EnclaveDEKRoundTrip {
		return nil, errors.New("enclave DEK round-trip mismatch")
	}

	kvAAD := []byte("cluster=shared-weight;tenant=" + tenantID)
	kvMetaPlain := []byte("kv-cache-policy=volatile-fifo;model=llama-fp16-64m")
	sealedMeta, err := enclave.SealPayload(key.PublicKeyBytes(), kvMetaPlain, kvAAD)
	if err != nil {
		return nil, fmt.Errorf("enclave.SealPayload: %w", err)
	}
	openedMeta, err := enclave.OpenPayload(key, sealedMeta, kvAAD)
	if err != nil {
		return nil, fmt.Errorf("enclave.OpenPayload: %w", err)
	}
	rep.EnclaveEnvelopeRoundTrip = bytes.Equal(kvMetaPlain, openedMeta)
	if !rep.EnclaveEnvelopeRoundTrip {
		return nil, errors.New("enclave payload round-trip mismatch")
	}

	// Stage 3: Allocate shared IOSurface weight slab and verify via x/xpctensor.
	pool, err := zerocopy.NewSurfacePool(metal.MTLDeviceObject{})
	if err != nil {
		return nil, fmt.Errorf("zerocopy.NewSurfacePool: %w", err)
	}
	defer pool.Close()

	surf, err := createGlobalLinearSurface(int(opts.WeightBytes))
	if err != nil {
		return nil, err
	}
	defer xpctensor.ReleaseSurface(surf)

	parentSlab, err := pool.Wrap(surf)
	if err != nil {
		return nil, fmt.Errorf("wrap parent surface: %w", err)
	}
	defer parentSlab.Close()

	weightBytes := parentSlab.Bytes()[:opts.WeightBytes]
	seedWeightSlab(weightBytes)

	if err := verifyXPCBrokerPhase(pool, surf, weightBytes, rep); err != nil {
		return nil, fmt.Errorf("xpctensor broker phase: %w", err)
	}

	// Sign tenant attestation binding surface ID, size, weight digest, and DEK hash.
	weightDigest := sha256.Sum256(weightBytes[:min(len(weightBytes), 1<<20)])
	dekHash := sha256.Sum256(wrappedDEK)
	surfID := iosurface.IOSurfaceGetID(surf)
	attestation := formatAttestation(tenantID, surfID, opts.WeightBytes, weightDigest, dekHash)
	attDigest := sha256.Sum256(attestation)
	signStart := time.Now()
	attSig, err := key.Sign(attDigest[:])
	if err != nil {
		return nil, fmt.Errorf("enclave.Sign attestation: %w", err)
	}
	rep.EnclaveSignLatency = time.Since(signStart)

	// Stage 4: Volatile KV-cache slab pool (x/purgeable) + memory pressure (x/mempressure).
	kvPool, err := purgeable.NewPool(purgeable.PoolConfig{
		SlabSize:    opts.KVSlabBytes,
		Capacity:    opts.KVSlabs,
		Preallocate: true,
		Options: purgeable.Options{
			Behavior: purgeable.FIFO,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("purgeable.NewPool: %w", err)
	}
	defer kvPool.Close()

	if err := populateEncryptedKVPool(kvPool, unsealedDEK, opts.KVSlabs); err != nil {
		return nil, fmt.Errorf("populate KV pool: %w", err)
	}

	var (
		lastReportMu sync.Mutex
		lastReport   mempressure.Report
	)
	ctrl := mempressure.NewController(mempressure.Config{
		BaseLimit: 512 << 20,
		WarnLimit: 384 << 20,
		CriticalLimit: 256 << 20,
		OnReport: func(r mempressure.Report) {
			lastReportMu.Lock()
			lastReport = r
			lastReportMu.Unlock()
		},
	})
	defer ctrl.Close()

	ctrl.Register(func(level mempressure.Level) uint64 {
		if level == mempressure.Normal {
			return 0
		}
		stats := kvPool.Stats()
		if stats.Idle == 0 {
			return 0
		}
		if err := kvPool.MarkAllEmpty(); err != nil {
			return 0
		}
		return uint64(stats.Idle * opts.KVSlabBytes)
	})

	watcher := mempressure.NewWatcher(func(level mempressure.Level) {
		ctrl.Handle(level)
	})
	defer watcher.Close()

	// Stage 5: Spawn N worker subprocesses communicating via x/ossync Shared mmap rings.
	tmpDir, err := os.MkdirTemp("", "shared-weight-cluster-*")
	if err != nil {
		return nil, fmt.Errorf("mkdirtemp: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	exe, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("os.Executable: %w", err)
	}

	workers := make([]*workerProc, 0, opts.Workers)
	defer func() {
		for _, w := range workers {
			if w.alive.Load() && w.cmd.Process != nil {
				_ = w.cmd.Process.Kill()
			}
			<-w.done
			<-w.reclaimed
			w.reqClose()
			w.respClose()
		}
	}()

	for i := range opts.Workers {
		w, err := spawnWorker(exe, tmpDir, i, surf, surfID, opts.WeightBytes, tenantID, key.PublicKeyBytes(), attestation, attSig)
		if err != nil {
			return nil, fmt.Errorf("spawn worker %d: %w", i, err)
		}
		workers = append(workers, w)
	}

	// Verify physical zero-copy aliasing across all workers + worker attestation + P-core pinning.
	const (
		forwardSentinelOff = 4096
		reverseSentinelOff = 8192
		forwardSentinelVal = uint64(0x0123456789ABCDEF)
		reverseSentinelVal = uint64(0xCAFEBABE12345678)
	)
	origForward := binary.LittleEndian.Uint64(weightBytes[forwardSentinelOff : forwardSentinelOff+8])
	binary.LittleEndian.PutUint64(weightBytes[forwardSentinelOff:forwardSentinelOff+8], forwardSentinelVal)

	allAttested := true
	allPCore := true
	allAliased := true
	attachSamples := make([]time.Duration, 0, len(workers))

	for idx, w := range workers {
		res, _, err := sendJob(w, jobDesc{
			Op:          opVerifyAlias,
			JobID:       uint32(idx + 1),
			SentinelOff: forwardSentinelOff,
		})
		if err != nil {
			binary.LittleEndian.PutUint64(weightBytes[forwardSentinelOff:forwardSentinelOff+8], origForward)
			return nil, fmt.Errorf("worker %d forward alias check: %w", w.id, err)
		}
		if res.Status != statusOK || res.SentinelVal != forwardSentinelVal {
			allAliased = false
		}
		if res.Flags&flagAttested == 0 {
			allAttested = false
		}
		if res.Flags&flagPCoreQoS == 0 || workgroup.QoSClass(res.QoSClass) != workgroup.UserInteractive {
			allPCore = false
		}
		w.attachNS = res.AttachNS
		w.maxThreads = res.MaxThreads
		attachSamples = append(attachSamples, time.Duration(res.AttachNS))
		if res.MaxThreads > rep.WorkerMaxThreads {
			rep.WorkerMaxThreads = res.MaxThreads
		}
	}
	binary.LittleEndian.PutUint64(weightBytes[forwardSentinelOff:forwardSentinelOff+8], origForward)

	// Reverse aliasing: worker 0 writes into its MTLBuffer; broker observes it directly.
	revRes, _, err := sendJob(workers[0], jobDesc{
		Op:          opVerifyAlias,
		JobID:       100,
		SentinelOff: reverseSentinelOff,
		SentinelVal: reverseSentinelVal,
		WriteBack:   1,
	})
	if err != nil {
		return nil, fmt.Errorf("worker 0 reverse alias check: %w", err)
	}
	gotReverse := binary.LittleEndian.Uint64(weightBytes[reverseSentinelOff : reverseSentinelOff+8])
	rep.ReverseAliasObserved = revRes.Status == statusOK && gotReverse == reverseSentinelVal

	slices.Sort(attachSamples)
	rep.WorkerAttachMedian = attachSamples[len(attachSamples)/2]
	rep.AllWorkersAttested = allAttested
	rep.AllWorkersPinnedPCore = allPCore
	rep.AllWorkersAliased = allAliased

	// Dispatch inference jobs round-robin across all N workers over x/ossync Shared mmap rings.
	const sliceLen = 64 << 10 // 64 KiB weight window per inference job
	wakeSamples := make([]time.Duration, 0, opts.Jobs)
	rttSamples := make([]time.Duration, 0, opts.Jobs)
	rep.JobsDispatched = opts.Jobs

	for j := range opts.Jobs {
		w := workers[j%len(workers)]
		off := (uint64(j) * sliceLen) % uint64(opts.WeightBytes-sliceLen)
		wantSum := weightSliceChecksum(weightBytes[off : off+sliceLen])

		res, rtt, err := sendJob(w, jobDesc{
			Op:     opInfer,
			JobID:  uint32(1000 + j),
			Offset: off,
			Length: sliceLen,
		})
		if err != nil {
			return nil, fmt.Errorf("job %d on worker %d: %w", j, w.id, err)
		}
		if res.Status != statusOK || res.Checksum != wantSum {
			return nil, fmt.Errorf("job %d checksum mismatch: got %#x, want %#x", j, res.Checksum, wantSum)
		}
		rep.JobsCompleted++
		wakeSamples = append(wakeSamples, time.Duration(res.WakeNS))
		rttSamples = append(rttSamples, rtt)
	}
	slices.Sort(wakeSamples)
	slices.Sort(rttSamples)
	rep.RingWakeMin = wakeSamples[0]
	rep.RingWakeMedian = wakeSamples[len(wakeSamples)/2]
	rep.JobRTTMin = rttSamples[0]
	rep.JobRTTMedian = rttSamples[len(rttSamples)/2]

	// Stage 6: Simulate SIGKILL of worker 0 and verify immediate lease reclamation
	// while surviving workers keep processing jobs.
	rep.UseCountBeforeKill = iosurface.IOSurfaceGetUseCount(surf)
	victim := workers[0]
	killStart := time.Now()
	if err := victim.cmd.Process.Signal(syscall.SIGKILL); err != nil {
		return nil, fmt.Errorf("sigkill worker 0: %w", err)
	}
	select {
	case <-victim.reclaimed:
		rep.KillReclaimLatency = time.Since(killStart)
	case <-time.After(5 * time.Second):
		return nil, errors.New("timed out waiting for SIGKILL worker lease reclaim")
	}
	rep.UseCountAfterKill = iosurface.IOSurfaceGetUseCount(surf)

	surviving := workers[1:]
	postKillJobs := len(surviving) * 4
	rep.PostKillJobsDispatched = postKillJobs
	for j := range postKillJobs {
		w := surviving[j%len(surviving)]
		off := (uint64(j+opts.Jobs) * sliceLen) % uint64(opts.WeightBytes-sliceLen)
		wantSum := weightSliceChecksum(weightBytes[off : off+sliceLen])
		res, _, err := sendJob(w, jobDesc{
			Op:     opInfer,
			JobID:  uint32(2000 + j),
			Offset: off,
			Length: sliceLen,
		})
		if err != nil {
			return nil, fmt.Errorf("post-kill job %d on worker %d: %w", j, w.id, err)
		}
		if res.Status != statusOK || res.Checksum != wantSum {
			return nil, fmt.Errorf("post-kill job %d checksum mismatch", j)
		}
		rep.PostKillJobsCompleted++
	}

	// Stage 7: Simulated memory pressure shedding on idle x/purgeable KV slabs.
	watcher.Notify(mempressure.Critical)
	lastReportMu.Lock()
	shedRep := lastReport
	lastReportMu.Unlock()

	rep.FootprintBeforeShed = shedRep.FootprintBefore
	rep.FootprintAfterShed = shedRep.FootprintAfter
	rep.PressureShedFreed = shedRep.FreedBytes
	rep.OldMemoryLimit = shedRep.OldMemoryLimit
	rep.NewMemoryLimit = shedRep.NewMemoryLimit

	reacqSlab, purged, err := kvPool.Acquire()
	if err != nil {
		return nil, fmt.Errorf("kvPool.Acquire after pressure: %w", err)
	}
	rep.KVSlabPurgedDetected = purged
	rep.KVPoolPurgedCount = kvPool.Stats().Purged
	_ = kvPool.Release(reacqSlab, purgeable.FIFO)
	watcher.Notify(mempressure.Normal)

	// Stage 8: Graceful shutdown of surviving workers and final zero-leak check.
	for _, w := range surviving {
		_, _, _ = sendJob(w, jobDesc{Op: opShutdown, JobID: 9999})
		select {
		case <-w.reclaimed:
		case <-time.After(5 * time.Second):
			if w.cmd.Process != nil {
				_ = w.cmd.Process.Kill()
			}
			<-w.reclaimed
		}
	}
	rep.FinalUseCount = iosurface.IOSurfaceGetUseCount(surf)
	rep.FinalInUse = iosurface.IOSurfaceIsInUse(surf)

	return rep, nil
}

func verifyXPCBrokerPhase(pool *zerocopy.SurfacePool, surf iosurface.IOSurfaceRef, weightBytes []byte, rep *ClusterReport) error {
	disconnected := make(chan []string, 1)
	broker, err := xpctensor.NewBroker(xpctensor.BrokerOptions{
		OnPeerDisconnect: func(_ uint64, released []string) {
			disconnected <- released
		},
	})
	if err != nil {
		return fmt.Errorf("NewBroker: %w", err)
	}
	defer broker.Close()

	desc := xpctensor.TensorDesc{
		Name:       "weights.fp16.shared",
		Shape:      []int64{int64(len(weightBytes)) / (8192 * 2), 8192},
		DType:      xpctensor.DTypeFloat16,
		ByteLength: int64(len(weightBytes)),
	}
	if err := broker.Register(desc, surf); err != nil {
		return fmt.Errorf("broker.Register: %w", err)
	}
	ep, err := broker.Endpoint()
	if err != nil {
		return fmt.Errorf("broker.Endpoint: %w", err)
	}
	client, err := xpctensor.ConnectEndpoint(ep, xpctensor.ClientOptions{Pool: pool})
	if err != nil {
		return fmt.Errorf("ConnectEndpoint: %w", err)
	}

	ctx := context.Background()
	samples := make([]time.Duration, 0, 3)
	for i := range 3 {
		start := time.Now()
		ten, err := client.Fetch(ctx, desc.Name)
		elapsed := time.Since(start)
		if err != nil {
			_ = client.Close()
			return fmt.Errorf("Fetch[%d]: %w", i, err)
		}
		if i == 0 {
			if err := ten.Verify(); err != nil {
				_ = ten.Close()
				_ = client.Close()
				return fmt.Errorf("tensor.Verify: %w", err)
			}
			if err := zerocopy.Check(weightBytes, ten.Bytes()); err != nil {
				_ = ten.Close()
				_ = client.Close()
				return fmt.Errorf("zerocopy.Check: %w", err)
			}
			rep.XPCBrokerAliased = true
		}
		samples = append(samples, elapsed)
		_ = ten.Close()
	}
	slices.Sort(samples)
	rep.XPCFetchMedian = samples[len(samples)/2]

	// Hold a lease and abruptly close the XPC client to prove kernel-backed
	// lease reclamation.
	held, err := client.Fetch(ctx, desc.Name)
	if err != nil {
		_ = client.Close()
		return fmt.Errorf("Fetch held: %w", err)
	}
	_ = client.Close()

	select {
	case released := <-disconnected:
		rep.XPCBrokerLeaseReclaimed = len(released) == 1 && released[0] == desc.Name &&
			broker.LeaseCount(desc.Name) == 0 && iosurface.IOSurfaceGetUseCount(surf) == 0
	case <-time.After(5 * time.Second):
		_ = held.Close()
		return errors.New("timed out waiting for XPC broker disconnect reclaim")
	}
	_ = held.Close()
	return nil
}

func spawnWorker(
	exe, tmpDir string,
	id int,
	surf iosurface.IOSurfaceRef,
	surfID uint32,
	weightBytes int64,
	tenantID string,
	pubKey, attestation, sig []byte,
) (*workerProc, error) {
	reqPath := filepath.Join(tmpDir, fmt.Sprintf("worker-%d-req.shm", id))
	respPath := filepath.Join(tmpDir, fmt.Sprintf("worker-%d-resp.shm", id))

	reqRing, reqClose, err := createSharedRing(reqPath, ringCapacity, ringSlotSize)
	if err != nil {
		return nil, fmt.Errorf("create req ring: %w", err)
	}
	respRing, respClose, err := createSharedRing(respPath, ringCapacity, ringSlotSize)
	if err != nil {
		reqClose()
		return nil, fmt.Errorf("create resp ring: %w", err)
	}

	cfgPath := filepath.Join(tmpDir, fmt.Sprintf("worker-%d.json", id))
	cfgBytes, err := json.Marshal(workerConfig{
		WorkerID:     id,
		SurfaceID:    surfID,
		WeightBytes:  weightBytes,
		ReqRingPath:  reqPath,
		RespRingPath: respPath,
		TenantID:     tenantID,
		PubKey:       pubKey,
		Attestation:  attestation,
		Signature:    sig,
	})
	if err != nil {
		reqClose()
		respClose()
		return nil, err
	}
	if err := os.WriteFile(cfgPath, cfgBytes, 0o600); err != nil {
		reqClose()
		respClose()
		return nil, err
	}

	cmd := exec.Command(exe, "-role=worker", "-config="+cfgPath)
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		reqClose()
		respClose()
		return nil, err
	}

	// Acquire the worker's IOSurface lease and release it automatically in the
	// supervisor goroutine as soon as the worker exits (gracefully or SIGKILL).
	iosurface.IOSurfaceIncrementUseCount(surf)
	w := &workerProc{
		id:        id,
		cmd:       cmd,
		reqRing:   reqRing,
		respRing:  respRing,
		reqClose:  reqClose,
		respClose: respClose,
		done:      make(chan error, 1),
		reclaimed: make(chan struct{}),
	}
	w.leaseHeld.Store(true)
	w.alive.Store(true)

	go func() {
		err := cmd.Wait()
		w.alive.Store(false)
		if w.leaseHeld.CompareAndSwap(true, false) {
			iosurface.IOSurfaceDecrementUseCount(surf)
		}
		close(w.reclaimed)
		w.done <- err
	}()

	return w, nil
}

func sendJob(w *workerProc, req jobDesc) (jobResult, time.Duration, error) {
	var reqBuf [ringSlotSize]byte
	var respBuf [ringSlotSize]byte

	req.SentNS = time.Now().UnixNano()
	req.encode(reqBuf[:])

	start := time.Now()
	if err := w.reqRing.PushTimeout(reqBuf[:], 5*time.Second); err != nil {
		return jobResult{}, 0, fmt.Errorf("push job %d: %w", req.JobID, err)
	}
	if err := w.respRing.PopTimeout(respBuf[:], 5*time.Second); err != nil {
		return jobResult{}, 0, fmt.Errorf("pop result %d: %w", req.JobID, err)
	}
	rtt := time.Since(start)
	res := decodeJobResult(respBuf[:])
	if res.JobID != req.JobID {
		return res, rtt, fmt.Errorf("job ID mismatch: got %d, want %d", res.JobID, req.JobID)
	}
	return res, rtt, nil
}

func createSharedRing(path string, capacity, slotSize int) (*ossync.Ring, func(), error) {
	size := ossync.RingSize(capacity, slotSize)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0o600)
	if err != nil {
		return nil, nil, err
	}
	if err := f.Truncate(int64(size)); err != nil {
		_ = f.Close()
		return nil, nil, err
	}
	data, err := syscall.Mmap(int(f.Fd()), 0, size, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		_ = f.Close()
		return nil, nil, err
	}
	ring, err := ossync.InitRing(data, capacity, slotSize, ossync.Shared)
	if err != nil {
		_ = syscall.Munmap(data)
		_ = f.Close()
		return nil, nil, err
	}
	cleanup := func() {
		_ = syscall.Munmap(data)
		_ = f.Close()
	}
	return ring, cleanup, nil
}

func populateEncryptedKVPool(kvPool *purgeable.Pool, dek []byte, count int) error {
	block, err := aes.NewCipher(dek)
	if err != nil {
		return err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}
	nonce := make([]byte, gcm.NonceSize())
	plain := make([]byte, 4096)
	for i := range plain {
		plain[i] = byte(i*31 + 7)
	}

	slabs := make([]*purgeable.Slab, 0, count)
	for i := range count {
		s, _, err := kvPool.Acquire()
		if err != nil {
			for _, held := range slabs {
				_ = kvPool.Release(held, purgeable.FIFO)
			}
			return err
		}
		binary.LittleEndian.PutUint64(nonce[:8], uint64(i+1))
		ct := gcm.Seal(nil, nonce, plain, nil)
		b := s.Bytes()
		// Touch every page of the slab so its physical pages are faulted in
		// before marking volatile for memory-pressure shedding.
		for off := 0; off+len(ct) <= len(b); off += 16384 {
			copy(b[off:], ct)
		}
		slabs = append(slabs, s)
	}
	for _, s := range slabs {
		if err := kvPool.Release(s, purgeable.FIFO); err != nil {
			return err
		}
	}
	return nil
}

func seedWeightSlab(b []byte) {
	// Touch every 16 KiB page with deterministic FP16-like weight words.
	for off := 0; off+8 <= len(b); off += 4096 {
		binary.LittleEndian.PutUint64(b[off:off+8], uint64(off)*0x9E3779B97F4A7C15^0x5A5A5A5A5A5A5A5A)
	}
}

// createGlobalLinearSurface allocates a linear IOSurface with IOSurfaceIsGlobal
// set so worker subprocesses can attach zero-copy via IOSurfaceLookup(id)
// without requiring a LaunchAgent MachService registration.
func createGlobalLinearSurface(allocSize int) (iosurface.IOSurfaceRef, error) {
	cfLib, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	if err != nil {
		return 0, fmt.Errorf("dlopen CoreFoundation: %w", err)
	}
	var cfRelease func(uintptr)
	purego.RegisterLibFunc(&cfRelease, cfLib, "CFRelease")

	cfTrue := uintptr(corefoundation.KCFBooleanTrue)
	cfStr := func(s string) uintptr {
		return uintptr(corefoundation.CFStringCreateWithCString(0, s, 0x08000100))
	}
	cfInt := func(v int) uintptr {
		val := int64(v)
		return uintptr(corefoundation.CFNumberCreate(0, corefoundation.KCFNumberSInt64Type, unsafe.Pointer(&val)))
	}

	keys := [7]uintptr{
		cfStr("IOSurfaceWidth"),
		cfStr("IOSurfaceHeight"),
		cfStr("IOSurfaceBytesPerElement"),
		cfStr("IOSurfaceBytesPerRow"),
		cfStr("IOSurfaceAllocSize"),
		cfStr("IOSurfacePixelFormat"),
		cfStr("IOSurfaceIsGlobal"),
	}
	values := [7]uintptr{
		cfInt(allocSize),
		cfInt(1),
		cfInt(1),
		cfInt(allocSize),
		cfInt(allocSize),
		cfInt(0),
		cfTrue,
	}
	dict := corefoundation.CFDictionaryCreate(
		0,
		unsafe.Pointer(&keys[0]),
		unsafe.Pointer(&values[0]),
		len(keys),
		nil,
		nil,
	)
	surf := iosurface.IOSurfaceCreate(corefoundation.CFDictionaryRef(dict))
	cfRelease(uintptr(dict))
	for i := range keys {
		cfRelease(keys[i])
		if i < 6 {
			cfRelease(values[i])
		}
	}
	if surf == 0 {
		return 0, fmt.Errorf("IOSurfaceCreate(%d bytes, global) failed", allocSize)
	}
	return surf, nil
}
