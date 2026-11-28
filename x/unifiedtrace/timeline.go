//go:build darwin

package unifiedtrace

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"sort"
)

// CounterSample records a named numeric counter series at a monotonic Mach
// timestamp. It is exported as a Chrome Trace "C" counter event.
type CounterSample struct {
	Name   string
	TSNS   uint64
	Values map[string]float64
}

// MarkerEvent records a global instant marker at a monotonic Mach timestamp.
// It is exported as a Chrome Trace "i" instant event with scope "g".
type MarkerEvent struct {
	Name string
	TSNS uint64
	Args map[string]any
}

// SpanEvent records a generic duration span on a named track (for external
// telemetry sources such as x/metalcounters, x/ane, or x/rdma). It is exported
// as a Chrome Trace "X" complete event.
type SpanEvent struct {
	Track   string
	Name    string
	StartNS uint64
	EndNS   uint64
	Args    map[string]any
}

// Timeline holds the correlated Go runtime/trace, x/signpost, Metal GPU, and
// generic track telemetry from a single recording window on Darwin's monotonic
// Mach clock.
type Timeline struct {
	DeviceName         string
	StartNS            uint64
	EndNS              uint64
	ContinuousOffsetNS int64
	Calibration        Calibration
	GoTrace            *GoTrace
	RawGoTrace         []byte
	Signposts          []SignpostEvent
	GPUEvents          []GPUEvent
	Counters           []CounterSample
	Markers            []MarkerEvent
	Spans              []SpanEvent
}

// RecordCounter appends a counter sample to t.
func (t *Timeline) RecordCounter(name string, tsNS uint64, values map[string]float64) {
	t.Counters = append(t.Counters, CounterSample{
		Name:   name,
		TSNS:   tsNS,
		Values: cloneFloatMap(values),
	})
}

// RecordMarker appends a global instant marker to t.
func (t *Timeline) RecordMarker(name string, tsNS uint64, args map[string]any) {
	t.Markers = append(t.Markers, MarkerEvent{
		Name: name,
		TSNS: tsNS,
		Args: cloneArgs(args),
	})
}

// RecordSpan appends a generic duration span on a named track to t.
func (t *Timeline) RecordSpan(track, name string, startNS, endNS uint64, args map[string]any) {
	t.Spans = append(t.Spans, SpanEvent{
		Track:   track,
		Name:    name,
		StartNS: startNS,
		EndNS:   endNS,
		Args:    cloneArgs(args),
	})
}

// Summary aggregates global duration, overlap, and event counts for a [Timeline].
type Summary struct {
	WallNS          uint64
	GPUExecNS       uint64
	GPUQueueWaitNS  int64 // signed sum of (GPUStartNS - CommitNS) to expose sub-µs skew
	STWPauseNS      uint64
	STWOverlapGPUNS uint64
	STWCount        int
	GCCycleCount    int
	MarkAssistCount int
	LockWaitCount   int
	UserRegionCount int
	UserTaskCount   int
	SignpostCount   int
	GPUEventCount   int
	CounterCount    int
	MarkerCount     int
	SpanCount       int
}

// IntervalOverlapNS returns the nanosecond overlap of [a0, a1] and [b0, b1].
func IntervalOverlapNS(a0, a1, b0, b1 uint64) uint64 {
	if a1 <= a0 || b1 <= b0 {
		return 0
	}
	start := max(a0, b0)
	end := min(a1, b1)
	if end <= start {
		return 0
	}
	return end - start
}

// STWOverlapNS returns the total nanosecond overlap between [startNS, endNS]
// and all stop-the-world GC pauses recorded in t.
func (t *Timeline) STWOverlapNS(startNS, endNS uint64) uint64 {
	if t == nil || t.GoTrace == nil || endNS <= startNS {
		return 0
	}
	var total uint64
	for _, p := range t.GoTrace.STWPauses {
		total += IntervalOverlapNS(startNS, endNS, p.StartNS, p.EndNS)
	}
	return total
}

// GCOverlapNS returns the total nanosecond overlap between [startNS, endNS]
// and all GC cycles recorded in t.
func (t *Timeline) GCOverlapNS(startNS, endNS uint64) uint64 {
	if t == nil || t.GoTrace == nil || endNS <= startNS {
		return 0
	}
	var total uint64
	for _, c := range t.GoTrace.GCCycles {
		total += IntervalOverlapNS(startNS, endNS, c.StartNS, c.EndNS)
	}
	return total
}

