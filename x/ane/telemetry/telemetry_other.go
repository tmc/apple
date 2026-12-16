//go:build !darwin

package telemetry

import (
	"fmt"
	"time"

	"github.com/tmc/apple/x/ane"
)

// ProbeClientInfo returns capability information about the ANE connection.
// On non-darwin platforms, it returns a zero-valued ClientInfo.
func ProbeClientInfo(_ *ane.Client) ClientInfo { return ClientInfo{} }

// ProbeCacheInfo returns ANE model cache information.
func ProbeCacheInfo(_ *ane.Client) CacheInfo { return CacheInfo{} }

// Snapshot captures a point-in-time snapshot of the host and ANE environment.
func Snapshot(_ *ane.Client) ClientSnapshot { return ClientSnapshot{} }

// ProbeDiagnostics returns best-effort diagnostic information about the model.
// On non-darwin platforms, it returns a zero-valued Diagnostics.
func ProbeDiagnostics(_ *ane.Model) Diagnostics { return Diagnostics{} }

// EvalWithStats executes the kernel and returns hardware performance stats.
// On non-darwin platforms, it returns ane.ErrNoANE.
func EvalWithStats(_ *ane.Model) (EvalStats, error) { return EvalStats{}, ane.ErrNoANE }

// EvalHWTimeOnly executes the kernel and returns only the hardware execution
// time in nanoseconds.
//
// Deprecated: Use HWTimer for repeated evals to avoid per-call allocations.
func EvalHWTimeOnly(_ *ane.Model) (uint64, error) { return 0, ane.ErrNoANE }

// HWTimer provides zero-allocation hardware timing for repeated evals.
type HWTimer struct{}

// NewHWTimer creates a HWTimer for the given model.
func NewHWTimer(_ *ane.Model) *HWTimer { return &HWTimer{} }

// Eval executes the kernel and returns the hardware execution time in nanoseconds.
// On non-darwin platforms, it returns ane.ErrNoANE.
func (t *HWTimer) Eval() (uint64, error) { return 0, ane.ErrNoANE }

// DRAMBytes is a count of bytes moved between the ANE and DRAM.
type DRAMBytes struct {
	Read            uint64
	Write           uint64
	CompressedRead  uint64
	CompressedWrite uint64
}

// Total returns the sum of all four counters.
func (b DRAMBytes) Total() uint64 {
	return b.Read + b.Write + b.CompressedRead + b.CompressedWrite
}

// Available reports whether any bytes were counted.
func (b DRAMBytes) Available() bool { return b.Total() > 0 }

// ReportMetrics emits the counters to a testing.B-compatible reporter.
func (b DRAMBytes) ReportMetrics(r interface {
	ReportMetric(float64, string)
}) {
	if !b.Available() {
		return
	}
	r.ReportMetric(float64(b.Read), "dram_rd_B")
	r.ReportMetric(float64(b.Write), "dram_wr_B")
	r.ReportMetric(float64(b.CompressedRead), "dram_dcs_rd_B")
	r.ReportMetric(float64(b.CompressedWrite), "dram_dcs_wr_B")
}

// DRAMMeter measures ANE DRAM traffic over a region.
type DRAMMeter struct{}

// StartDRAM begins measuring ANE DRAM traffic.
// On non-darwin platforms, it returns an error wrapping ane.ErrNoANE.
func StartDRAM() (*DRAMMeter, error) {
	return nil, fmt.Errorf("telemetry: dram counters: %w", ane.ErrNoANE)
}

// Stop ends the measurement and returns the bytes moved since StartDRAM.
// On non-darwin platforms, it returns an error wrapping ane.ErrNoANE.
func (m *DRAMMeter) Stop() (DRAMBytes, time.Duration, error) {
	return DRAMBytes{}, 0, fmt.Errorf("telemetry: dram counters: %w", ane.ErrNoANE)
}

// DRAMChannels returns the names of the ANE DRAM byte channels.
// On non-darwin platforms, it returns an error wrapping ane.ErrNoANE.
func DRAMChannels() ([]string, error) {
	return nil, fmt.Errorf("telemetry: dram counters: %w", ane.ErrNoANE)
}

// EvalWithSignalTiming evaluates the model with a signal event and returns
// wall-clock timing for the enqueue call.
func EvalWithSignalTiming(_ *ane.Model, _ uint32, _ uint64, _ ane.SharedEventEvalOptions) (EventTiming, error) {
	return EventTiming{}, ane.ErrNoANE
}

// ModelTelemetry collects post-evaluation telemetry from the model's current state.
func ModelTelemetry(_ *ane.Model, stats EvalStats) EvalTelemetry {
	return EvalTelemetry{Stats: stats}
}

// TelemetryWithSignal evaluates the model with a signal event and returns
// an EvalTelemetry value with timing and diagnostics populated.
func TelemetryWithSignal(_ *ane.Model, _ uint32, _ uint64, _ ane.SharedEventEvalOptions) (EvalTelemetry, error) {
	return EvalTelemetry{}, ane.ErrNoANE
}
