//go:build darwin

package main

import (
	"context"
	"fmt"
	"math"
	"os"
	"runtime/trace"
	"slices"
	"sync"
	"testing"
	"time"
	"unsafe"

	"github.com/tmc/apple/accelerate"
	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/ane"
	"github.com/tmc/apple/x/bnnsgraph"
	"github.com/tmc/apple/x/metalcounters"
	"github.com/tmc/apple/x/signpost"
	"github.com/tmc/apple/x/unifiedtrace"
	"github.com/tmc/apple/x/zerocopy"
)

// Config controls the 3-engine speculative decode benchmark and verification.
type Config struct {
	Dim        int
	Hidden     int
	Vocab      int
	K          int
	Steps      int
	Warmup     int
	DraftDelta float32
}

// DefaultConfig returns a balanced configuration that runs in <2 seconds on
// Apple Silicon while exercising all three engines and hardware overlap.
func DefaultConfig() Config {
	return Config{
		Dim:        64,
		Hidden:     256,
		Vocab:      128,
		K:          4,
		Steps:      24,
		Warmup:     6,
		DraftDelta: 0.012,
	}
}

// LatencyStats summarizes latency distribution in microseconds.
type LatencyStats struct {
	MeanUS float64
	P50US  float64
	P95US  float64
	P99US  float64
}

// ParityReport compares each engine's output against the float64 CPU reference.
type ParityReport struct {
	AMXDraftMaxErr          float64
	ANEFFNMaxErr            float64
	Metal4VerifiedMaxErr    float64 // isolated Metal 4 error given actual ANE output
	Metal4TargetLogitMaxErr float64 // isolated Metal 4 logit error given actual ANE output
	EndToEndLogitMaxErr     float64 // full AMX -> ANE (fp16) -> Metal 4 vs pure fp64 CPU
	DraftTokenMatches       int
	TargetTokenMatches      int
	TotalCheckedTokens      int
	ExactAcceptanceMatch    bool
	ANEElemSize             int
}

// RoundRecord captures per-round timestamps and speculative acceptance metrics.
type RoundRecord struct {
	Round            int
	AMXDraftNS       uint64
	ANEEvalNS        uint64
	Metal4DraftGPUNS uint64
	Metal4VerifyNS   uint64
	RoundWallNS      uint64
	OverlapNS        uint64 // hardware overlap between ANE eval and Metal 4 draft scoring
	Accepted         int
	Emitted          int // accepted + 1 bonus token
}

// OverlapSummary aggregates cross-engine overlap observed on x/unifiedtrace.
type OverlapSummary struct {
	TotalANEWallNS          uint64
	TotalMetal4DraftGPUNS   uint64
	TotalMetal4DraftWallNS  uint64
	TotalGPUOverlapNS       uint64
	TotalWallOverlapNS      uint64
	GPUOverlapFractionMetal float64
	WallOverlapFractionANE  float64
	STWOverlapGPUNS         uint64
}

// RunReport holds the complete verification, acceptance, latency, and
// x/unifiedtrace telemetry output of the 3-engine speculative decode run.
type RunReport struct {
	Config               Config
	DeviceName           string
	ANEElemSize          int
	ANESpatial           int
	ZeroCopyVerified     bool
	CounterHeapActive    bool
	BNNSGraphBytes       int
	BNNSWorkspaceBytes   int
	BNNSAllocsPerStep    float64
	AllocatorBytesBefore uint64
	AllocatorBytesAfter  uint64

	Parity ParityReport
	Rounds []RoundRecord

	TotalDraftedTokens  int
	TotalAcceptedTokens int
	TotalEmittedTokens  int
	AcceptanceRate      float64
	MeanTokensPerRound  float64

	AMXDraftPerToken LatencyStats
	AMXDraftPerRound LatencyStats
	ANEEval          LatencyStats
	Metal4DraftGPU   LatencyStats
	Metal4VerifyGPU  LatencyStats
	RoundWall        LatencyStats

	Overlap  OverlapSummary
	Timeline *unifiedtrace.Timeline
}

