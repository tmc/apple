//go:build darwin

package main

import (
	"os"
	"strings"
	"testing"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/pdfkit"
)

func TestSynthesizeAndOpenPDF(t *testing.T) {
	tmp, err := os.CreateTemp("", "pdf-vlm-raster-test-*.pdf")
	if err != nil {
		t.Fatalf("CreateTemp: %v", err)
	}
	pdfPath := tmp.Name()
	tmp.Close()
	defer os.Remove(pdfPath)

	specs := defaultPageSpecs()
	if err := synthesizePDF(pdfPath, specs); err != nil {
		t.Fatalf("synthesizePDF: %v", err)
	}

	url := foundation.NewURLFileURLWithPath(pdfPath)
	doc := pdfkit.NewPDFDocumentWithURL(url)
	if doc.ID == 0 {
		t.Fatalf("NewPDFDocumentWithURL returned nil")
	}
	defer releaseObj(doc.ID)

	if got := int(doc.PageCount()); got != len(specs) {
		t.Fatalf("PageCount() = %d, want %d", got, len(specs))
	}

	page0 := doc.PageAtIndex(0)
	if page0 == nil || page0.GetID() == 0 {
		t.Fatalf("PageAtIndex(0) returned nil")
	}
	text := page0.String()
	if !strings.Contains(text, "Q1 Financial Overview") {
		t.Errorf("page 0 extracted text %q does not contain title", text)
	}
}

func TestPDFVLMRasterPipeline(t *testing.T) {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		t.Skip("no Metal device available")
	}

	summary, err := run(runConfig{
		rasterSize:    800,
		cropMargin:    16,
		tensorSize:    384,
		diffThreshold: 0.005,
		sharpness:     0.4,
	})
	if err != nil {
		t.Fatalf("run: %v", err)
	}

	if summary.pageCount != 6 {
		t.Fatalf("pageCount = %d, want 6", summary.pageCount)
	}
	if summary.keyframes != 3 || summary.skipped != 3 {
		t.Fatalf("keyframes=%d skipped=%d, want 3 keyframes and 3 skipped", summary.keyframes, summary.skipped)
	}
	if summary.tensorShape != [3]int{3, 384, 384} {
		t.Fatalf("tensorShape = %v, want [3 384 384]", summary.tensorShape)
	}
	if summary.tensorBytes != 3*384*384*2 {
		t.Fatalf("tensorBytes = %d, want %d", summary.tensorBytes, 3*384*384*2)
	}

	wantChanged := []bool{true, false, true, false, false, true}
	for i, pm := range summary.pages {
		if pm.changed != wantChanged[i] {
			t.Errorf("page %d: changed=%v (diff=%.4f), want %v", pm.pageNum, pm.changed, pm.diffScore, wantChanged[i])
		}
		if !wantChanged[i] && pm.diffScore != 0 {
			t.Errorf("page %d (duplicate): diffScore=%v, want 0", pm.pageNum, pm.diffScore)
		}
		if wantChanged[i] {
			if !pm.checkedParity {
				t.Errorf("page %d: parity was not checked", pm.pageNum)
			}
			if pm.maxAbsErr > 5e-3 {
				t.Errorf("page %d: maxAbsErr=%g, want <= 5e-3", pm.pageNum, pm.maxAbsErr)
			}
			if pm.meanAbsErr > 1e-3 {
				t.Errorf("page %d: meanAbsErr=%g, want <= 1e-3", pm.pageNum, pm.meanAbsErr)
			}
		}
	}

	// Page 6 has only a localized callout badge over Page 3; verify tile-diff detected it.
	p6 := summary.pages[5]
	if !p6.changed || p6.diffScore < 0.005 {
		t.Errorf("page 6 (localized callout): changed=%v diffScore=%.4f, want changed=true diffScore>=0.005",
			p6.changed, p6.diffScore)
	}

	t.Logf("device=%s avg_raster=%.2fms avg_vlm=%.2fms avg_total=%.2fms cpu_ctrl=%.2fms skip_rate=%.1f%% worst_max_err=%.6f",
		summary.deviceName, summary.avgRasterMS, summary.avgVLMMS, summary.avgTotalMS,
		summary.avgCPUCtrlMS, summary.skipRate, summary.worstMaxAbsErr)
}
