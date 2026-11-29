//go:build darwin

package audiocodec

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"time"
	"unsafe"

	"github.com/tmc/apple/audiotoolbox"
	"github.com/tmc/apple/coreaudiotypes"
)

// Codec identifies an audio codec supported by AudioToolbox AudioConverter.
type Codec uint32

const (
	// Opus selects Apple's native Opus codec (kAudioFormatOpus).
	Opus Codec = Codec(coreaudiotypes.KAudioFormatOpus)
	// AAC selects Apple's native MPEG-4 AAC-LC codec (kAudioFormatMPEG4AAC).
	AAC Codec = Codec(coreaudiotypes.KAudioFormatMPEG4AAC)
)

// String returns the human-readable name of the codec.
func (c Codec) String() string {
	switch c {
	case Opus:
		return "Opus"
	case AAC:
		return "AAC"
	default:
		return fmt.Sprintf("Codec(0x%08x)", uint32(c))
	}
}

var (
	// ErrClosed is returned when an operation is attempted on a closed Encoder or Decoder.
	ErrClosed = errors.New("audiocodec: converter closed")
	// ErrInvalidConfig is returned when Config contains unsupported parameters.
	ErrInvalidConfig = errors.New("audiocodec: invalid config")
)

// Config configures an [Encoder] or [Decoder].
type Config struct {
	// Codec selects Opus or AAC. Defaults to Opus if zero.
	Codec Codec
	// SampleRate is the PCM sample rate in Hz. Defaults to 48000 if zero.
	SampleRate int
	// Channels is the number of interleaved audio channels (1 or 2).
	// Defaults to 1 if zero.
	Channels int
	// BitRate is the target encoding bitrate in bits per second (e.g., 32000–64000).
	// Ignored by Decoder. If zero, a sensible default (48000) is used for encoding.
	BitRate int
	// FrameDuration sets the Opus frame duration (default 20ms).
	// Ignored for AAC, which uses 1024-sample frames.
	FrameDuration time.Duration
	// MagicCookie is an optional codec-specific configuration cookie passed to
	// NewDecoder via kAudioConverterDecompressionMagicCookie.
	MagicCookie []byte
}

func (c Config) normalized() (Config, error) {
	if c.Codec == 0 {
		c.Codec = Opus
	}
	if c.Codec != Opus && c.Codec != AAC {
		return c, fmt.Errorf("%w: unsupported codec %v", ErrInvalidConfig, c.Codec)
	}
	if c.SampleRate == 0 {
		c.SampleRate = 48000
	}
	if c.SampleRate <= 0 {
		return c, fmt.Errorf("%w: sample rate %d must be positive", ErrInvalidConfig, c.SampleRate)
	}
	if c.Channels == 0 {
		c.Channels = 1
	}
	if c.Channels < 1 || c.Channels > 2 {
		return c, fmt.Errorf("%w: channels %d must be 1 or 2", ErrInvalidConfig, c.Channels)
	}
	if c.BitRate < 0 {
		return c, fmt.Errorf("%w: bitrate %d must be non-negative", ErrInvalidConfig, c.BitRate)
	}
	if c.BitRate == 0 {
		c.BitRate = 48000
	}
	if c.Codec == Opus {
		if c.FrameDuration == 0 {
			c.FrameDuration = 20 * time.Millisecond
		}
		if c.FrameDuration < 0 {
			return c, fmt.Errorf("%w: frame duration %v must be positive", ErrInvalidConfig, c.FrameDuration)
		}
	}
	return c, nil
}

// Packet holds one encoded audio packet and its PCM frame count.
type Packet struct {
	// Data contains the compressed codec payload bytes.
	Data []byte
	// Frames is the number of PCM frames (per channel) represented by this packet.
	Frames int
	// Duration is the playback duration of this packet.
	Duration time.Duration
}

