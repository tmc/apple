//go:build darwin

// Command pdf-vlm-raster demonstrates zero-cgo PDF rasterization into
// IOSurface-backed Metal textures via CoreGraphics, PDFKit, and Metal-backed
// CoreImage, feeding directly zero-copy into x/screentensor to produce
// [3, 384, 384] FP16 VLM tensors with GPU tile-diff duplicate-page skipping.
//
// The program synthesizes a multi-page PDF in $TMPDIR using CoreGraphics and
// CoreText (requiring no external PDF files and no TCC permissions), runs the
// GPU pipeline, verifies numerical parity against a CPU-copy control, reports
// per-page latency and duplicate-page skip rate, and cleans up its temp file.
package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"runtime"
	"strings"
	"time"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/coreimage"
	"github.com/tmc/apple/coretext"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/pdfkit"
	"github.com/tmc/apple/x/screentensor"
)

type runConfig struct {
	rasterSize    int
	cropMargin    int
	tensorSize    int
	diffThreshold float64
	sharpness     float64
}

type pageMetrics struct {
	pageNum       int
	title         string
	extractedText string
	changed       bool
	diffScore     float32
	rasterDur     time.Duration
	vlmWallDur    time.Duration
	vlmGPUDur     time.Duration
	cpuCtrlDur    time.Duration
	maxAbsErr     float32
	meanAbsErr    float32
	checkedParity bool
}

type runSummary struct {
	deviceName     string
	pageCount      int
	keyframes      int
	skipped        int
	skipRate       float64
	tensorShape    [3]int
	tensorBytes    int
	avgRasterMS    float64
	avgVLMMS       float64
	avgTotalMS     float64
	avgCPUCtrlMS   float64
	worstMaxAbsErr float32
	pages          []pageMetrics
}

type pageSpec struct {
	title    string
	subtitle string
	body     []string
	accent   [3]float64
	bars     []float64
	callout  string
}

func defaultPageSpecs() []pageSpec {
	p1 := pageSpec{
		title:    "Q1 Financial Overview",
		subtitle: "Synthetic PDF Page — CoreGraphics + CoreText",
		body: []string{
			"Revenue grew 24.8% YoY across cloud and silicon segments.",
			"Operating margin expanded 310 bps on unified memory efficiency.",
			"Zero-copy IOSurface pipelines eliminate CPU pixel staging.",
		},
		accent: [3]float64{0.10, 0.28, 0.56},
		bars:   []float64{0.35, 0.58, 0.74, 0.92},
	}
	p3 := pageSpec{
		title:    "Zero-Copy VLM Ingestion",
		subtitle: "PDFKit -> Metal CIContext -> IOSurface -> screentensor",
		body: []string{
			"Each PDFPage rasterizes into a BGRA8 IOSurface-backed MTLTexture.",
			"CoreImage applies GPU sharpening and margin crop on Metal.",
			"screentensor binds the IOSurface zero-copy for FP16 NCHW output.",
		},
		accent: [3]float64{0.08, 0.48, 0.34},
		bars:   []float64{0.82, 0.44, 0.67, 0.51},
	}
	p6 := p3
	p6.callout = "ALERT: LOCALIZED TILE CHANGE"

	return []pageSpec{
		p1, // Page 1: keyframe
		p1, // Page 2: exact duplicate of Page 1 (skipped)
		p3, // Page 3: new content (keyframe)
		p3, // Page 4: exact duplicate of Page 3 (skipped)
		p3, // Page 5: exact duplicate of Page 3 (skipped)
		p6, // Page 6: localized callout over Page 3 (keyframe via tile-diff)
	}
}

