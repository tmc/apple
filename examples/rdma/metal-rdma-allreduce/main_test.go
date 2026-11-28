//go:build darwin

package main

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/tmc/apple/rdma"
	xrdma "github.com/tmc/apple/x/rdma"
	"github.com/tmc/apple/x/unifiedtrace"
)

func TestMetalZeroCopyBufferRoundtrip(t *testing.T) {
	gpu, err := NewGPUContext()
	if err != nil {
		t.Fatalf("NewGPUContext: %v", err)
	}

	const elems = 16384 // 64 KiB = 4 pages on Apple Silicon
	slab, err := NewMetalSlab(gpu.Device, elems)
	if err != nil {
		t.Fatalf("NewMetalSlab: %v", err)
	}
	defer func() {
		if err := slab.Close(); err != nil {
			t.Errorf("slab.Close: %v", err)
		}
	}()

	pageSize := os.Getpagesize()
	if slab.Addr()%uintptr(pageSize) != 0 {
		t.Fatalf("slab addr %#x not aligned to page size %d", slab.Addr(), pageSize)
	}
	if got := uintptr(slab.Buffer().Contents()); got != slab.Addr() {
		t.Fatalf("MTLBuffer.Contents()=%#x != mmap addr=%#x", got, slab.Addr())
	}

	// 1. GPU writes deterministic values in-place; CPU observes them directly at same VA.
	if err := gpu.FillTensor(slab, 0); err != nil {
		t.Fatalf("FillTensor: %v", err)
	}
	sum, err := VerifyTensor(slab.Float32s(), func(i int) float32 { return ExpectedRankValue(0, i) })
	if err != nil {
		t.Fatalf("GPU->CPU zero-copy verify: %v", err)
	}
	t.Logf("GPU->CPU zero-copy verified: device=%s va=%#x elems=%d sum=%.2f", gpu.DeviceName, slab.Addr(), elems, sum)

	// 2. CPU mutates index 0 and last index in-place; GPU reduce_add observes both live mutations.
	other, err := NewMetalSlab(gpu.Device, elems)
	if err != nil {
		t.Fatalf("NewMetalSlab(other): %v", err)
	}
	defer func() { _ = other.Close() }()

	const sentinel0 = float32(1234.5)
	const sentinelLast = float32(-987.25)
	otherFloats := other.Float32s()
	otherFloats[0] = sentinel0
	otherFloats[elems-1] = sentinelLast

	if err := gpu.ReduceAdd(slab, other); err != nil {
		t.Fatalf("ReduceAdd: %v", err)
	}
	got := slab.Float32s()
	if math.Abs(float64(got[0]-(ExpectedRankValue(0, 0)+sentinel0))) > 1e-4 {
		t.Fatalf("index 0 did not reflect CPU mutation through GPU: got %g, want %g", got[0], ExpectedRankValue(0, 0)+sentinel0)
	}
	if math.Abs(float64(got[elems-1]-(ExpectedRankValue(0, elems-1)+sentinelLast))) > 1e-4 {
		t.Fatalf("last index did not reflect CPU mutation through GPU: got %g, want %g", got[elems-1], ExpectedRankValue(0, elems-1)+sentinelLast)
	}
}