func pcmASBD(sampleRate, channels int) coreaudiotypes.AudioStreamBasicDescription {
	bytesPerFrame := uint32(channels * 4)
	return coreaudiotypes.AudioStreamBasicDescription{
		MSampleRate:       float64(sampleRate),
		MFormatID:         coreaudiotypes.AudioFormatID(coreaudiotypes.KAudioFormatLinearPCMValue),
		MFormatFlags:      coreaudiotypes.AudioFormatFlags(coreaudiotypes.KAudioFormatFlagsNativeFloatPacked),
		MBytesPerPacket:   bytesPerFrame,
		MFramesPerPacket:  1,
		MBytesPerFrame:    bytesPerFrame,
		MChannelsPerFrame: uint32(channels),
		MBitsPerChannel:   32,
	}
}

func compressedASBD(cfg Config) coreaudiotypes.AudioStreamBasicDescription {
	var framesPerPacket uint32
	switch cfg.Codec {
	case Opus:
		frames := int(int64(cfg.SampleRate) * int64(cfg.FrameDuration) / int64(time.Second))
		if frames > 0 {
			framesPerPacket = uint32(frames)
		}
	case AAC:
		framesPerPacket = 1024
	}
	return coreaudiotypes.AudioStreamBasicDescription{
		MSampleRate:       float64(cfg.SampleRate),
		MFormatID:         coreaudiotypes.AudioFormatID(cfg.Codec),
		MFramesPerPacket:  framesPerPacket,
		MChannelsPerFrame: uint32(cfg.Channels),
	}
}

// Encoder encodes interleaved float32 PCM samples into compressed [Packet] values
// using Apple's AudioToolbox AudioConverter.
type Encoder struct {
	mu              sync.Mutex
	cfg             Config
	conv            audiotoolbox.AudioConverterRef
	handle          uintptr
	closed          bool
	frameSize       int
	maxPacketBytes  int
	primingFrames   int
	actualBitRate   int
	magicCookie     []byte
	pcmBuf          []float32
	pcmOff          int
	outBuf          []byte
	flushing        bool
	supplyBuf       []float32
}