func main() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	rasterSize := flag.Int("raster-size", 800, "pre-crop PDF raster width and height in pixels")
	cropMargin := flag.Int("crop-margin", 16, "CoreImage margin crop in pixels per edge (768x768 after default 16px crop)")
	tensorSize := flag.Int("tensor-size", 384, "output VLM tensor width and height")
	diffThreshold := flag.Float64("diff-threshold", 0.005, "GPU tile-diff threshold for duplicate-page skipping")
	sharpness := flag.Float64("sharpness", 0.4, "CoreImage CISharpenLuminance sharpness")
	flag.Parse()

	summary, err := run(runConfig{
		rasterSize:    *rasterSize,
		cropMargin:    *cropMargin,
		tensorSize:    *tensorSize,
		diffThreshold: *diffThreshold,
		sharpness:     *sharpness,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "pdf-vlm-raster: %v\n", err)
		os.Exit(1)
	}

	printSummary(summary)
}

func run(cfg runConfig) (*runSummary, error) {
	if cfg.rasterSize <= 2*cfg.cropMargin {
		return nil, fmt.Errorf("raster-size (%d) must exceed 2*crop-margin (%d)", cfg.rasterSize, 2*cfg.cropMargin)
	}
	if cfg.tensorSize <= 0 {
		return nil, fmt.Errorf("tensor-size (%d) must be positive", cfg.tensorSize)
	}

	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		return nil, fmt.Errorf("no Metal device available")
	}

	tmpFile, err := os.CreateTemp("", "pdf-vlm-raster-*.pdf")
	if err != nil {
		return nil, fmt.Errorf("create temp pdf: %w", err)
	}
	pdfPath := tmpFile.Name()
	tmpFile.Close()
	defer os.Remove(pdfPath)

	specs := defaultPageSpecs()
	if err := synthesizePDF(pdfPath, specs); err != nil {
		return nil, fmt.Errorf("synthesize pdf: %w", err)
	}

	url := foundation.NewURLFileURLWithPath(pdfPath)
	doc := pdfkit.NewPDFDocumentWithURL(url)
	if doc.ID == 0 {
		return nil, fmt.Errorf("open synthesized pdf with PDFKit failed")
	}
	defer releaseObj(doc.ID)

	pageCount := int(doc.PageCount())
	if pageCount != len(specs) {
		return nil, fmt.Errorf("PDFKit reported %d pages, want %d", pageCount, len(specs))
	}

	rast, err := newRasterizer(dev, cfg.rasterSize, cfg.rasterSize, cfg.cropMargin, cfg.sharpness)
	if err != nil {
		return nil, err
	}
	defer rast.close()

	pipe, err := screentensor.NewPipeline(dev, screentensor.Config{
		Width:         cfg.tensorSize,
		Height:        cfg.tensorSize,
		DType:         screentensor.FP16,
		DiffThreshold: float32(cfg.diffThreshold),
		TileSize:      32,
	})
	if err != nil {
		return nil, fmt.Errorf("create screentensor pipeline: %w", err)
	}
	defer pipe.Close()

	resolved := pipe.Config()
	summary := &runSummary{
		deviceName:  dev.Name(),
		pageCount:   pageCount,
		tensorShape: [3]int{3, resolved.Height, resolved.Width},
		tensorBytes: pipe.TensorBytes(),
		pages:       make([]pageMetrics, 0, pageCount),
	}

	var totalRaster, totalVLM, totalCPUCtrl time.Duration
	var cpuCtrlCount int

	for i := 0; i < pageCount; i++ {
		page := doc.PageAtIndex(uint(i))
		if page == nil || page.GetID() == 0 {
			return nil, fmt.Errorf("PDFKit PageAtIndex(%d) returned nil", i)
		}

		surf, rasterDur, err := rast.rasterizePage(page)
		if err != nil {
			return nil, fmt.Errorf("rasterize page %d: %w", i+1, err)
		}

		vlmStart := time.Now()
		res, err := pipe.ProcessSurface(surf)
		vlmWallDur := time.Since(vlmStart)
		if err != nil {
			return nil, fmt.Errorf("screentensor ProcessSurface page %d: %w", i+1, err)
		}

		pm := pageMetrics{
			pageNum:       i + 1,
			title:         specs[i].title,
			extractedText: firstLine(page.String()),
			changed:       res.Changed,
			diffScore:     res.DiffScore,
			rasterDur:     rasterDur,
			vlmWallDur:    vlmWallDur,
			vlmGPUDur:     res.GPUDuration,
		}

		if res.Changed {
			summary.keyframes++
			ref, cpuDur, err := cpuReferenceTensor(surf, resolved.Width, resolved.Height, resolved.Mean, resolved.Std)
			if err != nil {
				return nil, fmt.Errorf("cpu reference page %d: %w", i+1, err)
			}
			maxErr, meanErr := compareFP16Tensor(res.Buffer, ref)
			pm.cpuCtrlDur = cpuDur
			pm.maxAbsErr = maxErr
			pm.meanAbsErr = meanErr
			pm.checkedParity = true
			totalCPUCtrl += cpuDur
			cpuCtrlCount++
			if maxErr > summary.worstMaxAbsErr {
				summary.worstMaxAbsErr = maxErr
			}
		} else {
			summary.skipped++
		}

		totalRaster += rasterDur
		totalVLM += vlmWallDur
		summary.pages = append(summary.pages, pm)
	}

	if pageCount > 0 {
		summary.skipRate = float64(summary.skipped) / float64(pageCount) * 100.0
		summary.avgRasterMS = float64(totalRaster) / float64(time.Millisecond) / float64(pageCount)
		summary.avgVLMMS = float64(totalVLM) / float64(time.Millisecond) / float64(pageCount)
		summary.avgTotalMS = summary.avgRasterMS + summary.avgVLMMS
	}
	if cpuCtrlCount > 0 {
		summary.avgCPUCtrlMS = float64(totalCPUCtrl) / float64(time.Millisecond) / float64(cpuCtrlCount)
	}

	return summary, nil
}

