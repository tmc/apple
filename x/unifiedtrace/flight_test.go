//go:build darwin

package unifiedtrace_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"runtime/trace"
	"strings"
	"testing"
	"time"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/unifiedtrace"
)

func TestFlightRecorderRingSnapshot(t *testing.T) {
	fr := trace.NewFlightRecorder(trace.FlightRecorderConfig{
		MinAge:   2 * time.Second,
		MaxBytes: 1 << 20,
	})
	if err := fr.Start(); err != nil {
		t.Fatalf("FlightRecorder.Start: %v", err)
	}
	defer fr.Stop()

	dev := metal.MTLCreateSystemDefaultDevice()
	ring, err := unifiedtrace.NewRing(dev, unifiedtrace.RingOptions{
		MaxSpans:            64,
		MaxCounters:         64,
		MaxMarkers:          64,
		MaxSignposts:        64,
		MaxClockSamples:     32,
		ClockAnchorInterval: 5 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("NewRing: %v", err)
	}

	// Out-of-window events (ancient timestamps) must be excluded by Snapshot.
	ring.RecordCounter("stale_counter", 1, map[string]float64{"v": 99})
	ring.RecordMarker("stale_marker", 1, nil)
	ring.RecordSpan("ane", "stale_span", 1, 2, nil)

	ctx, task := trace.NewTask(context.Background(), "flight-test")
	sp := ring.BeginSignpost("flight_step", map[string]any{"iter": 1})
	trace.WithRegion(ctx, "flight-work", func() {
		now := ring.Clock().AbsoluteNowNS()
		ring.RecordCounter("thermal", now, map[string]float64{"state": 0, "temp_c": 42.5})
		ring.RecordMarker("spike", now, map[string]any{"ms": 12.3})
		ring.RecordSpan("ane", "eval_layer", now, now+500_000, map[string]any{"layer": 3})
		if dev.GetID() != 0 {
			if q := dev.NewCommandQueue(); q.GetID() != 0 {
				cb := q.CommandBuffer()
				commitNS := ring.Clock().AbsoluteNowNS()
				cb.Commit()
				cb.WaitUntilCompleted()
				ring.RecordCommandBuffer("flight_cb", commitNS, cb, nil)
			}
		}
		runtime.GC()
		time.Sleep(6 * time.Millisecond)
		ring.RecordCounter("thermal", 0, map[string]float64{"state": 1})
	})
	sp.End()
	task.End()

	tl, err := ring.Snapshot(fr)
	if err != nil {
		t.Fatalf("Ring.Snapshot: %v", err)
	}
	if len(tl.RawGoTrace) == 0 {
		t.Fatal("RawGoTrace is empty")
	}
	if tl.GoTrace == nil {
		t.Fatal("GoTrace is nil")
	}
	if tl.GoTrace.MinMonoNS == 0 || tl.GoTrace.MaxMonoNS < tl.GoTrace.MinMonoNS {
		t.Fatalf("invalid GoTrace mono window: [%d, %d]", tl.GoTrace.MinMonoNS, tl.GoTrace.MaxMonoNS)
	}
	if len(tl.GoTrace.Anchors) == 0 {
		t.Error("expected EvClockSnapshot anchors in FlightRecorder trace")
	}
	if len(tl.GoTrace.HeapCounters) == 0 {
		t.Error("expected heap counter samples from FlightRecorder trace")
	}
	if len(tl.Signposts) != 1 {
		t.Errorf("Signposts = %d, want 1", len(tl.Signposts))
	}
	if len(tl.Counters) != 2 {
		t.Errorf("Counters = %d, want 2 (stale counter should be sliced out)", len(tl.Counters))
	}
	if len(tl.Markers) != 1 {
		t.Errorf("Markers = %d, want 1 (stale marker should be sliced out)", len(tl.Markers))
	}
	if len(tl.Spans) != 1 {
		t.Errorf("Spans = %d, want 1 (stale span should be sliced out)", len(tl.Spans))
	}
	if len(tl.Calibration.Samples) < 2 {
		t.Errorf("Calibration.Samples = %d, want >= 2", len(tl.Calibration.Samples))
	}
	if tl.Calibration.SleepDiscontinuity {
		t.Errorf("unexpected SleepDiscontinuity=%v (delta=%d ns)", tl.Calibration.SleepDiscontinuity, tl.Calibration.ClockDiscontinuityNS)
	}

	// Non-destructive second snapshot must also succeed.
	tl2, err := ring.Snapshot(fr)
	if err != nil {
		t.Fatalf("second Ring.Snapshot: %v", err)
	}
	if len(tl2.RawGoTrace) == 0 {
		t.Fatal("second snapshot RawGoTrace is empty")
	}
}

func TestRingEviction(t *testing.T) {
	ring, err := unifiedtrace.NewRing(metal.MTLDeviceObject{}, unifiedtrace.RingOptions{
		MaxCounters: 3,
		MaxMarkers:  2,
		MaxSpans:    2,
	})
	if err != nil {
		t.Fatalf("NewRing: %v", err)
	}
	for i := range 6 {
		ts := uint64(1_000 + i*100)
		ring.RecordCounter("c", ts, map[string]float64{"i": float64(i)})
		ring.RecordMarker("m", ts, map[string]any{"i": i})
		ring.RecordSpan("rdma", "op", ts, ts+50, map[string]any{"i": i})
	}
	tl, err := ring.Snapshot(nil)
	if err != nil {
		t.Fatalf("Snapshot(nil): %v", err)
	}
	if len(tl.Counters) != 3 {
		t.Fatalf("Counters = %d, want 3", len(tl.Counters))
	}
	if tl.Counters[0].TSNS != 1_300 || tl.Counters[2].TSNS != 1_500 {
		t.Errorf("unexpected retained counter timestamps: %d..%d", tl.Counters[0].TSNS, tl.Counters[2].TSNS)
	}
	if len(tl.Markers) != 2 {
		t.Fatalf("Markers = %d, want 2", len(tl.Markers))
	}
	if len(tl.Spans) != 2 {
		t.Fatalf("Spans = %d, want 2", len(tl.Spans))
	}
}

func TestParseGoTraceMidGCActiveAndHeapAndMarkAssist(t *testing.T) {
	// Build a synthetic Go 1.27 trace v2 stream starting mid-GC (EvGCActive=28)
	// with EvGCEnd=30, EvGCMarkAssistActive=34, EvGCMarkAssistBegin=35,
	// EvGCMarkAssistEnd=36, EvHeapAlloc=37, EvHeapGoal=38.
	const (
		evEventBatch        byte = 1
		evFrequency         byte = 8
		evGoStart           byte = 16
		evGCActive          byte = 28
		evGCEnd             byte = 30
		evGCMarkAssistAct   byte = 34
		evGCMarkAssistBegin byte = 35
		evGCMarkAssistEnd   byte = 36
		evHeapAlloc         byte = 37
		evHeapGoal          byte = 38
		evSync              byte = 50
		evClockSnapshot     byte = 51
	)

	appendBatch := func(dst *bytes.Buffer, gen, mID, batchTS uint64, payload []byte) {
		dst.WriteByte(evEventBatch)
		var tmp [binary.MaxVarintLen64]byte
		for _, v := range []uint64{gen, mID, batchTS, uint64(len(payload))} {
			n := binary.PutUvarint(tmp[:], v)
			dst.Write(tmp[:n])
		}
		dst.Write(payload)
	}
	appendUvarints := func(dst *bytes.Buffer, vals ...uint64) {
		var tmp [binary.MaxVarintLen64]byte
		for _, v := range vals {
			n := binary.PutUvarint(tmp[:], v)
			dst.Write(tmp[:n])
		}
	}

	buildTrace := func(closeGC bool) []byte {
		var traceBuf bytes.Buffer
		traceBuf.WriteString("go 1.27 trace\x00\x00\x00")

		// Sync batch: freq=1e9 Hz, clock snapshot traceTS=1000 -> monoNS=1_000_000
		var syncPayload bytes.Buffer
		syncPayload.WriteByte(evSync)
		syncPayload.WriteByte(evFrequency)
		appendUvarints(&syncPayload, 1_000_000_000)
		syncPayload.WriteByte(evClockSnapshot)
		appendUvarints(&syncPayload, 0, 1_000_000, 1700000000, 0)
		appendBatch(&traceBuf, 1, 0, 1000, syncPayload.Bytes())

		// Timed batch on M=1 starting at traceTS=1000.
		var evPayload bytes.Buffer
		// EvGCActive: dt=10, gc_seq=7 -> ts=1010
		evPayload.WriteByte(evGCActive)
		appendUvarints(&evPayload, 10, 7)
		// EvGCMarkAssistActive: dt=5, g=42 -> ts=1015
		evPayload.WriteByte(evGCMarkAssistAct)
		appendUvarints(&evPayload, 5, 42)
		// EvGoStart: dt=5, g=42, g_seq=1 -> ts=1020
		evPayload.WriteByte(evGoStart)
		appendUvarints(&evPayload, 5, 42, 1)
		// EvGCMarkAssistEnd: dt=30 -> ts=1050 (closes active assist on g=42)
		evPayload.WriteByte(evGCMarkAssistEnd)
		appendUvarints(&evPayload, 30)
		// EvGCMarkAssistBegin: dt=10, stack=0 -> ts=1060 (on g=42)
		evPayload.WriteByte(evGCMarkAssistBegin)
		appendUvarints(&evPayload, 10, 0)
		// EvGCMarkAssistEnd: dt=40 -> ts=1100
		evPayload.WriteByte(evGCMarkAssistEnd)
		appendUvarints(&evPayload, 40)
		// EvHeapAlloc: dt=10, bytes=4194304 -> ts=1110
		evPayload.WriteByte(evHeapAlloc)
		appendUvarints(&evPayload, 10, 4<<20)
		// EvHeapGoal: dt=10, bytes=8388608 -> ts=1120
		evPayload.WriteByte(evHeapGoal)
		appendUvarints(&evPayload, 10, 8<<20)
		if closeGC {
			// EvGCEnd: dt=80, gc_seq=7 -> ts=1200
			evPayload.WriteByte(evGCEnd)
			appendUvarints(&evPayload, 80, 7)
		}
		appendBatch(&traceBuf, 1, 1, 1000, evPayload.Bytes())
		return traceBuf.Bytes()
	}

	gt, err := unifiedtrace.ParseGoTrace(buildTrace(true))
	if err != nil {
		t.Fatalf("ParseGoTrace(closed): %v", err)
	}
	if len(gt.GCCycles) != 1 {
		t.Fatalf("GCCycles = %d, want 1", len(gt.GCCycles))
	}
	if gt.GCCycles[0].StartNS != 1_000_010 || gt.GCCycles[0].EndNS != 1_000_200 {
		t.Errorf("GCCycles[0] = [%d, %d], want [1000010, 1000200]", gt.GCCycles[0].StartNS, gt.GCCycles[0].EndNS)
	}
	if len(gt.GCMarkAssists) != 2 {
		t.Fatalf("GCMarkAssists = %d, want 2", len(gt.GCMarkAssists))
	}
	if gt.GCMarkAssists[0].StartNS != 1_000_015 || gt.GCMarkAssists[0].EndNS != 1_000_050 || gt.GCMarkAssists[0].G != 42 {
		t.Errorf("GCMarkAssists[0] = %+v, want [1000015, 1000050] G=42", gt.GCMarkAssists[0])
	}
	if gt.GCMarkAssists[1].StartNS != 1_000_060 || gt.GCMarkAssists[1].EndNS != 1_000_100 {
		t.Errorf("GCMarkAssists[1] = %+v, want [1000060, 1000100]", gt.GCMarkAssists[1])
	}
	if len(gt.HeapCounters) != 2 {
		t.Fatalf("HeapCounters = %d, want 2", len(gt.HeapCounters))
	}
	if gt.HeapCounters[0].Name != "Go Heap Alloc" || gt.HeapCounters[0].Values["bytes"] != float64(4<<20) {
		t.Errorf("HeapCounters[0] = %+v", gt.HeapCounters[0])
	}
	if gt.HeapCounters[1].Name != "Go Heap Goal" || gt.HeapCounters[1].Values["bytes"] != float64(8<<20) {
		t.Errorf("HeapCounters[1] = %+v", gt.HeapCounters[1])
	}

	// Unclosed mid-GC snapshot (EvGCActive without EvGCEnd) must also be preserved.
	gtOpen, err := unifiedtrace.ParseGoTrace(buildTrace(false))
	if err != nil {
		t.Fatalf("ParseGoTrace(open): %v", err)
	}
	if len(gtOpen.GCCycles) != 1 {
		t.Fatalf("open GCCycles = %d, want 1", len(gtOpen.GCCycles))
	}
	if gtOpen.GCCycles[0].StartNS != 1_000_010 || gtOpen.GCCycles[0].EndNS != 1_000_120 {
		t.Errorf("open GCCycles[0] = [%d, %d], want [1000010, 1000120]", gtOpen.GCCycles[0].StartNS, gtOpen.GCCycles[0].EndNS)
	}
}

func TestFitCalibrationSleepDiscontinuity(t *testing.T) {
	normal := []unifiedtrace.ClockSample{
		{CPUNS: 10_000_000, GPUNS: 1_000_000, MachAbsNS: 10_000_000, MachContNS: 50_000_000},
		{CPUNS: 11_000_000, GPUNS: 2_000_000, MachAbsNS: 11_000_000, MachContNS: 51_000_500}, // +500ns jitter (< 1ms)
	}
	cal, err := unifiedtrace.FitCalibration(normal)
	if err != nil {
		t.Fatalf("FitCalibration(normal): %v", err)
	}
	if cal.SleepDiscontinuity {
		t.Errorf("normal SleepDiscontinuity = true, want false (delta=%d)", cal.ClockDiscontinuityNS)
	}
	if cal.ClockDiscontinuityNS != 500 {
		t.Errorf("normal ClockDiscontinuityNS = %d, want 500", cal.ClockDiscontinuityNS)
	}

	slept := []unifiedtrace.ClockSample{
		{CPUNS: 10_000_000, GPUNS: 1_000_000, MachAbsNS: 10_000_000, MachContNS: 50_000_000},
		{CPUNS: 11_000_000, GPUNS: 2_000_000, MachAbsNS: 11_000_000, MachContNS: 5_051_000_000}, // +5s system sleep
	}
	calSlept, err := unifiedtrace.FitCalibration(slept)
	if err != nil {
		t.Fatalf("FitCalibration(slept): %v", err)
	}
	if !calSlept.SleepDiscontinuity {
		t.Errorf("slept SleepDiscontinuity = false, want true")
	}
	if calSlept.ClockDiscontinuityNS != 5_000_000_000 {
		t.Errorf("slept ClockDiscontinuityNS = %d, want 5000000000", calSlept.ClockDiscontinuityNS)
	}
}

func TestStreamingCompactChromeTraceAndTracks(t *testing.T) {
	tl := &unifiedtrace.Timeline{
		DeviceName: "Apple M-series",
		StartNS:    1_000,
		EndNS:      10_000,
	}
	tl.RecordCounter("mem_pressure", 2_000, map[string]float64{"level": 2, "rss_mb": 512.5})
	tl.RecordMarker("latency_spike", 3_000, map[string]any{"p99_ms": 24.5})
	tl.RecordSpan("ane", "matmul", 4_000, 6_000, map[string]any{"layer": 1})
	tl.RecordSpan("rdma", "allreduce", 5_000, 8_000, map[string]any{"bytes": 65536})

	var buf bytes.Buffer
	if err := tl.WriteChromeTrace(&buf); err != nil {
		t.Fatalf("WriteChromeTrace: %v", err)
	}
	raw := buf.String()
	if strings.Contains(raw, "\n  ") {
		t.Errorf("WriteChromeTrace output appears pretty-printed; want compact streaming JSON")
	}
	if strings.Count(strings.TrimSuffix(raw, "\n"), "\n") != 0 {
		t.Errorf("WriteChromeTrace output contains embedded newlines; want compact JSON")
	}

	var parsed unifiedtrace.ChromeTrace
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}

	var (
		sawCounter bool
		sawMarker  bool
		spanTIDs   = make(map[string]int)
	)
	for _, ev := range parsed.TraceEvents {
		switch {
		case ev.Ph == "C" && ev.Name == "mem_pressure":
			sawCounter = true
			if ev.Args["level"] != float64(2) || ev.Args["rss_mb"] != 512.5 {
				t.Errorf("counter args = %+v", ev.Args)
			}
		case ev.Ph == "i" && ev.Name == "latency_spike":
			sawMarker = true
			if ev.Scope != "g" {
				t.Errorf("marker scope = %q, want %q", ev.Scope, "g")
			}
		case ev.Ph == "X" && (ev.Name == "matmul" || ev.Name == "allreduce"):
			spanTIDs[ev.Name] = ev.TID
		}
	}
	if !sawCounter {
		t.Error("missing counter event ph:C")
	}
	if !sawMarker {
		t.Error("missing marker event ph:i s:g")
	}
	if len(spanTIDs) != 2 || spanTIDs["matmul"] == spanTIDs["allreduce"] {
		t.Errorf("expected distinct TIDs for ane and rdma spans, got %+v", spanTIDs)
	}
}

