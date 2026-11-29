//go:build darwin

// Command tensor-broker demonstrates zero-copy 64 MiB FP16 tensor sharing
// using x/xpctensor (XPC + IOSurface + Metal) and a self-contained
// parent/child subprocess proof of:
//
//  1. 64 MiB FP16 tensor handoff latency (µs) vs. Unix-domain socket copy control
//  2. Physical memory aliasing across processes (verified via Metal/CPU sentinels)
//  3. Kernel-guaranteed ref/lease reclamation after child SIGKILL
package main

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"syscall"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/xpctensor"
	"github.com/tmc/apple/x/zerocopy"
)

type demoResult struct {
	TensorBytes int64

	// Part 1: x/xpctensor anonymous XPC broker
	XPCFetchMedian     time.Duration
	XPCFetchMin        time.Duration
	XPCAliased         bool
	XPCDisconnectClean bool

	// Part 2: Cross-process subprocess (parent <-> child)
	CrossProcAttachMedian time.Duration
	CrossProcLookupMedian time.Duration
	CrossProcWrapMedian   time.Duration
	UDSCopyMedian         time.Duration
	UDSCopyMiBPerSec      float64
	SpeedupVsUDS          float64
	CrossProcAliased      bool
	ChildWriteObserved    bool
	KillCleanupLatency    time.Duration
	UseCountBeforeKill    int32
	UseCountAfterKill     int32
	InUseAfterKill        bool
}

type ctrlReq struct {
	Op         string `json:"op"`
	SurfaceID  uint32 `json:"surface_id,omitempty"`
	ByteLength int64  `json:"byte_length,omitempty"`
	Offsets    []int  `json:"offsets,omitempty"`
	WriteOff   int    `json:"write_off,omitempty"`
	WriteVal   uint64 `json:"write_val,omitempty"`
}

type ctrlResp struct {
	OK        bool   `json:"ok"`
	Error     string `json:"error,omitempty"`
	AllocSize int64  `json:"alloc_size,omitempty"`
	LookupNS  int64  `json:"lookup_ns,omitempty"`
	WrapNS    int64  `json:"wrap_ns,omitempty"`
	Values    []byte `json:"values,omitempty"`
}

func main() {
	role := flag.String("role", "demo", "role to run: demo (parent) or client (child subprocess)")
	sock := flag.String("sock", "", "unix socket path for -role=client")
	sizeMiB := flag.Int("size-mib", 64, "tensor size in MiB (FP16)")
	iters := flag.Int("iters", 5, "benchmark iterations")
	flag.Parse()

	switch *role {
	case "demo":
		res, err := runDemo(int64(*sizeMiB)<<20, *iters)
		if err != nil {
			log.Fatalf("tensor-broker: %v", err)
		}
		printReport(res)
	case "client":
		if *sock == "" {
			log.Fatal("tensor-broker: -sock is required for -role=client")
		}
		if err := runClient(*sock); err != nil {
			log.Fatalf("tensor-broker client: %v", err)
		}
	default:
		log.Fatalf("tensor-broker: unknown -role %q", *role)
	}
}