func synthesizePDF(path string, pages []pageSpec) error {
	pathCF := cfStr(path)
	defer cfRelease(uintptr(pathCF))

	urlRef := corefoundation.CFURLCreateWithFileSystemPath(0, corefoundation.CFStringRef(pathCF), corefoundation.KCFURLPOSIXPathStyle, false)
	if urlRef == 0 {
		return fmt.Errorf("CFURLCreateWithFileSystemPath failed")
	}
	defer cfRelease(uintptr(urlRef))

	mediaBox := corefoundation.CGRect{
		Origin: corefoundation.CGPoint{X: 0, Y: 0},
		Size:   corefoundation.CGSize{Width: 612, Height: 792},
	}
	ctx := coregraphics.CGPDFContextCreateWithURL(urlRef, &mediaBox, 0)
	if ctx == 0 {
		return fmt.Errorf("CGPDFContextCreateWithURL failed")
	}
	defer coregraphics.CGContextRelease(ctx)

	colorSpace := coregraphics.CGColorSpaceCreateDeviceRGB()
	defer coregraphics.CGColorSpaceRelease(colorSpace)

	titleFontName := cfStr("Helvetica-Bold")
	defer cfRelease(uintptr(titleFontName))
	titleFont := coretext.CTFontCreateWithName(corefoundation.CFStringRef(titleFontName), 26, nil)
	defer cfRelease(uintptr(titleFont))

	subFontName := cfStr("Helvetica")
	defer cfRelease(uintptr(subFontName))
	subFont := coretext.CTFontCreateWithName(corefoundation.CFStringRef(subFontName), 14, nil)
	defer cfRelease(uintptr(subFont))

	bodyFont := coretext.CTFontCreateWithName(corefoundation.CFStringRef(subFontName), 13, nil)
	defer cfRelease(uintptr(bodyFont))

	whiteComps := [4]float64{1, 1, 1, 1}
	whiteColor := coregraphics.CGColorCreate(colorSpace, &whiteComps[0])
	defer cfRelease(uintptr(whiteColor))

	darkComps := [4]float64{0.12, 0.14, 0.18, 1}
	darkColor := coregraphics.CGColorCreate(colorSpace, &darkComps[0])
	defer cfRelease(uintptr(darkColor))

	for _, spec := range pages {
		coregraphics.CGContextBeginPage(ctx, &mediaBox)

		// White page background.
		coregraphics.CGContextSetRGBFillColor(ctx, 1, 1, 1, 1)
		coregraphics.CGContextFillRect(ctx, mediaBox)

		// Colored header banner.
		coregraphics.CGContextSetRGBFillColor(ctx, spec.accent[0], spec.accent[1], spec.accent[2], 1)
		coregraphics.CGContextFillRect(ctx, corefoundation.CGRect{
			Origin: corefoundation.CGPoint{X: 36, Y: 676},
			Size:   corefoundation.CGSize{Width: 540, Height: 80},
		})

		drawTextLine(ctx, spec.title, titleFont, whiteColor, 54, 718)
		drawTextLine(ctx, spec.subtitle, subFont, whiteColor, 54, 692)

		// Body text lines.
		y := 624.0
		for _, line := range spec.body {
			drawTextLine(ctx, line, bodyFont, darkColor, 54, y)
			y -= 26
		}

		// Vector bar chart panel.
		panelRect := corefoundation.CGRect{
			Origin: corefoundation.CGPoint{X: 54, Y: 240},
			Size:   corefoundation.CGSize{Width: 504, Height: 270},
		}
		coregraphics.CGContextSetRGBFillColor(ctx, 0.95, 0.96, 0.98, 1)
		coregraphics.CGContextFillRect(ctx, panelRect)
		coregraphics.CGContextSetRGBStrokeColor(ctx, 0.72, 0.76, 0.82, 1)
		coregraphics.CGContextSetLineWidth(ctx, 2)
		coregraphics.CGContextStrokeRect(ctx, panelRect)

		barColors := [][3]float64{
			{0.16, 0.45, 0.82},
			{0.14, 0.62, 0.46},
			{0.85, 0.50, 0.14},
			{0.68, 0.24, 0.48},
		}
		for i, frac := range spec.bars {
			bc := barColors[i%len(barColors)]
			coregraphics.CGContextSetRGBFillColor(ctx, bc[0], bc[1], bc[2], 1)
			barH := frac * 210
			coregraphics.CGContextFillRect(ctx, corefoundation.CGRect{
				Origin: corefoundation.CGPoint{X: 90 + float64(i)*110, Y: 264},
				Size:   corefoundation.CGSize{Width: 68, Height: barH},
			})
		}

		// Decorative vector circles at bottom.
		for i := 0; i < 4; i++ {
			bc := barColors[i%len(barColors)]
			coregraphics.CGContextSetRGBFillColor(ctx, bc[0], bc[1], bc[2], 0.85)
			coregraphics.CGContextFillEllipseInRect(ctx, corefoundation.CGRect{
				Origin: corefoundation.CGPoint{X: 96 + float64(i)*110, Y: 130},
				Size:   corefoundation.CGSize{Width: 56, Height: 56},
			})
		}

		// Optional localized callout badge (exercises tile-diff on localized updates).
		if spec.callout != "" {
			coregraphics.CGContextSetRGBFillColor(ctx, 0.88, 0.18, 0.16, 1)
			coregraphics.CGContextFillRect(ctx, corefoundation.CGRect{
				Origin: corefoundation.CGPoint{X: 300, Y: 64},
				Size:   corefoundation.CGSize{Width: 260, Height: 42},
			})
			drawTextLine(ctx, spec.callout, subFont, whiteColor, 314, 79)
		}

		coregraphics.CGContextEndPage(ctx)
	}

	coregraphics.CGPDFContextClose(ctx)
	return nil
}

