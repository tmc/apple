//go:build darwin

package main

import (
	"fmt"
	"strings"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/coretext"
	"github.com/tmc/apple/iosurface"
)

// FrameKind classifies a synthetic test frame for ground-truth evaluation.
type FrameKind string

const (
	KindTextDocument FrameKind = "text-doc"
	KindJitter       FrameKind = "jitter"
	KindMixedVisual  FrameKind = "mixed-visual"
)

// SyntheticFrame is an in-memory IOSurface-backed frame with a CGImage snapshot
// and ground-truth metadata for recall and routing verification.
type SyntheticFrame struct {
	Name        string
	Kind        FrameKind
	Width       int
	Height      int
	Surface     iosurface.IOSurfaceRef
	Image       coregraphics.CGImageRef
	GroundTruth []string // Expected text lines rendered onto the frame.
}

// Close releases the underlying CGImage and IOSurface.
func (f *SyntheticFrame) Close() {
	if f == nil {
		return
	}
	if f.Image != 0 {
		coregraphics.CGImageRelease(f.Image)
		f.Image = 0
	}
	if f.Surface != 0 {
		cfRelease(uintptr(f.Surface))
		f.Surface = 0
	}
}

// GroundTruthText returns the joined ground-truth lines.
func (f *SyntheticFrame) GroundTruthText() string {
	return strings.Join(f.GroundTruth, " ")
}

type rgb struct {
	r, g, b float64
}

type textDocSpec struct {
	name        string
	kind        FrameKind
	surround    rgb
	pageBg      rgb
	headerBg    rgb
	headerText  rgb
	bodyText    rgb
	title       string
	lines       []string
	cursorX     float64 // >0 draws a small blinking cursor bar for jitter simulation
	cursorY     float64
	statusBadge string
}

type mixedVisualSpec struct {
	name    string
	bg      rgb
	caption string
	subline string
	palette []rgb
	seed    int
}

const (
	defaultFrameWidth  = 1280
	defaultFrameHeight = 800
)