func TestWriteBundle(t *testing.T) {
	tl := &unifiedtrace.Timeline{
		DeviceName: "Test GPU",
		StartNS:    1_000,
		EndNS:      5_000,
		RawGoTrace: []byte("go 1.27 trace\x00\x00\x00payload"),
	}
	tl.RecordMarker("trigger", 2_000, map[string]any{"src": "test"})

	dir := filepath.Join(t.TempDir(), "bundle")
	extra := map[string]io.WriterTo{
		"heap.pprof":  bytes.NewReader([]byte("fake-heap-profile")),
		"skipped.txt": nil,
	}
	if err := unifiedtrace.WriteBundle(dir, tl, extra); err != nil {
		t.Fatalf("WriteBundle: %v", err)
	}

	gotTrace, err := os.ReadFile(filepath.Join(dir, "trace.out"))
	if err != nil {
		t.Fatalf("read trace.out: %v", err)
	}
	if !bytes.Equal(gotTrace, tl.RawGoTrace) {
		t.Errorf("trace.out mismatch")
	}

	gzFile, err := os.Open(filepath.Join(dir, "timeline.json.gz"))
	if err != nil {
		t.Fatalf("open timeline.json.gz: %v", err)
	}
	defer gzFile.Close()
	gzr, err := gzip.NewReader(gzFile)
	if err != nil {
		t.Fatalf("gzip.NewReader: %v", err)
	}
	defer gzr.Close()
	var ct unifiedtrace.ChromeTrace
	if err := json.NewDecoder(gzr).Decode(&ct); err != nil {
		t.Fatalf("decode timeline.json.gz: %v", err)
	}
	if len(ct.TraceEvents) == 0 {
		t.Error("timeline.json.gz decoded 0 events")
	}

	gotHeap, err := os.ReadFile(filepath.Join(dir, "heap.pprof"))
	if err != nil {
		t.Fatalf("read heap.pprof: %v", err)
	}
	if string(gotHeap) != "fake-heap-profile" {
		t.Errorf("heap.pprof = %q, want fake-heap-profile", gotHeap)
	}
	if _, err := os.Stat(filepath.Join(dir, "skipped.txt")); !os.IsNotExist(err) {
		t.Errorf("skipped.txt should not exist")
	}

	// Reject path traversal in extra attachment names.
	if err := unifiedtrace.WriteBundle(dir, tl, map[string]io.WriterTo{
		"../escape.txt": bytes.NewReader([]byte("x")),
	}); err == nil {
		t.Error("expected error for path traversal attachment name")
	}
}