// NewEncoder creates an audio encoder for the given configuration.
func NewEncoder(cfg Config) (*Encoder, error) {
	cfg, err := cfg.normalized()
	if err != nil {
		return nil, err
	}
	if err := initConverterBridge(); err != nil {
		return nil, err
	}

	srcDesc := pcmASBD(cfg.SampleRate, cfg.Channels)
	dstDesc := compressedASBD(cfg)

	var conv audiotoolbox.AudioConverterRef
	if st := audiotoolbox.AudioConverterNew(&srcDesc, &dstDesc, &conv); st != 0 {
		return nil, formatOSStatus("AudioConverterNew(encode)", st)
	}

	// Configure target bitrate.
	bitRate := uint32(cfg.BitRate)
	if st := audiotoolbox.AudioConverterSetProperty(
		conv,
		audiotoolbox.AudioConverterPropertyID(audiotoolbox.KAudioConverterEncodeBitRate),
		uint32(unsafe.Sizeof(bitRate)),
		unsafe.Pointer(&bitRate),
	); st != 0 {
		audiotoolbox.AudioConverterDispose(conv)
		return nil, formatOSStatus("AudioConverterSetProperty(EncodeBitRate)", st)
	}

	// Query resolved output stream description for exact frames per packet.
	var resolvedDst coreaudiotypes.AudioStreamBasicDescription
	dstSize := uint32(unsafe.Sizeof(resolvedDst))
	if st := audiotoolbox.AudioConverterGetProperty(
		conv,
		audiotoolbox.AudioConverterPropertyID(audiotoolbox.KAudioConverterCurrentOutputStreamDescription),
		&dstSize,
		unsafe.Pointer(&resolvedDst),
	); st == 0 && resolvedDst.MFramesPerPacket > 0 {
		dstDesc = resolvedDst
	}

	// Query actual bitrate.
	var actualBR uint32
	brSize := uint32(unsafe.Sizeof(actualBR))
	if st := audiotoolbox.AudioConverterGetProperty(
		conv,
		audiotoolbox.AudioConverterPropertyID(audiotoolbox.KAudioConverterEncodeBitRate),
		&brSize,
		unsafe.Pointer(&actualBR),
	); st != 0 {
		actualBR = bitRate
	}

	// Query maximum output packet size.
	var maxPkt uint32
	maxPktSize := uint32(unsafe.Sizeof(maxPkt))
	if st := audiotoolbox.AudioConverterGetProperty(
		conv,
		audiotoolbox.AudioConverterPropertyID(audiotoolbox.KAudioConverterPropertyMaximumOutputPacketSize),
		&maxPktSize,
		unsafe.Pointer(&maxPkt),
	); st != 0 || maxPkt == 0 {
		maxPkt = 4096
	}
	if maxPkt < 4096 {
		maxPkt = 4096
	}

	// Query optional compression magic cookie.
	var cookie []byte
	var cookieSize uint32
	if st := audiotoolbox.AudioConverterGetPropertyInfo(
		conv,
		audiotoolbox.AudioConverterPropertyID(audiotoolbox.KAudioConverterCompressionMagicCookie),
		&cookieSize,
		nil,
	); st == 0 && cookieSize > 0 {
		buf := make([]byte, cookieSize)
		if st2 := audiotoolbox.AudioConverterGetProperty(
			conv,
			audiotoolbox.AudioConverterPropertyID(audiotoolbox.KAudioConverterCompressionMagicCookie),
			&cookieSize,
			unsafe.Pointer(&buf[0]),
		); st2 == 0 {
			cookie = buf[:cookieSize]
		}
	}

	// Query priming info if available.
	var primeInfo audiotoolbox.AudioConverterPrimeInfo
	primeSize := uint32(unsafe.Sizeof(primeInfo))
	var primingFrames int
	if st := audiotoolbox.AudioConverterGetProperty(
		conv,
		audiotoolbox.AudioConverterPropertyID(audiotoolbox.KAudioConverterPrimeInfo),
		&primeSize,
		unsafe.Pointer(&primeInfo),
	); st == 0 {
		primingFrames = int(primeInfo.LeadingFrames)
	}

	frameSize := int(dstDesc.MFramesPerPacket)
	if frameSize == 0 {
		if cfg.Codec == AAC {
			frameSize = 1024
		} else {
			frameSize = cfg.SampleRate / 50
		}
	}

	e := &Encoder{
		cfg:            cfg,
		conv:           conv,
		frameSize:      frameSize,
		maxPacketBytes: int(maxPkt),
		primingFrames:  primingFrames,
		actualBitRate:  int(actualBR),
		magicCookie:    cookie,
		outBuf:         make([]byte, maxPkt),
	}
	handle, err := registerFeeder(e)
	if err != nil {
		audiotoolbox.AudioConverterDispose(conv)
		return nil, err
	}
	e.handle = handle
	return e, nil
}

// FrameSize returns the number of PCM frames per channel in each encoded packet.
func (e *Encoder) FrameSize() int {
	return e.frameSize
}

// BitRate returns the configured encoding bitrate in bits per second.
func (e *Encoder) BitRate() int {
	return e.actualBitRate
}

// PrimingFrames returns the encoder's leading priming frame count, if reported.
func (e *Encoder) PrimingFrames() int {
	return e.primingFrames
}

// MagicCookie returns a copy of the encoder's compression magic cookie, if any.
func (e *Encoder) MagicCookie() []byte {
	if len(e.magicCookie) == 0 {
		return nil
	}
	out := make([]byte, len(e.magicCookie))
	copy(out, e.magicCookie)
	return out
}

// supplyInput implements inputFeeder for AudioConverterFillComplexBuffer.
func (e *Encoder) supplyInput(
	ioNumberDataPackets *uint32,
	ioData *coreaudiotypes.AudioBufferList,
	_ **coreaudiotypes.AudioStreamPacketDescription,
) int32 {
	availSamples := len(e.pcmBuf) - e.pcmOff
	availFrames := availSamples / e.cfg.Channels
	if availFrames == 0 {
		*ioNumberDataPackets = 0
		if e.flushing {
			return 0 // signal EOF to flush remaining buffered frames
		}
		return statusNeedMoreData
	}

	wantFrames := int(*ioNumberDataPackets)
	if wantFrames <= 0 {
		wantFrames = e.frameSize
	}
	if availFrames < wantFrames && !e.flushing {
		*ioNumberDataPackets = 0
		return statusNeedMoreData
	}
	if wantFrames > availFrames {
		wantFrames = availFrames
	}
	nSamples := wantFrames * e.cfg.Channels
	e.supplyBuf = e.pcmBuf[e.pcmOff : e.pcmOff+nSamples]
	e.pcmOff += nSamples

	*ioNumberDataPackets = uint32(wantFrames)
	ioData.MNumberBuffers = 1
	ioData.MBuffers[0] = coreaudiotypes.AudioBuffer{
		MNumberChannels: uint32(e.cfg.Channels),
		MDataByteSize:   uint32(nSamples * 4),
		MData:           unsafe.Pointer(&e.supplyBuf[0]),
	}
	return 0
}