// BuildSyntheticSequence creates a deterministic stream of IOSurface-backed
// frames covering:
//   - text-heavy document pages (distinct layouts/palettes for page-change tests)
//   - identical and minor-jitter frames (blinking cursor / subtle status dot)
//   - mixed image+text dashboard frames with prominent non-text visual panels
func BuildSyntheticSequence() ([]*SyntheticFrame, error) {
	pageA := textDocSpec{
		name:       "doc-architecture-p1",
		kind:       KindTextDocument,
		surround:   rgb{0.14, 0.16, 0.20},
		pageBg:     rgb{0.98, 0.98, 0.96},
		headerBg:   rgb{0.12, 0.28, 0.48},
		headerText: rgb{1.0, 1.0, 1.0},
		bodyText:   rgb{0.08, 0.08, 0.10},
		title:      "Apple Neural Engine VLM Prefilter Architecture",
		lines: []string{
			"Stage one computes a compact image feature print on the Neural Engine.",
			"Frames with feature distance below zero point fifteen are deduplicated.",
			"Stage two runs document segmentation and optical character recognition.",
			"Text heavy pages bypass visual patch encoding and emit structured text.",
			"Stage three maps changed visual frames directly into Metal tensors.",
			"Zero copy IOSurface backing eliminates host memory copies per frame.",
			"Benchmark results confirm seventy percent image token reduction.",
		},
	}

	pageAIdentical := pageA
	pageAIdentical.name = "doc-architecture-p1-repeat"
	pageAIdentical.kind = KindJitter

	pageAJitter1 := pageA
	pageAJitter1.name = "doc-architecture-p1-cursor-blink"
	pageAJitter1.kind = KindJitter
	pageAJitter1.cursorX = 960
	pageAJitter1.cursorY = 232

	pageAJitter2 := pageA
	pageAJitter2.name = "doc-architecture-p1-status-dot"
	pageAJitter2.kind = KindJitter
	pageAJitter2.cursorX = 964
	pageAJitter2.cursorY = 232

	// Page B uses a distinct dark-mode terminal/code-review palette and layout
	// so Vision's feature print clearly separates it as a page change (>0.4).
	pageB := textDocSpec{
		name:       "doc-release-notes-p2",
		kind:       KindTextDocument,
		surround:   rgb{0.88, 0.86, 0.82},
		pageBg:     rgb{0.10, 0.12, 0.16},
		headerBg:   rgb{0.76, 0.30, 0.12},
		headerText: rgb{1.0, 1.0, 1.0},
		bodyText:   rgb{0.94, 0.95, 0.97},
		title:      "Release Notes Zero CGO Metal Vision Pipeline",
		lines: []string{
			"Pure Go bindings call Vision and Metal without any C compiler.",
			"Feature print distance separates minor cursor jitter from page turns.",
			"Document segmentation locates rectangular text blocks in real time.",
			"Accurate recognition achieves ninety five percent exact token recall.",
			"Fast recognition lowers latency for interactive terminal streams.",
			"Shared Metal buffers expose planar floating point tensors directly.",
			"No screen recording permission prompt is required for surface input.",
		},
	}

	pageBJitter := pageB
	pageBJitter.name = "doc-release-notes-p2-cursor"
	pageBJitter.kind = KindJitter
	pageBJitter.cursorX = 940
	pageBJitter.cursorY = 232

	// Mixed visual frames: prominent non-text graphics (multi-color charts,
	// heatmap tiles, geometric diagrams) with only a brief caption.
	mixed1 := mixedVisualSpec{
		name:    "mixed-telemetry-heatmap",
		bg:      rgb{0.07, 0.09, 0.14},
		caption: "GPU Telemetry Heatmap",
		subline: "Cluster A Frame 01",
		palette: []rgb{
			{0.95, 0.28, 0.22},
			{0.98, 0.68, 0.15},
			{0.20, 0.78, 0.55},
			{0.18, 0.52, 0.94},
			{0.68, 0.32, 0.88},
		},
		seed: 1,
	}

	mixed2 := mixedVisualSpec{
		name:    "mixed-architecture-diagram",
		bg:      rgb{0.94, 0.92, 0.88},
		caption: "Pipeline Topology View",
		subline: "Cluster B Frame 02",
		palette: []rgb{
			{0.10, 0.45, 0.75},
			{0.85, 0.35, 0.18},
			{0.15, 0.65, 0.40},
			{0.55, 0.25, 0.70},
			{0.90, 0.72, 0.12},
		},
		seed: 2,
	}

	// Second set of text-heavy + jitter frames so the 10-frame stream has
	// 8 non-visual frames (4 text-doc + 4 jitter) and 2 mixed visual frames.
	pageC := textDocSpec{
		name:       "doc-metrics-summary-p3",
		kind:       KindTextDocument,
		surround:   rgb{0.08, 0.22, 0.18},
		pageBg:     rgb{0.97, 0.99, 0.97},
		headerBg:   rgb{0.12, 0.44, 0.32},
		headerText: rgb{1.0, 1.0, 1.0},
		bodyText:   rgb{0.07, 0.12, 0.09},
		title:      "Latency Budget And Token Reduction Report",
		lines: []string{
			"Deduplication drops repeated frames before running text recognition.",
			"Optical character recognition converts dense pages into compact text.",
			"Visual token routing activates only when graphic panels dominate.",
			"Metal compute kernels resize and normalize surfaces in microseconds.",
			"End to end throughput stays well above interactive desktop frame rates.",
			"All measurements run locally on Apple silicon with zero network calls.",
			"Synthetic surface rendering keeps tests deterministic and repeatable.",
		},
	}

	pageCJitter := pageC
	pageCJitter.name = "doc-metrics-summary-p3-repeat"
	pageCJitter.kind = KindJitter

	specs := []any{
		pageA,
		pageAIdentical,
		pageAJitter1,
		pageAJitter2,
		pageB,
		pageBJitter,
		mixed1,
		pageC,
		pageCJitter,
		mixed2,
	}

	frames := make([]*SyntheticFrame, 0, len(specs))
	for _, s := range specs {
		var (
			f   *SyntheticFrame
			err error
		)
		switch spec := s.(type) {
		case textDocSpec:
			f, err = renderTextDocFrame(defaultFrameWidth, defaultFrameHeight, spec)
		case mixedVisualSpec:
			f, err = renderMixedVisualFrame(defaultFrameWidth, defaultFrameHeight, spec)
		}
		if err != nil {
			for _, prev := range frames {
				prev.Close()
			}
			return nil, err
		}
		frames = append(frames, f)
	}
	return frames, nil
}

