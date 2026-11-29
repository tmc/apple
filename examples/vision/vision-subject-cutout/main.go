//go:build darwin

// Command vision-subject-cutout lifts foreground subjects from images using
// macOS Vision's Neural Engine instance mask and CoreImage GPU compositing.
//
// Usage:
//
//	vision-subject-cutout [-in image.png] [-out cutout.png] [-blur blur.png] [-radius 18]
package main

import (
	"flag"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/coreimage"
	"github.com/tmc/apple/corevideo"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/vision"
	"github.com/tmc/apple/x/capture"
)

func main() {
	runtime.LockOSThread()
	inPath := flag.String("in", "", "input image path (default: synthetic test scene)")
	outPath := flag.String("out", "", "transparent cutout PNG path (default: temp dir)")
	blurPath := flag.String("blur", "", "portrait-blur PNG path (default: temp dir)")
	radius := flag.Float64("radius", 18.0, "background Gaussian blur sigma")
	flag.Parse()

	if err := run(*inPath, *outPath, *blurPath, *radius); err != nil {
		fmt.Fprintf(os.Stderr, "vision-subject-cutout: %v\n", err)
		os.Exit(1)
	}
}

func run(inPath, outPath, blurPath string, radius float64) error {
	srcCI, label, err := loadOrSynthesize(inPath)
	if err != nil {
		return err
	}
	extent := srcCI.Extent()
	t0 := time.Now()
	handler := vision.NewImageRequestHandlerWithCIImageOptions(&srcCI, nil)
	req := vision.NewVNGenerateForegroundInstanceMaskRequest()
	if ok, err := handler.PerformRequestsError([]vision.VNRequest{req.VNImageBasedRequest.VNRequest}); err != nil || !ok || len(req.Results()) == 0 {
		return fmt.Errorf("foreground mask for %s: %v", label, err)
	}
	obs := vision.VNInstanceMaskObservationFromID(req.Results()[0].ID)
	instances := obs.AllInstances()
	if instances.Count() == 0 {
		return fmt.Errorf("mask observation returned 0 instances")
	}
	maskDur := time.Since(t0)

	cutoutBuf, err := obs.GenerateMaskedImageOfInstancesFromRequestHandlerCroppedToInstancesExtentError(instances, handler, false)
	if err != nil {
		return fmt.Errorf("generate cutout: %w", err)
	}
	defer corevideo.CVPixelBufferRelease(corevideo.CVPixelBufferRef(cutoutBuf))
	maskBuf, err := obs.GenerateScaledMaskForImageForInstancesFromRequestHandlerError(instances, handler)
	if err != nil {
		return fmt.Errorf("generate mask: %w", err)
	}
	defer corevideo.CVPixelBufferRelease(corevideo.CVPixelBufferRef(maskBuf))

	t1 := time.Now()
	ciCtx := coreimage.NewCIContext()
	cs := coregraphics.CGColorSpaceCreateDeviceRGB()
	defer coregraphics.CGColorSpaceRelease(cs)
	cutoutImg, err := renderGoImage(ciCtx, coreimage.NewImageWithCVPixelBuffer(cutoutBuf), extent, cs)
	if err != nil {
		return err
	}
	blurredBG := srcCI.ImageByClampingToExtent().ImageByApplyingGaussianBlurWithSigma(radius).ImageByCroppingToRect(extent)
	blend := coreimage.NewFilterWithName("CIBlendWithMask")
	blend.SetValueForKey(srcCI, "inputImage")
	blend.SetValueForKey(blurredBG, "inputBackgroundImage")
	blend.SetValueForKey(coreimage.NewImageWithCVPixelBuffer(maskBuf), "inputMaskImage")
	blurImg, err := renderGoImage(ciCtx, blend.OutputImage().ImageByCroppingToRect(extent), extent, cs)
	if err != nil {
		return err
	}
	gpuDur := time.Since(t1)

	if outPath == "" || blurPath == "" {
		dir, err := os.MkdirTemp("", "vision-subject-cutout-*")
		if err != nil {
			return err
		}
		if outPath == "" {
			outPath = filepath.Join(dir, "cutout.png")
		}
		if blurPath == "" {
			blurPath = filepath.Join(dir, "portrait-blur.png")
		}
	}
	cutoutBytes, err := writePNG(outPath, cutoutImg)
	if err != nil {
		return err
	}
	blurBytes, err := writePNG(blurPath, blurImg)
	if err != nil {
		return err
	}
	fmt.Printf("Input:      %s (%.0fx%.0f)\nInstances:  %d detected (ANE mask: %s)\nCoverage:   %.1f%% foreground pixels (GPU blur+composite: %s)\nCutout PNG: %s (%d bytes)\nBlur PNG:   %s (%d bytes, sigma=%.1f)\n",
		label, extent.Size.Width, extent.Size.Height, instances.Count(), maskDur.Round(time.Millisecond),
		foregroundCoverage(cutoutImg), gpuDur.Round(time.Millisecond), outPath, cutoutBytes, blurPath, blurBytes, radius)
	return nil
}