// Encode encodes interleaved float32 PCM samples and returns any complete
// compressed packets produced. Unconsumed trailing samples are buffered until
// the next Encode, Flush, or Reset call.
func (e *Encoder) Encode(pcm []float32) ([]Packet, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.closed {
		return nil, ErrClosed
	}
	if len(pcm) == 0 {
		return nil, nil
	}
	if len(pcm)%e.cfg.Channels != 0 {
		return nil, fmt.Errorf("audiocodec: pcm length %d is not a multiple of channels %d", len(pcm), e.cfg.Channels)
	}

	e.pcmBuf = append(e.pcmBuf, pcm...)
	e.flushing = false
	pkts, err := e.drainLocked()
	e.compactPCMLocked()
	return pkts, err
}

// Flush signals end-of-stream to the encoder, returning any remaining buffered
// packets, and resets the converter so it can be reused if desired.
func (e *Encoder) Flush() ([]Packet, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.closed {
		return nil, ErrClosed
	}
	e.flushing = true
	pkts, err := e.drainLocked()
	e.flushing = false
	e.pcmBuf = e.pcmBuf[:0]
	e.pcmOff = 0
	if err != nil {
		return pkts, err
	}
	if st := audiotoolbox.AudioConverterReset(e.conv); st != 0 {
		return pkts, formatOSStatus("AudioConverterReset", st)
	}
	return pkts, nil
}

func (e *Encoder) drainLocked() ([]Packet, error) {
	var packets []Packet
	for {
		outPackets := uint32(1)
		var outDesc coreaudiotypes.AudioStreamPacketDescription
		outList := coreaudiotypes.AudioBufferList{
			MNumberBuffers: 1,
			MBuffers: [1]coreaudiotypes.AudioBuffer{{
				MNumberChannels: uint32(e.cfg.Channels),
				MDataByteSize:   uint32(len(e.outBuf)),
				MData:           unsafe.Pointer(&e.outBuf[0]),
			}},
		}

		st := fillComplexBuffer(
			e.conv,
			inputCallbackPtr,
			e.handle,
			&outPackets,
			&outList,
			&outDesc,
		)
		runtime.KeepAlive(e.pcmBuf)
		runtime.KeepAlive(e.supplyBuf)
		runtime.KeepAlive(e.outBuf)

		if outPackets > 0 {
			nBytes := int(outDesc.MDataByteSize)
			start := int(outDesc.MStartOffset)
			if nBytes == 0 {
				nBytes = int(outList.MBuffers[0].MDataByteSize)
				start = 0
			}
			if nBytes > 0 && start >= 0 && start+nBytes <= len(e.outBuf) {
				payload := make([]byte, nBytes)
				copy(payload, e.outBuf[start:start+nBytes])
				frames := int(outDesc.MVariableFramesInPacket)
				if frames == 0 {
					frames = e.frameSize
				}
				packets = append(packets, Packet{
					Data:     payload,
					Frames:   frames,
					Duration: time.Duration(frames) * time.Second / time.Duration(e.cfg.SampleRate),
				})
			}
		}

		if st == statusNeedMoreData {
			return packets, nil
		}
		if st != 0 {
			return packets, formatOSStatus("AudioConverterFillComplexBuffer(encode)", st)
		}
		if outPackets == 0 {
			return packets, nil
		}
	}
}

