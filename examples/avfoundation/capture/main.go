// Command capture saves a camera frame as PNG and one second of microphone
// audio as WAV using AVFoundation capture outputs.
//
// Run it from a terminal with Camera and Microphone access granted to that
// terminal. macOS prompts for access on the first run.
package main

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/png"
	"log"
	"math"
	"os"
	"time"
	"unsafe"

	"github.com/tmc/apple/avfoundation"
	"github.com/tmc/apple/coreaudiotypes"
	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/corevideo"
	"github.com/tmc/apple/dispatch"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

func main() {
	if err := capture(); err != nil {
		log.Fatal(err)
	}
}

func capture() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	devices := avfoundation.GetAVCaptureDeviceClass()
	for _, media := range []avfoundation.AVMediaType{avfoundation.AVMediaTypes.Video, avfoundation.AVMediaTypes.Audio} {
		ok, err := devices.RequestAccessForMediaType(ctx, media)
		if err != nil {
			return fmt.Errorf("request %s access: %w", media, err)
		}
		if !ok {
			return fmt.Errorf("%s access denied; grant permission in System Settings > Privacy & Security", media)
		}
	}

	videoDevice := devices.DefaultDeviceWithMediaType(avfoundation.AVMediaTypes.Video)
	audioDevice := devices.DefaultDeviceWithMediaType(avfoundation.AVMediaTypes.Audio)
	if videoDevice.ID == 0 || audioDevice.ID == 0 {
		return errors.New("camera or microphone is unavailable")
	}
	deviceInputs := avfoundation.GetAVCaptureDeviceInputClass()
	videoInput, err := deviceInputs.DeviceInputWithDeviceError(videoDevice)
	if err != nil {
		return fmt.Errorf("create camera input: %w", err)
	}
	audioInput, err := deviceInputs.DeviceInputWithDeviceError(audioDevice)
	if err != nil {
		return fmt.Errorf("create microphone input: %w", err)
	}

	session := avfoundation.NewAVCaptureSession()
	if !session.CanAddInput(videoInput) || !session.CanAddInput(audioInput) {
		return errors.New("capture session cannot add camera or microphone input")
	}
	session.AddInput(videoInput)
	session.AddInput(audioInput)

	videoOutput := avfoundation.NewAVCaptureVideoDataOutput()
	settings := foundation.GetNSDictionaryClass().DictionaryWithObjectsForKeys(
		[]objectivec.IObject{foundation.NewNumberWithUnsignedInt(uint32(corevideo.KCVPixelFormatType_32BGRA))},
		[]objectivec.IObject{foundation.NSStringFromID(objc.String(corevideo.KCVPixelBufferPixelFormatTypeKey))},
	)
	videoOutput.SetVideoSettings(settings)
	audioOutput := avfoundation.NewAVCaptureAudioDataOutput()
	if !session.CanAddOutput(videoOutput) || !session.CanAddOutput(audioOutput) {
		return errors.New("capture session cannot add video or audio output")
	}
	started := time.Now()
	frames := make(chan image.Image, 1)
	audio := make(chan audioChunk, 32)
	captureErr := make(chan error, 2)
	videoDelegate := avfoundation.NewAVCaptureVideoDataOutputSampleBufferDelegate(avfoundation.AVCaptureVideoDataOutputSampleBufferDelegateConfig{
		CaptureOutputDidOutputSampleBufferFromConnection: func(_ avfoundation.AVCaptureOutput, sample coremedia.CMSampleBufferRef, _ avfoundation.AVCaptureConnection) {
			if time.Since(started) < 500*time.Millisecond {
				return
			}
			img, err := frameImage(sample)
			if err != nil {
				select {
				case captureErr <- fmt.Errorf("read camera frame: %w", err):
				default:
				}
				return
			}
			if img != nil {
				select {
				case frames <- img:
				default:
				}
			}
		},
	})
	audioDelegate := avfoundation.NewAVCaptureAudioDataOutputSampleBufferDelegate(avfoundation.AVCaptureAudioDataOutputSampleBufferDelegateConfig{
		CaptureOutputDidOutputSampleBufferFromConnection: func(_ avfoundation.AVCaptureOutput, sample coremedia.CMSampleBufferRef, _ avfoundation.AVCaptureConnection) {
			chunk, err := samplePCM(sample)
			if err != nil {
				select {
				case captureErr <- fmt.Errorf("read microphone samples: %w", err):
				default:
				}
				return
			}
			select {
			case audio <- chunk:
			case <-ctx.Done():
			}
		},
	})
	queue := dispatch.QueueCreate("capture.example")
	videoOutput.SetSampleBufferDelegateQueue(videoDelegate, queue)
	audioOutput.SetSampleBufferDelegateQueue(audioDelegate, queue)
	session.AddOutput(videoOutput)
	session.AddOutput(audioOutput)
	session.StartRunning()
	defer func() {
		cancel()
		session.StopRunning()
	}()

	var img image.Image
	var pcm []byte
	var audioRate uint32
	var audioChannels uint16
	var audioFrames int
	for img == nil || audioRate == 0 || audioFrames < int(audioRate) {
		select {
		case img = <-frames:
		case chunk := <-audio:
			if audioRate == 0 {
				audioRate, audioChannels = chunk.rate, chunk.channels
			}
			if chunk.rate != audioRate || chunk.channels != audioChannels {
				return errors.New("microphone format changed during capture")
			}
			pcm = append(pcm, chunk.pcm...)
			audioFrames += chunk.frames
			if audioFrames >= int(audioRate) {
				pcm = pcm[:int(audioRate)*int(audioChannels)*2]
			}
		case err := <-captureErr:
			return err
		case <-ctx.Done():
			return fmt.Errorf("wait for camera and microphone: %w", ctx.Err())
		}
	}
	if err := writePNG("camera.png", img); err != nil {
		return err
	}
	wav := makeWAV(audioChannels, audioRate, pcm)
	if err := os.WriteFile("mic.wav", wav, 0o644); err != nil {
		return fmt.Errorf("write mic.wav: %w", err)
	}
	fmt.Println("wrote camera.png and mic.wav")
	return nil
}