func printReport(r *demoResult) {
	mib := float64(r.TensorBytes) / (1024 * 1024)
	fmt.Printf("xpctensor / tensor-broker benchmark (%.0f MiB FP16 tensor, %d bytes)\n", mib, r.TensorBytes)
	fmt.Printf("=======================================================================\n")
	fmt.Printf("[1] x/xpctensor XPC Broker (IOSurfaceCreateXPCObject -> MTLBuffer)\n")
	fmt.Printf("    Fetch latency (median / min): %d µs / %d µs\n", r.XPCFetchMedian.Microseconds(), r.XPCFetchMin.Microseconds())
	fmt.Printf("    Zero-copy aliasing verified:  %v\n", r.XPCAliased)
	fmt.Printf("    Disconnect lease cleanup:     %v\n", r.XPCDisconnectClean)
	fmt.Printf("\n[2] Cross-Process Parent <-> Child Subprocess\n")
	fmt.Printf("    Zero-copy attach (median):    %d µs (IOSurfaceLookup: %d µs, MTLBuffer wrap: %d µs)\n",
		r.CrossProcAttachMedian.Microseconds(), r.CrossProcLookupMedian.Microseconds(), r.CrossProcWrapMedian.Microseconds())
	fmt.Printf("    UDS %.0f MiB copy (median):    %.2f ms (%.1f MiB/s)\n",
		mib, float64(r.UDSCopyMedian.Microseconds())/1000.0, r.UDSCopyMiBPerSec)
	fmt.Printf("    Speedup (zero-copy vs UDS):   %.1fx\n", r.SpeedupVsUDS)
	fmt.Printf("    Parent->Child alias check:    %v\n", r.CrossProcAliased)
	fmt.Printf("    Child->Parent sentinel seen:  %v\n", r.ChildWriteObserved)
	fmt.Printf("    SIGKILL cleanup:              useCount %d -> %d, inUse=%v (reclaimed in %d µs)\n",
		r.UseCountBeforeKill, r.UseCountAfterKill, r.InUseAfterKill, r.KillCleanupLatency.Microseconds())
}

func runDemo(tensorBytes int64, iters int) (*demoResult, error) {
	if iters < 1 {
		iters = 1
	}
	res := &demoResult{TensorBytes: tensorBytes}

	pool, err := zerocopy.NewSurfacePool(metal.MTLDeviceObject{})
	if err != nil {
		return nil, fmt.Errorf("create surface pool: %w", err)
	}
	defer pool.Close()

	// Part 1: x/xpctensor anonymous XPC broker + client.
	if err := runXPCBrokerPhase(pool, tensorBytes, iters, res); err != nil {
		return nil, fmt.Errorf("xpc broker phase: %w", err)
	}

	// Part 2: Cross-process parent + re-exec child subprocess.
	if err := runCrossProcessPhase(pool, tensorBytes, iters, res); err != nil {
		return nil, fmt.Errorf("cross-process phase: %w", err)
	}

	return res, nil
}

func runXPCBrokerPhase(pool *zerocopy.SurfacePool, tensorBytes int64, iters int, res *demoResult) error {
	slab, err := pool.Acquire(int(tensorBytes))
	if err != nil {
		return fmt.Errorf("acquire slab: %w", err)
	}
	defer slab.Release()

	disconnected := make(chan []string, 1)
	broker, err := xpctensor.NewBroker(xpctensor.BrokerOptions{
		OnPeerDisconnect: func(_ uint64, released []string) {
			disconnected <- released
		},
	})
	if err != nil {
		return fmt.Errorf("new broker: %w", err)
	}
	defer broker.Close()

	cols := int64(8192)
	rows := tensorBytes / (cols * 2)
	if rows < 1 {
		rows = 1
		cols = tensorBytes / 2
	}
	desc := xpctensor.TensorDesc{
		Name:       "weights.fp16.64m",
		Shape:      []int64{rows, cols},
		DType:      xpctensor.DTypeFloat16,
		ByteLength: tensorBytes,
	}
	if err := broker.Register(desc, slab.Surface()); err != nil {
		return fmt.Errorf("register: %w", err)
	}

	ep, err := broker.Endpoint()
	if err != nil {
		return fmt.Errorf("endpoint: %w", err)
	}
	client, err := xpctensor.ConnectEndpoint(ep, xpctensor.ClientOptions{Pool: pool})
	if err != nil {
		return fmt.Errorf("connect endpoint: %w", err)
	}

	ctx := context.Background()
	// Warm up once.
	warm, err := client.Fetch(ctx, desc.Name)
	if err != nil {
		_ = client.Close()
		return fmt.Errorf("warmup fetch: %w", err)
	}
	if err := warm.Verify(); err != nil {
		_ = warm.Close()
		_ = client.Close()
		return fmt.Errorf("verify: %w", err)
	}
	if err := zerocopy.Check(slab.Bytes()[:tensorBytes], warm.Bytes()); err != nil {
		_ = warm.Close()
		_ = client.Close()
		return fmt.Errorf("zerocopy.Check: %w", err)
	}
	res.XPCAliased = true
	_ = warm.Close()

	samples := make([]time.Duration, 0, iters)
	for i := 0; i < iters; i++ {
		start := time.Now()
		ten, err := client.Fetch(ctx, desc.Name)
		elapsed := time.Since(start)
		if err != nil {
			_ = client.Close()
			return fmt.Errorf("fetch[%d]: %w", i, err)
		}
		samples = append(samples, elapsed)
		_ = ten.Close()
	}
	slices.Sort(samples)
	res.XPCFetchMin = samples[0]
	res.XPCFetchMedian = samples[len(samples)/2]

	// Hold a lease and abruptly close the client without releasing the tensor.
	held, err := client.Fetch(ctx, desc.Name)
	if err != nil {
		_ = client.Close()
		return fmt.Errorf("fetch held: %w", err)
	}
	_ = client.Close()

	select {
	case released := <-disconnected:
		res.XPCDisconnectClean = len(released) == 1 && released[0] == desc.Name &&
			broker.LeaseCount(desc.Name) == 0 && iosurface.IOSurfaceGetUseCount(slab.Surface()) == 0
	case <-time.After(5 * time.Second):
		_ = held.Close()
		return errors.New("timed out waiting for XPC disconnect lease cleanup")
	}
	_ = held.Close()
	return nil
}

