package mil

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func FuzzValidateBlob(f *testing.F) {
	f.Add(uint8(0), []byte{0, 60, 0, 64})
	f.Add(uint8(3), []byte{1, 2, 3})
	f.Fuzz(func(t *testing.T, kind uint8, data []byte) {
		if len(data) == 0 || len(data) > 4096 {
			return
		}
		dtype := BlobDataType(kind%4 + 1)
		width := [...]int{BlobFloat16: 2, BlobFloat32: 4, BlobUInt8: 1, BlobInt8: 1}[dtype]
		payload := data[:len(data)/width*width]
		if len(payload) == 0 {
			return
		}
		w := NewBlobWriter()
		w.AddRaw(dtype, payload)
		w.AddFloat32([]float32{1.5})
		blob, err := w.Build()
		if err != nil {
			t.Fatal(err)
		}
		if err := ValidateBlob(blob); err != nil {
			t.Fatal(err)
		}
		for i, want := range [][]byte{payload, {0, 0, 192, 63}} {
			off := w.Offset(i)
			meta := blob[off:]
			size := binary.LittleEndian.Uint64(meta[8:])
			start := binary.LittleEndian.Uint64(meta[16:])
			if off%64 != 0 || start != off+64 || size != uint64(len(want)) || !bytes.Equal(blob[start:start+size], want) {
				t.Fatalf("entry %d: offset %d, payload %d+%d", i, off, start, size)
			}
		}
	})
}