type enginePipeline struct {
	cfg     Config
	spatial int
	weights specDecWeights
	tmpDir  string

	// Engine 1: AMX / BNNSGraph
	bnnsGraph *bnnsgraph.Graph
	bnnsCtx   *bnnsgraph.Context
	bnnsWS    []byte

	// Engine 2: ANE + Zero-Copy IOSurfacePool
	aneClient *ane.Client
	aneModel  *ane.Model
	pool      *zerocopy.SurfacePool
	inLayout  ane.TensorLayout
	outLayout ane.TensorLayout
	inSlab    *zerocopy.SurfaceSlab
	outSlab   *zerocopy.SurfaceSlab

	// Engine 3: Metal 4 + MTL4CounterHeap
	m4 *metal4Verifier
}

func newEnginePipeline(cfg Config) (*enginePipeline, error) {
	if cfg.Dim <= 0 || cfg.Hidden <= 0 || cfg.Vocab <= 0 || cfg.K <= 0 || cfg.Steps <= 0 {
		return nil, fmt.Errorf("invalid config: %+v", cfg)
	}
	tmpDir, err := os.MkdirTemp("", "three-engine-specdec-*")
	if err != nil {
		return nil, fmt.Errorf("mkdirtemp: %w", err)
	}
	p := &enginePipeline{
		cfg:     cfg,
		spatial: aneSpatialSize(cfg.K),
		weights: makeSpecDecWeights(cfg.Dim, cfg.Hidden, cfg.Vocab, cfg.DraftDelta),
		tmpDir:  tmpDir,
	}
	ok := false
	defer func() {
		if !ok {
			p.Close()
		}
	}()

	// 1. Compile AMX draft MLP via x/coremlcompiler + x/bnnsgraph.
	draftBundle, err := compileDraftMLModelC(tmpDir, p.weights)
	if err != nil {
		return nil, err
	}
	g, err := bnnsgraph.CompileFromFile(draftBundle, &bnnsgraph.CompileOptions{
		SingleThread:           true,
		OptimizationPreference: accelerate.BNNSGraphOptimizationPreferencePerformance,
	})
	if err != nil {
		return nil, fmt.Errorf("bnnsgraph compile: %w", err)
	}
	p.bnnsGraph = g

	ctx, err := g.NewContext()
	if err != nil {
		return nil, fmt.Errorf("bnnsgraph context: %w", err)
	}
	p.bnnsCtx = ctx
	p.bnnsWS = bnnsgraph.NewWorkspace(ctx.WorkspaceSize())

	// 2. Compile parallel K-token ANE verify FFN via nnproto + x/ane.
	aneModelc, err := compileANEVerifyPackage(tmpDir, p.weights, p.spatial)
	if err != nil {
		return nil, err
	}
	aneClient, err := ane.Open()
	if err != nil {
		return nil, fmt.Errorf("ane open: %w", err)
	}
	p.aneClient = aneClient

	aneModel, err := aneClient.Compile(ane.CompileOptions{
		ModelType:   ane.ModelTypePackage,
		PackagePath: aneModelc,
	})
	if err != nil {
		return nil, fmt.Errorf("ane compile: %w", err)
	}
	p.aneModel = aneModel
	p.inLayout = aneModel.InputLayout(0)
	p.outLayout = aneModel.OutputLayout(0)
	if p.inLayout.ElemSize != p.outLayout.ElemSize || (p.inLayout.ElemSize != 2 && p.inLayout.ElemSize != 4) {
		return nil, fmt.Errorf("unsupported ANE elem sizes: in=%d out=%d", p.inLayout.ElemSize, p.outLayout.ElemSize)
	}

	// Wrap ANE input and output IOSurfaces as zero-copy Metal buffers via x/zerocopy.SurfacePool.
	pool, err := zerocopy.NewSurfacePool(metal.MTLDeviceObject{})
	if err != nil {
		return nil, fmt.Errorf("zerocopy surface pool: %w", err)
	}
	p.pool = pool

	inSlab, err := pool.Wrap(iosurface.IOSurfaceRef(aneModel.InputSurface(0)))
	if err != nil {
		return nil, fmt.Errorf("wrap ANE input surface: %w", err)
	}
	p.inSlab = inSlab

	outSlab, err := pool.Wrap(iosurface.IOSurfaceRef(aneModel.OutputSurface(0)))
	if err != nil {
		return nil, fmt.Errorf("wrap ANE output surface: %w", err)
	}
	p.outSlab = outSlab

	// Prove physical page aliasing between ANE IOSurface and Metal MTLBuffer.
	if err := p.inSlab.Verify(); err != nil {
		return nil, fmt.Errorf("zero-copy input verify: %w", err)
	}
	if err := p.outSlab.Verify(); err != nil {
		return nil, fmt.Errorf("zero-copy output verify: %w", err)
	}

	// 3. Initialize Metal 4 verifier + MTL4CounterHeap on the same Metal device.
	m4, err := newMetal4Verifier(pool.Device(), inSlab.Buffer(), outSlab.Buffer(), p.inLayout, p.outLayout, cfg.K, p.weights)
	if err != nil {
		return nil, err
	}
	p.m4 = m4

	ok = true
	return p, nil
}