func createBGRASurface(w, h int) (iosurface.IOSurfaceRef, error) {
	bpr := (w*4 + 15) &^ 15
	allocSize := bpr * h
	const bgraFourCC = 0x42475241 // 'BGRA'

	keys := [6]unsafe.Pointer{
		cfStrPtr("IOSurfaceWidth"),
		cfStrPtr("IOSurfaceHeight"),
		cfStrPtr("IOSurfaceBytesPerElement"),
		cfStrPtr("IOSurfaceBytesPerRow"),
		cfStrPtr("IOSurfaceAllocSize"),
		cfStrPtr("IOSurfacePixelFormat"),
	}
	vals := [6]unsafe.Pointer{
		cfInt32Ptr(int32(w)),
		cfInt32Ptr(int32(h)),
		cfInt32Ptr(4),
		cfInt32Ptr(int32(bpr)),
		cfInt32Ptr(int32(allocSize)),
		cfInt32Ptr(int32(bgraFourCC)),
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
		return 0, fmt.Errorf("IOSurfaceCreate(%dx%d) returned 0", w, h)
	}
	return surf, nil
}

func renderTextDocFrame(w, h int, spec textDocSpec) (*SyntheticFrame, error) {
	surf, err := createBGRASurface(w, h)
	if err != nil {
		return nil, err
	}

	img, err := drawToSurface(surf, w, h, func(ctx coregraphics.CGContextRef) error {
		// Outer desktop surround so VNDetectDocumentSegmentationRequest sees a
		// crisp rectangular page boundary.
		fillRect(ctx, 0, 0, float64(w), float64(h), spec.surround)

		// Page rectangle with margin.
		const marginX, marginY = 72.0, 56.0
		pageW := float64(w) - 2*marginX
		pageH := float64(h) - 2*marginY
		fillRect(ctx, marginX, marginY, pageW, pageH, spec.pageBg)

		// Header banner near the top of the page (CoreGraphics origin is bottom-left).
		headerH := 92.0
		headerY := marginY + pageH - headerH
		fillRect(ctx, marginX, headerY, pageW, headerH, spec.headerBg)

		// Subtle border around page.
		coregraphics.CGContextSetRGBStrokeColor(ctx, 0.45, 0.48, 0.54, 1.0)
		coregraphics.CGContextStrokeRectWithWidth(ctx, corefoundation.CGRect{
			Origin: corefoundation.CGPoint{X: marginX, Y: marginY},
			Size:   corefoundation.CGSize{Width: pageW, Height: pageH},
		}, 2.0)

		// Draw title in header.
		if err := drawCoreTextLine(ctx, spec.title, "Helvetica-Bold", 32, marginX+32, headerY+32, spec.headerText); err != nil {
			return err
		}

		// Draw body lines top-to-bottom.
		y := headerY - 64.0
		for _, line := range spec.lines {
			if err := drawCoreTextLine(ctx, line, "Helvetica", 25, marginX+36, y, spec.bodyText); err != nil {
				return err
			}
			y -= 68.0
		}

		// Optional tiny cursor bar to simulate minor frame jitter.
		if spec.cursorX > 0 {
			fillRect(ctx, spec.cursorX, spec.cursorY, 3, 24, spec.headerBg)
		}
		return nil
	})
	if err != nil {
		cfRelease(uintptr(surf))
		return nil, err
	}

	gt := make([]string, 0, 1+len(spec.lines))
	gt = append(gt, spec.title)
	gt = append(gt, spec.lines...)

	return &SyntheticFrame{
		Name:        spec.name,
		Kind:        spec.kind,
		Width:       w,
		Height:      h,
		Surface:     surf,
		Image:       img,
		GroundTruth: gt,
	}, nil
}

