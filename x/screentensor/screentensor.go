//go:build darwin

package screentensor

import (
	"fmt"
	"math"
	"sync"
	"time"
	"unsafe"

	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// Standard per-channel RGB normalization statistics.
var (
	// CLIPMean and CLIPStd are OpenAI CLIP / ViT-L normalization constants.
	CLIPMean = [3]float32{0.48145466, 0.4578275, 0.40821073}
	CLIPStd  = [3]float32{0.26862954, 0.26130258, 0.27577711}

	// ImageNetMean and ImageNetStd are standard ImageNet normalization constants.
	ImageNetMean = [3]float32{0.485, 0.456, 0.406}
	ImageNetStd  = [3]float32{0.229, 0.224, 0.225}
)

// DType selects the element precision of the output NCHW tensor buffer.
type DType uint8

const (
	// FP32 stores 32-bit IEEE-754 floats (4 bytes per element).
	FP32 DType = iota
	// FP16 stores 16-bit IEEE-754 half-precision floats (2 bytes per element).
	FP16
)

// String returns "fp32" or "fp16".
func (d DType) String() string {
	switch d {
	case FP32:
		return "fp32"
	case FP16:
		return "fp16"
	default:
		return fmt.Sprintf("DType(%d)", d)
	}
}

// ByteSize returns the byte width of a single element (4 for FP32, 2 for FP16).
func (d DType) ByteSize() int {
	switch d {
	case FP32:
		return 4
	case FP16:
		return 2
	default:
		return 0
	}
}

// Config configures a [Pipeline].
type Config struct {
	// Width and Height specify the output NCHW tensor spatial dimensions.
	// If both are zero, they default to 384x384.
	Width  int
	Height int

	// Mean and Std specify per-channel RGB normalization statistics.
	// If Std is all zeros, Mean and Std default to CLIPMean and CLIPStd.
	Mean [3]float32
	Std  [3]float32

	// DType selects FP32 (default) or FP16 output elements.
	DType DType

	// DiffThreshold is the maximum per-tile mean absolute RGB difference in [0, 1]
	// required to treat a frame as changed. When <= 0, change gating is disabled
	// and every frame runs full VLM preprocessing.
	DiffThreshold float32

	// TileSize is the square tile dimension in pixels used by the GPU tile-diff
	// shader. If zero, it defaults to 32.
	TileSize int
}

// FrameResult holds the outcome of processing one IOSurface frame.
type FrameResult struct {
	// Changed reports whether the frame exceeded DiffThreshold (or was the
	// first keyframe / had gating disabled) and triggered VLM preprocessing.
	Changed bool

	// DiffScore is the maximum per-tile mean absolute RGB difference in [0, 1]
	// relative to the previous keyframe. It is 1.0 for initial keyframes and
	// when change gating is disabled.
	DiffScore float32

	// Buffer is the shared Metal buffer containing the normalized planar NCHW
	// tensor ([3, Height, Width] in Config.DType). When Changed is false,
	// Buffer retains the previous keyframe's tensor.
	Buffer metal.MTLBuffer

	// GPUDuration is the GPU execution time reported by Metal command buffers
	// for this frame.
	GPUDuration time.Duration
}

const metalShaderSource = `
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

struct DiffParams {
    uint width;
    uint height;
    uint tileSize;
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

kernel void vlm_preprocess_nchw_f16(
    texture2d<float, access::sample> src [[texture(0)]],
    device half *dst [[buffer(0)]],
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
    dst[idx]             = half((c.r - p.meanR) * p.invStdR);
    dst[plane + idx]     = half((c.g - p.meanG) * p.invStdG);
    dst[2 * plane + idx] = half((c.b - p.meanB) * p.invStdB);
}

kernel void tile_diff_max(
    texture2d<float, access::read> cur [[texture(0)]],
    texture2d<float, access::read> prev [[texture(1)]],
    device atomic_uint *maxDiffBits [[buffer(0)]],
    constant DiffParams &p [[buffer(1)]],
    uint2 tgPos [[threadgroup_position_in_grid]],
    uint2 lid [[thread_position_in_threadgroup]],
    uint2 tgSize [[threads_per_threadgroup]])
{
    uint x0 = tgPos.x * p.tileSize;
    uint y0 = tgPos.y * p.tileSize;
    uint xEnd = min(x0 + p.tileSize, p.width);
    uint yEnd = min(y0 + p.tileSize, p.height);

    float localSum = 0.0f;
    for (uint y = y0 + lid.y; y < yEnd; y += tgSize.y) {
        for (uint x = x0 + lid.x; x < xEnd; x += tgSize.x) {
            float4 a = cur.read(uint2(x, y));
            float4 b = prev.read(uint2(x, y));
            float3 d = fabs(a.rgb - b.rgb);
            localSum += (d.r + d.g + d.b) * (1.0f / 3.0f);
        }
    }

    threadgroup float shared[256];
    uint tid = lid.y * tgSize.x + lid.x;
    shared[tid] = localSum;
    threadgroup_barrier(mem_flags::mem_threadgroup);

    for (uint stride = (tgSize.x * tgSize.y) >> 1; stride > 0; stride >>= 1) {
        if (tid < stride) {
            shared[tid] += shared[tid + stride];
        }
        threadgroup_barrier(mem_flags::mem_threadgroup);
    }

    if (tid == 0) {
        uint pixels = (xEnd - x0) * (yEnd - y0);
        if (pixels > 0) {
            float tileMean = shared[0] / float(pixels);
            if (tileMean > 0.0f) {
                atomic_fetch_max_explicit(maxDiffBits, as_type<uint>(tileMean), memory_order_relaxed);
            }
        }
    }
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

type diffParams struct {
	width    uint32
	height   uint32
	tileSize uint32
}

// Pipeline executes zero-copy IOSurface -> MTLTexture -> Metal VLM
// preprocessing with an optional GPU tile-diff change gate.
//
// A Pipeline is safe for concurrent use. Its zero value is not usable; create
// one with [NewPipeline] and release its GPU resources with [Pipeline.Close].
type Pipeline struct {
	mu     sync.Mutex
	closed bool

	cfg      Config
	device   metal.MTLDevice
	queue    metal.MTLCommandQueue
	vlmPipe  metal.MTLComputePipelineState
	diffPipe metal.MTLComputePipelineState

	outBuf       metal.MTLBuffer
	paramBuf     metal.MTLBuffer
	diffBuf      metal.MTLBuffer
	diffParamBuf metal.MTLBuffer

	srcDesc metal.MTLTextureDescriptor
	srcW    uint
	srcH    uint

	prevTex metal.MTLTexture
	prevW   uint
	prevH   uint
}

// NewPipeline creates a zero-copy screen tensor preprocessing pipeline on dev.
// If dev is nil or zero, the system default Metal device is used.
func NewPipeline(dev metal.MTLDevice, cfg Config) (*Pipeline, error) {
	resolved, err := normalizeConfig(cfg)
	if err != nil {
		return nil, err
	}

	if dev == nil || dev.GetID() == 0 {
		def := metal.MTLCreateSystemDefaultDevice()
		if def.GetID() == 0 {
			return nil, fmt.Errorf("screentensor: no Metal device available")
		}
		dev = def
	}

	lib, err := dev.NewLibraryWithSourceOptionsError(metalShaderSource, nil)
	if err != nil {
		return nil, fmt.Errorf("screentensor: compile Metal shaders: %w", err)
	}
	defer releaseObj(lib.GetID())

	vlmFnName := "vlm_preprocess_nchw_f32"
	if resolved.DType == FP16 {
		vlmFnName = "vlm_preprocess_nchw_f16"
	}
	vlmFn := lib.NewFunctionWithName(vlmFnName)
	if vlmFn == nil || vlmFn.GetID() == 0 {
		return nil, fmt.Errorf("screentensor: shader function %s not found", vlmFnName)
	}
	vlmPipe, err := dev.NewComputePipelineStateWithFunctionError(vlmFn)
	releaseObj(vlmFn.GetID())
	if err != nil {
		return nil, fmt.Errorf("screentensor: create VLM compute pipeline: %w", err)
	}

	diffFn := lib.NewFunctionWithName("tile_diff_max")
	if diffFn == nil || diffFn.GetID() == 0 {
		releaseObj(vlmPipe.GetID())
		return nil, fmt.Errorf("screentensor: shader function tile_diff_max not found")
	}
	diffPipe, err := dev.NewComputePipelineStateWithFunctionError(diffFn)
	releaseObj(diffFn.GetID())
	if err != nil {
		releaseObj(vlmPipe.GetID())
		return nil, fmt.Errorf("screentensor: create tile-diff compute pipeline: %w", err)
	}

	queue := dev.NewCommandQueue()
	if queue == nil || queue.GetID() == 0 {
		releaseObj(vlmPipe.GetID())
		releaseObj(diffPipe.GetID())
		return nil, fmt.Errorf("screentensor: create Metal command queue failed")
	}

	tensorBytes := uint(3 * resolved.Width * resolved.Height * resolved.DType.ByteSize())
	outBuf := dev.NewBufferWithLengthOptions(tensorBytes, metal.MTLResourceStorageModeShared)
	paramBuf := dev.NewBufferWithLengthOptions(uint(unsafe.Sizeof(vlmParams{})), metal.MTLResourceStorageModeShared)
	diffBuf := dev.NewBufferWithLengthOptions(4, metal.MTLResourceStorageModeShared)
	diffParamBuf := dev.NewBufferWithLengthOptions(uint(unsafe.Sizeof(diffParams{})), metal.MTLResourceStorageModeShared)
	if outBuf == nil || outBuf.GetID() == 0 ||
		paramBuf == nil || paramBuf.GetID() == 0 ||
		diffBuf == nil || diffBuf.GetID() == 0 ||
		diffParamBuf == nil || diffParamBuf.GetID() == 0 {
		releaseObj(outBuf)
		releaseObj(paramBuf)
		releaseObj(diffBuf)
		releaseObj(diffParamBuf)
		releaseObj(queue.GetID())
		releaseObj(vlmPipe.GetID())
		releaseObj(diffPipe.GetID())
		return nil, fmt.Errorf("screentensor: allocate Metal buffers failed")
	}

	*(*vlmParams)(paramBuf.Contents()) = vlmParams{
		dstWidth:  uint32(resolved.Width),
		dstHeight: uint32(resolved.Height),
		meanR:     resolved.Mean[0],
		meanG:     resolved.Mean[1],
		meanB:     resolved.Mean[2],
		invStdR:   1.0 / resolved.Std[0],
		invStdG:   1.0 / resolved.Std[1],
		invStdB:   1.0 / resolved.Std[2],
	}

	return &Pipeline{
		cfg:          resolved,
		device:       dev,
		queue:        queue,
		vlmPipe:      vlmPipe,
		diffPipe:     diffPipe,
		outBuf:       outBuf,
		paramBuf:     paramBuf,
		diffBuf:      diffBuf,
		diffParamBuf: diffParamBuf,
	}, nil
}

func normalizeConfig(cfg Config) (Config, error) {
	if cfg.Width == 0 && cfg.Height == 0 {
		cfg.Width = 384
		cfg.Height = 384
	}
	if cfg.Width <= 0 || cfg.Height <= 0 {
		return Config{}, fmt.Errorf("screentensor: invalid output dimensions %dx%d", cfg.Width, cfg.Height)
	}
	if cfg.Std == [3]float32{} {
		cfg.Mean = CLIPMean
		cfg.Std = CLIPStd
	}
	for i, s := range cfg.Std {
		if s <= 0 || math.IsNaN(float64(s)) || math.IsInf(float64(s), 0) {
			return Config{}, fmt.Errorf("screentensor: std[%d] must be finite and positive, got %v", i, s)
		}
	}
	if cfg.DType != FP32 && cfg.DType != FP16 {
		return Config{}, fmt.Errorf("screentensor: unsupported dtype %v", cfg.DType)
	}
	if cfg.TileSize == 0 {
		cfg.TileSize = 32
	}
	if cfg.TileSize < 1 {
		return Config{}, fmt.Errorf("screentensor: tile size %d must be positive", cfg.TileSize)
	}
	if math.IsNaN(float64(cfg.DiffThreshold)) {
		return Config{}, fmt.Errorf("screentensor: diff threshold must not be NaN")
	}
	return cfg, nil
}

// Config returns the resolved configuration of the pipeline.
func (p *Pipeline) Config() Config {
	return p.cfg
}

// TensorBytes returns the byte length of the output NCHW tensor buffer.
func (p *Pipeline) TensorBytes() int {
	return 3 * p.cfg.Width * p.cfg.Height * p.cfg.DType.ByteSize()
}

// Reset discards the cached keyframe texture so that the next call to
// [Pipeline.ProcessSurface] is treated as a keyframe.
func (p *Pipeline) Reset() {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.prevTex != nil && p.prevTex.GetID() != 0 {
		releaseObj(p.prevTex.GetID())
		p.prevTex = nil
		p.prevW = 0
		p.prevH = 0
	}
}

// ProcessSurface binds surf zero-copy as a Metal texture and runs the tile-diff
// change gate (when Config.DiffThreshold > 0) followed by bilinear resize and
// RGB normalization into the pipeline's output Metal buffer.
func (p *Pipeline) ProcessSurface(surf iosurface.IOSurfaceRef) (FrameResult, error) {
	if p == nil {
		return FrameResult{}, fmt.Errorf("screentensor: pipeline is nil")
	}
	if surf == 0 {
		return FrameResult{}, fmt.Errorf("screentensor: IOSurfaceRef is zero")
	}

	w := uint(iosurface.IOSurfaceGetWidth(surf))
	h := uint(iosurface.IOSurfaceGetHeight(surf))
	if w == 0 || h == 0 {
		return FrameResult{}, fmt.Errorf("screentensor: invalid IOSurface dimensions %dx%d", w, h)
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return FrameResult{}, fmt.Errorf("screentensor: pipeline is closed")
	}

	if err := p.ensureSrcDesc(w, h); err != nil {
		return FrameResult{}, err
	}

	curTex := p.device.NewTextureWithDescriptorIosurfacePlane(p.srcDesc, surf, 0)
	if curTex == nil || curTex.GetID() == 0 {
		return FrameResult{}, fmt.Errorf("screentensor: NewTextureWithDescriptorIosurfacePlane(%dx%d) failed", w, h)
	}
	defer releaseObj(curTex.GetID())

	// Gating disabled: always run full VLM preprocessing.
	if p.cfg.DiffThreshold <= 0 {
		gpuDur := p.dispatchVLM(curTex, nil)
		return FrameResult{
			Changed:     true,
			DiffScore:   1.0,
			Buffer:      p.outBuf,
			GPUDuration: gpuDur,
		}, nil
	}

	// First frame or surface dimension change: treat as keyframe.
	if p.prevTex == nil || p.prevW != w || p.prevH != h {
		if err := p.ensurePrevTex(w, h); err != nil {
			return FrameResult{}, err
		}
		gpuDur := p.dispatchVLM(curTex, p.prevTex)
		return FrameResult{
			Changed:     true,
			DiffScore:   1.0,
			Buffer:      p.outBuf,
			GPUDuration: gpuDur,
		}, nil
	}

	// Run fast GPU tile-diff gate against previous keyframe.
	score, diffGPU := p.dispatchTileDiff(curTex, p.prevTex, w, h)
	if score < p.cfg.DiffThreshold {
		return FrameResult{
			Changed:     false,
			DiffScore:   score,
			Buffer:      p.outBuf,
			GPUDuration: diffGPU,
		}, nil
	}

	// Frame changed: run full VLM preprocessing and update keyframe texture.
	vlmGPU := p.dispatchVLM(curTex, p.prevTex)
	return FrameResult{
		Changed:     true,
		DiffScore:   score,
		Buffer:      p.outBuf,
		GPUDuration: diffGPU + vlmGPU,
	}, nil
}

// Close releases all Metal resources owned by the pipeline.
// Calling Close multiple times is safe.
func (p *Pipeline) Close() error {
	if p == nil {
		return nil
	}
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil
	}
	p.closed = true
	srcDesc := p.srcDesc
	p.srcDesc = metal.MTLTextureDescriptor{}
	prevTex := p.prevTex
	p.prevTex = nil
	outBuf := p.outBuf
	p.outBuf = nil
	paramBuf := p.paramBuf
	p.paramBuf = nil
	diffBuf := p.diffBuf
	p.diffBuf = nil
	diffParamBuf := p.diffParamBuf
	p.diffParamBuf = nil
	vlmPipe := p.vlmPipe
	p.vlmPipe = nil
	diffPipe := p.diffPipe
	p.diffPipe = nil
	queue := p.queue
	p.queue = nil
	p.mu.Unlock()

	releaseObj(srcDesc.GetID())
	releaseObj(prevTex)
	releaseObj(outBuf)
	releaseObj(paramBuf)
	releaseObj(diffBuf)
	releaseObj(diffParamBuf)
	releaseObj(vlmPipe)
	releaseObj(diffPipe)
	releaseObj(queue)
	return nil
}

func (p *Pipeline) ensureSrcDesc(w, h uint) error {
	if p.srcDesc.GetID() != 0 && p.srcW == w && p.srcH == h {
		return nil
	}
	if p.srcDesc.GetID() != 0 {
		releaseObj(p.srcDesc.GetID())
		p.srcDesc = metal.MTLTextureDescriptor{}
	}
	desc := metal.GetMTLTextureDescriptorClass().Texture2DDescriptorWithPixelFormatWidthHeightMipmapped(
		metal.MTLPixelFormatBGRA8Unorm, w, h, false,
	)
	if desc.GetID() == 0 {
		return fmt.Errorf("screentensor: create source texture descriptor failed")
	}
	desc.SetUsage(metal.MTLTextureUsageShaderRead)
	desc.SetStorageMode(metal.MTLStorageModeShared)
	objectivec.ObjectFromID(desc.GetID()).Retain()
	p.srcDesc = desc
	p.srcW = w
	p.srcH = h
	return nil
}

func (p *Pipeline) ensurePrevTex(w, h uint) error {
	if p.prevTex != nil && p.prevTex.GetID() != 0 {
		releaseObj(p.prevTex.GetID())
		p.prevTex = nil
	}
	desc := metal.GetMTLTextureDescriptorClass().Texture2DDescriptorWithPixelFormatWidthHeightMipmapped(
		metal.MTLPixelFormatBGRA8Unorm, w, h, false,
	)
	if desc.GetID() == 0 {
		return fmt.Errorf("screentensor: create keyframe texture descriptor failed")
	}
	desc.SetUsage(metal.MTLTextureUsageShaderRead)
	desc.SetStorageMode(metal.MTLStorageModePrivate)
	tex := p.device.NewTextureWithDescriptor(desc)
	if tex == nil || tex.GetID() == 0 {
		return fmt.Errorf("screentensor: allocate keyframe texture %dx%d failed", w, h)
	}
	p.prevTex = tex
	p.prevW = w
	p.prevH = h
	return nil
}

func (p *Pipeline) dispatchTileDiff(curTex, prevTex metal.MTLTexture, w, h uint) (float32, time.Duration) {
	*(*uint32)(p.diffBuf.Contents()) = 0
	*(*diffParams)(p.diffParamBuf.Contents()) = diffParams{
		width:    uint32(w),
		height:   uint32(h),
		tileSize: uint32(p.cfg.TileSize),
	}

	tile := uint(p.cfg.TileSize)
	tilesX := (w + tile - 1) / tile
	tilesY := (h + tile - 1) / tile

	cb := p.queue.CommandBuffer()
	enc := cb.ComputeCommandEncoder()
	enc.SetComputePipelineState(p.diffPipe)
	enc.SetTextureAtIndex(curTex, 0)
	enc.SetTextureAtIndex(prevTex, 1)
	enc.SetBufferWithOffsetAtIndex(p.diffBuf, 0, 0)
	enc.SetBufferWithOffsetAtIndex(p.diffParamBuf, 0, 1)
	enc.DispatchThreadgroupsThreadsPerThreadgroup(
		metal.MTLSize{Width: tilesX, Height: tilesY, Depth: 1},
		metal.MTLSize{Width: 16, Height: 16, Depth: 1},
	)
	enc.EndEncoding()
	cb.Commit()
	cb.WaitUntilCompleted()

	score := math.Float32frombits(*(*uint32)(p.diffBuf.Contents()))
	return score, commandBufferGPUDuration(cb)
}

func (p *Pipeline) dispatchVLM(curTex, copyIntoPrev metal.MTLTexture) time.Duration {
	cb := p.queue.CommandBuffer()
	enc := cb.ComputeCommandEncoder()
	enc.SetComputePipelineState(p.vlmPipe)
	enc.SetTextureAtIndex(curTex, 0)
	enc.SetBufferWithOffsetAtIndex(p.outBuf, 0, 0)
	enc.SetBufferWithOffsetAtIndex(p.paramBuf, 0, 1)
	enc.DispatchThreadsThreadsPerThreadgroup(
		metal.MTLSize{Width: uint(p.cfg.Width), Height: uint(p.cfg.Height), Depth: 1},
		metal.MTLSize{Width: 16, Height: 16, Depth: 1},
	)
	enc.EndEncoding()

	if copyIntoPrev != nil && copyIntoPrev.GetID() != 0 {
		blit := cb.BlitCommandEncoder()
		blit.CopyFromTextureToTexture(curTex, copyIntoPrev)
		blit.EndEncoding()
	}

	cb.Commit()
	cb.WaitUntilCompleted()
	return commandBufferGPUDuration(cb)
}

func commandBufferGPUDuration(cb metal.MTLCommandBuffer) time.Duration {
	sec := cb.GPUEndTime() - cb.GPUStartTime()
	if sec <= 0 {
		return 0
	}
	return time.Duration(sec * float64(time.Second))
}

type objcIDGetter interface {
	GetID() objc.ID
}

func releaseObj(v any) {
	switch x := v.(type) {
	case nil:
		return
	case objc.ID:
		if x != 0 {
			objectivec.ObjectFromID(x).Release()
		}
	case objcIDGetter:
		if x != nil {
			if id := x.GetID(); id != 0 {
				objectivec.ObjectFromID(id).Release()
			}
		}
	}
}