func frameImage(sample coremedia.CMSampleBufferRef) (image.Image, error) {
	pb := corevideo.CVPixelBufferRef(coremedia.CMSampleBufferGetImageBuffer(sample))
	if pb == 0 {
		return nil, errors.New("video sample has no image buffer")
	}
	const readOnly = corevideo.KCVPixelBufferLock_ReadOnly
	if status := corevideo.CVPixelBufferLockBaseAddress(pb, readOnly); status != 0 {
		return nil, fmt.Errorf("lock camera frame: CVReturn %d", status)
	}
	defer corevideo.CVPixelBufferUnlockBaseAddress(pb, readOnly)
	w, h := int(corevideo.CVPixelBufferGetWidth(pb)), int(corevideo.CVPixelBufferGetHeight(pb))
	format := corevideo.CVPixelBufferGetPixelFormatType(pb)
	if format == fourCC("BGRA") {
		stride := int(corevideo.CVPixelBufferGetBytesPerRow(pb))
		base := corevideo.CVPixelBufferGetBaseAddress(pb)
		if base == nil || stride < 4*w {
			return nil, errors.New("invalid BGRA camera frame")
		}
		rgba := image.NewRGBA(image.Rect(0, 0, w, h))
		data := unsafe.Slice((*byte)(base), stride*h)
		for y := range h {
			for x := range w {
				src, dst := y*stride+4*x, y*rgba.Stride+4*x
				rgba.Pix[dst], rgba.Pix[dst+1], rgba.Pix[dst+2], rgba.Pix[dst+3] = data[src+2], data[src+1], data[src], data[src+3]
			}
		}
		return rgba, nil
	}
	if format != fourCC("420v") && format != fourCC("420f") || !corevideo.CVPixelBufferIsPlanar(pb) || corevideo.CVPixelBufferGetPlaneCount(pb) != 2 {
		return nil, fmt.Errorf("unsupported camera pixel format %#x", format)
	}
	yStride := int(corevideo.CVPixelBufferGetBytesPerRowOfPlane(pb, 0))
	cStride := int(corevideo.CVPixelBufferGetBytesPerRowOfPlane(pb, 1))
	yBase := corevideo.CVPixelBufferGetBaseAddressOfPlane(pb, 0)
	cBase := corevideo.CVPixelBufferGetBaseAddressOfPlane(pb, 1)
	if yBase == nil || cBase == nil || yStride < w || cStride < 2*((w+1)/2) {
		return nil, errors.New("invalid planar camera frame")
	}
	yBytes := unsafe.Slice((*byte)(yBase), yStride*h)
	cBytes := unsafe.Slice((*byte)(cBase), cStride*((h+1)/2))
	return ycbcr420(yBytes, cBytes, w, h, yStride, cStride, format == fourCC("420v"))
}

