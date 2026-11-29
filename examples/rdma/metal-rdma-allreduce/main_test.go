//go:build darwin

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
	"unsafe"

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

func TestUnifiedTraceNoSignpostWarning(t *testing.T) {
	gpu, err := NewGPUContext()
	if err != nil {
		t.Fatalf("NewGPUContext: %v", err)
	}
	rec, err := unifiedtrace.NewRecorder(gpu.Device, nil)
	if err != nil {
		t.Fatalf("NewRecorder: %v", err)
	}

	origStderr := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stderr = w
	defer func() { os.Stderr = origStderr }()

	if err := rec.Start(); err != nil {
		_ = w.Close()
		t.Fatalf("Recorder.Start: %v", err)
	}
	gpu.Recorder = rec
	runErr := runLoopback(gpu, 4096, "")
	tl, stopErr := rec.Stop()
	_ = w.Close()
	os.Stderr = origStderr

	stderrBytes, _ := io.ReadAll(r)
	_ = r.Close()

	if runErr != nil {
		t.Fatalf("runLoopback: %v", runErr)
	}
	if stopErr != nil {
		t.Fatalf("Recorder.Stop: %v", stopErr)
	}
	if strings.Contains(string(stderrBytes), "__oslogstring") {
		t.Fatalf("unexpected __oslogstring signpost warning on stderr: %s", string(stderrBytes))
	}
	if sum := tl.Summarize(); sum.SignpostCount < 3 {
		t.Fatalf("SignpostCount = %d, want >= 3", sum.SignpostCount)
	}
}

// strictUCMockPeer models one end of a 2-rank Unreliable Connection QP.
// PostSend immediately copies bytes into the peer's oldest armed PostRecv; if
// the peer has no receive armed, the packet is silently dropped (matching real
// UC hardware), which causes the receiver to stall and fail on timeout.
type strictUCMockPeer struct {
	mu       sync.Mutex
	peer     *strictUCMockPeer
	sendBase uint64
	sendBuf  []byte
	recvBase uint64
	recvBuf  []byte
	recvs    []mockRecvEntry
	cqe      []rdma.IbvWC
	dropped  int
}

type mockRecvEntry struct {
	wrID uint64
	addr uint64
	len  uint32
}

func newStrictUCMockPair(send0, recv0, send1, recv1 *MetalSlab) (*strictUCMockPeer, *strictUCMockPeer) {
	a := &strictUCMockPeer{
		sendBase: uint64(send0.Addr()),
		sendBuf:  send0.PayloadBytes(),
		recvBase: uint64(recv0.Addr()),
		recvBuf:  recv0.PayloadBytes(),
	}
	b := &strictUCMockPeer{
		sendBase: uint64(send1.Addr()),
		sendBuf:  send1.PayloadBytes(),
		recvBase: uint64(recv1.Addr()),
		recvBuf:  recv1.PayloadBytes(),
	}
	a.peer = b
	b.peer = a
	return a, b
}

func (m *strictUCMockPeer) PostRecv(wr *rdma.IbvRecvWR, bad **rdma.IbvRecvWR) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.recvs = append(m.recvs, mockRecvEntry{
		wrID: wr.WRID,
		addr: wr.SGList.Addr,
		len:  wr.SGList.Length,
	})
	return 0
}

