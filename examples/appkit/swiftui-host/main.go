//go:build darwin

// Command swiftui-host loads a Swift package that defines SwiftUI content and
// hosts it inside an AppKit window.
package main

import (
	"flag"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/x/swiftui"
)

var (
	uiDirFlag = flag.String("ui-dir", "", "path to the SwiftUI package directory (optional when built with -tags swiftui_embed)")
	window    appkit.NSWindow
	host      *swiftui.HostedViewController
)

func init() { runtime.LockOSThread() }

func main() {
	flag.Parse()

	app := appkit.GetNSApplicationClass().SharedApplication()
	app.SetActivationPolicy(appkit.NSApplicationActivationPolicyRegular)

	delegate := appkit.NewNSApplicationDelegate(appkit.NSApplicationDelegateConfig{
		ShouldTerminateAfterLastWindowClosed: func(_ appkit.NSApplication) bool { return true },
		DidFinishLaunching: func(_ foundation.NSNotification) {
			buildWindow(app)
		},
		WillTerminate: func(_ foundation.NSNotification) {
			if host != nil {
				host.Release()
				host = nil
			}
		},
	})
	app.SetDelegate(delegate)
	app.Run()
}

func buildWindow(app appkit.NSApplication) {
	window = appkit.NewWindowWithContentRectStyleMaskBackingDefer(
		corefoundation.CGRect{
			Origin: corefoundation.CGPoint{X: 0, Y: 0},
			Size:   corefoundation.CGSize{Width: 720, Height: 420},
		},
		appkit.NSWindowStyleMaskTitled|
			appkit.NSWindowStyleMaskClosable|
			appkit.NSWindowStyleMaskMiniaturizable|
			appkit.NSWindowStyleMaskResizable,
		appkit.NSBackingStoreBuffered,
		false,
	)
	window.SetTitle("SwiftUI Host")
	window.SetMinSize(corefoundation.CGSize{Width: 560, Height: 320})
	window.Center()

	embedded := embeddedExampleAppUI()
	uiDir := resolveUIDir(*uiDirFlag, len(embedded) > 0)
	if uiDir == "" && len(embedded) == 0 {
		log.Fatal("swiftui-host: UI package directory not found; pass -ui-dir, run from the repo/example directory, or build with `go generate && go install -tags swiftui_embed`")
	}

	bridge, err := swiftui.Open(swiftui.Config{
		Dir:             uiDir,
		Product:         "ExampleAppUI",
		FactoryClass:    "ExampleAppUIBridge",
		EmbeddedLibrary: embedded,
	})
	if err != nil {
		log.Fatalf("open swift package: %v", err)
	}
	host, err = bridge.NewViewController()
	if err != nil {
		log.Fatalf("create hosting controller: %v", err)
	}

	window.SetContentViewController(host)
	window.MakeKeyAndOrderFront(nil)
	app.Activate()
}

func resolveUIDir(flagDir string, hasEmbedded bool) string {
	if flagDir != "" {
		return flagDir
	}
	if hasEmbedded {
		return ""
	}
	candidates := []string{
		"ui",
		filepath.Join("examples", "appkit", "swiftui-host", "ui"),
	}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), "ui"))
	}
	for _, dir := range candidates {
		if hasSwiftPackage(dir) {
			return dir
		}
	}
	return ""
}

func hasSwiftPackage(dir string) bool {
	if _, err := os.Stat(filepath.Join(dir, "Package.swift")); err == nil {
		return true
	}
	if _, err := os.Stat(filepath.Join(dir, "libExampleAppUI.dylib")); err == nil {
		return true
	}
	return false
}
