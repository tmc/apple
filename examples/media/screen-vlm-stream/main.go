//go:build darwin

// Command screen-vlm-stream benchmarks and verifies a zero-cgo IOSurface ->
// Metal VLM preprocessing stream with GPU tile-diff change gating.
//
// By default it generates a synthetic 4K (3840x2160) IOSurface stream where 90%
// of frames are static and 10% contain localized moving-cursor/window updates,
// requiring no Screen Recording TCC permission. It compares zero-copy
// x/screentensor output against an FP32 CPU-copy control path, checking
// numerical parity and reporting latency and speedup.
//
// Pass -live-screen to stream live desktop frames via ScreenCaptureKit when
// Screen Recording permission is granted.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math"
	"runtime"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/corevideo"
	"github.com/tmc/apple/dispatch"
	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/screencapturekit"
	"github.com/tmc/apple/x/screentensor"
)

// controlShader is the FP32 Metal preprocessing kernel used by the CPU-copy
// control path to verify numerical parity against x/screentensor.
const controlShader = `
#include <metal_stdlib>
using namespace metal;

struct VLMParams {
    uint dstWidth;
    uint dstHeight;
    float meanR;
    float meanG;
    float meanB;
    float invStdR;
    float invStdG;
    float invStdB;
};

kernel void control_vlm_f32(
    texture2d<float, access::sample> src [[texture(0)]],
    device float *dst [[buffer(0)]],
    constant VLMParams &p [[buffer(1)]],
    uint2 gid [[thread_position_in_grid]])
{
    if (gid.x >= p.dstWidth || gid.y >= p.dstHeight) {
        return;
    }
    constexpr sampler s(coord::normalized, address::clamp_to_edge, filter::linear);
    float2 uv = (float2(gid) + 0.5f) / float2(float(p.dstWidth), float(p.dstHeight));
    float4 c = src.sample(s, uv);

    uint plane = p.dstWidth * p.dstHeight;
    uint idx = gid.y * p.dstWidth + gid.x;
    dst[idx]             = (c.r - p.meanR) * p.invStdR;
    dst[plane + idx]     = (c.g - p.meanG) * p.invStdG;
    dst[2 * plane + idx] = (c.b - p.meanB) * p.invStdB;
}
`

type controlParams struct {
	dstWidth  uint32
	dstHeight uint32
	meanR     float32
	meanG     float32
	meanB     float32
	invStdR   float32
	invStdG   float32
	invStdB   float32
}

// SyntheticConfig configures a synthetic 4K IOSurface benchmark run.
type SyntheticConfig struct {
	Width         int
	Height        int
	VLMSize       int
	Frames        int
	DType         screentensor.DType
	DiffThreshold float32
}

// Report holds timing, gating, and numerical parity measurements.
type Report struct {
	Width         int
	Height        int
	VLMSize       int
	DType         screentensor.DType
	Frames        int
	ChangedFrames int
	SkippedFrames int

	ChangedWallTotal time.Duration
	ChangedGPUTotal  time.Duration
	SkippedWallTotal time.Duration
	SkippedGPUTotal  time.Duration
	StreamWallTotal  time.Duration
	CPUCopyWallTotal time.Duration
	CPUCopyGPUTotal  time.Duration

	MaxAbsDiff      float32
	MinChangedScore float32
	MaxStaticScore  float32
}

func (r Report) changedAvgUs() float64 {
	if r.ChangedFrames == 0 {
		return 0
	}
	return float64(r.ChangedWallTotal.Microseconds()) / float64(r.ChangedFrames)
}

func (r Report) changedGPUUs() float64 {
	if r.ChangedFrames == 0 {
		return 0
	}
	return float64(r.ChangedGPUTotal.Microseconds()) / float64(r.ChangedFrames)
}

func (r Report) skippedAvgUs() float64 {
	if r.SkippedFrames == 0 {
		return 0
	}
	return float64(r.SkippedWallTotal.Microseconds()) / float64(r.SkippedFrames)
}

func (r Report) skippedGPUUs() float64 {
	if r.SkippedFrames == 0 {
		return 0
	}
	return float64(r.SkippedGPUTotal.Microseconds()) / float64(r.SkippedFrames)
}

