//go:build darwin

package unifiedtrace

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
)

// Timeline holds the correlated Go runtime/trace, x/signpost, and Metal GPU
// telemetry from a single recording window on Darwin's monotonic Mach clock.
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
	LockWaitCount   int
	UserRegionCount int
	UserTaskCount   int
	SignpostCount   int
	GPUEventCount   int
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
	Name string         `json:"name"`
	Cat  string         `json:"cat,omitempty"`
	Ph   string         `json:"ph"`
	TS   float64        `json:"ts"`
	Dur  float64        `json:"dur,omitempty"`
	PID  int            `json:"pid"`
	TID  int            `json:"tid"`
	Args map[string]any `json:"args,omitempty"`
}

// ChromeTrace projects all correlated sources in t onto a single Chrome Trace
// Event document anchored at the earliest observed timestamp.
func (t *Timeline) ChromeTrace() ChromeTrace {
	const (
		pidGoTrace  = 1
		pidSignpost = 2
		pidMetalGPU = 3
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
	if t.GoTrace != nil {
		for _, iv := range t.GoTrace.STWPauses {
			updateT0(iv.StartNS)
		}
		for _, iv := range t.GoTrace.GCCycles {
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

	var evs []ChromeEvent
	addMeta := func(pid, tid int, ph, name string) {
		evs = append(evs, ChromeEvent{
			Name: ph,
			Ph:   "M",
			PID:  pid,
			TID:  tid,
			Args: map[string]any{"name": name},
		})
	}

	addMeta(pidGoTrace, 0, "process_name", "Go runtime/trace")
	addMeta(pidGoTrace, 1, "thread_name", "User Tasks & Regions")
	addMeta(pidGoTrace, 2, "thread_name", "GC Cycles")
	addMeta(pidGoTrace, 3, "thread_name", "GC STW Pauses")
	addMeta(pidGoTrace, 4, "thread_name", "Sync / Lock Waits")

	addMeta(pidSignpost, 0, "process_name", "x/signpost")
	addMeta(pidSignpost, 1, "thread_name", "PointsOfInterest")

	gpuLabel := "Metal GPU"
	if t.DeviceName != "" {
		gpuLabel = "Metal GPU (" + t.DeviceName + ")"
	}
	addMeta(pidMetalGPU, 0, "process_name", gpuLabel)
	addMeta(pidMetalGPU, 1, "thread_name", "GPU Execution")
	addMeta(pidMetalGPU, 2, "thread_name", "GPU Queue Wait")
	addMeta(pidMetalGPU, 3, "thread_name", "Kernel Time")
	addMeta(pidMetalGPU, 4, "thread_name", "Clock Calibration")

	if t.GoTrace != nil {
		for _, iv := range t.GoTrace.UserTasks {
			evs = append(evs, ChromeEvent{
				Name: iv.Name,
				Cat:  "go-trace,task",
				Ph:   "X",
				TS:   relUS(iv.StartNS),
				Dur:  durUS(iv.StartNS, iv.EndNS),
				PID:  pidGoTrace,
				TID:  1,
				Args: map[string]any{"task_id": iv.TaskID, "g": iv.G},
			})
		}
		for _, iv := range t.GoTrace.UserRegions {
			evs = append(evs, ChromeEvent{
				Name: iv.Name,
				Cat:  "go-trace,region",
				Ph:   "X",
				TS:   relUS(iv.StartNS),
				Dur:  durUS(iv.StartNS, iv.EndNS),
				PID:  pidGoTrace,
				TID:  1,
				Args: map[string]any{"task_id": iv.TaskID, "g": iv.G},
			})
		}
		for _, iv := range t.GoTrace.GCCycles {
			evs = append(evs, ChromeEvent{
				Name: iv.Name,
				Cat:  "go-trace,gc",
				Ph:   "X",
				TS:   relUS(iv.StartNS),
				Dur:  durUS(iv.StartNS, iv.EndNS),
				PID:  pidGoTrace,
				TID:  2,
			})
		}
		for _, iv := range t.GoTrace.STWPauses {
			evs = append(evs, ChromeEvent{
				Name: "STW: " + iv.Name,
				Cat:  "go-trace,stw",
				Ph:   "X",
				TS:   relUS(iv.StartNS),
				Dur:  durUS(iv.StartNS, iv.EndNS),
				PID:  pidGoTrace,
				TID:  3,
				Args: map[string]any{"g": iv.G},
			})
		}
		for _, iv := range t.GoTrace.LockWaits {
			evs = append(evs, ChromeEvent{
				Name: iv.Name,
				Cat:  "go-trace,lock-wait",
				Ph:   "X",
				TS:   relUS(iv.StartNS),
				Dur:  durUS(iv.StartNS, iv.EndNS),
				PID:  pidGoTrace,
				TID:  4,
				Args: map[string]any{"g": iv.G},
			})
		}
	}

	for _, sp := range t.Signposts {
		args := map[string]any{"signpost_id": uint64(sp.ID)}
		maps.Copy(args, sp.Args)
		evs = append(evs, ChromeEvent{
			Name: sp.Name,
			Cat:  "signpost",
			Ph:   "X",
			TS:   relUS(sp.StartNS),
			Dur:  durUS(sp.StartNS, sp.EndNS),
			PID:  pidSignpost,
			TID:  1,
			Args: args,
		})
	}

	for _, ev := range t.GPUEvents {
		if ev.GPUStartNS > 0 && ev.GPUEndNS > ev.GPUStartNS {
			evs = append(evs, ChromeEvent{
				Name: ev.Name + " GPU",
				Cat:  "metal-gpu,exec",
				Ph:   "X",
				TS:   relUS(ev.GPUStartNS),
				Dur:  durUS(ev.GPUStartNS, ev.GPUEndNS),
				PID:  pidMetalGPU,
				TID:  1,
				Args: cloneArgs(ev.Args),
			})
		}
		if ev.CommitNS > 0 && ev.GPUStartNS > ev.CommitNS {
			evs = append(evs, ChromeEvent{
				Name: ev.Name + " queue",
				Cat:  "metal-gpu,queue",
				Ph:   "X",
				TS:   relUS(ev.CommitNS),
				Dur:  durUS(ev.CommitNS, ev.GPUStartNS),
				PID:  pidMetalGPU,
				TID:  2,
				Args: cloneArgs(ev.Args),
			})
		}
		if ev.KernelStartNS > 0 && ev.KernelEndNS > ev.KernelStartNS {
			evs = append(evs, ChromeEvent{
				Name: ev.Name + " kernel",
				Cat:  "metal-gpu,kernel",
				Ph:   "X",
				TS:   relUS(ev.KernelStartNS),
				Dur:  durUS(ev.KernelStartNS, ev.KernelEndNS),
				PID:  pidMetalGPU,
				TID:  3,
				Args: cloneArgs(ev.Args),
			})
		}
	}

	for i, s := range t.Calibration.Samples {
		if s.CPUNS >= t0 {
			evs = append(evs, ChromeEvent{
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
			})
		}
	}

	return ChromeTrace{
		DisplayTimeUnit: "ns",
		TraceEvents:     evs,
	}
}

// WriteChromeTrace encodes t as Chrome Trace Event JSON to w.
func (t *Timeline) WriteChromeTrace(w io.Writer) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(t.ChromeTrace()); err != nil {
		return fmt.Errorf("unifiedtrace: encode chrome trace: %w", err)
	}
	return nil
}