func TestLoopbackAllReduceCorrectness(t *testing.T) {
	gpu, err := NewGPUContext()
	if err != nil {
		t.Fatalf("NewGPUContext: %v", err)
	}

	const elems = 65536 // 256 KiB
	send0, err := NewMetalSlab(gpu.Device, elems)
	if err != nil {
		t.Fatalf("NewMetalSlab(send0): %v", err)
	}
	defer func() { _ = send0.Close() }()

	recv0, err := NewMetalSlab(gpu.Device, elems)
	if err != nil {
		t.Fatalf("NewMetalSlab(recv0): %v", err)
	}
	defer func() { _ = recv0.Close() }()

	send1, err := NewMetalSlab(gpu.Device, elems)
	if err != nil {
		t.Fatalf("NewMetalSlab(send1): %v", err)
	}
	defer func() { _ = send1.Close() }()

	recv1, err := NewMetalSlab(gpu.Device, elems)
	if err != nil {
		t.Fatalf("NewMetalSlab(recv1): %v", err)
	}
	defer func() { _ = recv1.Close() }()

	if err := gpu.FillTensor(send0, 0); err != nil {
		t.Fatalf("FillTensor(0): %v", err)
	}
	if err := gpu.FillTensor(send1, 1); err != nil {
		t.Fatalf("FillTensor(1): %v", err)
	}

	dur, err := LoopbackTCPExchange(send0, recv0, send1, recv1)
	if err != nil {
		t.Fatalf("LoopbackTCPExchange: %v", err)
	}
	if err := gpu.ReduceAdd(send0, recv0); err != nil {
		t.Fatalf("ReduceAdd(0): %v", err)
	}
	if err := gpu.ReduceAdd(send1, recv1); err != nil {
		t.Fatalf("ReduceAdd(1): %v", err)
	}

	wantFn := func(i int) float32 { return ExpectedRankValue(0, i) + ExpectedRankValue(1, i) }
	sum0, err := VerifyTensor(send0.Float32s(), wantFn)
	if err != nil {
		t.Fatalf("rank 0 verify: %v", err)
	}
	sum1, err := VerifyTensor(send1.Float32s(), wantFn)
	if err != nil {
		t.Fatalf("rank 1 verify: %v", err)
	}
	if sum0 != sum1 {
		t.Fatalf("rank checksums diverged: rank0=%.2f rank1=%.2f", sum0, sum1)
	}
	t.Logf("loopback allreduce passed: elems=%d exchange=%v sum=%.2f", elems, dur, sum0)
}

func TestRDMADeviceAndMetalMRProbe(t *testing.T) {
	gpu, err := NewGPUContext()
	if err != nil {
		t.Fatalf("NewGPUContext: %v", err)
	}

	const elems = 16384 // 64 KiB
	slab, err := NewMetalSlab(gpu.Device, elems)
	if err != nil {
		t.Fatalf("NewMetalSlab: %v", err)
	}
	defer func() { _ = slab.Close() }()

	if err := gpu.FillTensor(slab, 0); err != nil {
		t.Fatalf("FillTensor: %v", err)
	}

	probe := ProbeAndRegisterMetalMR(slab, "")
	t.Logf("librdma_available=%v devices=%d active_port=%v mr_registered=%v",
		probe.LibRDMAAvailable, len(probe.Devices), probe.ActivePortFound, probe.MRRegistered)
	for _, d := range probe.Devices {
		t.Logf("  device=%s state=%s link=%s active_mtu=%d safe_route=%v err=%q",
			d.Name, d.PortStateName, d.LinkLayerName, d.ActiveMTU, d.HasSafeRoute, d.Error)
	}

	if probe.MRRegistered {
		t.Logf("Metal MTLBuffer registered as RDMA MR: device=%s va=%#x len=%d mr=%#x lkey=%#x rkey=%#x",
			probe.SelectedDevice, probe.MRAddr, probe.MRLength, probe.MRHandle, probe.MRLKey, probe.MRRKey)
		if probe.MRAddr != slab.Addr() {
			t.Fatalf("MRAddr=%#x != slab.Addr()=%#x", probe.MRAddr, slab.Addr())
		}
		if probe.MRLKey == 0 {
			t.Fatalf("expected non-zero LKey for registered MR")
		}
	} else {
		t.Logf("RDMA MR registration not active on this host: %s", probe.MRError)
	}

	// Verify GPU-written contents remain intact after MR registration and deregistration.
	if _, err := VerifyTensor(slab.Float32s(), func(i int) float32 { return ExpectedRankValue(0, i) }); err != nil {
		t.Fatalf("tensor contents corrupted across RDMA MR probe: %v", err)
	}
}