func (r Report) streamAvgUs() float64 {
	if r.Frames == 0 {
		return 0
	}
	return float64(r.StreamWallTotal.Microseconds()) / float64(r.Frames)
}

func (r Report) cpuCopyAvgUs() float64 {
	if r.Frames == 0 {
		return 0
	}
	return float64(r.CPUCopyWallTotal.Microseconds()) / float64(r.Frames)
}

func (r Report) cpuCopyGPUUs() float64 {
	if r.Frames == 0 {
		return 0
	}
	return float64(r.CPUCopyGPUTotal.Microseconds()) / float64(r.Frames)
}

func fps(frames int, d time.Duration) float64 {
	if d <= 0 || frames <= 0 {
		return 0
	}
	return float64(frames) / d.Seconds()
}

type cpuControl struct {
	queue    metal.MTLCommandQueue
	pipeline metal.MTLComputePipelineState
	tex      metal.MTLTexture
	outBuf   metal.MTLBuffer
	paramBuf metal.MTLBuffer
	stage    []byte
	dstW     int
	dstH     int
}

func newCPUControl(dev metal.MTLDevice, srcW, srcH, dstW, dstH int) (*cpuControl, error) {
	lib, err := dev.NewLibraryWithSourceOptionsError(controlShader, nil)
	if err != nil {
		return nil, fmt.Errorf("compile control shader: %w", err)
	}
	defer releaseObj(lib.GetID())

	fn := lib.NewFunctionWithName("control_vlm_f32")
	pipe, err := dev.NewComputePipelineStateWithFunctionError(fn)
	releaseObj(fn.GetID())
	if err != nil {
		return nil, fmt.Errorf("create control pipeline: %w", err)
	}

	queue := dev.NewCommandQueue()
	desc := metal.GetMTLTextureDescriptorClass().Texture2DDescriptorWithPixelFormatWidthHeightMipmapped(
		metal.MTLPixelFormatBGRA8Unorm, uint(srcW), uint(srcH), false,
	)
	desc.SetUsage(metal.MTLTextureUsageShaderRead)
	desc.SetStorageMode(metal.MTLStorageModeShared)
	tex := dev.NewTextureWithDescriptor(desc)

	outBuf := dev.NewBufferWithLengthOptions(uint(3*dstW*dstH*4), metal.MTLResourceStorageModeShared)
	paramBuf := dev.NewBufferWithLengthOptions(uint(unsafe.Sizeof(controlParams{})), metal.MTLResourceStorageModeShared)
	*(*controlParams)(paramBuf.Contents()) = controlParams{
		dstWidth:  uint32(dstW),
		dstHeight: uint32(dstH),
		meanR:     screentensor.CLIPMean[0],
		meanG:     screentensor.CLIPMean[1],
		meanB:     screentensor.CLIPMean[2],
		invStdR:   1.0 / screentensor.CLIPStd[0],
		invStdG:   1.0 / screentensor.CLIPStd[1],
		invStdB:   1.0 / screentensor.CLIPStd[2],
	}

	return &cpuControl{
		queue:    queue,
		pipeline: pipe,
		tex:      tex,
		outBuf:   outBuf,
		paramBuf: paramBuf,
		stage:    make([]byte, srcW*srcH*4),
		dstW:     dstW,
		dstH:     dstH,
	}, nil
}

func (c *cpuControl) close() {
	releaseObj(c.tex.GetID())
	releaseObj(c.outBuf.GetID())
	releaseObj(c.paramBuf.GetID())
	releaseObj(c.pipeline.GetID())
	releaseObj(c.queue.GetID())
}