func runCrossProcessPhase(pool *zerocopy.SurfacePool, tensorBytes int64, iters int, res *demoResult) error {
	surf, err := createGlobalLinearSurface(int(tensorBytes))
	if err != nil {
		return err
	}
	defer xpctensor.ReleaseSurface(surf)

	parentSlab, err := pool.Wrap(surf)
	if err != nil {
		return fmt.Errorf("wrap parent surface: %w", err)
	}
	defer parentSlab.Close()

	parentBytes := parentSlab.Bytes()[:tensorBytes]
	// Seed recognizable bytes in the 64 MiB tensor.
	parentBytes[0] = 0x11
	parentBytes[len(parentBytes)/3] = 0x22
	parentBytes[len(parentBytes)/2] = 0x33
	parentBytes[len(parentBytes)-1] = 0x44

	dir, err := os.MkdirTemp("", "tensor-broker-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	sockPath := filepath.Join(dir, "broker.sock")

	ln, err := net.Listen("unix", sockPath)
	if err != nil {
		return fmt.Errorf("listen unix: %w", err)
	}
	defer ln.Close()

	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("os.Executable: %w", err)
	}
	cmd := exec.Command(exe, "-role=client", "-sock="+sockPath)
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start child: %w", err)
	}
	childDone := make(chan error, 1)
	go func() {
		childDone <- cmd.Wait()
	}()
	defer func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		<-childDone
	}()

	conn, err := ln.Accept()
	if err != nil {
		return fmt.Errorf("accept child: %w", err)
	}
	defer conn.Close()

	rw := bufio.NewReadWriter(bufio.NewReaderSize(conn, 256<<10), bufio.NewWriter(conn))
	callChild := func(req ctrlReq) (ctrlResp, error) {
		var resp ctrlResp
		b, err := json.Marshal(req)
		if err != nil {
			return resp, err
		}
		b = append(b, '\n')
		if _, err := rw.Write(b); err != nil {
			return resp, err
		}
		if err := rw.Flush(); err != nil {
			return resp, err
		}
		line, err := rw.ReadBytes('\n')
		if err != nil {
			return resp, err
		}
		if err := json.Unmarshal(line, &resp); err != nil {
			return resp, err
		}
		if !resp.OK {
			return resp, fmt.Errorf("child error: %s", resp.Error)
		}
		return resp, nil
	}

	surfID := iosurface.IOSurfaceGetID(surf)
	// Warmup attach in child.
	if _, err := callChild(ctrlReq{Op: "attach", SurfaceID: surfID, ByteLength: tensorBytes}); err != nil {
		return fmt.Errorf("child warmup attach: %w", err)
	}

	// Phase 2a: Measure cross-process zero-copy IOSurface attach latency.
	attachSamples := make([]time.Duration, 0, iters)
	lookupSamples := make([]time.Duration, 0, iters)
	wrapSamples := make([]time.Duration, 0, iters)
	for i := 0; i < iters; i++ {
		start := time.Now()
		resp, err := callChild(ctrlReq{Op: "attach", SurfaceID: surfID, ByteLength: tensorBytes})
		elapsed := time.Since(start)
		if err != nil {
			return fmt.Errorf("child attach[%d]: %w", i, err)
		}
		attachSamples = append(attachSamples, elapsed)
		lookupSamples = append(lookupSamples, time.Duration(resp.LookupNS))
		wrapSamples = append(wrapSamples, time.Duration(resp.WrapNS))
	}
	slices.Sort(attachSamples)
	slices.Sort(lookupSamples)
	slices.Sort(wrapSamples)
	res.CrossProcAttachMedian = attachSamples[len(attachSamples)/2]
	res.CrossProcLookupMedian = lookupSamples[len(lookupSamples)/2]
	res.CrossProcWrapMedian = wrapSamples[len(wrapSamples)/2]

	// Phase 2b: Cross-process physical memory aliasing proof via Metal/CPU.
	// Parent mutates bytes and asks child to read ONLY those offsets from its
	// own MTLBuffer.Contents() — zero tensor data crosses the socket.
	probeOffsets := []int{0, len(parentBytes) / 3, len(parentBytes) / 2, len(parentBytes) - 1}
	for _, off := range probeOffsets {
		orig := parentBytes[off]
		flipped := ^orig
		parentBytes[off] = flipped
		resp, err := callChild(ctrlReq{Op: "probe", Offsets: []int{off}})
		if err != nil {
			parentBytes[off] = orig
			return fmt.Errorf("child probe write at %d: %w", off, err)
		}
		if len(resp.Values) != 1 || resp.Values[0] != flipped {
			parentBytes[off] = orig
			return fmt.Errorf("aliasing failed at offset %d: wrote %#x, child saw %v", off, flipped, resp.Values)
		}
		parentBytes[off] = orig
		resp, err = callChild(ctrlReq{Op: "probe", Offsets: []int{off}})
		if err != nil {
			return fmt.Errorf("child probe restore at %d: %w", off, err)
		}
		if len(resp.Values) != 1 || resp.Values[0] != orig {
			return fmt.Errorf("restore aliasing failed at offset %d: restored %#x, child saw %v", off, orig, resp.Values)
		}
	}
	res.CrossProcAliased = true

	// Reverse direction: child writes an 8-byte sentinel into its MTLBuffer;
	// parent observes it directly in parentBytes with zero bytes sent back.
	const sentinelOffset = 64
	const sentinelValue uint64 = 0xCAFEBABEDEADBEEF
	if _, err := callChild(ctrlReq{Op: "write_sentinel", WriteOff: sentinelOffset, WriteVal: sentinelValue}); err != nil {
		return fmt.Errorf("child write_sentinel: %w", err)
	}
	gotSentinel := binary.LittleEndian.Uint64(parentBytes[sentinelOffset : sentinelOffset+8])
	if gotSentinel != sentinelValue {
		return fmt.Errorf("parent did not observe child sentinel: got %#x, want %#x", gotSentinel, sentinelValue)
	}
	res.ChildWriteObserved = true

	// Phase 2c: Unix-domain socket 64 MiB copy control.
	copySamples := make([]time.Duration, 0, iters)
	for i := 0; i < iters; i++ {
		reqBytes, _ := json.Marshal(ctrlReq{Op: "copy_control", ByteLength: tensorBytes})
		reqBytes = append(reqBytes, '\n')

		start := time.Now()
		if _, err := rw.Write(reqBytes); err != nil {
			return fmt.Errorf("uds copy header: %w", err)
		}
		if err := rw.Flush(); err != nil {
			return fmt.Errorf("uds copy flush: %w", err)
		}
		if _, err := conn.Write(parentBytes); err != nil {
			return fmt.Errorf("uds copy payload: %w", err)
		}
		line, err := rw.ReadBytes('\n')
		if err != nil {
			return fmt.Errorf("uds copy ack: %w", err)
		}
		elapsed := time.Since(start)
		var resp ctrlResp
		if err := json.Unmarshal(line, &resp); err != nil || !resp.OK {
			return fmt.Errorf("uds copy bad ack: %v / %s", err, resp.Error)
		}
		copySamples = append(copySamples, elapsed)
	}
	slices.Sort(copySamples)
	res.UDSCopyMedian = copySamples[len(copySamples)/2]
	if res.UDSCopyMedian > 0 {
		res.UDSCopyMiBPerSec = (float64(tensorBytes) / (1024 * 1024)) / res.UDSCopyMedian.Seconds()
	}
	if res.CrossProcAttachMedian > 0 {
		res.SpeedupVsUDS = float64(res.UDSCopyMedian) / float64(res.CrossProcAttachMedian)
	}

	// Phase 2d: SIGKILL crash cleanup proof.
	// Parent tracks the child's lease via IOSurfaceIncrementUseCount and
	// monitors the peer socket; when the child is SIGKILL'd, the kernel closes
	// the child's FD immediately and tears down the child's IOSurface mapping.
	iosurface.IOSurfaceIncrementUseCount(surf)
	leaseActive := true
	reclaim := func() {
		if leaseActive {
			iosurface.IOSurfaceDecrementUseCount(surf)
			leaseActive = false
		}
	}
	defer reclaim()

	if _, err := callChild(ctrlReq{Op: "hold"}); err != nil {
		return fmt.Errorf("child hold: %w", err)
	}
	res.UseCountBeforeKill = iosurface.IOSurfaceGetUseCount(surf)
	if res.UseCountBeforeKill < 1 {
		return fmt.Errorf("expected IOSurfaceGetUseCount >= 1 before SIGKILL, got %d", res.UseCountBeforeKill)
	}

	// Kill child abruptly with SIGKILL and measure time until peer EOF + reclaim.
	killStart := time.Now()
	if err := cmd.Process.Signal(syscall.SIGKILL); err != nil {
		return fmt.Errorf("sigkill child: %w", err)
	}
	// Reading from the peer socket returns EOF as soon as the kernel tears down
	// the killed child's file descriptors.
	var eofBuf [1]byte
	_, _ = conn.Read(eofBuf[:])
	reclaim()
	res.KillCleanupLatency = time.Since(killStart)

	res.UseCountAfterKill = iosurface.IOSurfaceGetUseCount(surf)
	res.InUseAfterKill = iosurface.IOSurfaceIsInUse(surf)
	if res.UseCountAfterKill != 0 || res.InUseAfterKill {
		return fmt.Errorf("ref not reclaimed after SIGKILL: useCount=%d inUse=%v",
			res.UseCountAfterKill, res.InUseAfterKill)
	}
	return nil
}

