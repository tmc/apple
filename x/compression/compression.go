//go:build darwin

package compression

import (
	"bytes"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// Algorithm identifies a libcompression codec.
type Algorithm uint32

const (
	// LZ4 is Apple's framed LZ4 format (high speed, moderate ratio).
	LZ4 Algorithm = 0x100

	// LZ4Raw is unframed raw LZ4 (buffer API only).
	LZ4Raw Algorithm = 0x101

	// Zlib is raw DEFLATE (RFC 1951, level 5 encoder).
	Zlib Algorithm = 0x205

	// LZMA is LZMA (level 6 encoder, high ratio).
	LZMA Algorithm = 0x306

	// LZBitmap is Apple's LZBitmap codec (buffer API only, macOS 12+).
	LZBitmap Algorithm = 0x702

	// LZFSE is Apple's LZFSE codec (balanced speed and ratio).
	LZFSE Algorithm = 0x801
)

// String returns the canonical name of the algorithm.
func (a Algorithm) String() string {
	switch a {
	case LZ4:
		return "LZ4"
	case LZ4Raw:
		return "LZ4Raw"
	case Zlib:
		return "Zlib"
	case LZMA:
		return "LZMA"
	case LZBitmap:
		return "LZBitmap"
	case LZFSE:
		return "LZFSE"
	default:
		return fmt.Sprintf("Algorithm(0x%x)", uint32(a))
	}
}

func (a Algorithm) valid() bool {
	switch a {
	case LZ4, LZ4Raw, Zlib, LZMA, LZBitmap, LZFSE:
		return true
	default:
		return false
	}
}

func (a Algorithm) supportsStream() bool {
	switch a {
	case LZ4, Zlib, LZMA, LZFSE:
		return true
	default:
		return false
	}
}

var (
	// ErrUnsupported reports that libcompression or the requested operation
	// (such as streaming with LZ4Raw or LZBitmap) is not supported.
	ErrUnsupported = errors.New("compression: unsupported")

	// ErrInvalidAlgorithm reports an unrecognized [Algorithm] value.
	ErrInvalidAlgorithm = errors.New("compression: invalid algorithm")

	// ErrCorrupt reports malformed, truncated, or un-decodable compressed input.
	ErrCorrupt = errors.New("compression: corrupt input")

	// ErrClosed reports an operation attempted on a closed [Writer] or [Reader].
	ErrClosed = errors.New("compression: closed")

	// ErrFailed reports an internal libcompression encoding or decoding failure.
	ErrFailed = errors.New("compression: operation failed")
)

const (
	streamOpEncode int32 = 0
	streamOpDecode int32 = 1

	streamFinalize int32 = 0x0001

	statusOK    int32 = 0
	statusError int32 = -1
	statusEnd   int32 = 1
)

// cStream mirrors C's compression_stream struct layout on 64-bit Darwin.
// Pointer fields are stored as uintptr so Go's GC never scans C-mutated
// end-of-slice pointers or C-allocated opaque state pointers; callers keep
// internal buffers alive across C calls. Pin caller buffers before converting
// their addresses to uintptr: KeepAlive alone cannot prevent stack moves.
type cStream struct {
	dstPtr  uintptr
	dstSize uintptr
	srcPtr  uintptr
	srcSize uintptr
	state   uintptr
}

var (
	libOnce sync.Once
	libErr  error

	fnEncodeBuffer  func(dst unsafe.Pointer, dstSize uintptr, src unsafe.Pointer, srcSize uintptr, scratch unsafe.Pointer, alg uint32) uintptr
	fnDecodeBuffer  func(dst unsafe.Pointer, dstSize uintptr, src unsafe.Pointer, srcSize uintptr, scratch unsafe.Pointer, alg uint32) uintptr
	fnStreamInit    func(stream *cStream, op int32, alg uint32) int32
	fnStreamProcess func(stream *cStream, flags int32) int32
	fnStreamDestroy func(stream *cStream) int32
)

func loadLibrary() error {
	libOnce.Do(func() {
		lib, err := purego.Dlopen("/usr/lib/libcompression.dylib", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			libErr = fmt.Errorf("compression: dlopen libcompression.dylib: %w", ErrUnsupported)
			return
		}

		bind := func(fn any, name string) error {
			addr, err := purego.Dlsym(lib, name)
			if err != nil || addr == 0 {
				return fmt.Errorf("compression: dlsym %s: %w", name, ErrUnsupported)
			}
			purego.RegisterFunc(fn, addr)
			return nil
		}

		for _, sym := range []struct {
			fn   any
			name string
		}{
			{&fnEncodeBuffer, "compression_encode_buffer"},
			{&fnDecodeBuffer, "compression_decode_buffer"},
			{&fnStreamInit, "compression_stream_init"},
			{&fnStreamProcess, "compression_stream_process"},
			{&fnStreamDestroy, "compression_stream_destroy"},
		} {
			if err := bind(sym.fn, sym.name); err != nil {
				libErr = err
				return
			}
		}
	})
	return libErr
}

// Encode compresses src using alg and returns the compressed bytes.
func Encode(alg Algorithm, src []byte) ([]byte, error) {
	if !alg.valid() {
		return nil, fmt.Errorf("compression: encode %s: %w", alg, ErrInvalidAlgorithm)
	}
	if err := loadLibrary(); err != nil {
		return nil, err
	}

	var empty byte
	srcPtr := unsafe.Pointer(&empty)
	if len(src) > 0 {
		srcPtr = unsafe.Pointer(unsafe.SliceData(src))
	}

	// Start with enough headroom for incompressible data plus framing headers.
	dstCap := len(src) + len(src)/16 + 4096
	if dstCap < 4096 {
		dstCap = 4096
	}

	const maxAttempts = 6
	for range maxAttempts {
		dst := make([]byte, dstCap)
		n := fnEncodeBuffer(
			unsafe.Pointer(unsafe.SliceData(dst)),
			uintptr(len(dst)),
			srcPtr,
			uintptr(len(src)),
			nil,
			uint32(alg),
		)
		runtime.KeepAlive(src)
		runtime.KeepAlive(dst)

		if n > 0 {
			return dst[:n], nil
		}
		// Empty input on unframed codecs (LZ4Raw) encodes to 0 bytes legitimately.
		if len(src) == 0 && alg == LZ4Raw {
			return []byte{}, nil
		}
		dstCap *= 2
	}

	return nil, fmt.Errorf("compression: encode %s (%d bytes): %w", alg, len(src), ErrFailed)
}

// Decode decompresses src using alg and returns the uncompressed bytes.
func Decode(alg Algorithm, src []byte) ([]byte, error) {
	if !alg.valid() {
		return nil, fmt.Errorf("compression: decode %s: %w", alg, ErrInvalidAlgorithm)
	}
	if err := loadLibrary(); err != nil {
		return nil, err
	}
	if len(src) == 0 {
		if alg == LZ4Raw {
			return []byte{}, nil
		}
		return nil, fmt.Errorf("compression: decode %s: empty input: %w", alg, ErrCorrupt)
	}

	if alg.supportsStream() {
		return decodeStream(alg, src)
	}
	return decodeBuffer(alg, src)
}

func decodeStream(alg Algorithm, src []byte) ([]byte, error) {
	var pin runtime.Pinner
	pin.Pin(&src[0])
	defer pin.Unpin()
	var s cStream
	if fnStreamInit(&s, streamOpDecode, uint32(alg)) != statusOK {
		return nil, fmt.Errorf("compression: init %s decoder: %w", alg, ErrFailed)
	}
	defer fnStreamDestroy(&s)

	s.srcPtr = uintptr(unsafe.Pointer(unsafe.SliceData(src)))
	s.srcSize = uintptr(len(src))

	dstCap := len(src) * 2
	if dstCap < 4096 {
		dstCap = 4096
	}
	out := make([]byte, dstCap)
	written := 0

	for {
		if written == len(out) {
			grown := make([]byte, len(out)*2)
			copy(grown, out)
			out = grown
		}
		avail := len(out) - written
		s.dstPtr = uintptr(unsafe.Pointer(&out[written]))
		s.dstSize = uintptr(avail)

		st := fnStreamProcess(&s, streamFinalize)
		runtime.KeepAlive(src)
		runtime.KeepAlive(out)

		produced := avail - int(s.dstSize)
		written += produced

		switch st {
		case statusEnd:
			return out[:written], nil
		case statusError:
			return nil, fmt.Errorf("compression: decode %s: %w", alg, ErrCorrupt)
		case statusOK:
			if produced == 0 && s.srcSize == 0 {
				return nil, fmt.Errorf("compression: decode %s: %w", alg, ErrCorrupt)
			}
		default:
			return nil, fmt.Errorf("compression: decode %s unexpected status %d: %w", alg, st, ErrFailed)
		}
	}
}

var (
	lzBitmapEmptyOnce  sync.Once
	lzBitmapEmptyBytes []byte
)

func lzBitmapEmptyFrame() []byte {
	lzBitmapEmptyOnce.Do(func() {
		enc, err := Encode(LZBitmap, []byte{})
		if err == nil {
			lzBitmapEmptyBytes = enc
		}
	})
	return lzBitmapEmptyBytes
}

func decodeBuffer(alg Algorithm, src []byte) ([]byte, error) {
	srcPtr := unsafe.Pointer(unsafe.SliceData(src))
	dstCap := len(src) * 4
	if dstCap < 4096 {
		dstCap = 4096
	}

	// compression_decode_buffer returns dst_size if the destination buffer was
	// too small (truncating output), and 0 on error. Grow the buffer whenever
	// it fills completely so we never return truncated data.
	const maxAttempts = 20
	for range maxAttempts {
		dst := make([]byte, dstCap)
		n := fnDecodeBuffer(
			unsafe.Pointer(unsafe.SliceData(dst)),
			uintptr(len(dst)),
			srcPtr,
			uintptr(len(src)),
			nil,
			uint32(alg),
		)
		runtime.KeepAlive(src)
		runtime.KeepAlive(dst)

		if n == 0 {
			if alg == LZBitmap && bytes.Equal(src, lzBitmapEmptyFrame()) {
				return []byte{}, nil
			}
			return nil, fmt.Errorf("compression: decode %s: %w", alg, ErrCorrupt)
		}
		if int(n) < len(dst) {
			return dst[:n], nil
		}
		dstCap *= 2
	}

	return nil, fmt.Errorf("compression: decode %s: output exceeded growth limit: %w", alg, ErrFailed)
}
