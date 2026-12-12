//go:build darwin

package compression

import (
	"errors"
	"fmt"
	"io"
	"runtime"
	"unsafe"
)

const defaultStreamBufSize = 64 * 1024

// Writer compresses data written to it and writes the compressed stream to an
// underlying [io.Writer]. Callers must call [Writer.Close] to flush the final
// frame and release native libcompression stream state.
//
// The zero value is not usable; create a Writer with [NewWriter].
type Writer struct {
	w      io.Writer
	alg    Algorithm
	stream cStream
	outBuf []byte
	err    error
	closed bool
}

// NewWriter returns a streaming compressor writing to w using alg.
// Only stream-capable algorithms ([LZ4], [LZFSE], [Zlib], [LZMA]) are supported;
// [LZ4Raw] and [LZBitmap] return an error wrapping [ErrUnsupported].
func NewWriter(w io.Writer, alg Algorithm) (*Writer, error) {
	if w == nil {
		return nil, errors.New("compression: nil writer")
	}
	if !alg.valid() {
		return nil, fmt.Errorf("compression: new writer %s: %w", alg, ErrInvalidAlgorithm)
	}
	if !alg.supportsStream() {
		return nil, fmt.Errorf("compression: %s does not support streaming: %w", alg, ErrUnsupported)
	}
	if err := loadLibrary(); err != nil {
		return nil, err
	}

	cw := &Writer{
		w:      w,
		alg:    alg,
		outBuf: make([]byte, defaultStreamBufSize),
	}
	if fnStreamInit(&cw.stream, streamOpEncode, uint32(alg)) != statusOK {
		return nil, fmt.Errorf("compression: init %s encoder stream: %w", alg, ErrFailed)
	}
	return cw, nil
}

// Write compresses p into the underlying writer.
func (w *Writer) Write(p []byte) (int, error) {
	if w == nil || w.closed {
		return 0, ErrClosed
	}
	if w.err != nil {
		return 0, w.err
	}
	n, err := w.write(p)
	w.err = err
	return n, err
}

func (w *Writer) write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}

	var pin runtime.Pinner
	pin.Pin(&p[0])
	defer pin.Unpin()
	offset := 0
	for offset < len(p) {
		rem := len(p) - offset
		w.stream.srcPtr = uintptr(unsafe.Pointer(&p[offset]))
		w.stream.srcSize = uintptr(rem)
		w.stream.dstPtr = uintptr(unsafe.Pointer(unsafe.SliceData(w.outBuf)))
		w.stream.dstSize = uintptr(len(w.outBuf))

		st := fnStreamProcess(&w.stream, 0)
		runtime.KeepAlive(p)
		runtime.KeepAlive(w.outBuf)

		produced := len(w.outBuf) - int(w.stream.dstSize)
		consumed := rem - int(w.stream.srcSize)
		offset += consumed

		if produced > 0 {
			if err := w.writeOutput(produced); err != nil {
				return offset, fmt.Errorf("compression: write %s output: %w", w.alg, err)
			}
		}
		if st == statusError {
			return offset, fmt.Errorf("compression: encode %s stream: %w", w.alg, ErrFailed)
		}
		if consumed == 0 && produced == 0 {
			return offset, fmt.Errorf("compression: encode %s stream made no progress: %w", w.alg, ErrFailed)
		}
	}
	return len(p), nil
}

func (w *Writer) writeOutput(size int) error {
	n, err := w.w.Write(w.outBuf[:size])
	if err == nil && n != size {
		return io.ErrShortWrite
	}
	return err
}

// Close flushes any buffered compressed data, writes the end-of-stream marker,
// and frees native stream resources. It does not close the underlying writer.
// Close is idempotent.
func (w *Writer) Close() error {
	if w == nil || w.closed {
		return nil
	}
	w.closed = true
	defer fnStreamDestroy(&w.stream)
	if w.err != nil {
		return w.err
	}

	for {
		w.stream.srcPtr = 0
		w.stream.srcSize = 0
		w.stream.dstPtr = uintptr(unsafe.Pointer(unsafe.SliceData(w.outBuf)))
		w.stream.dstSize = uintptr(len(w.outBuf))

		st := fnStreamProcess(&w.stream, streamFinalize)
		runtime.KeepAlive(w.outBuf)

		produced := len(w.outBuf) - int(w.stream.dstSize)
		if produced > 0 {
			if err := w.writeOutput(produced); err != nil {
				return fmt.Errorf("compression: flush %s output: %w", w.alg, err)
			}
		}

		switch st {
		case statusEnd:
			return nil
		case statusError:
			return fmt.Errorf("compression: finalize %s stream: %w", w.alg, ErrFailed)
		case statusOK:
			if produced == 0 {
				return fmt.Errorf("compression: finalize %s stream made no progress: %w", w.alg, ErrFailed)
			}
		default:
			return fmt.Errorf("compression: finalize %s unexpected status %d: %w", w.alg, st, ErrFailed)
		}
	}
}