func (m *strictUCMockPeer) PostSend(wr *rdma.IbvSendWR, bad **rdma.IbvSendWR) int {
	sendOff := wr.SGList.Addr - m.sendBase
	payload := append([]byte(nil), m.sendBuf[sendOff:sendOff+uint64(wr.SGList.Length)]...)

	m.peer.mu.Lock()
	if len(m.peer.recvs) == 0 {
		m.peer.dropped++
		m.peer.mu.Unlock()
	} else {
		rx := m.peer.recvs[0]
		m.peer.recvs = m.peer.recvs[1:]
		recvOff := rx.addr - m.peer.recvBase
		dst := m.peer.recvBuf[recvOff : recvOff+uint64(rx.len)]
		n := copy(dst, payload)
		m.peer.cqe = append(m.peer.cqe, rdma.IbvWC{
			WRID:    rx.wrID,
			Status:  rdma.IBV_WC_SUCCESS,
			ByteLen: uint32(n),
		})
		m.peer.mu.Unlock()
	}

	m.mu.Lock()
	m.cqe = append(m.cqe, rdma.IbvWC{
		WRID:    wr.WRID,
		Status:  rdma.IBV_WC_SUCCESS,
		ByteLen: wr.SGList.Length,
	})
	m.mu.Unlock()
	return 0
}

func (m *strictUCMockPeer) Poll(numEntries int, wc *rdma.IbvWC) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.cqe) == 0 || numEntries <= 0 {
		return 0
	}
	n := min(numEntries, len(m.cqe))
	out := unsafe.Slice(wc, n)
	copy(out, m.cqe[:n])
	m.cqe = m.cqe[n:]
	return n
}

func TestRDMAPipelineStrictUC(t *testing.T) {
	gpu, err := NewGPUContext()
	if err != nil {
		t.Fatalf("NewGPUContext: %v", err)
	}

	cases := []struct {
		name      string
		elems     int
		frameSize int
	}{
		{"single_chunk_4KiB", 1024, defaultRDMAFrameBytes},
		{"multi_chunk_exact_2MiB", 524288, defaultRDMAFrameBytes}, // 4 chunks of 512 KiB
		{"multi_chunk_odd_tail", 350000, 65536},                   // 22 chunks with partial tail
		{"multi_chunk_16MiB", 4194304, defaultRDMAFrameBytes},     // 32 chunks of 512 KiB
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			send0, err := NewMetalSlab(gpu.Device, tc.elems)
			if err != nil {
				t.Fatalf("NewMetalSlab(send0): %v", err)
			}
			defer func() { _ = send0.Close() }()
			recv0, err := NewMetalSlab(gpu.Device, tc.elems)
			if err != nil {
				t.Fatalf("NewMetalSlab(recv0): %v", err)
			}
			defer func() { _ = recv0.Close() }()
			send1, err := NewMetalSlab(gpu.Device, tc.elems)
			if err != nil {
				t.Fatalf("NewMetalSlab(send1): %v", err)
			}
			defer func() { _ = send1.Close() }()
			recv1, err := NewMetalSlab(gpu.Device, tc.elems)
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

			peer0, peer1 := newStrictUCMockPair(send0, recv0, send1, recv1)
			payloadLen := len(send0.PayloadBytes())
			pipe0 := newRDMAPipeline(peer0, uint64(send0.Addr()), 1, uint64(recv0.Addr()), 2, payloadLen, tc.frameSize)
			pipe1 := newRDMAPipeline(peer1, uint64(send1.Addr()), 3, uint64(recv1.Addr()), 4, payloadLen, tc.frameSize)

			// Pre-arm initial receives before barrier, matching RunTwoNodeRDMAAllReduce.
			if err := pipe0.armReceives(); err != nil {
				t.Fatalf("pipe0.armReceives: %v", err)
			}
			if err := pipe1.armReceives(); err != nil {
				t.Fatalf("pipe1.armReceives: %v", err)
			}

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			errCh := make(chan error, 2)
			go func() { errCh <- pipe0.run(ctx) }()
			go func() {
				// Deliberately skew peer1 scheduling to exercise causal credit bounds.
				time.Sleep(time.Millisecond)
				errCh <- pipe1.run(ctx)
			}()
			for range 2 {
				if err := <-errCh; err != nil {
					t.Fatalf("pipeline run failed: %v", err)
				}
			}
			if peer0.dropped != 0 || peer1.dropped != 0 {
				t.Fatalf("strict UC drops detected: peer0=%d peer1=%d", peer0.dropped, peer1.dropped)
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
		})
	}
}