// Summarize computes aggregate durations, GPU execution overlap with Go STW
// pauses, and event counts across all correlated sources.
func (t *Timeline) Summarize() Summary {
	if t == nil {
		return Summary{}
	}
	var sum Summary
	if t.EndNS > t.StartNS {
		sum.WallNS = t.EndNS - t.StartNS
	}
	if t.GoTrace != nil {
		sum.STWCount = len(t.GoTrace.STWPauses)
		sum.GCCycleCount = len(t.GoTrace.GCCycles)
		sum.MarkAssistCount = len(t.GoTrace.GCMarkAssists)
		sum.LockWaitCount = len(t.GoTrace.LockWaits)
		sum.UserRegionCount = len(t.GoTrace.UserRegions)
		sum.UserTaskCount = len(t.GoTrace.UserTasks)
		for _, p := range t.GoTrace.STWPauses {
			if p.EndNS > p.StartNS {
				sum.STWPauseNS += p.EndNS - p.StartNS
			}
		}
	}
	sum.SignpostCount = len(t.Signposts)
	sum.GPUEventCount = len(t.GPUEvents)
	sum.CounterCount = len(t.Counters)
	sum.MarkerCount = len(t.Markers)
	sum.SpanCount = len(t.Spans)

	for _, ev := range t.GPUEvents {
		if ev.GPUStartNS > 0 && ev.CommitNS > 0 {
			sum.GPUQueueWaitNS += int64(ev.GPUStartNS) - int64(ev.CommitNS)
		}
		if ev.GPUEndNS > ev.GPUStartNS {
			sum.GPUExecNS += ev.GPUEndNS - ev.GPUStartNS
			sum.STWOverlapGPUNS += t.STWOverlapNS(ev.GPUStartNS, ev.GPUEndNS)
		}
	}
	return sum
}

// ChromeTrace is the Chrome Trace Event Format (JSON Object Format) accepted
// by Perfetto (ui.perfetto.dev) and chrome://tracing.
type ChromeTrace struct {
	DisplayTimeUnit string        `json:"displayTimeUnit"`
	TraceEvents     []ChromeEvent `json:"traceEvents"`
}

// ChromeEvent represents a single event in Chrome Trace Event JSON.
// Timestamps (TS) and durations (Dur) are in microseconds relative to t0.
type ChromeEvent struct {
	Name  string         `json:"name"`
	Cat   string         `json:"cat,omitempty"`
	Ph    string         `json:"ph"`
	Scope string         `json:"s,omitempty"`
	TS    float64        `json:"ts"`
	Dur   float64        `json:"dur,omitempty"`
	PID   int            `json:"pid"`
	TID   int            `json:"tid"`
	Args  map[string]any `json:"args,omitempty"`
}

// ChromeTrace projects all correlated sources in t onto a single Chrome Trace
// Event document anchored at the earliest observed timestamp.
func (t *Timeline) ChromeTrace() ChromeTrace {
	var evs []ChromeEvent
	_ = t.eachChromeEvent(func(ev ChromeEvent) error {
		evs = append(evs, ev)
		return nil
	})
	return ChromeTrace{
		DisplayTimeUnit: "ns",
		TraceEvents:     evs,
	}
}

// WriteChromeTrace streams compact Chrome Trace Event JSON directly to w
// without materializing a full event slice. Callers may pass a gzip.Writer
// to compress the stream on the fly.
func (t *Timeline) WriteChromeTrace(w io.Writer) error {
	bw := bufio.NewWriterSize(w, 32<<10)
	if _, err := bw.WriteString(`{"displayTimeUnit":"ns","traceEvents":[`); err != nil {
		return fmt.Errorf("unifiedtrace: write chrome trace header: %w", err)
	}

	var (
		ebuf  bytes.Buffer
		enc   = json.NewEncoder(&ebuf)
		first = true
	)
	enc.SetEscapeHTML(false)

	err := t.eachChromeEvent(func(ev ChromeEvent) error {
		if !first {
			if err := bw.WriteByte(','); err != nil {
				return err
			}
		}
		first = false
		ebuf.Reset()
		if err := enc.Encode(ev); err != nil {
			return err
		}
		b := ebuf.Bytes()
		if len(b) > 0 && b[len(b)-1] == '\n' {
			b = b[:len(b)-1]
		}
		_, err := bw.Write(b)
		return err
	})
	if err != nil {
		return fmt.Errorf("unifiedtrace: encode chrome trace: %w", err)
	}

	if _, err := bw.WriteString("]}\n"); err != nil {
		return fmt.Errorf("unifiedtrace: write chrome trace footer: %w", err)
	}
	if err := bw.Flush(); err != nil {
		return fmt.Errorf("unifiedtrace: flush chrome trace: %w", err)
	}
	return nil
}

