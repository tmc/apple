//go:build darwin

// Command spritekit-sound-physics is a 60fps Metal SpriteKit physics/particle
// visualizer driven by Accelerate vDSP FFT bands from an AVFAudio groove.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"sync/atomic"
	"unsafe"

	"github.com/tmc/apple/accelerate"
	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/spritekit"
)

const width, height, sampleRate, fftLog2, fftSize, numBands = 640, 480, 44100.0, 10, 1024, 8

func must[T any](v T, err error) T {
	if err != nil {
		fmt.Fprintf(os.Stderr, "spritekit-sound-physics: %v\n", err)
		os.Exit(1)
	}
	return v
}

func main() {
	headless := flag.Bool("headless", false, "render offscreen via Metal SKRenderer")
	frames := flag.Int("frames", 30, "frames to simulate in -headless mode")
	outPath := flag.String("out", "", "optional PNG output path (with -headless)")
	flag.Parse()

	format := avfaudio.NewAudioFormatStandardFormatWithSampleRateChannels(sampleRate, 2)
	engine, player := setupGroove(format)
	setup := accelerate.VDSP_create_fftsetup(fftLog2, 0)
	defer accelerate.VDSP_destroy_fftsetup(setup)
	analyze := makeFFT(setup)
	if *headless {
		runHeadless(engine, player, format, analyze, *frames, *outPath)
		return
	}
	var latest atomic.Pointer[[numBands]float32]
	engine.MainMixerNode().InstallTapOnBusBufferSizeFormatBlock(0, fftSize, format, func(buf *avfaudio.AVAudioPCMBuffer, _ *avfaudio.AVAudioTime) {
		if buf != nil && buf.FrameLength() >= fftSize {
			b := analyze(unsafe.Slice(*(**float32)(buf.FloatChannelData()), int(buf.FrameLength())))
			latest.Store(&b)
		}
	})
	must(engine.StartAndReturnError())
	player.Play()
	appkit.RunApp(func(app appkit.NSApplication, _ appkit.NSApplicationDelegateObject) {
		win := appkit.NewWindowWithContentRectStyleMaskBackingDefer(
			corefoundation.CGRect{Size: corefoundation.CGSize{Width: width, Height: height}},
			appkit.NSWindowStyleMaskTitled|appkit.NSWindowStyleMaskClosable, appkit.NSBackingStoreBuffered, false)
		win.SetTitle("SpriteKit Sound Physics")
		view := spritekit.NewSKView()
		win.SetContentView(view.NSView)
		scene, apply := buildScene()
		scene.SetDelegate(spritekit.NewSKSceneDelegate(spritekit.SKSceneDelegateConfig{UpdateForScene: func(_ foundation.NSTimeInterval, _ spritekit.SKScene) {
			if b := latest.Load(); b != nil {
				apply(*b)
			}
		}}))
		view.PresentScene(scene)
		win.MakeKeyAndOrderFront(nil)
		app.Activate()
	})
}

func makeFFT(setup accelerate.FFTSetup) func([]float32) [numBands]float32 {
	win, tmp := make([]float32, fftSize), make([]float32, fftSize)
	re, im, mg := make([]float32, fftSize/2), make([]float32, fftSize/2), make([]float32, fftSize/2)
	accelerate.VDSP_hann_window(win, fftSize, 0)
	edges := [numBands + 1]int{1, 3, 6, 12, 24, 48, 96, 192, fftSize / 2}
	return func(samples []float32) (bands [numBands]float32) {
		accelerate.VDSP_vmul(samples[:fftSize], 1, win, 1, tmp, 1, fftSize)
		for i := range re {
			re[i], im[i] = tmp[2*i], tmp[2*i+1]
		}
		sp := accelerate.DSPSplitComplex{Realp: &re[0], Imagp: &im[0]}
		accelerate.VDSP_fft_zrip(setup, &sp, 1, fftLog2, 1)
		accelerate.VDSP_zvabs(&sp, 1, mg, 1, fftSize/2)
		for b := range bands {
			var sum float32
			for _, v := range mg[edges[b]:edges[b+1]] {
				sum += v
			}
			bands[b] = float32(math.Min(1, math.Log1p(float64(sum)/float64(edges[b+1]-edges[b])*0.25)/3.5))
		}
		return bands
	}
}

func setupGroove(format avfaudio.AVAudioFormat) (avfaudio.AVAudioEngine, avfaudio.AVAudioPlayerNode) {
	engine, player, n := avfaudio.NewAVAudioEngine(), avfaudio.NewAVAudioPlayerNode(), int(sampleRate*2)
	engine.AttachNode(player)
	engine.ConnectToFormat(player, engine.MainMixerNode(), format)
	buf := avfaudio.NewAudioPCMBufferWithPCMFormatFrameCapacity(format, avfaudio.AVAudioFrameCount(n))
	buf.SetFrameLength(avfaudio.AVAudioFrameCount(n))
	chs, arp := unsafe.Slice((**float32)(buf.FloatChannelData()), 2), [4]float64{220, 277.18, 329.63, 440}
	l, r := unsafe.Slice(chs[0], n), unsafe.Slice(chs[1], n)
	for i := range n {
		t, beat := float64(i)/sampleRate, math.Mod(float64(i)/sampleRate*2, 1)
		s := float32(math.Sin(2*math.Pi*(45+95*math.Exp(-beat*18))*beat)*math.Exp(-beat*8)*0.55 +
			math.Sin(2*math.Pi*5800*t+math.Sin(t*3100)*3)*math.Exp(-math.Mod(t*4, 1)*28)*0.2 +
			(math.Sin(2*math.Pi*arp[int(t*4)%4]*t)+0.5*math.Sin(4*math.Pi*arp[int(t*4)%4]*t))*0.22)
		l[i], r[i] = s, s
	}
	player.ScheduleBufferAtTimeOptionsCompletionHandler(buf, nil, avfaudio.AVAudioPlayerNodeBufferLoops, func() {})
	return engine, player
}

