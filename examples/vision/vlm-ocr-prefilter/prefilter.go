//go:build darwin

package main

import (
	"fmt"
	"math"
	"strings"
	"time"
	"unicode"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/vision"
	"github.com/tmc/apple/x/screentensor"
)

// Route describes which stage terminated processing for a frame.
type Route string

const (
	RouteDeduped  Route = "stage1-dedup"
	RouteOCROnly  Route = "stage2-ocr-only"
	RouteVLMRGB   Route = "stage3-vlm-tensor"
)

// PrefilterConfig configures the 3-stage ANE VLM prefilter.
type PrefilterConfig struct {
	// FeaturePrintThreshold is the Stage 1 VNFeaturePrintObservation distance
	// below which a frame is treated as a duplicate/jitter frame.
	// Defaults to 0.15.
	FeaturePrintThreshold float32

	// RecognitionLevel selects Fast or Accurate OCR in Stage 2.
	// Defaults to VNRequestTextRecognitionLevelAccurate.
	RecognitionLevel vision.VNRequestTextRecognitionLevel

	// MinTextTokensForOCROnly is the minimum recognized token count required
	// (alongside document/text coverage) to route a frame as text-only and
	// skip Stage 3 VLM visual patch encoding. Defaults to 25.
	MinTextTokensForOCROnly int

	// TensorWidth and TensorHeight configure the Stage 3 screentensor output
	// NCHW dimensions (default 384x384).
	TensorWidth  int
	TensorHeight int

	// PatchSize is the ViT patch stride used to estimate VLM image tokens
	// (default 14 -> 27x27 = 729 tokens for 384x384).
	PatchSize int
}

// FrameMetrics captures per-stage outputs, timings, and token accounting for
// a single processed frame.
type FrameMetrics struct {
	Name  string
	Kind  FrameKind
	Route Route

	// Stage 1: Feature print dedup.
	FeatureDistance float32
	IsFirstKeyframe bool
	Stage1Duration  time.Duration

	// Stage 2: Document segmentation + OCR.
	DocDetected    bool
	DocConfidence  float32
	DocArea        float64
	OCRText        string
	OCRLines       int
	OCRTokens      int
	TextCoverage   float64
	TokenRecall    float64
	Stage2Duration time.Duration

	// Stage 3: Metal zero-copy VLM tensor preprocessing.
	VLMChanged      bool
	VLMTensorBytes  int
	Stage3Duration  time.Duration
	Stage3GPU       time.Duration

	// Token accounting.
	BaselineImageTokens int
	EmittedImageTokens  int
	TotalDuration       time.Duration
}

// OCRComparison holds a side-by-side Fast vs. Accurate OCR evaluation.
type OCRComparison struct {
	FrameName       string
	FastRecall      float64
	FastDuration    time.Duration
	FastTokens      int
	AccurateRecall  float64
	AccurateDuration time.Duration
	AccurateTokens  int
}

// Prefilter executes the 3-stage zero-cgo ANE + Metal VLM prefilter.
type Prefilter struct {
	cfg      PrefilterConfig
	tensor   *screentensor.Pipeline
	lastFP   vision.VNFeaturePrintObservation
	hasLast  bool
}

// NewPrefilter initializes the 3-stage prefilter and its Stage 3 Metal pipeline.
func NewPrefilter(cfg PrefilterConfig) (*Prefilter, error) {
	if cfg.FeaturePrintThreshold <= 0 {
		cfg.FeaturePrintThreshold = 0.15
	}
	if cfg.MinTextTokensForOCROnly <= 0 {
		cfg.MinTextTokensForOCROnly = 25
	}
	if cfg.TensorWidth <= 0 {
		cfg.TensorWidth = 384
	}
	if cfg.TensorHeight <= 0 {
		cfg.TensorHeight = 384
	}
	if cfg.PatchSize <= 0 {
		cfg.PatchSize = 14
	}

	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		return nil, fmt.Errorf("prefilter: no Metal device available")
	}

	// Stage 1 already gates duplicates via Vision feature print, so Stage 3
	// always encodes routed visual frames into FP16 NCHW tensors.
	pipe, err := screentensor.NewPipeline(dev, screentensor.Config{
		Width:         cfg.TensorWidth,
		Height:        cfg.TensorHeight,
		DType:         screentensor.FP16,
		DiffThreshold: 0,
	})
	if err != nil {
		return nil, fmt.Errorf("prefilter: init screentensor: %w", err)
	}

	return &Prefilter{
		cfg:    cfg,
		tensor: pipe,
	}, nil
}