func (c *cpuControl) run(surf iosurface.IOSurfaceRef) (wall, gpu time.Duration, err error) {
	t0 := time.Now()
	if rc := iosurface.IOSurfaceLock(surf, iosurface.KIOSurfaceLockReadOnly, nil); rc != 0 {
		return 0, 0, fmt.Errorf("IOSurfaceLock(read-only): %d", rc)
	}
	base := iosurface.IOSurfaceGetBaseAddress(surf)
	w := int(iosurface.IOSurfaceGetWidth(surf))
	h := int(iosurface.IOSurfaceGetHeight(surf))
	bpr := int(iosurface.IOSurfaceGetBytesPerRow(surf))
	rowBytes := w * 4
	src := unsafe.Slice((*byte)(base), bpr*h)
	for y := 0; y < h; y++ {
		copy(c.stage[y*rowBytes:(y+1)*rowBytes], src[y*bpr:y*bpr+rowBytes])
	}
	iosurface.IOSurfaceUnlock(surf, iosurface.KIOSurfaceLockReadOnly, nil)

	region := metal.MTLRegion{
		Origin: metal.MTLOrigin{X: 0, Y: 0, Z: 0},
		Size:   metal.MTLSize{Width: uint(w), Height: uint(h), Depth: 1},
	}
	c.tex.ReplaceRegionMipmapLevelWithBytesBytesPerRow(region, 0, unsafe.Pointer(&c.stage[0]), uint(rowBytes))

	cb := c.queue.CommandBuffer()
	enc := cb.ComputeCommandEncoder()
	enc.SetComputePipelineState(c.pipeline)
	enc.SetTextureAtIndex(c.tex, 0)
	enc.SetBufferWithOffsetAtIndex(c.outBuf, 0, 0)
	enc.SetBufferWithOffsetAtIndex(c.paramBuf, 0, 1)
	enc.DispatchThreadsThreadsPerThreadgroup(
		metal.MTLSize{Width: uint(c.dstW), Height: uint(c.dstH), Depth: 1},
		metal.MTLSize{Width: 16, Height: 16, Depth: 1},
	)
	enc.EndEncoding()
	cb.Commit()
	cb.WaitUntilCompleted()

	gpuSec := cb.GPUEndTime() - cb.GPUStartTime()
	if gpuSec > 0 {
		gpu = time.Duration(gpuSec * float64(time.Second))
	}
	return time.Since(t0), gpu, nil
}

func (c *cpuControl) floats() []float32 {
	return unsafe.Slice((*float32)(c.outBuf.Contents()), 3*c.dstW*c.dstH)
}

// RunSynthetic runs a headless synthetic IOSurface stream where frame 0 is the
// initial desktop keyframe and ~10% of subsequent frames apply a localized
// moving-cursor / window update while ~90% remain static.
func RunSynthetic(cfg SyntheticConfig) (Report, error) {
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.VLMSize <= 0 || cfg.Frames <= 0 {
		return Report{}, fmt.Errorf("invalid config: dimensions, vlm-size, and frames must be positive")
	}

	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		return Report{}, fmt.Errorf("no Metal device available")
	}

	surf, err := createBGRASurface(cfg.Width, cfg.Height)
	if err != nil {
		return Report{}, err
	}
	defer cfRelease(uintptr(surf))

	pipe, err := screentensor.NewPipeline(dev, screentensor.Config{
		Width:         cfg.VLMSize,
		Height:        cfg.VLMSize,
		Mean:          screentensor.CLIPMean,
		Std:           screentensor.CLIPStd,
		DType:         cfg.DType,
		DiffThreshold: cfg.DiffThreshold,
		TileSize:      32,
	})
	if err != nil {
		return Report{}, err
	}
	defer pipe.Close()

	ctrl, err := newCPUControl(dev, cfg.Width, cfg.Height, cfg.VLMSize, cfg.VLMSize)
	if err != nil {
		return Report{}, err
	}
	defer ctrl.close()

	// Paint initial desktop-like background.
	drawDesktopBase(surf, cfg.Width, cfg.Height)

	// Warm up both Metal pipelines so frame 0 does not include GPU cold-start.
	if _, err := pipe.ProcessSurface(surf); err != nil {
		return Report{}, fmt.Errorf("warmup screentensor: %w", err)
	}
	if _, _, err := ctrl.run(surf); err != nil {
		return Report{}, fmt.Errorf("warmup cpu control: %w", err)
	}
	pipe.Reset()

	rep := Report{
		Width:           cfg.Width,
		Height:          cfg.Height,
		VLMSize:         cfg.VLMSize,
		DType:           cfg.DType,
		Frames:          cfg.Frames,
		MinChangedScore: 1.0,
	}

	// Track previous cursor rectangle so we can restore background cleanly.
	prevCursorX, prevCursorY := -1, -1

	for i := 0; i < cfg.Frames; i++ {
		// Frame 0 is the initial keyframe; every 10th frame applies a localized
		// moving-cursor + window-region update (~10% changed, ~90% static).
		if i > 0 && i%10 == 0 {
			if prevCursorX >= 0 {
				drawRect(surf, prevCursorX, prevCursorY, 28, 28, 40, 50, 70)
			}
			cx := 120 + ((i * 73) % max(1, cfg.Width-260))
			cy := 120 + ((i * 41) % max(1, cfg.Height-260))
			drawRect(surf, cx, cy, 28, 28, 245, 245, 245)
			drawRect(surf, cx+48, cy, 96, 48, 230, 80, 60)
			prevCursorX, prevCursorY = cx, cy
		}

		t0 := time.Now()
		res, err := pipe.ProcessSurface(surf)
		wall := time.Since(t0)
		if err != nil {
			return Report{}, fmt.Errorf("frame %d ProcessSurface: %w", i, err)
		}
		rep.StreamWallTotal += wall

		if res.Changed {
			rep.ChangedFrames++
			rep.ChangedWallTotal += wall
			rep.ChangedGPUTotal += res.GPUDuration
			if i > 0 && res.DiffScore < rep.MinChangedScore {
				rep.MinChangedScore = res.DiffScore
			}
		} else {
			rep.SkippedFrames++
			rep.SkippedWallTotal += wall
			rep.SkippedGPUTotal += res.GPUDuration
			if res.DiffScore > rep.MaxStaticScore {
				rep.MaxStaticScore = res.DiffScore
			}
		}

		// Run CPU-copy control on every frame for apples-to-apples throughput,
		// and check numerical parity on every changed frame.
		cWall, cGPU, err := ctrl.run(surf)
		if err != nil {
			return Report{}, fmt.Errorf("frame %d cpu control: %w", i, err)
		}
		rep.CPUCopyWallTotal += cWall
		rep.CPUCopyGPUTotal += cGPU

		if res.Changed {
			diff := maxAbsDiff(res.Buffer, cfg.DType, ctrl.floats())
			if diff > rep.MaxAbsDiff {
				rep.MaxAbsDiff = diff
			}
		}
	}

	return rep, nil
}

