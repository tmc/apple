//go:build darwin

// Package compression provides zero-cgo Go bindings to Apple's
// /usr/lib/libcompression.dylib via purego.
//
// It supports buffer-level compression and decompression ([Encode], [Decode])
// for [LZ4], [LZ4Raw], [LZFSE], [Zlib], [LZMA], and [LZBitmap], as well as
// streaming [io.WriteCloser] and [io.ReadCloser] adapters ([NewWriter],
// [NewReader]) for the stream-capable algorithms ([LZ4], [LZFSE], [Zlib],
// [LZMA]).
//
// Basic usage:
//
//	encoded, err := compression.Encode(compression.LZFSE, data)
//	if err != nil {
//		return err
//	}
//	decoded, err := compression.Decode(compression.LZFSE, encoded)
//	if err != nil {
//		return err
//	}
package compression