func (p *enginePipeline) Close() {
	if p.m4 != nil {
		p.m4.Close()
	}
	if p.outSlab != nil {
		p.outSlab.Close()
	}
	if p.inSlab != nil {
		p.inSlab.Close()
	}
	if p.pool != nil {
		p.pool.Close()
	}
	if p.aneModel != nil {
		p.aneModel.Close()
	}
	if p.aneClient != nil {
		p.aneClient.Close()
	}
	if p.bnnsCtx != nil {
		p.bnnsCtx.Close()
	}
	if p.bnnsGraph != nil {
		p.bnnsGraph.Close()
	}
	if p.tmpDir != "" {
		os.RemoveAll(p.tmpDir)
	}
}

// writeDraftStatesToInputSurface writes K draft hidden states [K, Dim] into the
// ANE input IOSurface in CHW [Dim, 1, Spatial] layout (zero-copy shared memory).
func (p *enginePipeline) writeDraftStatesToInputSurface(states []float32) error {
	surf := iosurface.IOSurfaceRef(p.aneModel.InputSurface(0))
	if rc := iosurface.IOSurfaceLock(surf, 0, nil); rc != 0 {
		return fmt.Errorf("IOSurfaceLock input rc=%d", rc)
	}
	defer iosurface.IOSurfaceUnlock(surf, 0, nil)

	planeElems := p.inLayout.PlaneStride / p.inLayout.ElemSize
	base := iosurface.IOSurfaceGetBaseAddress(surf)
	if p.inLayout.ElemSize == 2 {
		dst := unsafe.Slice((*uint16)(base), p.inLayout.Channels*planeElems)
		for c := range p.cfg.Dim {
			row := c * planeElems
			for t := range p.cfg.K {
				dst[row+t] = float32ToFP16(states[t*p.cfg.Dim+c])
			}
			for t := p.cfg.K; t < p.spatial; t++ {
				dst[row+t] = 0
			}
		}
	} else {
		dst := unsafe.Slice((*float32)(base), p.inLayout.Channels*planeElems)
		for c := range p.cfg.Dim {
			row := c * planeElems
			for t := range p.cfg.K {
				dst[row+t] = states[t*p.cfg.Dim+c]
			}
			for t := p.cfg.K; t < p.spatial; t++ {
				dst[row+t] = 0
			}
		}
	}
	return nil
}