func maxAbsDiff(buf metal.MTLBuffer, dtype screentensor.DType, ref []float32) float32 {
	var maxD float32
	if dtype == screentensor.FP32 {
		got := unsafe.Slice((*float32)(buf.Contents()), len(ref))
		for i, g := range got {
			d := float32(math.Abs(float64(g - ref[i])))
			if d > maxD {
				maxD = d
			}
		}
		return maxD
	}
	got16 := unsafe.Slice((*uint16)(buf.Contents()), len(ref))
	for i, bits := range got16 {
		d := float32(math.Abs(float64(float16ToFloat32(bits) - ref[i])))
		if d > maxD {
			maxD = d
		}
	}
	return maxD
}

func float16ToFloat32(h uint16) float32 {
	sign := uint32(h>>15) << 31
	exp := uint32((h >> 10) & 0x1f)
	frac := uint32(h & 0x3ff)
	switch exp {
	case 0:
		if frac == 0 {
			return math.Float32frombits(sign)
		}
		f := float32(frac) / (1 << 24)
		if sign != 0 {
			return -f
		}
		return f
	case 31:
		if frac == 0 {
			return math.Float32frombits(sign | 0x7f800000)
		}
		return math.Float32frombits(sign | 0x7fc00000 | (frac << 13))
	default:
		return math.Float32frombits(sign | ((exp + 112) << 23) | (frac << 13))
	}
}