func renderMixedVisualFrame(w, h int, spec mixedVisualSpec) (*SyntheticFrame, error) {
	surf, err := createBGRASurface(w, h)
	if err != nil {
		return nil, err
	}

	img, err := drawToSurface(surf, w, h, func(ctx coregraphics.CGContextRef) error {
		fillRect(ctx, 0, 0, float64(w), float64(h), spec.bg)

		// Draw a large visual dashboard/heatmap + bar chart occupying ~75% of the frame.
		if spec.seed%2 == 1 {
			// Colorful 8x5 heatmap grid on the left + tall bar chart on the right.
			cols, rows := 8, 5
			tileW, tileH := 82.0, 92.0
			startX, startY := 64.0, 180.0
			for r := 0; r < rows; r++ {
				for c := 0; c < cols; c++ {
					col := spec.palette[(r*3+c*2+spec.seed)%len(spec.palette)]
					fillRect(ctx, startX+float64(c)*(tileW+8), startY+float64(r)*(tileH+8), tileW, tileH, col)
				}
			}
			// Right-side vertical bars.
			barHeights := []float64{180, 320, 440, 260, 480, 370}
			for i, bh := range barHeights {
				col := spec.palette[i%len(spec.palette)]
				fillRect(ctx, 820+float64(i)*64, 180, 46, bh, col)
			}
		} else {
			// Large geometric architecture blocks + diagonal bands.
			for i := 0; i < 6; i++ {
				col := spec.palette[i%len(spec.palette)]
				x := 80.0 + float64(i%3)*380.0
				y := 180.0 + float64(i/3)*260.0
				fillRect(ctx, x, y, 320, 200, col)
				// Inner nested contrast panel.
				inner := spec.palette[(i+2)%len(spec.palette)]
				fillRect(ctx, x+36, y+36, 248, 128, inner)
				coregraphics.CGContextSetRGBStrokeColor(ctx, 1, 1, 1, 0.9)
				coregraphics.CGContextStrokeRectWithWidth(ctx, corefoundation.CGRect{
					Origin: corefoundation.CGPoint{X: x + 12, Y: y + 12},
					Size:   corefoundation.CGSize{Width: 296, Height: 176},
				}, 4.0)
			}
		}

		// Brief caption at the bottom-left (small text area vs large visual area).
		textCol := rgb{0.95, 0.96, 0.98}
		if spec.bg.r > 0.5 {
			textCol = rgb{0.10, 0.12, 0.16}
		}
		if err := drawCoreTextLine(ctx, spec.caption, "Helvetica-Bold", 28, 64, 96, textCol); err != nil {
			return err
		}
		if err := drawCoreTextLine(ctx, spec.subline, "Helvetica", 22, 64, 54, textCol); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		cfRelease(uintptr(surf))
		return nil, err
	}

	return &SyntheticFrame{
		Name:        spec.name,
		Kind:        KindMixedVisual,
		Width:       w,
		Height:      h,
		Surface:     surf,
		Image:       img,
		GroundTruth: []string{spec.caption, spec.subline},
	}, nil
}

func drawToSurface(surf iosurface.IOSurfaceRef, w, h int, fn func(ctx coregraphics.CGContextRef) error) (coregraphics.CGImageRef, error) {
	if rc := iosurface.IOSurfaceLock(surf, 0, nil); rc != 0 {
		return 0, fmt.Errorf("IOSurfaceLock failed: %d", rc)
	}
	defer iosurface.IOSurfaceUnlock(surf, 0, nil)

	base := iosurface.IOSurfaceGetBaseAddress(surf)
	bpr := iosurface.IOSurfaceGetBytesPerRow(surf)

	space := coregraphics.CGColorSpaceCreateDeviceRGB()
	if space == 0 {
		return 0, fmt.Errorf("CGColorSpaceCreateDeviceRGB returned 0")
	}
	defer coregraphics.CGColorSpaceRelease(space)

	bitmapInfo := coregraphics.CGBitmapInfo(coregraphics.KCGBitmapByteOrder32Little) |
		coregraphics.CGBitmapInfo(coregraphics.KCGImageAlphaPremultipliedFirst)

	ctx := coregraphics.CGBitmapContextCreate(
		base,
		uintptr(w),
		uintptr(h),
		8,
		bpr,
		space,
		bitmapInfo,
	)
	if ctx == 0 {
		return 0, fmt.Errorf("CGBitmapContextCreate(%dx%d) returned 0", w, h)
	}
	defer coregraphics.CGContextRelease(ctx)

	if err := fn(ctx); err != nil {
		return 0, err
	}

	img := coregraphics.CGBitmapContextCreateImage(ctx)
	if img == 0 {
		return 0, fmt.Errorf("CGBitmapContextCreateImage returned 0")
	}
	return img, nil
}

func fillRect(ctx coregraphics.CGContextRef, x, y, w, h float64, c rgb) {
	coregraphics.CGContextSetRGBFillColor(ctx, c.r, c.g, c.b, 1.0)
	coregraphics.CGContextFillRect(ctx, corefoundation.CGRect{
		Origin: corefoundation.CGPoint{X: x, Y: y},
		Size:   corefoundation.CGSize{Width: w, Height: h},
	})
}

func drawCoreTextLine(ctx coregraphics.CGContextRef, text, fontName string, fontSize, x, y float64, col rgb) error {
	fNameRef := cfString(fontName)
	defer cfRelease(uintptr(fNameRef))

	font := coretext.CTFontCreateWithName(fNameRef, fontSize, nil)
	if font == 0 {
		return fmt.Errorf("CTFontCreateWithName(%q) returned 0", fontName)
	}
	defer cfRelease(uintptr(font))

	cgColor := coregraphics.CGColorCreateGenericRGB(col.r, col.g, col.b, 1.0)
	if cgColor == 0 {
		return fmt.Errorf("CGColorCreateGenericRGB returned 0")
	}
	defer coregraphics.CGColorRelease(cgColor)

	fontKey := cfString(coretext.KCTFontAttributeName)
	defer cfRelease(uintptr(fontKey))
	colorKey := cfString(coretext.KCTForegroundColorAttributeName)
	defer cfRelease(uintptr(colorKey))

	keys := [2]unsafe.Pointer{refPtr(uintptr(fontKey)), refPtr(uintptr(colorKey))}
	vals := [2]unsafe.Pointer{refPtr(uintptr(font)), refPtr(uintptr(cgColor))}
	attrs := corefoundation.CFDictionaryCreate(
		0,
		unsafe.Pointer(&keys[0]),
		unsafe.Pointer(&vals[0]),
		2,
		&corefoundation.KCFTypeDictionaryKeyCallBacks,
		&corefoundation.KCFTypeDictionaryValueCallBacks,
	)
	if attrs == 0 {
		return fmt.Errorf("CFDictionaryCreate for CoreText attributes failed")
	}
	defer cfRelease(uintptr(attrs))

	strRef := cfString(text)
	defer cfRelease(uintptr(strRef))

	attrStr := corefoundation.CFAttributedStringCreate(0, strRef, attrs)
	if attrStr == 0 {
		return fmt.Errorf("CFAttributedStringCreate failed")
	}
	defer cfRelease(uintptr(attrStr))

	line := coretext.CTLineCreateWithAttributedString(attrStr)
	if line == 0 {
		return fmt.Errorf("CTLineCreateWithAttributedString failed")
	}
	defer cfRelease(uintptr(line))

	coregraphics.CGContextSetTextMatrix(ctx, coregraphics.CGAffineTransformIdentity)
	coregraphics.CGContextSetTextPosition(ctx, x, y)
	coretext.CTLineDraw(line, ctx)
	return nil
}

func cfString(s string) corefoundation.CFStringRef {
	return corefoundation.CFStringCreateWithCString(0, s, uint32(corefoundation.KCFStringEncodingUTF8))
}

func cfStrPtr(s string) unsafe.Pointer {
	return refPtr(uintptr(cfString(s)))
}

func cfInt32Ptr(v int32) unsafe.Pointer {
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