func (e *Encoder) compactPCMLocked() {
	if e.pcmOff == 0 {
		return
	}
	rem := len(e.pcmBuf) - e.pcmOff
	if rem == 0 {
		e.pcmBuf = e.pcmBuf[:0]
		e.pcmOff = 0
		return
	}
	copy(e.pcmBuf, e.pcmBuf[e.pcmOff:])
	e.pcmBuf = e.pcmBuf[:rem]
	e.pcmOff = 0
}

// Reset clears internal encoder buffers and resets the underlying AudioConverter.
func (e *Encoder) Reset() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.closed {
		return ErrClosed
	}
	e.pcmBuf = e.pcmBuf[:0]
	e.pcmOff = 0
	e.supplyBuf = nil
	if st := audiotoolbox.AudioConverterReset(e.conv); st != 0 {
		return formatOSStatus("AudioConverterReset", st)
	}
	return nil
}

// Close releases the underlying AudioConverterRef. It is safe to call Close
// more than once.
func (e *Encoder) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.closed {
		return nil
	}
	e.closed = true
	unregisterFeeder(e.handle)
	e.handle = 0
	e.pcmBuf = nil
	e.supplyBuf = nil
	if e.conv != 0 {
		st := audiotoolbox.AudioConverterDispose(e.conv)
		e.conv = 0
		if st != 0 {
			return formatOSStatus("AudioConverterDispose", st)
		}
	}
	return nil
}

// Decoder decodes compressed [Packet] values into interleaved float32 PCM
// samples using Apple's AudioToolbox AudioConverter.
type Decoder struct {
	mu           sync.Mutex
	cfg          Config
	conv         audiotoolbox.AudioConverterRef
	handle       uintptr
	closed       bool
	frameSize    int
	outPCM       []float32
	inData       []byte
	inConsumed   bool
	inPacketDesc coreaudiotypes.AudioStreamPacketDescription
}

// NewDecoder creates an audio decoder for the given configuration.
func NewDecoder(cfg Config) (*Decoder, error) {
	cfg, err := cfg.normalized()
	if err != nil {
		return nil, err
	}
	if err := initConverterBridge(); err != nil {
		return nil, err
	}

	srcDesc := compressedASBD(cfg)
	dstDesc := pcmASBD(cfg.SampleRate, cfg.Channels)

	var conv audiotoolbox.AudioConverterRef
	if st := audiotoolbox.AudioConverterNew(&srcDesc, &dstDesc, &conv); st != 0 {
		return nil, formatOSStatus("AudioConverterNew(decode)", st)
	}

	if len(cfg.MagicCookie) > 0 {
		if st := audiotoolbox.AudioConverterSetProperty(
			conv,
			audiotoolbox.AudioConverterPropertyID(audiotoolbox.KAudioConverterDecompressionMagicCookie),
			uint32(len(cfg.MagicCookie)),
			unsafe.Pointer(&cfg.MagicCookie[0]),
		); st != 0 {
			audiotoolbox.AudioConverterDispose(conv)
			return nil, formatOSStatus("AudioConverterSetProperty(DecompressionMagicCookie)", st)
		}
	}

	// Query resolved source description for exact frames per packet.
	var resolvedSrc coreaudiotypes.AudioStreamBasicDescription
	srcSize := uint32(unsafe.Sizeof(resolvedSrc))
	if st := audiotoolbox.AudioConverterGetProperty(
		conv,
		audiotoolbox.AudioConverterPropertyID(audiotoolbox.KAudioConverterCurrentInputStreamDescription),
		&srcSize,
		unsafe.Pointer(&resolvedSrc),
	); st == 0 && resolvedSrc.MFramesPerPacket > 0 {
		srcDesc = resolvedSrc
	}

	frameSize := int(srcDesc.MFramesPerPacket)
	if frameSize == 0 {
		if cfg.Codec == AAC {
			frameSize = 1024
		} else {
			frameSize = cfg.SampleRate / 50
		}
	}
	bufFrames := frameSize
	if bufFrames < 2048 {
		bufFrames = 2048
	}

	d := &Decoder{
		cfg:       cfg,
		conv:      conv,
		frameSize: frameSize,
		outPCM:    make([]float32, bufFrames*cfg.Channels),
	}
	handle, err := registerFeeder(d)
	if err != nil {
		audiotoolbox.AudioConverterDispose(conv)
		return nil, err
	}
	d.handle = handle
	return d, nil
}

