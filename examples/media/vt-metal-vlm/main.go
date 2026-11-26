//go:build darwin

// Command vt-metal-vlm demonstrates a zero-cgo hardware video decode to Metal
// VLM preprocessing pipeline on macOS:
//
//	synthetic frames -> VTCompressionSession (H.264/HEVC)
//	                 -> VTDecompressionSession (IOSurface-backed CVPixelBuffer)
//	                 -> zero-copy MTLTexture (NewTextureWithDescriptorIosurfacePlane)
//	                 -> Metal compute kernel (bilinear resize + RGB normalize -> NCHW FP32 tensor)
//
// Each decoded frame is processed through both the zero-copy IOSurface -> Metal
// path and a CPU-readback + texture-upload control path. The program verifies
// numerical parity between both paths, confirms pixel content survived hardware
// encode/decode, and reports per-stage latency and throughput.
package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"runtime"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/corevideo"
	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/videotoolbox"
)

// vlmShader bilinearly resizes a BGRA8Unorm texture into a normalized planar
// NCHW float32 RGB tensor using CLIP/ImageNet channel statistics.
const vlmShader = `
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

kernel void vlm_preprocess_nchw_f32(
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

type vlmParams struct {
	dstWidth  uint32
	dstHeight uint32
	meanR     float32
	meanG     float32
	meanB     float32
	invStdR   float32
	invStdG   float32
	invStdB   float32
}

// Config configures a benchmark and verification run.
type Config struct {
	Width   int
	Height  int
	VLMSize int
	Frames  int
	Codec   string // "hevc" or "h264"
}

// Report holds timing, throughput, and numerical parity measurements.
type Report struct {
	Codec           string
	HardwareDecode  bool
	Width           int
	Height          int
	VLMSize         int
	Frames          int
	CompressedBytes int64
	UniqueSurfaces  int
	FirstSurfaceID  uint32
	PixelFormat     uint32

	EncodeTotal     time.Duration
	DecodeTotal     time.Duration
	ZeroCopyTotal   time.Duration
	ZeroCopyGPUTot  time.Duration
	CPUCopyTotal    time.Duration
	CPUCopyGPUTot   time.Duration
	MaxAbsDiff      float32
	DistinctTensors int
	SampleMean      float64
	SampleStd       float64
	QuadrantCheckOK bool
}

func (r Report) encodeAvgUs() float64   { return float64(r.EncodeTotal.Microseconds()) / float64(r.Frames) }
func (r Report) decodeAvgUs() float64   { return float64(r.DecodeTotal.Microseconds()) / float64(r.Frames) }
func (r Report) zeroCopyAvgUs() float64 { return float64(r.ZeroCopyTotal.Microseconds()) / float64(r.Frames) }
func (r Report) zeroCopyGPUUs() float64 { return float64(r.ZeroCopyGPUTot.Microseconds()) / float64(r.Frames) }
func (r Report) cpuCopyAvgUs() float64  { return float64(r.CPUCopyTotal.Microseconds()) / float64(r.Frames) }
func (r Report) cpuCopyGPUUs() float64  { return float64(r.CPUCopyGPUTot.Microseconds()) / float64(r.Frames) }

func fps(frames int, d time.Duration) float64 {
	if d <= 0 {
		return 0
	}
	return float64(frames) / d.Seconds()
}

type vlmProcessor struct {
	device   metal.MTLDeviceObject
	queue    metal.MTLCommandQueue
	pipeline metal.MTLComputePipelineState
	zeroDesc metal.MTLTextureDescriptor
	zeroBuf  metal.MTLBuffer
	cpuBuf   metal.MTLBuffer
	paramBuf metal.MTLBuffer
	cpuTex   metal.MTLTexture
	cpuStage []byte
	srcW     int
	srcH     int
	dstW     int
	dstH     int
}

func newVLMProcessor(srcW, srcH, dstW, dstH int) (*vlmProcessor, error) {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		return nil, fmt.Errorf("no Metal device available")
	}
	lib, err := dev.NewLibraryWithSourceOptionsError(vlmShader, nil)
	if err != nil {
		return nil, fmt.Errorf("compile Metal shader: %w", err)
	}
	fn := lib.NewFunctionWithName("vlm_preprocess_nchw_f32")
	if fn.GetID() == 0 {
		return nil, fmt.Errorf("lookup shader function vlm_preprocess_nchw_f32 failed")
	}
	pipe, err := dev.NewComputePipelineStateWithFunctionError(fn)
	if err != nil {
		return nil, fmt.Errorf("create compute pipeline: %w", err)
	}
	queue := dev.NewCommandQueue()
	if queue.GetID() == 0 {
		return nil, fmt.Errorf("create Metal command queue failed")
	}

	tensorBytes := uint(3 * dstW * dstH * 4)
	zeroBuf := dev.NewBufferWithLengthOptions(tensorBytes, metal.MTLResourceStorageModeShared)
	cpuBuf := dev.NewBufferWithLengthOptions(tensorBytes, metal.MTLResourceStorageModeShared)
	paramBuf := dev.NewBufferWithLengthOptions(uint(unsafe.Sizeof(vlmParams{})), metal.MTLResourceStorageModeShared)
	if zeroBuf.GetID() == 0 || cpuBuf.GetID() == 0 || paramBuf.GetID() == 0 {
		return nil, fmt.Errorf("allocate Metal buffers failed")
	}

	// CLIP ViT-L / OpenAI VLM normalization constants.
	*(*vlmParams)(paramBuf.Contents()) = vlmParams{
		dstWidth:  uint32(dstW),
		dstHeight: uint32(dstH),
		meanR:     0.48145466,
		meanG:     0.4578275,
		meanB:     0.40821073,
		invStdR:   1.0 / 0.26862954,
		invStdG:   1.0 / 0.26130258,
		invStdB:   1.0 / 0.27577711,
	}

	zeroDesc := metal.GetMTLTextureDescriptorClass().Texture2DDescriptorWithPixelFormatWidthHeightMipmapped(
		metal.MTLPixelFormatBGRA8Unorm, uint(srcW), uint(srcH), false)
	zeroDesc.SetUsage(metal.MTLTextureUsageShaderRead)
	zeroDesc.SetStorageMode(metal.MTLStorageModeShared)
	corefoundation.CFRetain(refPointer(uintptr(zeroDesc.GetID())))

	cpuDesc := metal.GetMTLTextureDescriptorClass().Texture2DDescriptorWithPixelFormatWidthHeightMipmapped(
		metal.MTLPixelFormatBGRA8Unorm, uint(srcW), uint(srcH), false)
	cpuDesc.SetUsage(metal.MTLTextureUsageShaderRead)
	cpuDesc.SetStorageMode(metal.MTLStorageModeShared)
	cpuTex := dev.NewTextureWithDescriptor(cpuDesc)
	if cpuTex.GetID() == 0 {
		return nil, fmt.Errorf("allocate CPU control Metal texture failed")
	}

	p := &vlmProcessor{
		device:   dev,
		queue:    queue,
		pipeline: pipe,
		zeroDesc: zeroDesc,
		zeroBuf:  zeroBuf,
		cpuBuf:   cpuBuf,
		paramBuf: paramBuf,
		cpuTex:   cpuTex,
		cpuStage: make([]byte, srcW*srcH*4),
		srcW:     srcW,
		srcH:     srcH,
		dstW:     dstW,
		dstH:     dstH,
	}
	// Warm up the Metal compute pipeline so frame 0 does not absorb GPU cold-start.
	p.dispatch(p.cpuTex, p.cpuBuf)
	return p, nil
}

func (p *vlmProcessor) close() {
	if p.zeroDesc.GetID() != 0 {
		releaseRef(uintptr(p.zeroDesc.GetID()))
	}
}

func (p *vlmProcessor) dispatch(tex metal.MTLTexture, outBuf metal.MTLBuffer) time.Duration {
	cb := p.queue.CommandBuffer()
	enc := cb.ComputeCommandEncoder()
	enc.SetComputePipelineState(p.pipeline)
	enc.SetTextureAtIndex(tex, 0)
	enc.SetBufferWithOffsetAtIndex(outBuf, 0, 0)
	enc.SetBufferWithOffsetAtIndex(p.paramBuf, 0, 1)
	enc.DispatchThreadsThreadsPerThreadgroup(
		metal.MTLSize{Width: uint(p.dstW), Height: uint(p.dstH), Depth: 1},
		metal.MTLSize{Width: 16, Height: 16, Depth: 1},
	)
	enc.EndEncoding()
	cb.Commit()
	cb.WaitUntilCompleted()
	gpuSec := cb.GPUEndTime() - cb.GPUStartTime()
	if gpuSec < 0 {
		return 0
	}
	return time.Duration(gpuSec * float64(time.Second))
}

func (p *vlmProcessor) runZeroCopy(pb corevideo.CVPixelBufferRef) (surfID uint32, wall, gpu time.Duration, err error) {
	t0 := time.Now()
	surfPtr := corevideo.CVPixelBufferGetIOSurface(pb)
	if surfPtr == nil {
		return 0, 0, 0, fmt.Errorf("decoded CVPixelBuffer is not IOSurface-backed")
	}
	surf := iosurface.IOSurfaceRef(uintptr(surfPtr))
	surfID = iosurface.IOSurfaceGetID(surf)
	if surfID == 0 {
		return 0, 0, 0, fmt.Errorf("IOSurfaceGetID returned 0")
	}
	tex := p.device.NewTextureWithDescriptorIosurfacePlane(p.zeroDesc, surf, 0)
	if tex.GetID() == 0 {
		return surfID, 0, 0, fmt.Errorf("NewTextureWithDescriptorIosurfacePlane returned nil")
	}
	defer releaseRef(uintptr(tex.GetID()))
	gpu = p.dispatch(tex, p.zeroBuf)
	wall = time.Since(t0)
	return surfID, wall, gpu, nil
}

func (p *vlmProcessor) runCPUCopy(pb corevideo.CVPixelBufferRef) (wall, gpu time.Duration, err error) {
	t0 := time.Now()
	if rc := corevideo.CVPixelBufferLockBaseAddress(pb, corevideo.KCVPixelBufferLock_ReadOnly); rc != 0 {
		return 0, 0, fmt.Errorf("CVPixelBufferLockBaseAddress: %d", rc)
	}
	base := corevideo.CVPixelBufferGetBaseAddress(pb)
	bpr := int(corevideo.CVPixelBufferGetBytesPerRow(pb))
	w := int(corevideo.CVPixelBufferGetWidth(pb))
	h := int(corevideo.CVPixelBufferGetHeight(pb))
	rowBytes := w * 4
	if base == nil {
		corevideo.CVPixelBufferUnlockBaseAddress(pb, corevideo.KCVPixelBufferLock_ReadOnly)
		return 0, 0, fmt.Errorf("CVPixelBufferGetBaseAddress returned nil")
	}
	src := unsafe.Slice((*byte)(base), bpr*h)
	for y := 0; y < h; y++ {
		copy(p.cpuStage[y*rowBytes:(y+1)*rowBytes], src[y*bpr:y*bpr+rowBytes])
	}
	corevideo.CVPixelBufferUnlockBaseAddress(pb, corevideo.KCVPixelBufferLock_ReadOnly)

	region := metal.MTLRegion{
		Origin: metal.MTLOrigin{X: 0, Y: 0, Z: 0},
		Size:   metal.MTLSize{Width: uint(w), Height: uint(h), Depth: 1},
	}
	p.cpuTex.ReplaceRegionMipmapLevelWithBytesBytesPerRow(
		region, 0, unsafe.Pointer(&p.cpuStage[0]), uint(rowBytes),
	)
	gpu = p.dispatch(p.cpuTex, p.cpuBuf)
	wall = time.Since(t0)
	return wall, gpu, nil
}

func (p *vlmProcessor) zeroFloats() []float32 {
	return unsafe.Slice((*float32)(p.zeroBuf.Contents()), 3*p.dstW*p.dstH)
}

func (p *vlmProcessor) cpuFloats() []float32 {
	return unsafe.Slice((*float32)(p.cpuBuf.Contents()), 3*p.dstW*p.dstH)
}

// Run executes the full encode -> hardware decode -> Metal VLM preprocess
// pipeline and compares the zero-copy IOSurface path against the CPU-copy control.
func Run(cfg Config) (Report, error) {
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.VLMSize <= 0 || cfg.Frames <= 0 {
		return Report{}, fmt.Errorf("invalid config: dimensions, vlm-size, and frames must be positive")
	}

	codecType, codecName, err := resolveCodec(cfg.Codec)
	if err != nil {
		return Report{}, err
	}
	hwDecode := videotoolbox.VTIsHardwareDecodeSupported(codecType)

	proc, err := newVLMProcessor(cfg.Width, cfg.Height, cfg.VLMSize, cfg.VLMSize)
	if err != nil {
		return Report{}, err
	}
	defer proc.close()

	// 1. Hardware encode synthetic BGRA frames via VTCompressionSession.
	samples, compressedBytes, encodeDur, err := encodeSyntheticFrames(cfg.Width, cfg.Height, cfg.Frames, codecType)
	if err != nil {
		return Report{}, fmt.Errorf("encode: %w", err)
	}
	defer func() {
		for _, sb := range samples {
			if sb != 0 {
				releaseRef(uintptr(sb))
			}
		}
	}()
	if len(samples) != cfg.Frames {
		return Report{}, fmt.Errorf("encoded %d frames, want %d", len(samples), cfg.Frames)
	}

	// 2. Create hardware VTDecompressionSession outputting IOSurface-backed BGRA CVPixelBuffers.
	fmtDesc := coremedia.CMSampleBufferGetFormatDescription(samples[0])
	if fmtDesc == 0 {
		return Report{}, fmt.Errorf("CMSampleBufferGetFormatDescription returned nil")
	}

	dstAttrs := makePixelBufferAttrs(uint32(corevideo.KCVPixelFormatType_32BGRA))
	defer releaseRef(uintptr(dstAttrs))

	var decoded corevideo.CVPixelBufferRef
	var decodeErr error

	// VTDecompressionOutputCallback passes the first 5 parameters in integer
	// registers (refCon, sourceFrameRefCon, status, infoFlags, imageBuffer) on
	// both arm64 and amd64; trailing CMTime structs are unused here.
	decodeCB := purego.NewCallback(func(_ uintptr, _ uintptr, status int32, _ uint32, imageBuffer uintptr) uintptr {
		if status != 0 {
			decodeErr = fmt.Errorf("decode callback status %d", status)
			return 0
		}
		if imageBuffer == 0 {
			decodeErr = fmt.Errorf("decode callback returned nil imageBuffer")
			return 0
		}
		corefoundation.CFRetain(refPointer(imageBuffer))
		decoded = corevideo.CVPixelBufferRef(imageBuffer)
		return 0
	})
	var cbRec videotoolbox.VTDecompressionOutputCallbackRecord
	cbRec.SetDecompressionOutputCallback(decodeCB)

	var decSession videotoolbox.VTDecompressionSessionRef
	if st := videotoolbox.VTDecompressionSessionCreate(
		0, uintptr(fmtDesc), 0, dstAttrs, &cbRec, &decSession,
	); st != 0 {
		return Report{}, fmt.Errorf("VTDecompressionSessionCreate: OSStatus %d", st)
	}
	defer func() {
		videotoolbox.VTDecompressionSessionInvalidate(decSession)
		releaseRef(uintptr(decSession))
	}()

	// 3. Decode each frame and run both zero-copy and CPU-copy VLM preprocessing.
	rep := Report{
		Codec:           codecName,
		HardwareDecode:  hwDecode,
		Width:           cfg.Width,
		Height:          cfg.Height,
		VLMSize:         cfg.VLMSize,
		Frames:          cfg.Frames,
		CompressedBytes: compressedBytes,
		EncodeTotal:     encodeDur,
		QuadrantCheckOK: true,
	}

	surfaceIDs := make(map[uint32]struct{})
	checksums := make(map[uint64]struct{})

	for i, sb := range samples {
		decoded = 0
		decodeErr = nil
		var infoFlags videotoolbox.VTDecodeInfoFlags

		decStart := time.Now()
		st := videotoolbox.VTDecompressionSessionDecodeFrame(
			decSession,
			uintptr(sb),
			0, // synchronous decode
			nil,
			&infoFlags,
		)
		rep.DecodeTotal += time.Since(decStart)
		if st != 0 {
			if decoded != 0 {
				releaseRef(uintptr(decoded))
			}
			return Report{}, fmt.Errorf("frame %d VTDecompressionSessionDecodeFrame: OSStatus %d", i, st)
		}
		if decodeErr != nil {
			if decoded != 0 {
				releaseRef(uintptr(decoded))
			}
			return Report{}, fmt.Errorf("frame %d: %w", i, decodeErr)
		}
		if decoded == 0 {
			return Report{}, fmt.Errorf("frame %d produced no decoded pixel buffer", i)
		}

		if i == 0 {
			rep.PixelFormat = corevideo.CVPixelBufferGetPixelFormatType(decoded)
		}

		// Zero-copy IOSurface -> MTLTexture -> Metal compute VLM preprocessing.
		surfID, zWall, zGPU, err := proc.runZeroCopy(decoded)
		if err != nil {
			releaseRef(uintptr(decoded))
			return Report{}, fmt.Errorf("frame %d zero-copy: %w", i, err)
		}
		if rep.FirstSurfaceID == 0 {
			rep.FirstSurfaceID = surfID
		}
		surfaceIDs[surfID] = struct{}{}
		rep.ZeroCopyTotal += zWall
		rep.ZeroCopyGPUTot += zGPU

		// CPU-readback + upload control path on the exact same decoded frame.
		cWall, cGPU, err := proc.runCPUCopy(decoded)
		releaseRef(uintptr(decoded))
		if err != nil {
			return Report{}, fmt.Errorf("frame %d cpu-copy: %w", i, err)
		}
		rep.CPUCopyTotal += cWall
		rep.CPUCopyGPUTot += cGPU

		// Compare zero-copy tensor against CPU-copy tensor element-by-element.
		zf := proc.zeroFloats()
		cf := proc.cpuFloats()
		var sum, sumSq float64
		var csum uint64
		for k := range zf {
			d := float32(math.Abs(float64(zf[k] - cf[k])))
			if d > rep.MaxAbsDiff {
				rep.MaxAbsDiff = d
			}
			v := float64(zf[k])
			sum += v
			sumSq += v * v
			csum = csum*1315423911 ^ uint64(math.Float32bits(zf[k]))
		}
		checksums[csum] = struct{}{}

		if i == 0 {
			n := float64(len(zf))
			rep.SampleMean = sum / n
			variance := sumSq/n - rep.SampleMean*rep.SampleMean
			if variance < 0 {
				variance = 0
			}
			rep.SampleStd = math.Sqrt(variance)
		}

		// Verify synthetic quadrant color dominance survived encode -> decode -> Metal normalize:
		// Top-left quadrant is red-dominant, top-right is green-dominant, bottom-left is blue-dominant.
		if !verifyQuadrants(zf, cfg.VLMSize, cfg.VLMSize) {
			rep.QuadrantCheckOK = false
		}
	}

	rep.UniqueSurfaces = len(surfaceIDs)
	rep.DistinctTensors = len(checksums)
	return rep, nil
}

// verifyQuadrants samples the center of the three colored quadrants in the
// normalized NCHW tensor to confirm real RGB content survived the codec round-trip.
func verifyQuadrants(tensor []float32, w, h int) bool {
	plane := w * h
	at := func(x, y int) (r, g, b float32) {
		idx := y*w + x
		return tensor[idx], tensor[plane+idx], tensor[2*plane+idx]
	}
	// Top-left (red-dominant)
	r0, g0, b0 := at(w/4, h/4)
	// Top-right (green-dominant)
	r1, g1, b1 := at(3*w/4, h/4)
	// Bottom-left (blue-dominant)
	r2, g2, b2 := at(w/4, 3*h/4)

	return (r0 > g0 && r0 > b0) && (g1 > r1 && g1 > b1) && (b2 > r2 && b2 > g2)
}

func resolveCodec(name string) (uint32, string, error) {
	switch name {
	case "hevc", "h265":
		if videotoolbox.VTIsHardwareDecodeSupported(uint32(coremedia.KCMVideoCodecType_HEVC)) {
			return uint32(coremedia.KCMVideoCodecType_HEVC), "HEVC (hvc1)", nil
		}
		return uint32(coremedia.KCMVideoCodecType_H264), "H.264 (avc1, fallback)", nil
	case "h264", "avc":
		return uint32(coremedia.KCMVideoCodecType_H264), "H.264 (avc1)", nil
	default:
		return 0, "", fmt.Errorf("unsupported codec %q (use hevc or h264)", name)
	}
}

func encodeSyntheticFrames(width, height, frames int, codecType uint32) ([]coremedia.CMSampleBufferRef, int64, time.Duration, error) {
	samples := make([]coremedia.CMSampleBufferRef, 0, frames)
	var compressedBytes int64
	var cbErr error

	// Note: purego compiles Go func arguments via purego.NewCallback, so
	// outputCallback must be non-nil even when using output handlers. Using the
	// session callback directly also avoids allocating an ObjC block per frame.
	onEncoded := func(_ unsafe.Pointer, _ unsafe.Pointer, status int32, _ uint, sampleBuffer uintptr) {
		if status != 0 {
			cbErr = fmt.Errorf("encode callback status %d", status)
			return
		}
		if sampleBuffer == 0 {
			return
		}
		sb := coremedia.CMSampleBufferRef(sampleBuffer)
		corefoundation.CFRetain(refPointer(sampleBuffer))
		samples = append(samples, sb)
		if dataBuf := coremedia.CMSampleBufferGetDataBuffer(sb); dataBuf != 0 {
			compressedBytes += int64(coremedia.CMBlockBufferGetDataLength(dataBuf))
		}
	}

	var enc videotoolbox.VTCompressionSessionRef
	if st := videotoolbox.VTCompressionSessionCreate(
		0, int32(width), int32(height), codecType, 0, 0, 0, onEncoded, nil, &enc,
	); st != 0 {
		return nil, 0, 0, fmt.Errorf("VTCompressionSessionCreate: OSStatus %d", st)
	}
	defer func() {
		videotoolbox.VTCompressionSessionInvalidate(enc)
		releaseRef(uintptr(enc))
	}()

	setVTBool(enc, videotoolbox.KVTCompressionPropertyKey_RealTime, true)
	setVTBool(enc, videotoolbox.KVTCompressionPropertyKey_AllowFrameReordering, false)

	if st := videotoolbox.VTCompressionSessionPrepareToEncodeFrames(enc); st != 0 {
		return nil, 0, 0, fmt.Errorf("VTCompressionSessionPrepareToEncodeFrames: OSStatus %d", st)
	}

	srcAttrs := makePixelBufferAttrs(uint32(corevideo.KCVPixelFormatType_32BGRA))
	defer releaseRef(uintptr(srcAttrs))

	var pb corevideo.CVPixelBufferRef
	if rc := corevideo.CVPixelBufferCreate(
		0, uintptr(width), uintptr(height), uint32(corevideo.KCVPixelFormatType_32BGRA), srcAttrs, &pb,
	); rc != 0 {
		return nil, 0, 0, fmt.Errorf("CVPixelBufferCreate: %d", rc)
	}
	defer releaseRef(uintptr(pb))

	var encodeDur time.Duration

	dur := coremedia.CMTimeMake(1, 30)
	for i := 0; i < frames; i++ {
		if err := fillSyntheticBGRA(pb, width, height, i); err != nil {
			return nil, 0, 0, err
		}
		pts := coremedia.CMTimeMake(int64(i), 30)
		var infoFlags videotoolbox.VTEncodeInfoFlags
		t0 := time.Now()
		st := videotoolbox.VTCompressionSessionEncodeFrame(
			enc,
			corevideo.CVImageBufferRef(pb),
			pts,
			dur,
			0,
			nil,
			&infoFlags,
		)
		if st != 0 {
			return nil, 0, 0, fmt.Errorf("frame %d VTCompressionSessionEncodeFrame: OSStatus %d", i, st)
		}
		encodeDur += time.Since(t0)
	}

	tFlush := time.Now()
	if st := videotoolbox.VTCompressionSessionCompleteFrames(enc, coremedia.KCMTimeInvalid); st != 0 {
		return nil, 0, 0, fmt.Errorf("VTCompressionSessionCompleteFrames: OSStatus %d", st)
	}
	encodeDur += time.Since(tFlush)
	runtime.KeepAlive(onEncoded)
	if cbErr != nil {
		return nil, 0, 0, cbErr
	}
	return samples, compressedBytes, encodeDur, nil
}

// fillSyntheticBGRA draws a deterministic test pattern into a BGRA pixel buffer:
//   - Top-left: red-dominant gradient
//   - Top-right: green-dominant gradient
//   - Bottom-left: blue-dominant gradient
//   - Bottom-right: moving bright bar indexed by frameIdx so every frame is distinct
func fillSyntheticBGRA(pb corevideo.CVPixelBufferRef, w, h, frameIdx int) error {
	if rc := corevideo.CVPixelBufferLockBaseAddress(pb, 0); rc != 0 {
		return fmt.Errorf("CVPixelBufferLockBaseAddress: %d", rc)
	}
	defer corevideo.CVPixelBufferUnlockBaseAddress(pb, 0)

	base := corevideo.CVPixelBufferGetBaseAddress(pb)
	if base == nil {
		return fmt.Errorf("CVPixelBufferGetBaseAddress returned nil")
	}
	bpr := int(corevideo.CVPixelBufferGetBytesPerRow(pb))
	buf := unsafe.Slice((*byte)(base), bpr*h)

	halfW, halfH := w/2, h/2
	barX := halfW + ((frameIdx * 23) % max(1, halfW-40))

	for y := 0; y < h; y++ {
		row := buf[y*bpr : y*bpr+w*4]
		for x := 0; x < w; x++ {
			var r, g, b byte
			switch {
			case y < halfH && x < halfW:
				r = 220
				g = byte((x * 60) / max(1, halfW))
				b = byte((y * 60) / max(1, halfH))
			case y < halfH && x >= halfW:
				r = byte(((x - halfW) * 60) / max(1, halfW))
				g = 220
				b = byte((y * 60) / max(1, halfH))
			case y >= halfH && x < halfW:
				r = byte((x * 60) / max(1, halfW))
				g = byte(((y - halfH) * 60) / max(1, halfH))
				b = 220
			default:
				if x >= barX && x < barX+40 {
					r, g, b = 240, 240, 240
				} else {
					v := byte(((x + y + frameIdx*7) * 200) / max(1, w+h))
					r, g, b = v, v, v
				}
			}
			off := x * 4
			row[off+0] = b
			row[off+1] = g
			row[off+2] = r
			row[off+3] = 255
		}
	}
	return nil
}

func setVTBool(session videotoolbox.VTCompressionSessionRef, key string, val bool) {
	k := cfString(key)
	defer releaseRef(uintptr(k))
	var v unsafe.Pointer
	if val {
		v = refPointer(uintptr(corefoundation.KCFBooleanTrue))
	} else {
		v = refPointer(uintptr(corefoundation.KCFBooleanFalse))
	}
	videotoolbox.VTSessionSetProperty(
		videotoolbox.VTSessionRef(refPointer(uintptr(session))),
		corefoundation.CFStringRef(uintptr(k)),
		corefoundation.CFTypeRef(v),
	)
}

func makePixelBufferAttrs(pixelFormat uint32) corefoundation.CFDictionaryRef {
	emptyDict := corefoundation.CFDictionaryCreate(
		0, nil, nil, 0,
		&corefoundation.KCFTypeDictionaryKeyCallBacks,
		&corefoundation.KCFTypeDictionaryValueCallBacks,
	)
	kFmt := cfString(corevideo.KCVPixelBufferPixelFormatTypeKey)
	vFmt := cfInt32(int32(pixelFormat))
	kSurf := cfString(corevideo.KCVPixelBufferIOSurfacePropertiesKey)
	kMetal := cfString(corevideo.KCVPixelBufferMetalCompatibilityKey)
	vTrue := refPointer(uintptr(corefoundation.KCFBooleanTrue))

	keys := []unsafe.Pointer{kFmt, kSurf, kMetal}
	vals := []unsafe.Pointer{vFmt, refPointer(uintptr(emptyDict)), vTrue}

	dict := corefoundation.CFDictionaryCreate(
		0,
		unsafe.Pointer(&keys[0]),
		unsafe.Pointer(&vals[0]),
		corefoundation.CFIndex(len(keys)),
		&corefoundation.KCFTypeDictionaryKeyCallBacks,
		&corefoundation.KCFTypeDictionaryValueCallBacks,
	)
	releaseRef(uintptr(emptyDict))
	releaseRef(uintptr(kFmt))
	releaseRef(uintptr(vFmt))
	releaseRef(uintptr(kSurf))
	releaseRef(uintptr(kMetal))
	return dict
}

func cfString(s string) unsafe.Pointer {
	ref := corefoundation.CFStringCreateWithCString(0, s, 0x08000100) // kCFStringEncodingUTF8
	return refPointer(uintptr(ref))
}

func cfInt32(v int32) unsafe.Pointer {
	ref := corefoundation.CFNumberCreate(0, corefoundation.KCFNumberSInt32Type, unsafe.Pointer(&v))
	return refPointer(uintptr(ref))
}

func refPointer(p uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&p))
}

func releaseRef(p uintptr) {
	if p != 0 {
		corefoundation.CFRelease(refPointer(p))
	}
}

func fourCC(v uint32) string {
	return string([]byte{byte(v >> 24), byte(v >> 16), byte(v >> 8), byte(v)})
}

func main() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	width := flag.Int("width", 1920, "video frame width")
	height := flag.Int("height", 1080, "video frame height")
	vlmSize := flag.Int("vlm-size", 384, "target square VLM input tensor size (3xNxN FP32)")
	frames := flag.Int("frames", 30, "number of frames to encode, decode, and preprocess")
	codec := flag.String("codec", "hevc", "video codec: hevc or h264")
	flag.Parse()

	rep, err := Run(Config{
		Width:   *width,
		Height:  *height,
		VLMSize: *vlmSize,
		Frames:  *frames,
		Codec:   *codec,
	})
	if err != nil {
		log.Fatalf("vt-metal-vlm: %v", err)
	}

	rawBytes := int64(rep.Width) * int64(rep.Height) * 4 * int64(rep.Frames)
	speedup := rep.cpuCopyAvgUs() / rep.zeroCopyAvgUs()

	fmt.Printf("vt-metal-vlm: zero-cgo VideoToolbox -> IOSurface -> Metal VLM pipeline\n")
	fmt.Printf("  codec:           %s (hw_decode=%v)\n", rep.Codec, rep.HardwareDecode)
	fmt.Printf("  video:           %dx%d x %d frames (raw=%.2f MiB, compressed=%.1f KiB, ratio=%.1fx)\n",
		rep.Width, rep.Height, rep.Frames,
		float64(rawBytes)/(1<<20), float64(rep.CompressedBytes)/1024.0,
		float64(rawBytes)/float64(max(1, rep.CompressedBytes)))
	fmt.Printf("  vlm tensor:      [3, %d, %d] float32 (%.2f MiB/frame, CLIP normalized)\n",
		rep.VLMSize, rep.VLMSize, float64(3*rep.VLMSize*rep.VLMSize*4)/(1<<20))
	fmt.Printf("  iosurface:       first_id=%d unique_surfaces=%d pixel_format=%s\n",
		rep.FirstSurfaceID, rep.UniqueSurfaces, fourCC(rep.PixelFormat))
	fmt.Printf("  parity:          max_abs_diff=%g distinct_tensors=%d/%d quadrant_rgb_ok=%v (frame0 mean=%.4f std=%.4f)\n",
		rep.MaxAbsDiff, rep.DistinctTensors, rep.Frames, rep.QuadrantCheckOK, rep.SampleMean, rep.SampleStd)
	fmt.Printf("\n")
	fmt.Printf("  %-34s %10s %10s\n", "stage", "avg_us", "fps")
	fmt.Printf("  %-34s %10.1f %10.1f\n", "vt hardware encode", rep.encodeAvgUs(), fps(rep.Frames, rep.EncodeTotal))
	fmt.Printf("  %-34s %10.1f %10.1f\n", "vt hardware decode", rep.decodeAvgUs(), fps(rep.Frames, rep.DecodeTotal))
	fmt.Printf("  %-34s %10.1f %10.1f  (gpu=%.1f us)\n", "zero-copy iosurface + metal vlm", rep.zeroCopyAvgUs(), fps(rep.Frames, rep.ZeroCopyTotal), rep.zeroCopyGPUUs())
	fmt.Printf("  %-34s %10.1f %10.1f  (gpu=%.1f us)\n", "cpu-copy control + metal vlm", rep.cpuCopyAvgUs(), fps(rep.Frames, rep.CPUCopyTotal), rep.cpuCopyGPUUs())
	fmt.Printf("  zero-copy preprocess speedup: %.2fx over cpu-copy control\n", speedup)
}
