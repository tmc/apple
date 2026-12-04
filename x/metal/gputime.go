//go:build darwin

package metal

import (
	"time"

	apple "github.com/tmc/apple/metal"
)

// CommandBufferTiming is the GPU execution window of one completed command
// buffer, as reported by Metal itself.
type CommandBufferTiming struct {
	Start time.Duration // GPUStartTime, relative to an arbitrary origin
	End   time.Duration // GPUEndTime, on the same origin as Start
}

// GPU reports how long the GPU spent executing the command buffer.
func (t CommandBufferTiming) GPU() time.Duration { return t.End - t.Start }

// Valid reports whether the timing describes a real execution window. Metal
// leaves both timestamps at zero for a command buffer that has not completed,
// and a scheduling error can leave End before Start.
func (t CommandBufferTiming) Valid() bool { return t.Start > 0 && t.End > t.Start }

// GPUTiming reports the GPU execution window of a completed command buffer and
// whether the window is valid.
//
// The timestamps come from Metal's own GPUStartTime and GPUEndTime, so unlike
// a capture they cost nothing and do not perturb what they measure. Call it
// after the command buffer has completed; before that both timestamps are zero
// and ok is false.
//
// Subtracting this from wall-clock time around a submission attributes the
// remainder to host work: allocation, encoding, submission, and copy-back.
func GPUTiming(cb apple.MTLCommandBuffer) (CommandBufferTiming, bool) {
	if cb == nil || cb.GetID() == 0 {
		return CommandBufferTiming{}, false
	}
	t := CommandBufferTiming{
		Start: seconds(float64(cb.GPUStartTime())),
		End:   seconds(float64(cb.GPUEndTime())),
	}
	return t, t.Valid()
}

func seconds(v float64) time.Duration {
	return time.Duration(v * float64(time.Second))
}