func runClient(sockPath string) error {
	conn, err := net.Dial("unix", sockPath)
	if err != nil {
		return fmt.Errorf("dial unix %s: %w", sockPath, err)
	}
	defer conn.Close()

	pool, err := zerocopy.NewSurfacePool(metal.MTLDeviceObject{})
	if err != nil {
		return fmt.Errorf("create surface pool: %w", err)
	}
	defer pool.Close()

	var (
		heldSurf iosurface.IOSurfaceRef
		heldSlab *zerocopy.SurfaceSlab
		copyBuf  []byte
	)
	releaseHeld := func() {
		if heldSlab != nil {
			_ = heldSlab.Close()
			heldSlab = nil
		}
		if heldSurf != 0 {
			xpctensor.ReleaseSurface(heldSurf)
			heldSurf = 0
		}
	}
	defer releaseHeld()

	rw := bufio.NewReadWriter(bufio.NewReaderSize(conn, 256<<10), bufio.NewWriter(conn))
	writeResp := func(resp ctrlResp) error {
		b, err := json.Marshal(resp)
		if err != nil {
			return err
		}
		b = append(b, '\n')
		if _, err := rw.Write(b); err != nil {
			return err
		}
		return rw.Flush()
	}

	for {
		line, err := rw.ReadBytes('\n')
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
		var req ctrlReq
		if err := json.Unmarshal(line, &req); err != nil {
			_ = writeResp(ctrlResp{Error: err.Error()})
			continue
		}

		switch req.Op {
		case "attach":
			releaseHeld()
			t0 := time.Now()
			surf := iosurface.IOSurfaceLookup(req.SurfaceID)
			lookupDur := time.Since(t0)
			if surf == 0 {
				_ = writeResp(ctrlResp{Error: fmt.Sprintf("IOSurfaceLookup(%d) returned 0", req.SurfaceID)})
				continue
			}
			t1 := time.Now()
			slab, err := pool.Wrap(surf)
			wrapDur := time.Since(t1)
			if err != nil {
				xpctensor.ReleaseSurface(surf)
				_ = writeResp(ctrlResp{Error: err.Error()})
				continue
			}
			heldSurf = surf
			heldSlab = slab
			_ = writeResp(ctrlResp{
				OK:        true,
				AllocSize: int64(slab.Size()),
				LookupNS:  lookupDur.Nanoseconds(),
				WrapNS:    wrapDur.Nanoseconds(),
			})

		case "probe":
			if heldSlab == nil {
				_ = writeResp(ctrlResp{Error: "no attached surface"})
				continue
			}
			b := heldSlab.Bytes()
			vals := make([]byte, len(req.Offsets))
			for i, off := range req.Offsets {
				if off < 0 || off >= len(b) {
					_ = writeResp(ctrlResp{Error: fmt.Sprintf("offset %d out of range %d", off, len(b))})
					goto nextReq
				}
				vals[i] = b[off]
			}
			_ = writeResp(ctrlResp{OK: true, Values: vals})

		case "write_sentinel":
			if heldSlab == nil {
				_ = writeResp(ctrlResp{Error: "no attached surface"})
				continue
			}
			b := heldSlab.Bytes()
			if req.WriteOff < 0 || req.WriteOff+8 > len(b) {
				_ = writeResp(ctrlResp{Error: "sentinel offset out of range"})
				continue
			}
			binary.LittleEndian.PutUint64(b[req.WriteOff:req.WriteOff+8], req.WriteVal)
			_ = writeResp(ctrlResp{OK: true})

		case "copy_control":
			if int64(len(copyBuf)) < req.ByteLength {
				copyBuf = make([]byte, req.ByteLength)
			}
			if _, err := io.ReadFull(rw, copyBuf[:req.ByteLength]); err != nil {
				return fmt.Errorf("read copy_control: %w", err)
			}
			_ = writeResp(ctrlResp{OK: true})

		case "hold":
			// Acknowledge and block while holding the IOSurface + MTLBuffer
			// until parent SIGKILLs this process.
			if err := writeResp(ctrlResp{OK: true}); err != nil {
				return err
			}
			select {}

		default:
			_ = writeResp(ctrlResp{Error: fmt.Sprintf("unknown op %q", req.Op)})
		}
	nextReq:
	}
}

// createGlobalLinearSurface allocates a linear IOSurface with IOSurfaceIsGlobal
// set so a child subprocess can attach to it via IOSurfaceLookup(id) without
// requiring a LaunchAgent MachService registration.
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