func buildScene() (spritekit.SKScene, func([numBands]float32)) {
	bounds := corefoundation.CGRect{Size: corefoundation.CGSize{Width: width, Height: height}}
	scene, em := spritekit.NewSceneWithSize(bounds.Size), spritekit.NewSKEmitterNode()
	scene.SetPhysicsBody(spritekit.NewPhysicsBodyWithEdgeLoopFromRect(bounds))
	scene.PhysicsWorld().SetGravity(corefoundation.CGVector{Dx: 0, Dy: -7})
	var orbs [numBands]spritekit.SKShapeNode
	for i := range orbs {
		orb, body := spritekit.NewShapeNodeWithCircleOfRadius(24), spritekit.NewPhysicsBodyWithCircleOfRadius(24)
		orb.SetFillColor(appkit.NewColorWithCalibratedHueSaturationBrightnessAlpha(float64(i)/numBands, 0.85, 0.95, 1))
		orb.SetPosition(corefoundation.CGPoint{X: float64(i+1) * width / (numBands + 1), Y: 140 + float64(i%3)*50})
		body.SetRestitution(0.84)
		orb.SetPhysicsBody(body)
		scene.AddChild(orb.SKNode)
		orbs[i] = orb
	}
	em.SetPosition(corefoundation.CGPoint{X: width / 2, Y: 28})
	em.SetParticleLifetime(1.4)
	em.SetParticleSize(corefoundation.CGSize{Width: 6, Height: 6})
	scene.AddChild(em.SKNode)
	return scene, func(bands [numBands]float32) {
		for i, b := range bands {
			orbs[i].SetScale(0.85 + float64(b)*0.65)
			if b > 0.12 {
				orbs[i].PhysicsBody().ApplyImpulse(corefoundation.CGVector{Dx: (float64(i%3) - 1) * 0.5, Dy: float64(b) * 16})
			}
		}
		energy := float64(bands[0] + bands[1] + bands[2])
		em.SetParticleBirthRate(30 + energy*90)
		em.SetParticleSpeed(120 + energy*140)
	}
}

func runHeadless(engine avfaudio.AVAudioEngine, player avfaudio.AVAudioPlayerNode, format avfaudio.AVAudioFormat, analyze func([]float32) [numBands]float32, frames int, outPath string) {
	must(engine.EnableManualRenderingModeFormatMaximumFrameCountError(avfaudio.AVAudioEngineManualRenderingModeOffline, format, fftSize))
	must(engine.StartAndReturnError())
	defer engine.Stop()
	player.Play()
	scene, apply := buildScene()
	dev := metal.MTLCreateSystemDefaultDevice()
	queue, renderer := dev.NewCommandQueue(), spritekit.NewRendererWithDevice(dev)
	renderer.SetScene(scene)
	td := metal.GetMTLTextureDescriptorClass().Texture2DDescriptorWithPixelFormatWidthHeightMipmapped(metal.MTLPixelFormatRGBA8Unorm, width, height, false)
	td.SetUsage(metal.MTLTextureUsageRenderTarget)
	td.SetStorageMode(metal.MTLStorageModeShared)
	tex, rpd := dev.NewTextureWithDescriptor(td), metal.NewMTLRenderPassDescriptor()
	att := rpd.ColorAttachments().ObjectAtIndexedSubscript(0)
	att.SetTexture(tex)
	att.SetLoadAction(metal.MTLLoadActionClear)
	audioBuf, vp := avfaudio.NewAudioPCMBufferWithPCMFormatFrameCapacity(format, fftSize), corefoundation.CGRect{Size: corefoundation.CGSize{Width: width, Height: height}}
	var peaks [numBands]float32
	for f := range frames {
		must(engine.RenderOfflineToBufferError(fftSize, audioBuf))
		bands := analyze(unsafe.Slice(*(**float32)(audioBuf.FloatChannelData()), int(audioBuf.FrameLength())))
		for i, b := range bands {
			peaks[i] = max(peaks[i], b)
		}
		apply(bands)
		renderer.UpdateAtTime(foundation.NSTimeInterval(float64(f) / 60.0))
		cb := queue.CommandBuffer()
		renderer.RenderWithViewportCommandBufferRenderPassDescriptor(vp, cb, rpd)
		cb.Commit()
		cb.WaitUntilCompleted()
	}
	img, nonBg := image.NewRGBA(image.Rect(0, 0, width, height)), 0
	tex.GetBytesBytesPerRowFromRegionMipmapLevel(unsafe.Pointer(&img.Pix[0]), width*4, metal.MTLRegion{Size: metal.MTLSize{Width: width, Height: height, Depth: 1}}, 0)
	for i := 0; i < len(img.Pix); i += 4 {
		if img.Pix[i]|img.Pix[i+1]|img.Pix[i+2] > 24 {
			nonBg++
		}
	}
	fmt.Printf("rendered %d Metal frames (%dx%d), active pixels=%d (%.1f%%), peak FFT bands=%.2f\n",
		frames, width, height, nonBg, 100*float64(nonBg)/float64(width*height), peaks)
	if outPath != "" {
		f := must(os.Create(outPath))
		defer f.Close()
		must(0, png.Encode(f, img))
	}
}