// Reader decompresses data read from an underlying [io.Reader]. Callers must
// call [Reader.Close] to release native libcompression stream state.
//
// The zero value is not usable; create a Reader with [NewReader].
type Reader struct {
	r      io.Reader
	alg    Algorithm
	stream cStream
	inBuf  []byte
	inPos  int
	inLen  int
	srcErr error
	eof    bool
	closed bool
}

// NewReader returns a streaming decompressor reading from r using alg.
// Only stream-capable algorithms ([LZ4], [LZFSE], [Zlib], [LZMA]) are supported;
// [LZ4Raw] and [LZBitmap] return an error wrapping [ErrUnsupported].
func NewReader(r io.Reader, alg Algorithm) (*Reader, error) {
	if r == nil {
		return nil, errors.New("compression: nil reader")
	}
	if !alg.valid() {
		return nil, fmt.Errorf("compression: new reader %s: %w", alg, ErrInvalidAlgorithm)
	}
	if !alg.supportsStream() {
		return nil, fmt.Errorf("compression: %s does not support streaming: %w", alg, ErrUnsupported)
	}
	if err := loadLibrary(); err != nil {
		return nil, err
	}

	cr := &Reader{
		r:     r,
		alg:   alg,
		inBuf: make([]byte, defaultStreamBufSize),
	}
	if fnStreamInit(&cr.stream, streamOpDecode, uint32(alg)) != statusOK {
		return nil, fmt.Errorf("compression: init %s decoder stream: %w", alg, ErrFailed)
	}
	return cr, nil
}

// Read decompresses data into p.
func (r *Reader) Read(p []byte) (int, error) {
	if r == nil || r.closed {
		return 0, ErrClosed
	}
	if r.eof {
		return 0, io.EOF
	}
	if len(p) == 0 {
		return 0, nil
	}

	var pin runtime.Pinner
	pin.Pin(&p[0])
	defer pin.Unpin()
	for {
		if r.inPos == r.inLen && r.srcErr == nil {
			n, err := r.r.Read(r.inBuf)
			if n == 0 && err == nil {
				return 0, nil
			}
			r.inPos = 0
			r.inLen = n
			// A reader may return data and an error together. Drain the
			// decoder before reporting the error.
			if err != nil && err != io.EOF {
				err = fmt.Errorf("compression: read %s input: %w", r.alg, err)
				if n == 0 {
					return 0, err
				}
			}
			r.srcErr = err
		}

		avail := r.inLen - r.inPos
		if avail > 0 {
			r.stream.srcPtr = uintptr(unsafe.Pointer(&r.inBuf[r.inPos]))
			r.stream.srcSize = uintptr(avail)
		} else {
			r.stream.srcPtr = 0
			r.stream.srcSize = 0
		}
		r.stream.dstPtr = uintptr(unsafe.Pointer(unsafe.SliceData(p)))
		r.stream.dstSize = uintptr(len(p))

		var flags int32
		if r.srcErr != nil {
			flags = streamFinalize
		}

		st := fnStreamProcess(&r.stream, flags)
		runtime.KeepAlive(p)
		runtime.KeepAlive(r.inBuf)

		produced := len(p) - int(r.stream.dstSize)
		consumed := avail - int(r.stream.srcSize)
		r.inPos += consumed

		if r.srcErr != nil && r.srcErr != io.EOF && (st != statusOK || produced == 0 && consumed == 0) {
			r.eof = true
			return produced, r.srcErr
		}
		switch st {
		case statusEnd:
			r.eof = true
			if produced > 0 {
				return produced, nil
			}
			return 0, io.EOF
		case statusError:
			return produced, fmt.Errorf("compression: decode %s stream: %w", r.alg, ErrCorrupt)
		case statusOK:
			if produced > 0 {
				return produced, nil
			}
			if consumed == 0 && r.srcErr != nil {
				return 0, fmt.Errorf("compression: decode %s stream: %w", r.alg, io.ErrUnexpectedEOF)
			}
		default:
			return produced, fmt.Errorf("compression: decode %s unexpected status %d: %w", r.alg, st, ErrFailed)
		}
	}
}

// Close frees native stream resources. It does not close the underlying reader.
// Close is idempotent.
func (r *Reader) Close() error {
	if r == nil || r.closed {
		return nil
	}
	r.closed = true
	fnStreamDestroy(&r.stream)
	return nil
}