// Close releases retained Vision observations and Metal resources.
func (p *Prefilter) Close() error {
	if p == nil {
		return nil
	}
	if p.hasLast && p.lastFP.ID != 0 {
		objectivec.ObjectFromID(p.lastFP.ID).Release()
		p.lastFP = vision.VNFeaturePrintObservation{}
		p.hasLast = false
	}
	if p.tensor != nil {
		err := p.tensor.Close()
		p.tensor = nil
		return err
	}
	return nil
}

// ImageTokensPerFrame returns the ViT patch token count for a single full frame.
func (p *Prefilter) ImageTokensPerFrame() int {
	gw := p.cfg.TensorWidth / p.cfg.PatchSize
	gh := p.cfg.TensorHeight / p.cfg.PatchSize
	if gw < 1 {
		gw = 1
	}
	if gh < 1 {
		gh = 1
	}
	return gw * gh
}

// ProcessFrame runs Stage 1 -> Stage 2 -> Stage 3 on a single synthetic frame.
func (p *Prefilter) ProcessFrame(frame *SyntheticFrame) (FrameMetrics, error) {
	tTotal := time.Now()
	baseTokens := p.ImageTokensPerFrame()
	m := FrameMetrics{
		Name:                frame.Name,
		Kind:                frame.Kind,
		BaselineImageTokens: baseTokens,
	}

	// Stage 1: ANE image feature print dedup.
	t1 := time.Now()
	fp, err := computeFeaturePrint(frame)
	if err != nil {
		return m, fmt.Errorf("stage 1 (%s): %w", frame.Name, err)
	}

	var dist float32
	if !p.hasLast {
		m.IsFirstKeyframe = true
		dist = 1.0
	} else {
		dist, err = fp.ComputeDistanceToFeaturePrintObservationError(p.lastFP)
		if err != nil {
			objectivec.ObjectFromID(fp.ID).Release()
			return m, fmt.Errorf("stage 1 distance (%s): %w", frame.Name, err)
		}
	}
	m.FeatureDistance = dist
	m.Stage1Duration = time.Since(t1)

	if p.hasLast && dist < p.cfg.FeaturePrintThreshold {
		objectivec.ObjectFromID(fp.ID).Release()
		m.Route = RouteDeduped
		m.EmittedImageTokens = 0
		m.TotalDuration = time.Since(tTotal)
		return m, nil
	}

	// Update reference keyframe feature print.
	if p.hasLast && p.lastFP.ID != 0 {
		objectivec.ObjectFromID(p.lastFP.ID).Release()
	}
	p.lastFP = fp
	p.hasLast = true

	// Stage 2: Document segmentation + OCR.
	t2 := time.Now()
	docDet, docConf, docArea, ocrText, ocrLines, textCov, err := runStage2DocumentAndOCR(frame, p.cfg.RecognitionLevel)
	if err != nil {
		return m, fmt.Errorf("stage 2 (%s): %w", frame.Name, err)
	}
	m.Stage2Duration = time.Since(t2)
	m.DocDetected = docDet
	m.DocConfidence = docConf
	m.DocArea = docArea
	m.OCRText = ocrText
	m.OCRLines = ocrLines
	m.OCRTokens = len(tokenize(ocrText))
	m.TextCoverage = textCov
	if len(frame.GroundTruth) > 0 {
		m.TokenRecall = TokenRecall(frame.GroundTruthText(), ocrText)
	}

	// Route text-heavy document pages directly to OCR-only (0 VLM image tokens).
	// Mixed visual/diagram pages with sparse text fall through to Stage 3.
	if m.OCRTokens >= p.cfg.MinTextTokensForOCROnly && (docDet || m.TextCoverage >= 0.08) {
		m.Route = RouteOCROnly
		m.EmittedImageTokens = 0
		m.TotalDuration = time.Since(tTotal)
		return m, nil
	}

	// Stage 3: Zero-copy IOSurface -> Metal NCHW VLM tensor preprocessing.
	t3 := time.Now()
	res, err := p.tensor.ProcessSurface(frame.Surface)
	if err != nil {
		return m, fmt.Errorf("stage 3 (%s): %w", frame.Name, err)
	}
	m.Stage3Duration = time.Since(t3)
	m.Stage3GPU = res.GPUDuration
	m.VLMChanged = res.Changed
	if res.Buffer != nil && res.Buffer.GetID() != 0 {
		m.VLMTensorBytes = p.tensor.TensorBytes()
	}
	m.Route = RouteVLMRGB
	m.EmittedImageTokens = baseTokens
	m.TotalDuration = time.Since(tTotal)
	return m, nil
}

