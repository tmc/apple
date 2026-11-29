//go:build darwin

// Command webkit-pdf-snap renders HTML/CSS/SVG or a URL headlessly with WebKit
// to a vector PDF and PNG snapshot, then verifies the output using PDFKit and
// Vision OCR—without Chrome or Playwright.
//
// Usage:
//
//	webkit-pdf-snap [-url URL | -html file.html] [-pdf out.pdf] [-png out.png]
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unsafe"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/pdfkit"
	"github.com/tmc/apple/vision"
	"github.com/tmc/apple/webkit"
)

const defaultHTML = `<!doctype html><html><head><meta charset="utf-8"><style>
body{margin:0;padding:36px;background:#0f172a;color:#f8fafc;font:16px -apple-system,sans-serif}
.card{background:#1e293b;border:1px solid #334155;border-radius:16px;padding:32px;max-width:680px}
.tag{display:inline-block;background:#0ea5e9;color:#082f49;font-weight:700;padding:4px 10px;border-radius:999px;font-size:12px}
h1{margin:14px 0 8px;font-size:28px;letter-spacing:-.02em}
p{margin:0 0 20px;color:#cbd5e1;line-height:1.5}
.row{display:flex;gap:16px;align-items:center}
.metric{flex:1;background:#0f172a;border-radius:10px;padding:14px}
.val{font-size:22px;font-weight:700;color:#38bdf8}.lbl{font-size:12px;color:#94a3b8}
</style></head><body><div class="card">
<span class="tag">ZERO-CGO MACOS</span>
<h1>WebKit Headless PDF &amp; Snapshot</h1>
<p>Rendered offline via WKWebView, inspected with PDFKit, and verified by Vision OCR.</p>
<div class="row">
<svg width="110" height="72" viewBox="0 0 110 72"><rect width="110" height="72" rx="10" fill="#0f172a"/>
<polyline points="12,56 36,40 58,46 82,22 98,14" fill="none" stroke="#38bdf8" stroke-width="4" stroke-linecap="round"/></svg>
<div class="metric"><div class="val">Vector PDF</div><div class="lbl">WKPDFConfiguration</div></div>
<div class="metric"><div class="val">Vision OCR</div><div class="lbl">Round-Trip Verified</div></div>
</div></div></body></html>`

