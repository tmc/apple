//go:build darwin

package main

import (
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/tmc/apple/x/unifiedtrace"
)

// StepSummary holds correlated metrics for a single decode step on the unified
// monotonic nanosecond timeline.
type StepSummary struct {
	Step           int
	EncodeNS       uint64
	LockWaitNS     uint64
	GPUQueueWaitNS int64 // GPUStartNS - CommitNS (signed to expose sub-µs clock skew)
	GPUExecNS      uint64
	GCOverlapStep  uint64 // STW GC pause overlap with the step window
	GCOverlapGPU   uint64 // STW GC pause overlap with GPU execution
}

// ReportSummary combines the global timeline summary with per-step breakdowns.
type ReportSummary struct {
	Global             unifiedtrace.Summary
	Steps              []StepSummary
	TotalEncodeNS      uint64
	TotalLockWaitNS    uint64
	TotalGCOverlapStep uint64
}

// Summarize computes per-step and global correlated metrics from res.
func Summarize(res *RunResult) ReportSummary {
	sum := ReportSummary{
		Global: res.Timeline.Summarize(),
		Steps:  make([]StepSummary, 0, len(res.Steps)),
	}
	for _, st := range res.Steps {
		s := StepSummary{Step: st.Step}
		if st.EncodeEndNS > st.EncodeStartNS {
			s.EncodeNS = st.EncodeEndNS - st.EncodeStartNS
		}
		if st.LockWaitEnd > st.LockWaitStart {
			s.LockWaitNS = st.LockWaitEnd - st.LockWaitStart
		}
		if st.GPU.GPUStartNS > 0 && st.GPU.CommitNS > 0 {
			s.GPUQueueWaitNS = int64(st.GPU.GPUStartNS) - int64(st.GPU.CommitNS)
		}
		if st.GPU.GPUEndNS > st.GPU.GPUStartNS {
			s.GPUExecNS = st.GPU.GPUEndNS - st.GPU.GPUStartNS
			s.GCOverlapGPU = res.Timeline.STWOverlapNS(st.GPU.GPUStartNS, st.GPU.GPUEndNS)
		}
		s.GCOverlapStep = res.Timeline.STWOverlapNS(st.StepStartNS, st.StepEndNS)

		sum.TotalEncodeNS += s.EncodeNS
		sum.TotalLockWaitNS += s.LockWaitNS
		sum.TotalGCOverlapStep += s.GCOverlapStep
		sum.Steps = append(sum.Steps, s)
	}
	return sum
}

// PrintSummary writes the correlated timeline report to w.
func PrintSummary(w io.Writer, res *RunResult, sum ReportSummary) {
	tl := res.Timeline
	g := sum.Global

	fmt.Fprintf(w, "Unified Timeline Summary (zero-cgo, mach_absolute_time / mach_continuous_time)\n")
	fmt.Fprintf(w, "Device: %s | Steps: %d | Elements: %d | Iters: %d | Checksum: %.4f\n",
		tl.DeviceName, res.Config.Steps, res.Config.Elements, res.Config.Iters, res.Checksum)
	fmt.Fprintf(w, "Clock calibration (MTLDevice.SampleTimestamps, %d samples): slope=%.9f drift=%+.2f ppm max_res=%.1f ns rms_res=%.1f ns monotonic=(cpu:%t gpu:%t)\n",
		len(tl.Calibration.Samples),
		tl.Calibration.Slope,
		tl.Calibration.DriftPPM,
		tl.Calibration.MaxResidualNS,
		tl.Calibration.RMSResidualNS,
		tl.Calibration.MonotonicCPU,
		tl.Calibration.MonotonicGPU,
	)
	fmt.Fprintf(w, "Clock domain offset (mach_continuous - mach_absolute): %d ns\n", tl.ContinuousOffsetNS)
	if tl.GoTrace != nil {
		fmt.Fprintf(w, "Go runtime/trace (%s): freq=%d Hz anchors=%d events=%d regions=%d stw=%d gc=%d lock_waits=%d | x/signpost intervals=%d\n\n",
			tl.GoTrace.Header,
			tl.GoTrace.FreqHz,
			len(tl.GoTrace.Anchors),
			tl.GoTrace.TotalEvents,
			g.UserRegionCount,
			g.STWCount,
			g.GCCycleCount,
			g.LockWaitCount,
			g.SignpostCount,
		)
	}

	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "STEP\tCPU ENCODE\tLOCK WAIT\tGPU QUEUE\tGPU EXEC\tGC OVERLAP (STEP)\tGC OVERLAP (GPU)")
	fmt.Fprintln(tw, "----\t----------\t---------\t---------\t--------\t-----------------\t----------------")
	for _, s := range sum.Steps {
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\t%s\t%s\n",
			s.Step,
			fmtNS(s.EncodeNS),
			fmtNS(s.LockWaitNS),
			fmtSignedNS(s.GPUQueueWaitNS),
			fmtNS(s.GPUExecNS),
			fmtNS(s.GCOverlapStep),
			fmtNS(s.GCOverlapGPU),
		)
	}
	fmt.Fprintln(tw, "----\t----------\t---------\t---------\t--------\t-----------------\t----------------")
	fmt.Fprintf(tw, "TOTAL\t%s\t%s\t%s\t%s\t%s\t%s\n",
		fmtNS(sum.TotalEncodeNS),
		fmtNS(sum.TotalLockWaitNS),
		fmtSignedNS(g.GPUQueueWaitNS),
		fmtNS(g.GPUExecNS),
		fmtNS(sum.TotalGCOverlapStep),
		fmtNS(g.STWOverlapGPUNS),
	)
	tw.Flush()

	fmt.Fprintf(w, "\nWall time: %s | Total STW GC pause: %s (%d pauses)\n",
		fmtNS(g.WallNS), fmtNS(g.STWPauseNS), g.STWCount)
}

func fmtNS(ns uint64) string {
	switch {
	case ns == 0:
		return "0"
	case ns < 1_000:
		return fmt.Sprintf("%d ns", ns)
	case ns < 1_000_000:
		return fmt.Sprintf("%.1f µs", float64(ns)/1e3)
	default:
		return fmt.Sprintf("%.2f ms", float64(ns)/1e6)
	}
}

func fmtSignedNS(ns int64) string {
	if ns < 0 {
		return "-" + fmtNS(uint64(-ns))
	}
	return fmtNS(uint64(ns))
}
