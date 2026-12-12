//go:build darwin

package duplexaudio

import (
	"slices"
	"testing"
)

func FuzzRingBufferFIFO(f *testing.F) {
	// Each operation encodes a write, read or flush in its remainder mod 3.
	f.Add(byte(3), []byte{12, 7, 9, 16})
	f.Add(byte(4), []byte{9, 2, 2, 6, 10, 2, 1, 4})
	f.Fuzz(func(t *testing.T, size byte, ops []byte) {
		r := NewRingBuffer(1 + int(size%32))
		capacity := r.Capacity()
		var queue []float32
		var underruns, overruns, flushes uint64
		// Flushed samples occupy slots until the next read.
		pending := 0
		ops = ops[:min(len(ops), 512)]
		for i, op := range ops {
			n := int(op / 3)
			switch op % 3 {
			case 0:
				src := make([]float32, n)
				for j := range src {
					src[j] = float32(100*i + j + 1)
				}
				want := min(n, capacity-len(queue)-pending)
				if got := r.Write(src); got != want {
					t.Fatalf("op %d: Write = %d, want %d", i, got, want)
				}
				queue = append(queue, src[:want]...)
				if want < n {
					overruns++
				}
			case 1:
				dst := make([]float32, n)
				for j := range dst {
					dst[j] = -1
				}
				samples := make([]float32, n)
				want := copy(samples, queue)
				if got := r.Read(dst); got != want || !slices.Equal(dst, samples) {
					t.Fatalf("op %d: Read = %d %v, want %d %v", i, got, dst, want, samples)
				}
				queue = queue[want:]
				if want < n && pending == 0 {
					underruns++
				}
				pending = 0
			case 2:
				if got := r.Flush(); got != len(queue) {
					t.Fatalf("op %d: Flush = %d, want %d", i, got, len(queue))
				}
				if len(queue) > 0 {
					flushes++
					pending += len(queue)
					queue = nil
				}
			}
			free := capacity - len(queue) - pending
			if r.Available() != len(queue) || r.Free() != free {
				t.Fatalf("op %d: available/free = %d/%d, want %d/%d", i, r.Available(), r.Free(), len(queue), free)
			}
			if r.Underruns() != underruns || r.Overruns() != overruns || r.Flushes() != flushes {
				t.Fatalf("op %d: underruns/overruns/flushes = %d/%d/%d, want %d/%d/%d", i, r.Underruns(), r.Overruns(), r.Flushes(), underruns, overruns, flushes)
			}
		}
	})
}