func main() {
	runtime.LockOSThread()
	urlStr := flag.String("url", "", "URL to render (default: built-in HTML+SVG card)")
	htmlPath := flag.String("html", "", "local HTML file to render")
	pdfOut := flag.String("pdf", "", "output PDF path (default: temp dir)")
	pngOut := flag.String("png", "", "output PNG snapshot path (default: temp dir)")
	width := flag.Float64("width", 760, "viewport width in points")
	height := flag.Float64("height", 360, "viewport height in points")
	flag.Parse()

	if *pdfOut == "" || *pngOut == "" {
		dir, err := os.MkdirTemp("", "webkit-pdf-snap-*")
		if err != nil {
			fatalf("temp dir: %v", err)
		}
		if *pdfOut == "" {
			*pdfOut = filepath.Join(dir, "render.pdf")
		}
		if *pngOut == "" {
			*pngOut = filepath.Join(dir, "snapshot.png")
		}
	}

	html, source := defaultHTML, "inline HTML+SVG card"
	if *urlStr != "" {
		source = *urlStr
	} else if *htmlPath != "" {
		b, err := os.ReadFile(*htmlPath)
		if err != nil {
			fatalf("read html: %v", err)
		}
		html, source = string(b), *htmlPath
	}

	app := appkit.GetNSApplicationClass().SharedApplication()
	app.SetActivationPolicy(appkit.NSApplicationActivationPolicyProhibited)
	frame := corefoundation.CGRect{Size: corefoundation.CGSize{Width: *width, Height: *height}}
	webView := webkit.NewWebViewWithFrameConfiguration(frame, webkit.NewWKWebViewConfiguration())
	start := time.Now()
	var pdfDone, snapDone bool
	var pdfSummary, snapSummary string

	finish := func(err error) {
		if err != nil {
			fatalf("%v", err)
		}
		if pdfDone && snapDone {
			fmt.Printf("Source: %s (%.0fx%.0f, %s)\n%s\n%s\n",
				source, *width, *height, time.Since(start).Round(time.Millisecond), pdfSummary, snapSummary)
			app.Terminate(nil)
		}
	}

	delegate := webkit.NewWKNavigationDelegate(webkit.WKNavigationDelegateConfig{
		WebViewDidFinishNavigation: func(w webkit.WKWebView, _ webkit.WKNavigation) {
			pdfCfg := webkit.NewWKPDFConfiguration()
			pdfCfg.SetRect(frame)
			w.CreatePDFWithConfigurationCompletionHandler(pdfCfg, func(data *foundation.NSData, err error) {
				if err != nil {
					finish(fmt.Errorf("create pdf: %w", err))
				}
				raw := nsDataBytes(*data)
				if err := os.WriteFile(*pdfOut, raw, 0o644); err != nil {
					finish(fmt.Errorf("write pdf: %w", err))
				}
				doc := pdfkit.NewPDFDocumentWithData(*data)
				pdfSummary = fmt.Sprintf("PDF:    %s (%d bytes, %d page(s), %d text chars via PDFKit)",
					*pdfOut, len(raw), doc.PageCount(), len(strings.TrimSpace(doc.String())))
				pdfDone = true
				finish(nil)
			})
			snapCfg := webkit.NewWKSnapshotConfiguration()
			snapCfg.SetRect(frame)
			w.TakeSnapshotWithConfigurationCompletionHandler(snapCfg, func(img *appkit.NSImage, err error) {
				if err != nil {
					finish(fmt.Errorf("take snapshot: %w", err))
				}
				cgImg := img.CGImageForProposedRectContextHints(nil, nil, nil)
				if cgImg == 0 {
					finish(fmt.Errorf("snapshot produced nil CGImage"))
				}
				raw := nsDataBytes(appkit.NewBitmapImageRepWithCGImage(cgImg).
					RepresentationUsingTypeProperties(appkit.NSBitmapImageFileTypePNG, nil))
				if err := os.WriteFile(*pngOut, raw, 0o644); err != nil {
					finish(fmt.Errorf("write png: %w", err))
				}
				lines, err := recognizeText(cgImg)
				if err != nil {
					finish(fmt.Errorf("vision ocr: %w", err))
				}
				snapSummary = fmt.Sprintf("PNG:    %s (%d bytes, %dx%d)\nOCR:    %d lines recognized -> %q",
					*pngOut, len(raw), coregraphics.CGImageGetWidth(cgImg), coregraphics.CGImageGetHeight(cgImg),
					len(lines), strings.Join(lines, " | "))
				snapDone = true
				finish(nil)
			})
		},
		WebViewDidFailNavigationWithError: func(_ webkit.WKWebView, _ webkit.WKNavigation, e foundation.NSError) {
			finish(fmt.Errorf("navigation failed: %s", e.LocalizedDescription()))
		},
		WebViewDidFailProvisionalNavigationWithError: func(_ webkit.WKWebView, _ webkit.WKNavigation, e foundation.NSError) {
			finish(fmt.Errorf("load failed: %s", e.LocalizedDescription()))
		},
	})
	webView.SetNavigationDelegate(delegate)
	if *urlStr != "" {
		u := foundation.NewURLWithString(*urlStr)
		if u.GetID() == 0 {
			fatalf("invalid URL: %s", *urlStr)
		}
		webView.LoadRequest(foundation.NewURLRequestWithURL(u))
	} else {
		webView.LoadHTMLStringBaseURL(html, foundation.NSURL{})
	}
	app.Run()
}

func recognizeText(cgImg coregraphics.CGImageRef) ([]string, error) {
	handler := vision.NewImageRequestHandlerWithCGImageOptions(cgImg, nil)
	req := vision.NewVNRecognizeTextRequest()
	req.SetRecognitionLevel(vision.VNRequestTextRecognitionLevelAccurate)
	if ok, err := handler.PerformRequestsError([]vision.VNRequest{req.VNImageBasedRequest.VNRequest}); err != nil || !ok {
		return nil, fmt.Errorf("perform OCR: %v", err)
	}
	var lines []string
	for _, obs := range req.Results() {
		if top := vision.VNRecognizedTextObservationFromID(obs.ID).TopCandidates(1); len(top) > 0 {
			lines = append(lines, top[0].String())
		}
	}
	return lines, nil
}

func nsDataBytes(d foundation.NSData) []byte {
	if n := int(d.Length()); n > 0 && d.Bytes() != nil {
		out := make([]byte, n)
		copy(out, unsafe.Slice((*byte)(d.Bytes()), n))
		return out
	}
	return nil
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "webkit-pdf-snap: "+format+"\n", args...)
	os.Exit(1)
}