type audioChunk struct {
	rate     uint32
	channels uint16
	frames   int
	pcm      []byte
}

func samplePCM(sample coremedia.CMSampleBufferRef) (audioChunk, error) {
	fd := coremedia.CMSampleBufferGetFormatDescription(sample)
	if fd == 0 {
		return audioChunk{}, errors.New("audio sample has no format description")
	}
	asbd := coremedia.CMAudioFormatDescriptionGetStreamBasicDescription(coremedia.CMAudioFormatDescriptionRef(fd))
	if asbd == nil || asbd.MFormatID != coreaudiotypes.KAudioFormatLinearPCM {
		return audioChunk{}, errors.New("audio sample is not linear PCM")
	}
	flags := asbd.MFormatFlags
	buffer := coremedia.CMSampleBufferGetDataBuffer(sample)
	if buffer == 0 {
		return audioChunk{}, errors.New("audio sample has no data buffer")
	}
	frames := int(coremedia.CMSampleBufferGetNumSamples(sample))
	channels := int(asbd.MChannelsPerFrame)
	n := int(coremedia.CMBlockBufferGetDataLength(buffer))
	if n <= 0 || n > 1<<25 {
		return audioChunk{}, fmt.Errorf("invalid audio data length %d", n)
	}
	raw := make([]byte, n)
	if status := coremedia.CMBlockBufferCopyDataBytes(buffer, 0, uintptr(n), unsafe.Pointer(&raw[0])); status != 0 {
		return audioChunk{}, fmt.Errorf("copy audio sample: OSStatus %d", status)
	}
	pcm, err := pcmToS16LE(raw, frames, channels, asbd.MBitsPerChannel, uint32(flags))
	if err != nil {
		return audioChunk{}, err
	}
	return audioChunk{rate: uint32(asbd.MSampleRate), channels: uint16(channels), frames: frames, pcm: pcm}, nil
}