func runLiveScreen(vlmSize int, dtype screentensor.DType, threshold float32, duration time.Duration, targetFPS int) error {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		return fmt.Errorf("no Metal device available")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	content, err := screencapturekit.GetSCShareableContentClass().GetShareableContent(ctx)
	if err != nil || len(content.Displays()) == 0 {
		return fmt.Errorf("screen recording permission or display unavailable: %w", err)
	}
	display := content.Displays()[0]
	filter := screencapturekit.NewContentFilterWithDisplayExcludingWindows(display, nil)
	scCfg := screencapturekit.NewSCStreamConfiguration()
	scCfg.SetWidth(uintptr(display.Width()))
	scCfg.SetHeight(uintptr(display.Height()))
	scCfg.SetQueueDepth(3)
	scCfg.SetCapturesAudio(false)
	scCfg.SetMinimumFrameInterval(coremedia.CMTimeMake(1, int32(targetFPS)))

	pipe, err := screentensor.NewPipeline(dev, screentensor.Config{
		Width:         vlmSize,
		Height:        vlmSize,
		DType:         dtype,
		DiffThreshold: threshold,
	})
	if err != nil {
		return err
	}
	defer pipe.Close()

	var totalFrames, changedFrames, skippedFrames atomic.Uint64
	var totalGPUNs atomic.Int64

	output := screencapturekit.NewSCStreamOutput(screencapturekit.SCStreamOutputConfig{
		StreamDidOutputSampleBufferOfType: func(_ screencapturekit.SCStream, sample coremedia.CMSampleBufferRef, typ screencapturekit.SCStreamOutputType) {
			if typ != screencapturekit.SCStreamOutputTypeScreen {
				return
			}
			imgBuf := coremedia.CMSampleBufferGetImageBuffer(sample)
			if imgBuf == 0 {
				return
			}
			surfPtr := corevideo.CVPixelBufferGetIOSurface(corevideo.CVPixelBufferRef(imgBuf))
			if surfPtr == nil {
				return
			}
			res, err := pipe.ProcessSurface(iosurface.IOSurfaceRef(uintptr(surfPtr)))
			if err != nil {
				return
			}
			n := totalFrames.Add(1)
			totalGPUNs.Add(res.GPUDuration.Nanoseconds())
			if res.Changed {
				changedFrames.Add(1)
			} else {
				skippedFrames.Add(1)
			}
			if n <= 10 || res.Changed {
				fmt.Printf("live frame=%d changed=%v diff=%.4f gpu=%s\n",
					n, res.Changed, res.DiffScore, res.GPUDuration.Round(time.Microsecond))
			}
		},
	})
	delegate := screencapturekit.NewSCStreamDelegate(screencapturekit.SCStreamDelegateConfig{})
	stream := screencapturekit.NewStreamWithFilterConfigurationDelegate(filter, scCfg, delegate)
	queue := dispatch.QueueCreate("github.com.tmc.apple.examples.screen-vlm-stream")
	if _, err := stream.AddStreamOutputTypeSampleHandlerQueueError(output, screencapturekit.SCStreamOutputTypeScreen, queue); err != nil {
		return fmt.Errorf("add stream output: %w", err)
	}
	if err := stream.StartCapture(ctx); err != nil {
		return fmt.Errorf("start capture: %w", err)
	}

	<-time.After(duration)

	stopCtx, stopCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer stopCancel()
	if err := stream.StopCapture(stopCtx); err != nil {
		return fmt.Errorf("stop capture: %w", err)
	}
	_, _ = stream.RemoveStreamOutputTypeError(output, screencapturekit.SCStreamOutputTypeScreen)

	n := totalFrames.Load()
	avgGPU := time.Duration(0)
	if n > 0 {
		avgGPU = time.Duration(totalGPUNs.Load() / int64(n))
	}
	fmt.Printf("live-screen summary: display=%dx%d frames=%d changed=%d skipped=%d avg_gpu=%s\n",
		display.Width(), display.Height(), n, changedFrames.Load(), skippedFrames.Load(), avgGPU.Round(time.Microsecond))

	runtime.KeepAlive(output)
	runtime.KeepAlive(delegate)
	runtime.KeepAlive(stream)
	return nil
}

