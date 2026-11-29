//go:build darwin

// Command vlm-ocr-prefilter demonstrates a self-contained zero-cgo 3-stage ANE
// VLM prefilter on macOS using purego Vision, CoreGraphics, CoreText,
// IOSurface, Metal, and x/screentensor with zero TCC prompts.
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/tmc/apple/vision"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "vlm-ocr-prefilter: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	frames, err := BuildSyntheticSequence()
	if err != nil {
		return fmt.Errorf("build synthetic frames: %w", err)
	}
	defer func() {
		for _, f := range frames {
			f.Close()
		}
	}()

	pf, err := NewPrefilter(PrefilterConfig{
		FeaturePrintThreshold:   0.15,
		RecognitionLevel:        vision.VNRequestTextRecognitionLevelAccurate,
		MinTextTokensForOCROnly: 25,
		TensorWidth:             384,
		TensorHeight:            384,
		PatchSize:               14,
	})
	if err != nil {
		return err
	}
	defer pf.Close()

	fmt.Printf("3-Stage ANE VLM Prefilter (%d synthetic %dx%d IOSurface frames, %d ViT-14 image tokens/frame)\n\n",
		len(frames), defaultFrameWidth, defaultFrameHeight, pf.ImageTokensPerFrame())

	fmt.Printf("%-34s %-12s %-17s %6s %4s %6s %7s %7s %7s %7s %6s\n",
		"FRAME", "KIND", "ROUTE", "FPDIST", "DOC", "RECALL", "S1(ms)", "S2(ms)", "S3(ms)", "TOT(ms)", "IMGTOK")

	metrics := make([]FrameMetrics, 0, len(frames))
	var sumS1, sumS2, sumS3, sumTot time.Duration
	var s2Count, s3Count int
	var textHeavyBase, textHeavyEmit int

	for _, f := range frames {
		m, err := pf.ProcessFrame(f)
		if err != nil {
			return err
		}
		metrics = append(metrics, m)

		sumS1 += m.Stage1Duration
		sumTot += m.TotalDuration
		if m.Stage2Duration > 0 {
			sumS2 += m.Stage2Duration
			s2Count++
		}
		if m.Stage3Duration > 0 {
			sumS3 += m.Stage3Duration
			s3Count++
		}
		if m.Kind == KindTextDocument || m.Kind == KindJitter {
			textHeavyBase += m.BaselineImageTokens
			textHeavyEmit += m.EmittedImageTokens
		}

		docStr := "-"
		if m.Stage2Duration > 0 {
			if m.DocDetected {
				docStr = fmt.Sprintf("%.2f", m.DocConfidence)
			} else {
				docStr = "no"
			}
		}
		recallStr := "-"
		if m.Stage2Duration > 0 {
			recallStr = fmt.Sprintf("%5.1f%%", m.TokenRecall*100)
		}

		fmt.Printf("%-34s %-12s %-17s %6.3f %4s %6s %7.2f %7.2f %7.2f %7.2f %6d\n",
			m.Name,
			m.Kind,
			m.Route,
			m.FeatureDistance,
			docStr,
			recallStr,
			ms(m.Stage1Duration),
			ms(m.Stage2Duration),
			ms(m.Stage3Duration),
			ms(m.TotalDuration),
			m.EmittedImageTokens,
		)
	}

	baseTok, emitTok, reduction := SummarizeTokenReduction(metrics)
	textReduction := 0.0
	if textHeavyBase > 0 {
		textReduction = float64(textHeavyBase-textHeavyEmit) / float64(textHeavyBase)
	}

	fmt.Printf("\nVLM Image-Token Reduction:\n")
	fmt.Printf("  Overall stream:   %d -> %d image tokens (%.1f%% reduction)\n", baseTok, emitTok, reduction*100)
	fmt.Printf("  Text-heavy/jitter: %d -> %d image tokens (%.1f%% reduction)\n", textHeavyBase, textHeavyEmit, textReduction*100)

	fmt.Printf("\nLatency Breakdown (mean ms/frame):\n")
	fmt.Printf("  Stage 1 (FeaturePrint, n=%d): %.2f ms\n", len(metrics), ms(sumS1)/float64(len(metrics)))
	if s2Count > 0 {
		fmt.Printf("  Stage 2 (DocSeg+OCR,   n=%d): %.2f ms\n", s2Count, ms(sumS2)/float64(s2Count))
	}
	if s3Count > 0 {
		fmt.Printf("  Stage 3 (Metal NCHW,   n=%d): %.2f ms\n", s3Count, ms(sumS3)/float64(s3Count))
	}
	fmt.Printf("  End-to-end average    (n=%d): %.2f ms/frame\n", len(metrics), ms(sumTot)/float64(len(metrics)))

	fmt.Printf("\nStage 2 OCR Comparison (Fast vs. Accurate on text-heavy pages):\n")
	for _, f := range frames {
		if f.Kind != KindTextDocument {
			continue
		}
		cmp, err := CompareRecognitionLevels(f)
		if err != nil {
			return err
		}
		fmt.Printf("  %-26s Fast: %5.1f%% recall (%.2f ms, %d tok) | Accurate: %5.1f%% recall (%.2f ms, %d tok)\n",
			cmp.FrameName,
			cmp.FastRecall*100, ms(cmp.FastDuration), cmp.FastTokens,
			cmp.AccurateRecall*100, ms(cmp.AccurateDuration), cmp.AccurateTokens,
		)
	}
	return nil
}

func ms(d time.Duration) float64 {
	return float64(d) / float64(time.Millisecond)
}