// CompareRecognitionLevels benchmarks Fast vs. Accurate OCR on a frame.
func CompareRecognitionLevels(frame *SyntheticFrame) (OCRComparison, error) {
	cmp := OCRComparison{FrameName: frame.Name}

	tFast := time.Now()
	fastText, _, _, err := runOCR(frame, vision.VNRequestTextRecognitionLevelFast)
	if err != nil {
		return cmp, fmt.Errorf("fast OCR: %w", err)
	}
	cmp.FastDuration = time.Since(tFast)
	cmp.FastTokens = len(tokenize(fastText))
	cmp.FastRecall = TokenRecall(frame.GroundTruthText(), fastText)

	tAcc := time.Now()
	accText, _, _, err := runOCR(frame, vision.VNRequestTextRecognitionLevelAccurate)
	if err != nil {
		return cmp, fmt.Errorf("accurate OCR: %w", err)
	}
	cmp.AccurateDuration = time.Since(tAcc)
	cmp.AccurateTokens = len(tokenize(accText))
	cmp.AccurateRecall = TokenRecall(frame.GroundTruthText(), accText)

	return cmp, nil
}

// computeFeaturePrint returns a retained VNFeaturePrintObservation for frame.
func computeFeaturePrint(frame *SyntheticFrame) (vision.VNFeaturePrintObservation, error) {
	handler := vision.NewImageRequestHandlerWithCGImageOptions(frame.Image, nil)
	if handler.ID == 0 {
		return vision.VNFeaturePrintObservation{}, fmt.Errorf("NewImageRequestHandlerWithCGImageOptions returned 0")
	}
	defer objectivec.ObjectFromID(handler.ID).Release()

	req := vision.NewVNGenerateImageFeaturePrintRequest()
	if req.ID == 0 {
		return vision.VNFeaturePrintObservation{}, fmt.Errorf("NewVNGenerateImageFeaturePrintRequest returned 0")
	}
	defer objectivec.ObjectFromID(req.ID).Release()

	ok, err := handler.PerformRequestsError([]vision.VNRequest{req.VNImageBasedRequest.VNRequest})
	if err != nil {
		return vision.VNFeaturePrintObservation{}, err
	}
	if !ok {
		return vision.VNFeaturePrintObservation{}, fmt.Errorf("feature print request returned false")
	}

	results := req.Results()
	if len(results) == 0 {
		return vision.VNFeaturePrintObservation{}, fmt.Errorf("feature print request returned 0 observations")
	}
	obs := vision.VNFeaturePrintObservationFromID(results[0].ID)
	// Retain so the observation survives after req/handler are released.
	objectivec.ObjectFromID(obs.ID).Retain()
	return obs, nil
}