func drawTextLine(ctx coregraphics.CGContextRef, text string, font coretext.CTFontRef, color coregraphics.CGColorRef, x, y float64) {
	strCF := cfStr(text)
	defer cfRelease(uintptr(strCF))

	fontKey := cfStr(coretext.KCTFontAttributeName)
	defer cfRelease(uintptr(fontKey))
	colorKey := cfStr(coretext.KCTForegroundColorAttributeName)
	defer cfRelease(uintptr(colorKey))

	keys := [2]unsafe.Pointer{fontKey, colorKey}
	vals := [2]unsafe.Pointer{refPtr(uintptr(font)), refPtr(uintptr(color))}

	attrs := corefoundation.CFDictionaryCreate(
		0,
		unsafe.Pointer(&keys[0]),
		unsafe.Pointer(&vals[0]),
		2,
		&corefoundation.KCFTypeDictionaryKeyCallBacks,
		&corefoundation.KCFTypeDictionaryValueCallBacks,
	)
	defer cfRelease(uintptr(attrs))

	attrStr := corefoundation.CFAttributedStringCreate(0, corefoundation.CFStringRef(strCF), attrs)
	defer cfRelease(uintptr(attrStr))

	line := coretext.CTLineCreateWithAttributedString(attrStr)
	defer cfRelease(uintptr(line))

	coregraphics.CGContextSaveGState(ctx)
	coregraphics.CGContextSetTextMatrix(ctx, corefoundation.CGAffineTransform{A: 1, D: 1})
	coregraphics.CGContextSetTextPosition(ctx, x, y)
	coretext.CTLineDraw(line, ctx)
	coregraphics.CGContextRestoreGState(ctx)
}