// FrameSize returns the nominal number of PCM frames per channel decoded per packet.
func (d *Decoder) FrameSize() int {
	return d.frameSize
}

// supplyInput implements inputFeeder for AudioConverterFillComplexBuffer.
func (d *Decoder) supplyInput(
	ioNumberDataPackets *uint32,
	ioData *coreaudiotypes.AudioBufferList,
	outDataPacketDescription **coreaudiotypes.AudioStreamPacketDescription,
) int32 {
	if d.inConsumed || len(d.inData) == 0 {
		*ioNumberDataPackets = 0
		return statusNeedMoreData
	}
	d.inConsumed = true
	*ioNumberDataPackets = 1
	ioData.MNumberBuffers = 1
	ioData.MBuffers[0] = coreaudiotypes.AudioBuffer{
		MNumberChannels: uint32(d.cfg.Channels),
		MDataByteSize:   uint32(len(d.inData)),
		MData:           unsafe.Pointer(&d.inData[0]),
	}
	d.inPacketDesc = coreaudiotypes.AudioStreamPacketDescription{
		MStartOffset:            0,
		MVariableFramesInPacket: 0,
		MDataByteSize:           uint32(len(d.inData)),
	}
	if outDataPacketDescription != nil {
		*outDataPacketDescription = &d.inPacketDesc
	}
	return 0
}

// Decode decodes a single compressed packet into interleaved float32 PCM samples.
func (d *Decoder) Decode(pkt Packet) ([]float32, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.closed {
		return nil, ErrClosed
	}
	if len(pkt.Data) == 0 {
		return nil, nil
	}

	d.inData = pkt.Data
	d.inConsumed = false
	defer func() {
		d.inData = nil
	}()

	wantFrames := d.frameSize
	if pkt.Frames > 0 && pkt.Frames <= len(d.outPCM)/d.cfg.Channels {
		wantFrames = pkt.Frames
	}

	var out []float32
	for {
		outPackets := uint32(wantFrames)
		outList := coreaudiotypes.AudioBufferList{
			MNumberBuffers: 1,
			MBuffers: [1]coreaudiotypes.AudioBuffer{{
				MNumberChannels: uint32(d.cfg.Channels),
				MDataByteSize:   uint32(wantFrames * d.cfg.Channels * 4),
				MData:           unsafe.Pointer(&d.outPCM[0]),
			}},
		}

		st := fillComplexBuffer(
			d.conv,
			inputCallbackPtr,
			d.handle,
			&outPackets,
			&outList,
			nil,
		)
		runtime.KeepAlive(d.inData)
		runtime.KeepAlive(d.outPCM)
		runtime.KeepAlive(&d.inPacketDesc)

		if outPackets > 0 {
			nSamples := int(outPackets) * d.cfg.Channels
			if nSamples > len(d.outPCM) {
				nSamples = len(d.outPCM)
			}
			out = append(out, d.outPCM[:nSamples]...)
		}

		if st == statusNeedMoreData {
			return out, nil
		}
		if st != 0 {
			return out, formatOSStatus("AudioConverterFillComplexBuffer(decode)", st)
		}
		if outPackets == 0 || d.inConsumed {
			return out, nil
		}
	}
}

// Reset clears internal decoder state and resets the underlying AudioConverter.
func (d *Decoder) Reset() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.closed {
		return ErrClosed
	}
	d.inData = nil
	d.inConsumed = true
	if st := audiotoolbox.AudioConverterReset(d.conv); st != 0 {
		return formatOSStatus("AudioConverterReset", st)
	}
	return nil
}

// Close releases the underlying AudioConverterRef. It is safe to call Close
// more than once.
func (d *Decoder) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.closed {
		return nil
	}
	d.closed = true
	unregisterFeeder(d.handle)
	d.handle = 0
	d.inData = nil
	if d.conv != 0 {
		st := audiotoolbox.AudioConverterDispose(d.conv)
		d.conv = 0
		if st != 0 {
			return formatOSStatus("AudioConverterDispose", st)
		}
	}
	return nil
}