func pcmToS16LE(raw []byte, frames, channels int, bits, flags uint32) ([]byte, error) {
	const (
		isFloat        = uint32(coreaudiotypes.KAudioFormatFlagIsFloat)
		isBigEndian    = uint32(coreaudiotypes.KAudioFormatFlagIsBigEndian)
		isSigned       = uint32(coreaudiotypes.KAudioFormatFlagIsSignedInteger)
		nonInterleaved = uint32(coreaudiotypes.KAudioFormatFlagIsNonInterleaved)
	)
	if frames <= 0 || channels <= 0 {
		return nil, errors.New("invalid audio dimensions")
	}
	if flags&isBigEndian != 0 {
		return nil, errors.New("big-endian PCM is unsupported")
	}
	floatSamples := flags&isFloat != 0
	switch {
	case bits == 16 && !floatSamples && flags&isSigned != 0:
	case bits == 32 && floatSamples && flags&isSigned == 0:
	case bits == 32 && !floatSamples && flags&isSigned != 0:
	default:
		return nil, fmt.Errorf("unsupported %d-bit PCM flags %#x", bits, flags)
	}
	bytesPerSample := int(bits / 8)
	if frames > int(^uint(0)>>1)/(channels*bytesPerSample) || len(raw) != frames*channels*bytesPerSample {
		return nil, fmt.Errorf("invalid PCM data length %d for %d frames and %d channels", len(raw), frames, channels)
	}
	input := raw
	if flags&nonInterleaved != 0 && channels > 1 {
		input = make([]byte, len(raw))
		planeSize := frames * bytesPerSample
		for frame := range frames {
			for channel := range channels {
				src := channel*planeSize + frame*bytesPerSample
				dst := (frame*channels + channel) * bytesPerSample
				copy(input[dst:dst+bytesPerSample], raw[src:src+bytesPerSample])
			}
		}
	}
	if bits == 16 {
		return append([]byte(nil), input...), nil
	}
	out := make([]byte, frames*channels*2)
	for i := 0; i < len(input); i += 4 {
		var sample int16
		if floatSamples {
			f := math.Float32frombits(binary.LittleEndian.Uint32(input[i : i+4]))
			switch {
			case math.IsNaN(float64(f)):
				sample = 0
			case f <= -1:
				sample = -32768
			case f >= 1:
				sample = 32767
			default:
				sample = int16(math.Round(float64(f) * 32767))
			}
		} else {
			sample = int16(int32(binary.LittleEndian.Uint32(input[i:i+4])) >> 16)
		}
		binary.LittleEndian.PutUint16(out[i/2:], uint16(sample))
	}
	return out, nil
}

func makeWAV(channels uint16, rate uint32, pcm []byte) []byte {
	b := make([]byte, 44, 44+len(pcm))
	copy(b, "RIFF")
	binary.LittleEndian.PutUint32(b[4:], uint32(36+len(pcm)))
	copy(b[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(b[16:], 16)
	binary.LittleEndian.PutUint16(b[20:], 1)
	binary.LittleEndian.PutUint16(b[22:], channels)
	binary.LittleEndian.PutUint32(b[24:], rate)
	block := channels * 2
	binary.LittleEndian.PutUint32(b[28:], rate*uint32(block))
	binary.LittleEndian.PutUint16(b[32:], block)
	binary.LittleEndian.PutUint16(b[34:], 16)
	copy(b[36:], "data")
	binary.LittleEndian.PutUint32(b[40:], uint32(len(pcm)))
	return append(b, pcm...)
}

func ycbcr420(yPlane, chromaPlane []byte, width, height, yStride, chromaStride int, videoRange bool) (*image.YCbCr, error) {
	chromaWidth, chromaHeight := (width+1)/2, (height+1)/2
	if width <= 0 || height <= 0 || yStride < width || chromaStride < 2*chromaWidth ||
		len(yPlane) < yStride*height || len(chromaPlane) < chromaStride*chromaHeight {
		return nil, errors.New("invalid 420 image planes")
	}
	img := image.NewYCbCr(image.Rect(0, 0, width, height), image.YCbCrSubsampleRatio420)
	for y := range height {
		for x := range width {
			v := yPlane[y*yStride+x]
			if videoRange {
				v = clamp((int(v) - 16) * 255 / 219)
			}
			img.Y[y*img.YStride+x] = v
		}
	}
	for y := range chromaHeight {
		for x := range chromaWidth {
			cb, cr := int(chromaPlane[y*chromaStride+2*x]), int(chromaPlane[y*chromaStride+2*x+1])
			if videoRange {
				cb = int(clamp((cb-128)*255/224 + 128))
				cr = int(clamp((cr-128)*255/224 + 128))
			}
			img.Cb[y*img.CStride+x], img.Cr[y*img.CStride+x] = byte(cb), byte(cr)
		}
	}
	return img, nil
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return fmt.Errorf("encode %s: %w", path, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close %s: %w", path, err)
	}
	return nil
}

func fourCC(s string) uint32 {
	return uint32(s[0])<<24 | uint32(s[1])<<16 | uint32(s[2])<<8 | uint32(s[3])
}
func clamp(v int) byte { return byte(min(max(v, 0), 255)) }