func (t *Timeline) eachChromeEvent(emit func(ChromeEvent) error) error {
	const (
		pidGoTrace  = 1
		pidSignpost = 2
		pidMetalGPU = 3
		pidTracks   = 4
	)

	t0 := t.StartNS
	updateT0 := func(ts uint64) {
		if ts == 0 {
			return
		}
		if t0 == 0 || ts < t0 {
			t0 = ts
		}
	}
	for _, sp := range t.Signposts {
		updateT0(sp.StartNS)
	}
	for _, ev := range t.GPUEvents {
		updateT0(ev.CommitNS)
		updateT0(ev.GPUStartNS)
		updateT0(ev.KernelStartNS)
	}
	for _, c := range t.Counters {
		updateT0(c.TSNS)
	}
	for _, m := range t.Markers {
		updateT0(m.TSNS)
	}
	for _, sp := range t.Spans {
		updateT0(sp.StartNS)
	}
	if t.GoTrace != nil {
		for _, iv := range t.GoTrace.STWPauses {
			updateT0(iv.StartNS)
		}
		for _, iv := range t.GoTrace.GCCycles {
			updateT0(iv.StartNS)
		}
		for _, iv := range t.GoTrace.GCMarkAssists {
			updateT0(iv.StartNS)
		}
		for _, iv := range t.GoTrace.LockWaits {
			updateT0(iv.StartNS)
		}
		for _, iv := range t.GoTrace.UserRegions {
			updateT0(iv.StartNS)
		}
		for _, iv := range t.GoTrace.UserTasks {
			updateT0(iv.StartNS)
		}
		for _, c := range t.GoTrace.HeapCounters {
			updateT0(c.TSNS)
		}
	}

	relUS := func(ns uint64) float64 {
		if ns <= t0 {
			return 0
		}
		return float64(ns-t0) / 1e3
	}
	durUS := func(startNS, endNS uint64) float64 {
		if endNS <= startNS {
			return 0
		}
		return float64(endNS-startNS) / 1e3
	}

	emitMeta := func(pid, tid int, ph, name string) error {
		return emit(ChromeEvent{
			Name: ph,
			Ph:   "M",
			PID:  pid,
			TID:  tid,
			Args: map[string]any{"name": name},
		})
	}

	meta := []struct {
		pid  int
		tid  int
		ph   string
		name string
	}{
		{pidGoTrace, 0, "process_name", "Go runtime/trace"},
		{pidGoTrace, 1, "thread_name", "User Tasks & Regions"},
		{pidGoTrace, 2, "thread_name", "GC Cycles"},
		{pidGoTrace, 3, "thread_name", "GC STW Pauses"},
		{pidGoTrace, 4, "thread_name", "Sync / Lock Waits"},
		{pidSignpost, 0, "process_name", "x/signpost"},
		{pidSignpost, 1, "thread_name", "PointsOfInterest"},
	}
	for _, m := range meta {
		if err := emitMeta(m.pid, m.tid, m.ph, m.name); err != nil {
			return err
		}
	}
	if t.GoTrace != nil && len(t.GoTrace.GCMarkAssists) > 0 {
		if err := emitMeta(pidGoTrace, 5, "thread_name", "GC Mark Assists"); err != nil {
			return err
		}
	}

	gpuLabel := "Metal GPU"
	if t.DeviceName != "" {
		gpuLabel = "Metal GPU (" + t.DeviceName + ")"
	}
	gpuMeta := []struct {
		tid  int
		ph   string
		name string
	}{
		{0, "process_name", gpuLabel},
		{1, "thread_name", "GPU Execution"},
		{2, "thread_name", "GPU Queue Wait"},
		{3, "thread_name", "Kernel Time"},
		{4, "thread_name", "Clock Calibration"},
	}
	for _, m := range gpuMeta {
		if err := emitMeta(pidMetalGPU, m.tid, m.ph, m.name); err != nil {
			return err
		}
	}

	var trackTID map[string]int
	if len(t.Spans) > 0 || len(t.Counters) > 0 || len(t.Markers) > 0 {
		if err := emitMeta(pidTracks, 0, "process_name", "Telemetry Tracks"); err != nil {
			return err
		}
		if len(t.Spans) > 0 {
			seen := make(map[string]struct{}, len(t.Spans))
			var names []string
			for _, sp := range t.Spans {
				if _, ok := seen[sp.Track]; !ok {
					seen[sp.Track] = struct{}{}
					names = append(names, sp.Track)
				}
			}
			sort.Strings(names)
			trackTID = make(map[string]int, len(names))
			for i, name := range names {
				tid := i + 1
				trackTID[name] = tid
				label := name
				if label == "" {
					label = "default"
				}
				if err := emitMeta(pidTracks, tid, "thread_name", label); err != nil {
					return err
				}
			}
		}
	}

	if t.GoTrace != nil {
		for _, iv := range t.GoTrace.UserTasks {
			if err := emit(ChromeEvent{
				Name: iv.Name,
				Cat:  "go-trace,task",
				Ph:   "X",
				TS:   relUS(iv.StartNS),
				Dur:  durUS(iv.StartNS, iv.EndNS),
				PID:  pidGoTrace,
				TID:  1,
				Args: map[string]any{"task_id": iv.TaskID, "g": iv.G},
			}); err != nil {
				return err
			}
		}
		for _, iv := range t.GoTrace.UserRegions {
			if err := emit(ChromeEvent{
				Name: iv.Name,
				Cat:  "go-trace,region",
				Ph:   "X",
				TS:   relUS(iv.StartNS),
				Dur:  durUS(iv.StartNS, iv.EndNS),
				PID:  pidGoTrace,
				TID:  1,
				Args: map[string]any{"task_id": iv.TaskID, "g": iv.G},
			}); err != nil {
				return err
			}
		}
		for _, iv := range t.GoTrace.GCCycles {
			if err := emit(ChromeEvent{
				Name: iv.Name,
				Cat:  "go-trace,gc",
				Ph:   "X",
				TS:   relUS(iv.StartNS),
				Dur:  durUS(iv.StartNS, iv.EndNS),
				PID:  pidGoTrace,
				TID:  2,
			}); err != nil {
				return err
			}
		}
		for _, iv := range t.GoTrace.STWPauses {
			if err := emit(ChromeEvent{
				Name: "STW: " + iv.Name,
				Cat:  "go-trace,stw",
				Ph:   "X",
				TS:   relUS(iv.StartNS),
				Dur:  durUS(iv.StartNS, iv.EndNS),
				PID:  pidGoTrace,
				TID:  3,
				Args: map[string]any{"g": iv.G},
			}); err != nil {
				return err
			}
		}
		for _, iv := range t.GoTrace.LockWaits {
			if err := emit(ChromeEvent{
				Name: iv.Name,
				Cat:  "go-trace,lock-wait",
				Ph:   "X",
				TS:   relUS(iv.StartNS),
				Dur:  durUS(iv.StartNS, iv.EndNS),
				PID:  pidGoTrace,
				TID:  4,
				Args: map[string]any{"g": iv.G},
			}); err != nil {
				return err
			}
		}
		for _, iv := range t.GoTrace.GCMarkAssists {
			if err := emit(ChromeEvent{
				Name: iv.Name,
				Cat:  "go-trace,gc-mark-assist",
				Ph:   "X",
				TS:   relUS(iv.StartNS),
				Dur:  durUS(iv.StartNS, iv.EndNS),
				PID:  pidGoTrace,
				TID:  5,
				Args: map[string]any{"g": iv.G},
			}); err != nil {
				return err
			}
		}
		for _, c := range t.GoTrace.HeapCounters {
			if err := emit(ChromeEvent{
				Name: c.Name,
				Cat:  "go-trace,heap",
				Ph:   "C",
				TS:   relUS(c.TSNS),
				PID:  pidGoTrace,
				TID:  0,
				Args: floatMapToAny(c.Values),
			}); err != nil {
				return err
			}
		}
	}

	for _, sp := range t.Signposts {
		args := map[string]any{"signpost_id": uint64(sp.ID)}
		maps.Copy(args, sp.Args)
		if err := emit(ChromeEvent{
			Name: sp.Name,
			Cat:  "signpost",
			Ph:   "X",
			TS:   relUS(sp.StartNS),
			Dur:  durUS(sp.StartNS, sp.EndNS),
			PID:  pidSignpost,
			TID:  1,
			Args: args,
		}); err != nil {
			return err
		}
	}

	for _, ev := range t.GPUEvents {
		if ev.GPUStartNS > 0 && ev.GPUEndNS > ev.GPUStartNS {
			if err := emit(ChromeEvent{
				Name: ev.Name + " GPU",
				Cat:  "metal-gpu,exec",
				Ph:   "X",
				TS:   relUS(ev.GPUStartNS),
				Dur:  durUS(ev.GPUStartNS, ev.GPUEndNS),
				PID:  pidMetalGPU,
				TID:  1,
				Args: cloneArgs(ev.Args),
			}); err != nil {
				return err
			}
		}
		if ev.CommitNS > 0 && ev.GPUStartNS > ev.CommitNS {
			if err := emit(ChromeEvent{
				Name: ev.Name + " queue",
				Cat:  "metal-gpu,queue",
				Ph:   "X",
				TS:   relUS(ev.CommitNS),
				Dur:  durUS(ev.CommitNS, ev.GPUStartNS),
				PID:  pidMetalGPU,
				TID:  2,
				Args: cloneArgs(ev.Args),
			}); err != nil {
				return err
			}
		}
		if ev.KernelStartNS > 0 && ev.KernelEndNS > ev.KernelStartNS {
			if err := emit(ChromeEvent{
				Name: ev.Name + " kernel",
				Cat:  "metal-gpu,kernel",
				Ph:   "X",
				TS:   relUS(ev.KernelStartNS),
				Dur:  durUS(ev.KernelStartNS, ev.KernelEndNS),
				PID:  pidMetalGPU,
				TID:  3,
				Args: cloneArgs(ev.Args),
			}); err != nil {
				return err
			}
		}
	}

	for i, s := range t.Calibration.Samples {
		if s.CPUNS >= t0 {
			if err := emit(ChromeEvent{
				Name: fmt.Sprintf("SampleTimestamps#%d", i),
				Cat:  "metal-gpu,calibration",
				Ph:   "i",
				TS:   relUS(s.CPUNS),
				PID:  pidMetalGPU,
				TID:  4,
				Args: map[string]any{
					"cpu_ns":      s.CPUNS,
					"gpu_ns":      s.GPUNS,
					"mach_abs_ns": s.MachAbsNS,
				},
			}); err != nil {
				return err
			}
		}
	}

	for _, c := range t.Counters {
		if err := emit(ChromeEvent{
			Name: c.Name,
			Cat:  "counter",
			Ph:   "C",
			TS:   relUS(c.TSNS),
			PID:  pidTracks,
			TID:  0,
			Args: floatMapToAny(c.Values),
		}); err != nil {
			return err
		}
	}

	for _, m := range t.Markers {
		if err := emit(ChromeEvent{
			Name:  m.Name,
			Cat:   "marker",
			Ph:    "i",
			Scope: "g",
			TS:    relUS(m.TSNS),
			PID:   pidTracks,
			TID:   0,
			Args:  cloneArgs(m.Args),
		}); err != nil {
			return err
		}
	}

	for _, sp := range t.Spans {
		cat := "track"
		if sp.Track != "" {
			cat = "track," + sp.Track
		}
		if err := emit(ChromeEvent{
			Name: sp.Name,
			Cat:  cat,
			Ph:   "X",
			TS:   relUS(sp.StartNS),
			Dur:  durUS(sp.StartNS, sp.EndNS),
			PID:  pidTracks,
			TID:  trackTID[sp.Track],
			Args: cloneArgs(sp.Args),
		}); err != nil {
			return err
		}
	}

	return nil
}

func floatMapToAny(src map[string]float64) map[string]any {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]any, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}