func runStage2DocumentAndOCR(
	frame *SyntheticFrame,
	level vision.VNRequestTextRecognitionLevel,
) (docDetected bool, docConf float32, docArea float64, text string, lines int, textCoverage float64, err error) {
	handler := vision.NewImageRequestHandlerWithCGImageOptions(frame.Image, nil)
	if handler.ID == 0 {
		return false, 0, 0, "", 0, 0, fmt.Errorf("NewImageRequestHandlerWithCGImageOptions returned 0")
	}
	defer objectivec.ObjectFromID(handler.ID).Release()

	docReq := vision.NewVNDetectDocumentSegmentationRequest()
	if docReq.ID == 0 {
		return false, 0, 0, "", 0, 0, fmt.Errorf("NewVNDetectDocumentSegmentationRequest returned 0")
	}
	defer objectivec.ObjectFromID(docReq.ID).Release()

	ocrReq := vision.NewVNRecognizeTextRequest()
	if ocrReq.ID == 0 {
		return false, 0, 0, "", 0, 0, fmt.Errorf("NewVNRecognizeTextRequest returned 0")
	}
	defer objectivec.ObjectFromID(ocrReq.ID).Release()

	ocrReq.SetRecognitionLevel(level)
	ocrReq.SetUsesLanguageCorrection(true)

	reqs := []vision.VNRequest{
		docReq.VNImageBasedRequest.VNRequest,
		ocrReq.VNImageBasedRequest.VNRequest,
	}
	ok, perr := handler.PerformRequestsError(reqs)
	if perr != nil {
		return false, 0, 0, "", 0, 0, perr
	}
	if !ok {
		return false, 0, 0, "", 0, 0, fmt.Errorf("stage 2 requests returned false")
	}

	for _, obs := range docReq.Results() {
		rectObs := vision.VNRectangleObservationFromID(obs.ID)
		bb := rectObs.BoundingBox()
		area := bb.Size.Width * bb.Size.Height
		if area > docArea {
			docArea = area
			docConf = float32(rectObs.Confidence())
			docDetected = true
		}
	}

	var sb strings.Builder
	for _, obs := range ocrReq.Results() {
		textObs := vision.VNRecognizedTextObservationFromID(obs.ID)
		bb := textObs.BoundingBox()
		textCoverage += bb.Size.Width * bb.Size.Height
		cands := textObs.TopCandidates(1)
		if len(cands) == 0 {
			continue
		}
		s := strings.TrimSpace(cands[0].String())
		if s == "" {
			continue
		}
		if sb.Len() > 0 {
			sb.WriteByte(' ')
		}
		sb.WriteString(s)
		lines++
	}

	return docDetected, docConf, docArea, sb.String(), lines, math.Min(textCoverage, 1.0), nil
}

func runOCR(frame *SyntheticFrame, level vision.VNRequestTextRecognitionLevel) (text string, lines int, textCoverage float64, err error) {
	handler := vision.NewImageRequestHandlerWithCGImageOptions(frame.Image, nil)
	if handler.ID == 0 {
		return "", 0, 0, fmt.Errorf("NewImageRequestHandlerWithCGImageOptions returned 0")
	}
	defer objectivec.ObjectFromID(handler.ID).Release()

	ocrReq := vision.NewVNRecognizeTextRequest()
	if ocrReq.ID == 0 {
		return "", 0, 0, fmt.Errorf("NewVNRecognizeTextRequest returned 0")
	}
	defer objectivec.ObjectFromID(ocrReq.ID).Release()

	ocrReq.SetRecognitionLevel(level)
	ocrReq.SetUsesLanguageCorrection(true)

	ok, perr := handler.PerformRequestsError([]vision.VNRequest{ocrReq.VNImageBasedRequest.VNRequest})
	if perr != nil {
		return "", 0, 0, perr
	}
	if !ok {
		return "", 0, 0, fmt.Errorf("OCR request returned false")
	}

	var sb strings.Builder
	for _, obs := range ocrReq.Results() {
		textObs := vision.VNRecognizedTextObservationFromID(obs.ID)
		bb := textObs.BoundingBox()
		textCoverage += bb.Size.Width * bb.Size.Height
		cands := textObs.TopCandidates(1)
		if len(cands) == 0 {
			continue
		}
		s := strings.TrimSpace(cands[0].String())
		if s == "" {
			continue
		}
		if sb.Len() > 0 {
			sb.WriteByte(' ')
		}
		sb.WriteString(s)
		lines++
	}
	return sb.String(), lines, math.Min(textCoverage, 1.0), nil
}

// TokenRecall computes exact multiset token recall of recognized text against
// ground-truth text (case-insensitive, alphanumeric tokens).
func TokenRecall(groundTruth, recognized string) float64 {
	gtTokens := tokenize(groundTruth)
	if len(gtTokens) == 0 {
		return 1.0
	}
	gotCounts := make(map[string]int, len(gtTokens))
	for _, tok := range tokenize(recognized) {
		gotCounts[tok]++
	}
	matched := 0
	for _, tok := range gtTokens {
		if gotCounts[tok] > 0 {
			gotCounts[tok]--
			matched++
		}
	}
	return float64(matched) / float64(len(gtTokens))
}

func tokenize(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

// SummarizeTokenReduction returns baseline image tokens, emitted image tokens,
// and reduction fraction in [0, 1].
func SummarizeTokenReduction(metrics []FrameMetrics) (baseline, emitted int, reduction float64) {
	for _, m := range metrics {
		baseline += m.BaselineImageTokens
		emitted += m.EmittedImageTokens
	}
	if baseline == 0 {
		return 0, 0, 0
	}
	return baseline, emitted, float64(baseline-emitted) / float64(baseline)
}

var _ objc.ID // keep objc import explicit if needed