type rasterizer struct {
	dev        metal.MTLDevice
	queue      metal.MTLCommandQueue
	ciCtx      coreimage.CIContext
	colorSpace coregraphics.CGColorSpaceRef
	surf       iosurface.IOSurfaceRef
	dstTex     metal.MTLTexture

	rasterW    int
	rasterH    int
	cropMargin int
	dstW       int
	dstH       int
	sharpness  float64
}

func newRasterizer(dev metal.MTLDevice, rasterW, rasterH, cropMargin int, sharpness float64) (*rasterizer, error) {
	dstW := rasterW - 2*cropMargin
	dstH := rasterH - 2*cropMargin

	queue := dev.NewCommandQueue()
	if queue == nil || queue.GetID() == 0 {
		return nil, fmt.Errorf("create Metal command queue failed")
	}

	ciCtx := coreimage.NewContextWithMTLDevice(dev)
	if ciCtx.ID == 0 {
		releaseObj(queue.GetID())
		return nil, fmt.Errorf("CIContext contextWithMTLDevice failed")
	}

	colorSpace := coregraphics.CGColorSpaceCreateDeviceRGB()
	if colorSpace == 0 {
		releaseObj(ciCtx.ID)
		releaseObj(queue.GetID())
		return nil, fmt.Errorf("CGColorSpaceCreateDeviceRGB failed")
	}

	surf, err := createBGRASurface(dstW, dstH)
	if err != nil {
		coregraphics.CGColorSpaceRelease(colorSpace)
		releaseObj(ciCtx.ID)
		releaseObj(queue.GetID())
		return nil, err
	}

	desc := metal.GetMTLTextureDescriptorClass().Texture2DDescriptorWithPixelFormatWidthHeightMipmapped(
		metal.MTLPixelFormatBGRA8Unorm, uint(dstW), uint(dstH), false,
	)
	if desc.GetID() == 0 {
		cfRelease(uintptr(surf))
		coregraphics.CGColorSpaceRelease(colorSpace)
		releaseObj(ciCtx.ID)
		releaseObj(queue.GetID())
		return nil, fmt.Errorf("create MTLTextureDescriptor failed")
	}
	desc.SetUsage(metal.MTLTextureUsageShaderRead | metal.MTLTextureUsageShaderWrite)
	desc.SetStorageMode(metal.MTLStorageModeShared)

	dstTex := dev.NewTextureWithDescriptorIosurfacePlane(desc, surf, 0)
	if dstTex == nil || dstTex.GetID() == 0 {
		cfRelease(uintptr(surf))
		coregraphics.CGColorSpaceRelease(colorSpace)
		releaseObj(ciCtx.ID)
		releaseObj(queue.GetID())
		return nil, fmt.Errorf("NewTextureWithDescriptorIosurfacePlane(%dx%d) failed", dstW, dstH)
	}

	return &rasterizer{
		dev:        dev,
		queue:      queue,
		ciCtx:      ciCtx,
		colorSpace: colorSpace,
		surf:       surf,
		dstTex:     dstTex,
		rasterW:    rasterW,
		rasterH:    rasterH,
		cropMargin: cropMargin,
		dstW:       dstW,
		dstH:       dstH,
		sharpness:  sharpness,
	}, nil
}

