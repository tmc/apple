//go:build darwin

package ossync_test

import (
	"bytes"
	"testing"

	"github.com/tmc/apple/x/ossync"
)

func FuzzRingFIFO(f *testing.F) {
	f.Add(byte(0), byte(0), []byte{0, 1, 3, 5, 0, 7, 0, 0})
	f.Add(byte(2), byte(16), []byte{1, 3, 5, 7, 0, 0, 9, 11, 13, 15, 17, 19, 21})
	f.Fuzz(func(t *testing.T, size, width byte, ops []byte) {
		capacity := 2 << (size % 5)
		slot := 1 + int(width%64)
		buf := make([]byte, ossync.RingSize(capacity, slot))
		producer, err := ossync.InitRing(buf, capacity, slot, ossync.Local)
		if err != nil {
			t.Fatal(err)
		}
		consumer, err := ossync.OpenRing(buf)
		if err != nil {
			t.Fatal(err)
		}

		var queue [][]byte
		data := make([]byte, slot)
		ops = ops[:min(len(ops), 512)]
		// Finish with enough pops to check every remaining slot.
		for i := range len(ops) + capacity {
			if i < len(ops) && ops[i]&1 != 0 {
				for j := range data {
					data[j] = ops[i] + byte(i+j)
				}
				ok, err := producer.TryPush(data)
				if err != nil || ok != (len(queue) < capacity) {
					t.Fatalf("op %d: TryPush with %d/%d slots used = %v, %v", i, len(queue), capacity, ok, err)
				}
				if ok {
					queue = append(queue, bytes.Clone(data))
				}
			} else {
				clear(data)
				ok, err := consumer.TryPop(data)
				if err != nil || ok != (len(queue) > 0) {
					t.Fatalf("op %d: TryPop with %d slots used = %v, %v", i, len(queue), ok, err)
				}
				if ok {
					if !bytes.Equal(data, queue[0]) {
						t.Fatalf("op %d: popped %x, want %x", i, data, queue[0])
					}
					queue = queue[1:]
				}
			}
			if producer.Len() != len(queue) || consumer.Len() != len(queue) {
				t.Fatalf("op %d: lengths = %d, %d, want %d", i, producer.Len(), consumer.Len(), len(queue))
			}
		}
	})
}