func TestTwoNodeHandshakeAndRTRAttr(t *testing.T) {
	var gid rdma.IbvGID
	gid[10] = 0xff
	gid[11] = 0xff
	gid[12] = 10
	gid[13] = 0
	gid[14] = 0
	gid[15] = 2

	want := QPHandshake{
		Rank:      1,
		Elems:     262144,
		FrameSize: 4096,
		QPN:       42,
		PSN:       1337,
		LID:       1,
		GIDIndex:  1,
		GID:       gid,
		ActiveMTU: rdma.IBV_MTU_4096,
		LinkLayer: rdma.IBV_LINK_LAYER_THUNDERBOLT,
	}
	wire, err := encodeHandshake(want)
	if err != nil {
		t.Fatalf("encodeHandshake: %v", err)
	}
	got, err := decodeHandshake(bytes.NewReader(wire))
	if err != nil {
		t.Fatalf("decodeHandshake: %v", err)
	}
	if got != want {
		t.Fatalf("handshake roundtrip mismatch: got %+v, want %+v", got, want)
	}

	attr, mask, err := xrdma.RTRAttr(
		xrdma.LocalQP{PortNum: 1, GIDIndex: 1, ActiveMTU: rdma.IBV_MTU_4096, LinkLayer: rdma.IBV_LINK_LAYER_THUNDERBOLT},
		xrdma.RemoteQP{LID: got.LID, QPN: got.QPN, PSN: got.PSN, GIDIndex: got.GIDIndex, GID: got.GID, UseGlobal: true, ActiveMTU: got.ActiveMTU},
		xrdma.RTRPolicy{MaxPathMTU: rdma.IBV_MTU_1024},
	)
	if err != nil {
		t.Fatalf("RTRAttr: %v", err)
	}
	if attr.PathMTU != rdma.IBV_MTU_1024 {
		t.Fatalf("PathMTU=%d, want %d (capped for Apple Thunderbolt RDMA)", attr.PathMTU, rdma.IBV_MTU_1024)
	}
	if mask != xrdma.RTRAttrMask {
		t.Fatalf("mask=%#x, want %#x", mask, xrdma.RTRAttrMask)
	}
}

func TestUnifiedTraceOutput(t *testing.T) {
	gpu, err := NewGPUContext()
	if err != nil {
		t.Fatalf("NewGPUContext: %v", err)
	}
	rec, err := unifiedtrace.NewRecorder(gpu.Device, nil)
	if err != nil {
		t.Fatalf("NewRecorder: %v", err)
	}
	if err := rec.Start(); err != nil {
		t.Fatalf("Recorder.Start: %v", err)
	}
	gpu.Recorder = rec

	if err := runLoopback(gpu, 16384, ""); err != nil {
		_, _ = rec.Stop()
		t.Fatalf("runLoopback: %v", err)
	}

	tracePath := filepath.Join(t.TempDir(), "trace.json")
	tl, err := writeUnifiedTrace(rec, tracePath)
	if err != nil {
		t.Fatalf("writeUnifiedTrace: %v", err)
	}
	sum := tl.Summarize()
	if sum.GPUEventCount < 4 {
		t.Fatalf("GPUEventCount = %d, want >= 4", sum.GPUEventCount)
	}
	if sum.SignpostCount < 3 {
		t.Fatalf("SignpostCount = %d, want >= 3", sum.SignpostCount)
	}

	raw, err := os.ReadFile(tracePath)
	if err != nil {
		t.Fatalf("ReadFile(%s): %v", tracePath, err)
	}
	var ct unifiedtrace.ChromeTrace
	if err := json.Unmarshal(raw, &ct); err != nil {
		t.Fatalf("Unmarshal ChromeTrace: %v", err)
	}
	if len(ct.TraceEvents) == 0 {
		t.Fatal("ChromeTrace has no traceEvents")
	}
	t.Logf("unified trace verified: path=%s events=%d gpu=%d signposts=%d stw=%d",
		tracePath, len(ct.TraceEvents), sum.GPUEventCount, sum.SignpostCount, sum.STWCount)
}
