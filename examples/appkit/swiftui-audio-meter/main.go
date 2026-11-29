//go:build darwin

// Command swiftui-audio-meter demonstrates x/duplexaudio host probing,
// full-duplex RMS metering, and instant barge-in flush-to-silence inside an
// AppKit window (optionally hosting a SwiftUI view via x/swiftui) or headless.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math"
	"runtime"
	"time"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/dispatch"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/x/duplexaudio"
	"github.com/tmc/apple/x/swiftui"
)

func init() { runtime.LockOSThread() }

func main() {
	headless := flag.Bool("headless", false, "run probe + loopback barge-in meter on stdout and exit")
	uiDir := flag.String("ui-dir", "", "optional SwiftUI package directory to host via x/swiftui")
	product := flag.String("product", "ExampleAppUI", "SwiftUI dynamic library product name")
	factory := flag.String("factory", "ExampleAppUIBridge", "SwiftUI ObjC factory class name")
	flag.Parse()

	caps := duplexaudio.Probe()
	eng, err := duplexaudio.NewEngine(duplexaudio.Config{
		SampleRate: 24000, Channels: 1, Workgroup: true,
		Mode: duplexaudio.ModeLoopback, LoopbackEcho: true,
	})
	if err != nil {
		log.Fatalf("swiftui-audio-meter: new engine: %v", err)
	}
	defer eng.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := eng.Start(ctx); err != nil {
		log.Fatalf("swiftui-audio-meter: start engine: %v", err)
	}

	tone := makeTone(24000, 440, 2048)
	if *headless {
		eng.WritePlayback(tone)
		time.Sleep(30 * time.Millisecond)
		buf := make([]float32, 512)
		n := eng.ReadCapture(buf)
		fmt.Printf("devices=%d mic=%s vpIO=%v sysTap=%v workgroup=%v\n",
			len(caps.Devices), caps.MicPermission, caps.VoiceProcessingIOAvailable,
			caps.SystemTapAvailable, caps.WorkgroupAvailable)
		fmt.Printf("captured=%d rms=%.4f bargeIn=%v\n", n, rms(buf[:n]), eng.BargeIn())
		return
	}

	var host *swiftui.HostedViewController
	var window appkit.NSWindow
	app := appkit.GetNSApplicationClass().SharedApplication()
	app.SetActivationPolicy(appkit.NSApplicationActivationPolicyRegular)
	app.SetDelegate(appkit.NewNSApplicationDelegate(appkit.NSApplicationDelegateConfig{
		ShouldTerminateAfterLastWindowClosed: func(_ appkit.NSApplication) bool { return true },
		DidFinishLaunching: func(_ foundation.NSNotification) {
			window = appkit.NewWindowWithContentRectStyleMaskBackingDefer(
				corefoundation.CGRect{Size: corefoundation.CGSize{Width: 520, Height: 200}},
				appkit.NSWindowStyleMaskTitled|appkit.NSWindowStyleMaskClosable|appkit.NSWindowStyleMaskResizable,
				appkit.NSBackingStoreBuffered, false,
			)
			window.SetTitle("SwiftUI Audio Meter")
			window.Center()
			if *uiDir != "" {
				bridge, err := swiftui.Open(swiftui.Config{Dir: *uiDir, Product: *product, FactoryClass: *factory})
				if err != nil {
					log.Fatalf("swiftui-audio-meter: open swiftui: %v", err)
				}
				if host, err = bridge.NewViewController(); err != nil {
					log.Fatalf("swiftui-audio-meter: view controller: %v", err)
				}
				window.SetContentViewController(host)
			} else {
				attachMeterUI(ctx, window, caps, eng, tone)
			}
			window.MakeKeyAndOrderFront(nil)
			app.Activate()
		},
		WillTerminate: func(_ foundation.NSNotification) {
			cancel()
			if host != nil {
				host.Release()
			}
		},
	}))
	app.Run()
}

func attachMeterUI(ctx context.Context, window appkit.NSWindow, caps duplexaudio.HostCapabilities, eng *duplexaudio.Engine, tone []float32) {
	content := appkit.NSViewFromID(window.ContentView().GetID())
	rect := func(x, y, w, h float64) corefoundation.CGRect {
		return corefoundation.CGRect{Origin: corefoundation.CGPoint{X: x, Y: y}, Size: corefoundation.CGSize{Width: w, Height: h}}
	}
	header := appkit.NewTextFieldLabelWithString(fmt.Sprintf("Devices: %d | Mic: %s | VP-IO: %v | Workgroup: %v",
		len(caps.Devices), caps.MicPermission, caps.VoiceProcessingIOAvailable, caps.WorkgroupAvailable))
	header.SetFrame(rect(20, 145, 480, 24))
	content.AddSubview(header)

	meter := appkit.NewTextFieldLabelWithString("RMS: 0.0000 | Barge-In: --")
	meter.SetFrame(rect(20, 100, 480, 26))
	content.AddSubview(meter)

	btn := appkit.NewButtonWithFrame(rect(20, 36, 160, 32))
	btn.SetTitle("Trigger Barge-In")
	btn.SetActionHandler(func() {
		meter.SetStringValue(fmt.Sprintf("RMS: 0.0000 | Barge-In flushed in %v", eng.BargeIn()))
	})
	content.AddSubview(btn)

	go func() {
		t, buf := time.NewTicker(100*time.Millisecond), make([]float32, 512)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				eng.WritePlayback(tone[:256])
				n := eng.ReadCapture(buf)
				lvl, st := rms(buf[:n]), eng.Stats()
				dispatch.MainQueue().Async(func() {
					meter.SetStringValue(fmt.Sprintf("RMS: %.4f | Callbacks: %d | Last Barge-In: %v", lvl, st.RenderCallbacks, st.LastBargeInLatency))
				})
			}
		}
	}()
}

func makeTone(sr int, freq float64, n int) []float32 {
	out := make([]float32, n)
	for i := range out {
		out[i] = float32(0.5 * math.Sin(2*math.Pi*freq*float64(i)/float64(sr)))
	}
	return out
}

func rms(samples []float32) float64 {
	var sum float64
	for _, s := range samples {
		sum += float64(s) * float64(s)
	}
	if len(samples) == 0 {
		return 0
	}
	return math.Sqrt(sum / float64(len(samples)))
}
