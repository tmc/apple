//go:build darwin

package main

import (
	"testing"

	"github.com/tmc/apple/vision"
)

func TestStage1FeaturePrintDedup(t *testing.T) {
	frames, err := BuildSyntheticSequence()
	if err != nil {
		t.Fatalf("BuildSyntheticSequence: %v", err)
	}
	defer func() {
		for _, f := range frames {
			f.Close()
		}
	}()

	pf, err := NewPrefilter(PrefilterConfig{
		FeaturePrintThreshold: 0.15,
		RecognitionLevel:      vision.VNRequestTextRecognitionLevelAccurate,
	})
	if err != nil {
		t.Fatalf("NewPrefilter: %v", err)
	}
	defer pf.Close()

	var jitterSeen, pageChangesSeen int
	for i, f := range frames {
		m, err := pf.ProcessFrame(f)
		if err != nil {
			t.Fatalf("ProcessFrame(%s): %v", f.Name, err)
		}
		t.Logf("[%d] %-32s kind=%-12s route=%-17s fpDist=%.4f s1=%.2fms",
			i, m.Name, m.Kind, m.Route, m.FeatureDistance, ms(m.Stage1Duration))

		if i == 0 {
			if !m.IsFirstKeyframe {
				t.Fatalf("frame 0: expected IsFirstKeyframe=true")
			}
			continue
		}

		if f.Kind == KindJitter {
			jitterSeen++
			if m.FeatureDistance >= 0.15 {
				t.Errorf("jitter frame %s: feature distance = %.4f, want < 0.15", f.Name, m.FeatureDistance)
			}
			if m.Route != RouteDeduped {
				t.Errorf("jitter frame %s: route = %s, want %s", f.Name, m.Route, RouteDeduped)
			}
		} else {
			pageChangesSeen++
			if m.FeatureDistance <= 0.40 {
				t.Errorf("page-change frame %s: feature distance = %.4f, want > 0.40", f.Name, m.FeatureDistance)
			}
			if m.Route == RouteDeduped {
				t.Errorf("page-change frame %s: unexpectedly deduped", f.Name)
			}
		}
	}

	if jitterSeen == 0 || pageChangesSeen == 0 {
		t.Fatalf("expected both jitter (%d) and page-change (%d) frames", jitterSeen, pageChangesSeen)
	}
}

func TestStage2DocumentSegmentationAndOCR(t *testing.T) {
	frames, err := BuildSyntheticSequence()
	if err != nil {
		t.Fatalf("BuildSyntheticSequence: %v", err)
	}
	defer func() {
		for _, f := range frames {
			f.Close()
		}
	}()

	var docsChecked int
	for _, f := range frames {
		if f.Kind != KindTextDocument {
			continue
		}
		docsChecked++

		docDet, docConf, docArea, accText, lines, cov, err := runStage2DocumentAndOCR(f, vision.VNRequestTextRecognitionLevelAccurate)
		if err != nil {
			t.Fatalf("runStage2DocumentAndOCR(%s): %v", f.Name, err)
		}
		accRecall := TokenRecall(f.GroundTruthText(), accText)

		cmp, err := CompareRecognitionLevels(f)
		if err != nil {
			t.Fatalf("CompareRecognitionLevels(%s): %v", f.Name, err)
		}

		t.Logf("%-26s doc=%v(conf=%.2f area=%.2f) lines=%d cov=%.2f | Fast=%.1f%%(%.1fms) Accurate=%.1f%%(%.1fms)",
			f.Name, docDet, docConf, docArea, lines, cov,
			cmp.FastRecall*100, ms(cmp.FastDuration),
			cmp.AccurateRecall*100, ms(cmp.AccurateDuration))

		if !docDet {
			t.Errorf("%s: expected VNDetectDocumentSegmentationRequest to detect document region", f.Name)
		}
		if accRecall < 0.95 {
			t.Errorf("%s: Accurate OCR token recall = %.2f%%, want >= 95%% (got %q)", f.Name, accRecall*100, accText)
		}
		if cmp.FastRecall < 0.90 {
			t.Errorf("%s: Fast OCR token recall = %.2f%%, want >= 90%%", f.Name, cmp.FastRecall*100)
		}
	}
	if docsChecked == 0 {
		t.Fatalf("no text document frames checked")
	}
}

func TestStage3PrefilterEndToEnd(t *testing.T) {
	frames, err := BuildSyntheticSequence()
	if err != nil {
		t.Fatalf("BuildSyntheticSequence: %v", err)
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
		t.Fatalf("NewPrefilter: %v", err)
	}
	defer pf.Close()

	metrics := make([]FrameMetrics, 0, len(frames))
	var vlmFrames, ocrFrames, dedupFrames int
	var textBase, textEmit int

	for _, f := range frames {
		m, err := pf.ProcessFrame(f)
		if err != nil {
			t.Fatalf("ProcessFrame(%s): %v", f.Name, err)
		}
		metrics = append(metrics, m)

		switch m.Route {
		case RouteDeduped:
			dedupFrames++
		case RouteOCROnly:
			ocrFrames++
		case RouteVLMRGB:
			vlmFrames++
			if m.VLMTensorBytes != 3*384*384*2 {
				t.Errorf("%s: VLMTensorBytes = %d, want %d", f.Name, m.VLMTensorBytes, 3*384*384*2)
			}
		}

		if f.Kind == KindTextDocument || f.Kind == KindJitter {
			textBase += m.BaselineImageTokens
			textEmit += m.EmittedImageTokens
		}
		if f.Kind == KindMixedVisual && m.Route != RouteVLMRGB {
			t.Errorf("%s: mixed visual frame routed to %s, want %s", f.Name, m.Route, RouteVLMRGB)
		}
	}

	baseTok, emitTok, reduction := SummarizeTokenReduction(metrics)
	textReduction := float64(textBase-textEmit) / float64(textBase)

	t.Logf("routes: dedup=%d ocr=%d vlm=%d | overall reduction=%.1f%% (%d->%d) | text-heavy reduction=%.1f%% (%d->%d)",
		dedupFrames, ocrFrames, vlmFrames, reduction*100, baseTok, emitTok, textReduction*100, textBase, textEmit)

	if dedupFrames == 0 || ocrFrames == 0 || vlmFrames == 0 {
		t.Fatalf("expected all 3 routes exercised, got dedup=%d ocr=%d vlm=%d", dedupFrames, ocrFrames, vlmFrames)
	}
	if reduction < 0.70 {
		t.Errorf("overall VLM image-token reduction = %.1f%%, want >= 70%%", reduction*100)
	}
	if textReduction < 0.70 {
		t.Errorf("text-heavy VLM image-token reduction = %.1f%%, want >= 70%%", textReduction*100)
	}
}