// readANEOutputSurface reads K output vectors [K, Dim] from the ANE output
// IOSurface for numerical parity verification against the CPU reference.
func (p *enginePipeline) readANEOutputSurface() ([]float32, error) {
	surf := iosurface.IOSurfaceRef(p.aneModel.OutputSurface(0))
	if rc := iosurface.IOSurfaceLock(surf, 1, nil); rc != 0 {
		return nil, fmt.Errorf("IOSurfaceLock output rc=%d", rc)
	}
	defer iosurface.IOSurfaceUnlock(surf, 1, nil)

	planeElems := p.outLayout.PlaneStride / p.outLayout.ElemSize
	base := iosurface.IOSurfaceGetBaseAddress(surf)
	out := make([]float32, p.cfg.K*p.cfg.Dim)
	if p.outLayout.ElemSize == 2 {
		src := unsafe.Slice((*uint16)(base), p.outLayout.Channels*planeElems)
		for c := range p.cfg.Dim {
			row := c * planeElems
			for t := range p.cfg.K {
				out[t*p.cfg.Dim+c] = fp16ToFloat32(src[row+t])
			}
		}
	} else {
		src := unsafe.Slice((*float32)(base), p.outLayout.Channels*planeElems)
		for c := range p.cfg.Dim {
			row := c * planeElems
			for t := range p.cfg.K {
				out[t*p.cfg.Dim+c] = src[row+t]
			}
		}
	}
	return out, nil
}