func createBGRASurface(w, h int) (iosurface.IOSurfaceRef, error) {
	bpr := (w*4 + 15) &^ 15
	allocSize := bpr * h
	const bgraFourCC = 0x42475241 // 'BGRA'

	keys := [6]unsafe.Pointer{
		cfStr("IOSurfaceWidth"),
		cfStr("IOSurfaceHeight"),
		cfStr("IOSurfaceBytesPerElement"),
		cfStr("IOSurfaceBytesPerRow"),
		cfStr("IOSurfaceAllocSize"),
		cfStr("IOSurfacePixelFormat"),
	}
	vals := [6]unsafe.Pointer{
		cfInt32(int32(w)),
		cfInt32(int32(h)),
		cfInt32(4),
		cfInt32(int32(bpr)),
		cfInt32(int32(allocSize)),
		cfInt32(int32(bgraFourCC)),
	}
	dict := corefoundation.CFDictionaryCreate(
		0,
		unsafe.Pointer(&keys[0]),
		unsafe.Pointer(&vals[0]),
		corefoundation.CFIndex(len(keys)),
		&corefoundation.KCFTypeDictionaryKeyCallBacks,
		&corefoundation.KCFTypeDictionaryValueCallBacks,
	)
	surf := iosurface.IOSurfaceCreate(dict)
	cfRelease(uintptr(dict))
	for i := range keys {
		cfRelease(uintptr(keys[i]))
		cfRelease(uintptr(vals[i]))
	}
	if surf == 0 {
		return 0, fmt.Errorf("IOSurfaceCreate(%dx%d) failed", w, h)
	}
	return surf, nil
}

func drawDesktopBase(surf iosurface.IOSurfaceRef, w, h int) {
	if iosurface.IOSurfaceLock(surf, 0, nil) != 0 {
		return
	}
	defer iosurface.IOSurfaceUnlock(surf, 0, nil)

	bpr := int(iosurface.IOSurfaceGetBytesPerRow(surf))
	base := iosurface.IOSurfaceGetBaseAddress(surf)
	buf := unsafe.Slice((*byte)(base), bpr*h)

	for y := 0; y < h; y++ {
		row := buf[y*bpr : y*bpr+w*4]
		for x := 0; x < w; x++ {
			var r, g, b byte = 40, 50, 70
			if y < 36 {
				// Menu bar
				r, g, b = 30, 32, 38
			} else if x < w/2 && y < h/2 {
				r = byte(60 + (x*140)/max(1, w/2))
				g = 70
				b = 95
			} else if x >= w/2 && y < h/2 {
				r = 55
				g = byte(80 + (y*120)/max(1, h/2))
				b = 90
			} else if x < w/2 && y >= h/2 {
				r = 50
				g = 65
				b = byte(90 + (x*130)/max(1, w/2))
			}
			off := x * 4
			row[off+0] = b
			row[off+1] = g
			row[off+2] = r
			row[off+3] = 255
		}
	}
}

func drawRect(surf iosurface.IOSurfaceRef, x0, y0, rw, rh int, r, g, b byte) {
	if iosurface.IOSurfaceLock(surf, 0, nil) != 0 {
		return
	}
	defer iosurface.IOSurfaceUnlock(surf, 0, nil)

	w := int(iosurface.IOSurfaceGetWidth(surf))
	h := int(iosurface.IOSurfaceGetHeight(surf))
	bpr := int(iosurface.IOSurfaceGetBytesPerRow(surf))
	base := iosurface.IOSurfaceGetBaseAddress(surf)
	buf := unsafe.Slice((*byte)(base), bpr*h)

	for y := y0; y < y0+rh && y < h; y++ {
		if y < 0 {
			continue
		}
		row := buf[y*bpr : y*bpr+w*4]
		for x := x0; x < x0+rw && x < w; x++ {
			if x < 0 {
				continue
			}
			off := x * 4
			row[off+0] = b
			row[off+1] = g
			row[off+2] = r
			row[off+3] = 255
		}
	}
}

func parseDType(s string) (screentensor.DType, error) {
	switch s {
	case "fp16", "f16":
		return screentensor.FP16, nil
	case "fp32", "f32":
		return screentensor.FP32, nil
	default:
		return 0, fmt.Errorf("unsupported dtype %q (use fp16 or fp32)", s)
	}
}

func cfStr(s string) unsafe.Pointer {
	ref := corefoundation.CFStringCreateWithCString(0, s, 0x08000100)
	return refPtr(uintptr(ref))
}

func cfInt32(v int32) unsafe.Pointer {
	ref := corefoundation.CFNumberCreate(0, corefoundation.KCFNumberSInt32Type, unsafe.Pointer(&v))
	return refPtr(uintptr(ref))
}

func refPtr(p uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&p))
}

func cfRelease(p uintptr) {
	if p != 0 {
		corefoundation.CFRelease(refPtr(p))
	}
}