func loadOrSynthesize(path string) (coreimage.CIImage, string, error) {
	if path != "" {
		abs, err := filepath.Abs(path)
		if err != nil {
			return coreimage.CIImage{}, "", err
		}
		if img := coreimage.NewImageWithContentsOfURL(foundation.NewURLFileURLWithPath(abs)); img.ID != 0 {
			return img, path, nil
		}
		return coreimage.CIImage{}, "", fmt.Errorf("cannot load image: %s", path)
	}
	cgImg, err := synthesizeScene(640, 640)
	if err != nil {
		return coreimage.CIImage{}, "", err
	}
	defer coregraphics.CGImageRelease(cgImg)
	return coreimage.NewImageWithCGImage(cgImg), "synthetic studio scene", nil
}

func synthesizeScene(w, h int) (coregraphics.CGImageRef, error) {
	cs := coregraphics.CGColorSpaceCreateDeviceRGB()
	defer coregraphics.CGColorSpaceRelease(cs)
	ctx := coregraphics.CGBitmapContextCreate(nil, uintptr(w), uintptr(h), 8, uintptr(w*4), cs,
		coregraphics.CGBitmapInfo(coregraphics.KCGImageAlphaPremultipliedLast))
	if ctx == 0 {
		return 0, fmt.Errorf("create bitmap context")
	}
	defer coregraphics.CGContextRelease(ctx)
	fill := func(r, g, b, a, x, y, rw, rh float64, ellipse bool) {
		coregraphics.CGContextSetRGBFillColor(ctx, r, g, b, a)
		rc := corefoundation.CGRect{Origin: corefoundation.CGPoint{X: x, Y: y}, Size: corefoundation.CGSize{Width: rw, Height: rh}}
		if ellipse {
			coregraphics.CGContextFillEllipseInRect(ctx, rc)
		} else {
			coregraphics.CGContextFillRect(ctx, rc)
		}
	}
	fill(0.88, 0.91, 0.95, 1, 0, 0, float64(w), float64(h), false)
	fill(0.78, 0.82, 0.87, 1, 0, 0, float64(w), float64(h)*0.28, false)
	fill(0.55, 0.59, 0.65, 0.55, 165, 105, 310, 48, true)
	coregraphics.CGContextSetRGBStrokeColor(ctx, 0.82, 0.20, 0.16, 1)
	coregraphics.CGContextSetLineWidth(ctx, 30)
	coregraphics.CGContextStrokeEllipseInRect(ctx, corefoundation.CGRect{
		Origin: corefoundation.CGPoint{X: 395, Y: 205}, Size: corefoundation.CGSize{Width: 115, Height: 170},
	})
	fill(0.85, 0.22, 0.18, 1, 190, 130, 250, 300, false)
	fill(0.94, 0.42, 0.36, 0.55, 215, 150, 42, 260, false)
	fill(0.22, 0.12, 0.08, 1, 190, 405, 250, 50, true)
	if img := coregraphics.CGBitmapContextCreateImage(ctx); img != 0 {
		return img, nil
	}
	return 0, fmt.Errorf("create cgimage")
}

func renderGoImage(ctx coreimage.CIContext, img coreimage.ICIImage, rect corefoundation.CGRect, cs coregraphics.CGColorSpaceRef) (image.Image, error) {
	cgImg := ctx.CreateCGImageFromRectFormatColorSpace(img, rect, coreimage.CIFormat(coreimage.KCIFormatBGRA8), cs)
	if cgImg == 0 {
		return nil, fmt.Errorf("create cgimage from coreimage")
	}
	defer coregraphics.CGImageRelease(cgImg)
	return capture.GoImageFromCGImage(cgImg, 0)
}

func writePNG(path string, img image.Image) (int, error) {
	data, err := capture.EncodePNG(img)
	if err != nil {
		return 0, err
	}
	return len(data), os.WriteFile(path, data, 0o644)
}

func foregroundCoverage(img image.Image) float64 {
	b, fg := img.Bounds(), 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0x1000 {
				fg++
			}
		}
	}
	return 100 * float64(fg) / float64(b.Dx()*b.Dy())
}