// RunThreeEngineSpecDec executes the full 3-engine speculative decode pipeline
// (AMX BNNSGraph -> Zero-Copy IOSurface -> Parallel ANE + Metal 4) with
// x/unifiedtrace + x/metalcounters telemetry and CPU reference verification.
func RunThreeEngineSpecDec(cfg Config) (*RunReport, error) {
	p, err := newEnginePipeline(cfg)
	if err != nil {
		return nil, err
	}
	defer p.Close()

	// Preallocated buffers for zero-allocation AMX draft stepping.
	curIn := make([]float32, cfg.Dim)
	curOut := make([]float32, cfg.Dim)
	draftStates := make([]float32, cfg.K*cfg.Dim)
	bnnsArgs := []bnnsgraph.Argument{
		bnnsgraph.Float32Arg(curOut),
		bnnsgraph.Float32Arg(curIn),
	}

	// Warmup all three engines before recording telemetry.
	calWarm := metalcounters.Calibrate(p.pool.Device())
	for w := range cfg.Warmup {
		copy(curIn, makeSeedState(cfg.Dim, w))
		for t := range cfg.K {
			if err := p.bnnsCtx.Execute(bnnsArgs, p.bnnsWS); err != nil {
				return nil, fmt.Errorf("warmup bnns: %w", err)
			}
			copy(draftStates[t*cfg.Dim:(t+1)*cfg.Dim], curOut)
			copy(curIn, curOut)
		}
		if err := p.writeDraftStatesToInputSurface(draftStates); err != nil {
			return nil, err
		}
		if err := p.aneModel.Eval(); err != nil {
			return nil, fmt.Errorf("warmup ane: %w", err)
		}
		if _, _, err := p.m4.runDraftScore(calWarm); err != nil {
			return nil, fmt.Errorf("warmup metal4 draft: %w", err)
		}
		if _, _, err := p.m4.runTargetVerify(calWarm); err != nil {
			return nil, fmt.Errorf("warmup metal4 verify: %w", err)
		}
	}

	// Measure per-step heap allocations for AMX BNNSGraph draft execution.
	var allocExecErr error
	bnnsAllocs := testing.AllocsPerRun(50, func() {
		if err := p.bnnsCtx.Execute(bnnsArgs, p.bnnsWS); err != nil && allocExecErr == nil {
			allocExecErr = err
		}
	})
	if allocExecErr != nil {
		return nil, fmt.Errorf("bnns alloc check: %w", allocExecErr)
	}

	allocBefore := p.m4.ctx.Pool().AllocatedSize()

	// Start unified monotonic tracing (Go runtime/trace + x/signpost + Metal GPU).
	devObj := metal.MTLDeviceObjectFromID(p.pool.Device().GetID())
	sp := signpost.New("com.github.tmc.apple.threeenginespecdec", signpost.PointsOfInterest)
	rec, err := unifiedtrace.NewRecorder(devObj, sp)
	if err != nil {
		return nil, fmt.Errorf("unifiedtrace new recorder: %w", err)
	}
	if err := rec.Start(); err != nil {
		return nil, fmt.Errorf("unifiedtrace start: %w", err)
	}
	clk := rec.Clock()
	cal := metalcounters.BeginCalibration(p.pool.Device())

	traceCtx, traceTask := trace.NewTask(context.Background(), "three-engine-specdec")

	rounds := make([]RoundRecord, 0, cfg.Steps)
	amxPerTokDurs := make([]time.Duration, 0, cfg.Steps*cfg.K)
	amxPerRoundDurs := make([]time.Duration, 0, cfg.Steps)
	aneDurs := make([]time.Duration, 0, cfg.Steps)
	m4DraftDurs := make([]time.Duration, 0, cfg.Steps)
	m4VerifyDurs := make([]time.Duration, 0, cfg.Steps)
	roundWallDurs := make([]time.Duration, 0, cfg.Steps)

	var (
		totalDrafted  int
		totalAccepted int
		totalEmitted  int
		overlapSum    OverlapSummary
		parity        ParityReport
	)
	parity.ANEElemSize = p.outLayout.ElemSize
	parity.ExactAcceptanceMatch = true

	// Run cfg.Steps speculative decode rounds.
	for step := range cfg.Steps {
		roundArgs := map[string]any{"round": step, "k": cfg.K}
		roundSpan := rec.BeginSignpost("specdec_round", roundArgs)
		roundT0 := time.Now()

		seed := makeSeedState(cfg.Dim, step)
		copy(curIn, seed)

		// Stage 1: AMX Draft (K autoregressive batch=1 steps via x/bnnsgraph).
		var amxStartNS, amxEndNS uint64
		trace.WithRegion(traceCtx, "amx-draft", func() {
			amxSpan := rec.BeginSignpost("amx_draft", roundArgs)
			amxStartNS = amxSpan.StartNS()
			for t := range cfg.K {
				t0 := time.Now()
				if err := p.bnnsCtx.Execute(bnnsArgs, p.bnnsWS); err != nil {
					allocExecErr = fmt.Errorf("round %d bnns token %d: %w", step, t, err)
					break
				}
				amxPerTokDurs = append(amxPerTokDurs, time.Since(t0))
				copy(draftStates[t*cfg.Dim:(t+1)*cfg.Dim], curOut)
				copy(curIn, curOut)
			}
			if allocExecErr == nil {
				allocExecErr = p.writeDraftStatesToInputSurface(draftStates)
			}
			amxEndNS = amxSpan.End().EndNS
		})
		if allocExecErr != nil {
			traceTask.End()
			_, _ = rec.Stop()
			return nil, allocExecErr
		}
		amxRoundNS := amxEndNS - amxStartNS
		amxPerRoundDurs = append(amxPerRoundDurs, time.Duration(amxRoundNS))

		// Stage 2: Parallel execution on ANE (K-token FFN) AND Metal 4 (draft
		// logits scoring), both reading the same zero-copy input IOSurface.
		var (
			wg             sync.WaitGroup
			aneErr         error
			m4DraftErr     error
			aneStartNS     uint64
			aneEndNS       uint64
			m4DraftCommit  uint64
			m4DraftStartNS uint64
			m4DraftEndNS   uint64
			m4DraftWallNS  uint64
		)
		wg.Add(2)
		go func() {
			defer wg.Done()
			trace.WithRegion(traceCtx, "ane-eval", func() {
				aneSpan := rec.BeginSignpost("ane_eval", roundArgs)
				aneStartNS = aneSpan.StartNS()
				aneErr = p.aneModel.Eval()
				aneEndNS = aneSpan.End().EndNS
			})
		}()
		go func() {
			defer wg.Done()
			trace.WithRegion(traceCtx, "metal4-draft-score", func() {
				m4Span := rec.BeginSignpost("metal4_draft_score", roundArgs)
				m4DraftCommit = m4Span.StartNS()
				m4DraftStartNS, m4DraftEndNS, m4DraftErr = p.m4.runDraftScore(cal)
				ev := m4Span.End()
				if m4DraftStartNS == 0 || m4DraftEndNS <= m4DraftStartNS {
					m4DraftStartNS = ev.StartNS
					m4DraftEndNS = ev.EndNS
				}
				m4DraftWallNS = ev.EndNS - ev.StartNS
			})
		}()
		wg.Wait()

		if aneErr != nil {
			traceTask.End()
			_, _ = rec.Stop()
			return nil, fmt.Errorf("round %d ane eval: %w", step, aneErr)
		}
		if m4DraftErr != nil {
			traceTask.End()
			_, _ = rec.Stop()
			return nil, fmt.Errorf("round %d metal4 draft score: %w", step, m4DraftErr)
		}

		rec.RecordGPUEvent(unifiedtrace.GPUEvent{
			Name:       fmt.Sprintf("metal4_draft_score[%d]", step),
			CommitNS:   m4DraftCommit,
			GPUStartNS: m4DraftStartNS,
			GPUEndNS:   m4DraftEndNS,
			CompleteNS: clk.AbsoluteNowNS(),
			Args:       roundArgs,
		})

		// Stage 3: Metal 4 Verify + Target Logits reading ANE output IOSurface
		// (outSlab) + draft input IOSurface (inSlab) with zero copies.
		var (
			m4VerifyCommit  uint64
			m4VerifyStartNS uint64
			m4VerifyEndNS   uint64
			m4VerifyErr     error
		)
		trace.WithRegion(traceCtx, "metal4-verify", func() {
			vSpan := rec.BeginSignpost("metal4_verify_logits", roundArgs)
			m4VerifyCommit = vSpan.StartNS()
			m4VerifyStartNS, m4VerifyEndNS, m4VerifyErr = p.m4.runTargetVerify(cal)
			ev := vSpan.End()
			if m4VerifyStartNS == 0 || m4VerifyEndNS <= m4VerifyStartNS {
				m4VerifyStartNS = ev.StartNS
				m4VerifyEndNS = ev.EndNS
			}
		})
		if m4VerifyErr != nil {
			traceTask.End()
			_, _ = rec.Stop()
			return nil, fmt.Errorf("round %d metal4 verify: %w", step, m4VerifyErr)
		}

		rec.RecordGPUEvent(unifiedtrace.GPUEvent{
			Name:       fmt.Sprintf("metal4_verify[%d]", step),
			CommitNS:   m4VerifyCommit,
			GPUStartNS: m4VerifyStartNS,
			GPUEndNS:   m4VerifyEndNS,
			CompleteNS: clk.AbsoluteNowNS(),
			Args:       roundArgs,
		})

		// Stage 4: Speculative prefix acceptance.
		draftToks := p.m4.readDraftTokens()
		targetToks := p.m4.readTargetTokens()
		accepted := countAcceptedPrefix(draftToks, targetToks)
		emitted := accepted + 1 // accepted prefix + 1 target bonus/correction token

		roundSpan.End()
		roundWall := time.Since(roundT0)

		aneNS := aneEndNS - aneStartNS
		m4DraftNS := m4DraftEndNS - m4DraftStartNS
		m4VerifyNS := m4VerifyEndNS - m4VerifyStartNS
		gpuOverlapNS := unifiedtrace.IntervalOverlapNS(aneStartNS, aneEndNS, m4DraftStartNS, m4DraftEndNS)
		wallOverlapNS := unifiedtrace.IntervalOverlapNS(aneStartNS, aneEndNS, m4DraftCommit, m4DraftCommit+m4DraftWallNS)

		aneDurs = append(aneDurs, time.Duration(aneNS))
		m4DraftDurs = append(m4DraftDurs, time.Duration(m4DraftNS))
		m4VerifyDurs = append(m4VerifyDurs, time.Duration(m4VerifyNS))
		roundWallDurs = append(roundWallDurs, roundWall)

		overlapSum.TotalANEWallNS += aneNS
		overlapSum.TotalMetal4DraftGPUNS += m4DraftNS
		overlapSum.TotalMetal4DraftWallNS += m4DraftWallNS
		overlapSum.TotalGPUOverlapNS += gpuOverlapNS
		overlapSum.TotalWallOverlapNS += wallOverlapNS

		totalDrafted += cfg.K
		totalAccepted += accepted
		totalEmitted += emitted

		rounds = append(rounds, RoundRecord{
			Round:            step,
			AMXDraftNS:       amxRoundNS,
			ANEEvalNS:        aneNS,
			Metal4DraftGPUNS: m4DraftNS,
			Metal4VerifyNS:   m4VerifyNS,
			RoundWallNS:      uint64(roundWall.Nanoseconds()),
			OverlapNS:        gpuOverlapNS,
			Accepted:         accepted,
			Emitted:          emitted,
		})

		// Verify numerical parity against the float64 CPU reference on every
		// round (fast for K=4, dim=64, vocab=128).
		cpuRef := runCPURound(seed, cfg.K, p.weights)
		aneActual, err := p.readANEOutputSurface()
		if err != nil {
			traceTask.End()
			_, _ = rec.Stop()
			return nil, err
		}
		m4VerifiedActual := p.m4.readVerifiedHidden()
		m4TargetLogitsActual := p.m4.readTargetLogits()

		// Isolated Metal 4 CPU reference fed the exact same zero-copy IOSurface
		// inputs (fp16-quantized inSurf + ANE outSurf) so we separate fp16
		// surface quantization from Metal 4 fp32 compute accuracy.
		aneInActual := make([]float32, len(draftStates))
		if p.inLayout.ElemSize == 2 {
			for i, v := range draftStates {
				aneInActual[i] = fp16ToFloat32(float32ToFP16(v))
			}
		} else {
			copy(aneInActual, draftStates)
		}
		isoVerifiedRef := cpuVerifyRMSNorm(aneInActual, aneActual, cfg.K, p.weights)
		isoTargetLogitsRef, isoTargetToksRef := cpuLogitsAndArgmax(
			isoVerifiedRef, p.weights.WVocab, p.weights.BVocab, cfg.K, cfg.Dim, cfg.Vocab)
		_, isoDraftToksRef := cpuLogitsAndArgmax(
			aneInActual, p.weights.WVocabDraft, p.weights.BVocabDraft, cfg.K, cfg.Dim, cfg.Vocab)

		parity.AMXDraftMaxErr = math.Max(parity.AMXDraftMaxErr, maxAbsDiff(draftStates, cpuRef.DraftStates))
		parity.ANEFFNMaxErr = math.Max(parity.ANEFFNMaxErr, maxAbsDiff(aneActual, cpuRef.ANEOut))
		parity.Metal4VerifiedMaxErr = math.Max(parity.Metal4VerifiedMaxErr, maxAbsDiff(m4VerifiedActual, isoVerifiedRef))
		parity.Metal4TargetLogitMaxErr = math.Max(parity.Metal4TargetLogitMaxErr, maxAbsDiff(m4TargetLogitsActual, isoTargetLogitsRef))
		parity.EndToEndLogitMaxErr = math.Max(parity.EndToEndLogitMaxErr, maxAbsDiff(m4TargetLogitsActual, cpuRef.TargetLogits))

		for t := range cfg.K {
			parity.TotalCheckedTokens++
			if draftToks[t] == isoDraftToksRef[t] {
				parity.DraftTokenMatches++
			}
			if targetToks[t] == isoTargetToksRef[t] {
				parity.TargetTokenMatches++
			}
		}
		if accepted != countAcceptedPrefix(isoDraftToksRef, isoTargetToksRef) {
			parity.ExactAcceptanceMatch = false
		}

		if step == cfg.Steps/2 {
			_, _ = rec.SampleClock()
		}
	}

	cal.Finish(p.pool.Device())
	traceTask.End()
	tl, err := rec.Stop()
	if err != nil {
		return nil, fmt.Errorf("unifiedtrace stop: %w", err)
	}

	allocAfter := p.m4.ctx.Pool().AllocatedSize()
	tlSum := tl.Summarize()
	overlapSum.STWOverlapGPUNS = tlSum.STWOverlapGPUNS
	if overlapSum.TotalANEWallNS > 0 {
		overlapSum.WallOverlapFractionANE = float64(overlapSum.TotalWallOverlapNS) / float64(overlapSum.TotalANEWallNS)
	}
	if overlapSum.TotalMetal4DraftGPUNS > 0 {
		overlapSum.GPUOverlapFractionMetal = float64(overlapSum.TotalGPUOverlapNS) / float64(overlapSum.TotalMetal4DraftGPUNS)
	}

	return &RunReport{
		Config:               cfg,
		DeviceName:           p.pool.Device().Name(),
		ANEElemSize:          p.outLayout.ElemSize,
		ANESpatial:           p.spatial,
		ZeroCopyVerified:     true,
		CounterHeapActive:    p.m4.counterHeapActive(),
		BNNSGraphBytes:       p.bnnsGraph.Size(),
		BNNSWorkspaceBytes:   p.bnnsCtx.WorkspaceSize(),
		BNNSAllocsPerStep:    bnnsAllocs,
		AllocatorBytesBefore: allocBefore,
		AllocatorBytesAfter:  allocAfter,
		Parity:               parity,
		Rounds:               rounds,
		TotalDraftedTokens:   totalDrafted,
		TotalAcceptedTokens:  totalAccepted,
		TotalEmittedTokens:   totalEmitted,
		AcceptanceRate:       float64(totalAccepted) / float64(totalDrafted),
		MeanTokensPerRound:   float64(totalEmitted) / float64(cfg.Steps),
		AMXDraftPerToken:     summarizeLatency(amxPerTokDurs),
		AMXDraftPerRound:     summarizeLatency(amxPerRoundDurs),
		ANEEval:              summarizeLatency(aneDurs),
		Metal4DraftGPU:       summarizeLatency(m4DraftDurs),
		Metal4VerifyGPU:      summarizeLatency(m4VerifyDurs),
		RoundWall:            summarizeLatency(roundWallDurs),
		Overlap:              overlapSum,
		Timeline:             tl,
	}, nil
}

func summarizeLatency(samples []time.Duration) LatencyStats {
	if len(samples) == 0 {
		return LatencyStats{}
	}
	sorted := make([]time.Duration, len(samples))
	copy(sorted, samples)
	slices.Sort(sorted)

	var sum time.Duration
	for _, d := range sorted {
		sum += d
	}
	pct := func(p float64) float64 {
		idx := int(math.Ceil(p*float64(len(sorted)))) - 1
		if idx < 0 {
			idx = 0
		}
		if idx >= len(sorted) {
			idx = len(sorted) - 1
		}
		return float64(sorted[idx].Nanoseconds()) / 1000.0
	}
	return LatencyStats{
		MeanUS: float64(sum.Nanoseconds()) / float64(len(sorted)) / 1000.0,
		P50US:  pct(0.50),
		P95US:  pct(0.95),
		P99US:  pct(0.99),
	}
}