func releaseObj(id objc.ID) {
	if id != 0 {
		objectivec.ObjectFromID(id).Release()
	}
}

func main() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	width := flag.Int("width", 3840, "synthetic surface width")
	height := flag.Int("height", 2160, "synthetic surface height")
	vlmSize := flag.Int("vlm-size", 384, "target square VLM input tensor size ([3, N, N])")
	frames := flag.Int("frames", 60, "number of synthetic frames to process")
	dtypeFlag := flag.String("dtype", "fp16", "output tensor dtype: fp16 or fp32")
	threshold := flag.Float64("threshold", 0.005, "GPU tile-diff change gate threshold in [0, 1]")
	liveScreen := flag.Bool("live-screen", false, "capture live desktop via ScreenCaptureKit")
	duration := flag.Duration("duration", 5*time.Second, "live-screen capture duration")
	targetFPS := flag.Int("fps", 30, "live-screen capture rate")
	flag.Parse()

	dtype, err := parseDType(*dtypeFlag)
	if err != nil {
		log.Fatalf("screen-vlm-stream: %v", err)
	}

	if *liveScreen {
		if err := runLiveScreen(*vlmSize, dtype, float32(*threshold), *duration, *targetFPS); err != nil {
			log.Fatalf("screen-vlm-stream: %v", err)
		}
		return
	}

	rep, err := RunSynthetic(SyntheticConfig{
		Width:         *width,
		Height:        *height,
		VLMSize:       *vlmSize,
		Frames:        *frames,
		DType:         dtype,
		DiffThreshold: float32(*threshold),
	})
	if err != nil {
		log.Fatalf("screen-vlm-stream: %v", err)
	}

	tensorMiB := float64(3*rep.VLMSize*rep.VLMSize*rep.DType.ByteSize()) / (1 << 20)
	fullSpeedup := rep.cpuCopyAvgUs() / max(1e-9, rep.changedAvgUs())
	streamSpeedup := rep.cpuCopyAvgUs() / max(1e-9, rep.streamAvgUs())

	fmt.Printf("screen-vlm-stream: zero-cgo IOSurface -> Metal VLM pipeline with GPU tile-diff gate\n")
	fmt.Printf("  surface:         %dx%d BGRA x %d frames (changed=%d, skipped=%d)\n",
		rep.Width, rep.Height, rep.Frames, rep.ChangedFrames, rep.SkippedFrames)
	fmt.Printf("  vlm tensor:      [3, %d, %d] %s (%.2f MiB/frame, CLIP normalized)\n",
		rep.VLMSize, rep.VLMSize, rep.DType, tensorMiB)
	fmt.Printf("  parity:          max_abs_diff=%g (vs FP32 cpu-copy control) min_changed_diff=%.4f max_static_diff=%.4f\n",
		rep.MaxAbsDiff, rep.MinChangedScore, rep.MaxStaticScore)
	fmt.Printf("\n")
	fmt.Printf("  %-36s %10s %10s\n", "stage", "avg_us", "fps")
	fmt.Printf("  %-36s %10.1f %10.1f  (gpu=%.1f us)\n", "zero-copy changed (tile-diff + vlm)", rep.changedAvgUs(), fps(rep.ChangedFrames, rep.ChangedWallTotal), rep.changedGPUUs())
	fmt.Printf("  %-36s %10.1f %10.1f  (gpu=%.1f us)\n", "zero-copy static skip (tile-diff)", rep.skippedAvgUs(), fps(rep.SkippedFrames, rep.SkippedWallTotal), rep.skippedGPUUs())
	fmt.Printf("  %-36s %10.1f %10.1f\n", "zero-copy gated stream (effective)", rep.streamAvgUs(), fps(rep.Frames, rep.StreamWallTotal))
	fmt.Printf("  %-36s %10.1f %10.1f  (gpu=%.1f us)\n", "cpu-copy control + metal vlm (fp32)", rep.cpuCopyAvgUs(), fps(rep.Frames, rep.CPUCopyWallTotal), rep.cpuCopyGPUUs())
	fmt.Printf("  speedup vs cpu-copy control: %.2fx (changed frame), %.2fx (gated stream)\n", fullSpeedup, streamSpeedup)
}