func (r *rasterizer) close() {
	if r == nil {
		return
	}
	if r.dstTex != nil {
		releaseObj(r.dstTex.GetID())
		r.dstTex = nil
	}
	if r.surf != 0 {
		cfRelease(uintptr(r.surf))
		r.surf = 0
	}
	if r.colorSpace != 0 {
		coregraphics.CGColorSpaceRelease(r.colorSpace)
		r.colorSpace = 0
	}
	if r.ciCtx.ID != 0 {
		releaseObj(r.ciCtx.ID)
		r.ciCtx = coreimage.CIContext{}
	}
	if r.queue != nil {
		releaseObj(r.queue.GetID())
		r.queue = nil
	}
}

func (r *rasterizer) rasterizePage(page pdfkit.IPDFPage) (iosurface.IOSurfaceRef, time.Duration, error) {
	start := time.Now()

	bounds := page.BoundsForBox(pdfkit.KPDFDisplayBoxMediaBox)
	if bounds.Size.Width <= 0 || bounds.Size.Height <= 0 {
		return 0, 0, fmt.Errorf("invalid PDFPage mediaBox %vx%v", bounds.Size.Width, bounds.Size.Height)
	}

	bitmapInfo := coregraphics.CGBitmapInfo(coregraphics.KCGImageAlphaPremultipliedFirst) |
		coregraphics.CGBitmapInfo(coregraphics.KCGImageByteOrder32Little)
	cgCtx := coregraphics.CGBitmapContextCreate(
		nil,
		uintptr(r.rasterW),
		uintptr(r.rasterH),
		8,
		uintptr(r.rasterW*4),
		r.colorSpace,
		bitmapInfo,
	)
	if cgCtx == 0 {
		return 0, 0, fmt.Errorf("CGBitmapContextCreate(%dx%d) failed", r.rasterW, r.rasterH)
	}
	defer coregraphics.CGContextRelease(cgCtx)

	// Fill white background and scale PDF page user-space to bitmap pixels.
	coregraphics.CGContextSetRGBFillColor(cgCtx, 1, 1, 1, 1)
	coregraphics.CGContextFillRect(cgCtx, corefoundation.CGRect{
		Origin: corefoundation.CGPoint{X: 0, Y: 0},
		Size:   corefoundation.CGSize{Width: float64(r.rasterW), Height: float64(r.rasterH)},
	})
	coregraphics.CGContextSaveGState(cgCtx)
	coregraphics.CGContextScaleCTM(
		cgCtx,
		float64(r.rasterW)/bounds.Size.Width,
		float64(r.rasterH)/bounds.Size.Height,
	)
	page.DrawWithBoxToContext(pdfkit.KPDFDisplayBoxMediaBox, cgCtx)
	coregraphics.CGContextRestoreGState(cgCtx)

	cgImg := coregraphics.CGBitmapContextCreateImage(cgCtx)
	if cgImg == 0 {
		return 0, 0, fmt.Errorf("CGBitmapContextCreateImage failed")
	}
	defer coregraphics.CGImageRelease(cgImg)

	ciImg := coreimage.NewImageWithCGImage(cgImg)
	if ciImg.ID == 0 {
		return 0, 0, fmt.Errorf("CIImage imageWithCGImage failed")
	}
	defer releaseObj(ciImg.ID)

	var filtered coreimage.ICIImage = ciImg
	if r.sharpness > 0 {
		filter := coreimage.NewFilterWithName("CISharpenLuminance")
		if filter.ID == 0 {
			return 0, 0, fmt.Errorf("CISharpenLuminance filter unavailable")
		}
		defer releaseObj(filter.ID)
		filter.SetValueForKey(ciImg, "inputImage")
		filter.SetValueForKey(foundation.NewNumberWithDouble(r.sharpness), "inputSharpness")
		out := filter.OutputImage()
		if out == nil || out.GetID() == 0 {
			return 0, 0, fmt.Errorf("CISharpenLuminance produced nil output")
		}
		filtered = out
	}

	cropRect := corefoundation.CGRect{
		Origin: corefoundation.CGPoint{X: float64(r.cropMargin), Y: float64(r.cropMargin)},
		Size:   corefoundation.CGSize{Width: float64(r.dstW), Height: float64(r.dstH)},
	}
	cropped := filtered.ImageByCroppingToRect(cropRect)
	if r.cropMargin != 0 {
		cropped = cropped.ImageByApplyingTransform(corefoundation.CGAffineTransform{
			A:  1,
			D:  1,
			Tx: -float64(r.cropMargin),
			Ty: -float64(r.cropMargin),
		})
	}

	dstRect := corefoundation.CGRect{
		Origin: corefoundation.CGPoint{X: 0, Y: 0},
		Size:   corefoundation.CGSize{Width: float64(r.dstW), Height: float64(r.dstH)},
	}
	cb := r.queue.CommandBuffer()
	r.ciCtx.RenderToMTLTextureCommandBufferBoundsColorSpace(cropped, r.dstTex, cb, dstRect, r.colorSpace)
	cb.Commit()
	cb.WaitUntilCompleted()

	return r.surf, time.Since(start), nil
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

// cpuReferenceTensor copies BGRA8 pixels out of surf into CPU memory and
// computes bilinear resize + CLIP normalization to [3, dstH, dstW] float32.
func cpuReferenceTensor(surf iosurface.IOSurfaceRef, dstW, dstH int, mean, std [3]float32) ([]float32, time.Duration, error) {
	start := time.Now()

	if rc := iosurface.IOSurfaceLock(surf, iosurface.KIOSurfaceLockReadOnly, nil); rc != 0 {
		return nil, 0, fmt.Errorf("IOSurfaceLock: %d", rc)
	}
	srcW := int(iosurface.IOSurfaceGetWidth(surf))
	srcH := int(iosurface.IOSurfaceGetHeight(surf))
	bpr := int(iosurface.IOSurfaceGetBytesPerRow(surf))
	base := iosurface.IOSurfaceGetBaseAddress(surf)
	raw := unsafe.Slice((*byte)(base), bpr*srcH)
	pixels := make([]byte, len(raw))
	copy(pixels, raw)
	iosurface.IOSurfaceUnlock(surf, iosurface.KIOSurfaceLockReadOnly, nil)

	plane := dstW * dstH
	out := make([]float32, 3*plane)
	invStd := [3]float64{1.0 / float64(std[0]), 1.0 / float64(std[1]), 1.0 / float64(std[2])}
	mean64 := [3]float64{float64(mean[0]), float64(mean[1]), float64(mean[2])}

	clampInt := func(v, hi int) int {
		if v < 0 {
			return 0
		}
		if v > hi {
			return hi
		}
		return v
	}

	for y := 0; y < dstH; y++ {
		v := (float64(y) + 0.5) / float64(dstH)
		sy := v*float64(srcH) - 0.5
		y0 := int(math.Floor(sy))
		fy := sy - float64(y0)
		y1 := clampInt(y0+1, srcH-1)
		y0 = clampInt(y0, srcH-1)

		row0 := pixels[y0*bpr:]
		row1 := pixels[y1*bpr:]

		for x := 0; x < dstW; x++ {
			u := (float64(x) + 0.5) / float64(dstW)
			sx := u*float64(srcW) - 0.5
			x0 := int(math.Floor(sx))
			fx := sx - float64(x0)
			x1 := clampInt(x0+1, srcW-1)
			x0 = clampInt(x0, srcW-1)

			o00 := x0 * 4
			o10 := x1 * 4

			// BGRA byte layout: [0]=B, [1]=G, [2]=R, [3]=A.
			sample := func(ch int) float64 {
				c00 := float64(row0[o00+ch]) / 255.0
				c10 := float64(row0[o10+ch]) / 255.0
				c01 := float64(row1[o00+ch]) / 255.0
				c11 := float64(row1[o10+ch]) / 255.0
				top := c00*(1-fx) + c10*fx
				bot := c01*(1-fx) + c11*fx
				return top*(1-fy) + bot*fy
			}

			r := sample(2)
			g := sample(1)
			b := sample(0)

			idx := y*dstW + x
			out[idx] = float32((r - mean64[0]) * invStd[0])
			out[plane+idx] = float32((g - mean64[1]) * invStd[1])
			out[2*plane+idx] = float32((b - mean64[2]) * invStd[2])
		}
	}

	return out, time.Since(start), nil
}

func compareFP16Tensor(buf metal.MTLBuffer, ref []float32) (maxAbsErr, meanAbsErr float32) {
	raw := unsafe.Slice((*uint16)(buf.Contents()), len(ref))
	var sumErr float64
	var maxErr float64
	for i, want := range ref {
		got := float16ToFloat32(raw[i])
		d := math.Abs(float64(got - want))
		sumErr += d
		if d > maxErr {
			maxErr = d
		}
	}
	return float32(maxErr), float32(sumErr / float64(len(ref)))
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

func printSummary(s *runSummary) {
	fmt.Printf("PDF -> Metal CoreImage -> IOSurface -> x/screentensor VLM Demo\n")
	fmt.Printf("Metal device:   %s\n", s.deviceName)
	fmt.Printf("Output tensor:  [%d, %d, %d] FP16 (%d bytes)\n",
		s.tensorShape[0], s.tensorShape[1], s.tensorShape[2], s.tensorBytes)
	fmt.Printf("Pages:          %d total (%d keyframes, %d duplicate skips -> %.1f%% skip rate)\n\n",
		s.pageCount, s.keyframes, s.skipped, s.skipRate)

	fmt.Printf("%-4s %-9s %-8s %-9s %-9s %-9s %-10s %-10s %s\n",
		"Page", "Status", "Diff", "Raster", "VLM Wall", "VLM GPU", "CPU Ctrl", "MaxErr", "Extracted Text")
	for _, p := range s.pages {
		status := "SKIPPED"
		if p.changed {
			status = "KEYFRAME"
		}
		cpuStr := "-"
		errStr := "-"
		if p.checkedParity {
			cpuStr = fmt.Sprintf("%.2fms", float64(p.cpuCtrlDur)/float64(time.Millisecond))
			errStr = fmt.Sprintf("%.5f", p.maxAbsErr)
		}
		fmt.Printf("%-4d %-9s %-8.4f %-9s %-9s %-9s %-10s %-10s %s\n",
			p.pageNum,
			status,
			p.diffScore,
			fmt.Sprintf("%.2fms", float64(p.rasterDur)/float64(time.Millisecond)),
			fmt.Sprintf("%.2fms", float64(p.vlmWallDur)/float64(time.Millisecond)),
			fmt.Sprintf("%.2fms", float64(p.vlmGPUDur)/float64(time.Millisecond)),
			cpuStr,
			errStr,
			p.extractedText,
		)
	}

	fmt.Printf("\nAverages: raster=%.2f ms/page | vlm=%.2f ms/page | total=%.2f ms/page | cpu-copy control=%.2f ms/keyframe\n",
		s.avgRasterMS, s.avgVLMMS, s.avgTotalMS, s.avgCPUCtrlMS)
	fmt.Printf("Parity:   worst max_abs_err=%.6f (FP16 vs CPU-copy float32 control)\n", s.worstMaxAbsErr)
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if idx := strings.IndexAny(s, "\r\n"); idx >= 0 {
		s = s[:idx]
	}
	if len(s) > 40 {
		return s[:40] + "..."
	}
	return s
}

func cfStr(s string) unsafe.Pointer {
	ref := corefoundation.CFStringCreateWithCString(0, s, corefoundation.CFStringEncoding(corefoundation.KCFStringEncodingUTF8))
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
