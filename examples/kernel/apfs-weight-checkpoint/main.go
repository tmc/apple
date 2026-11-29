//go:build darwin

// Command apfs-weight-checkpoint demonstrates unified-memory weight streaming
// with madvise page reclamation and crash-safe APFS CoW atomic checkpointing.
package main

import (
	"encoding/binary"
	"fmt"
	"log"
	"math/bits"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/tmc/apple/x/apfs"
)

const (
	shardBytes   = 32 << 20 // 32 MiB synthetic weight shard
	layerBytes   = 1 << 20  // 1 MiB layer slice updated atomically
	layerOffset  = 8 << 20  // update layer at 8 MiB offset
	scratchBytes = 4 << 20  // 4 MiB unified-memory anonymous scratch buffer
)

func main() {
	root, err := os.MkdirTemp("", "apfs-weight-ckpt-*")
	must(err, "mkdirtemp")
	defer os.RemoveAll(root)

	livePath := filepath.Join(root, "shard-00001.weights")
	ckptPath := filepath.Join(root, "shard-00001.ckpt.v1")
	stagePath := filepath.Join(root, "shard-00001.staging")
	fmt.Printf("apfs-weight-checkpoint (size=%d MiB, temp=%s)\n\n", shardBytes>>20, root)

	// [1] Create synthetic 32 MiB weight shard and flush with F_FULLFSYNC.
	t0 := time.Now()
	origSum := writeShard(livePath, shardBytes)
	writeDur := time.Since(t0)
	fmt.Printf("[1] Created & F_FULLFSYNC'd %d MiB weight shard in %v (%.1f MiB/s)\n",
		shardBytes>>20, writeDur.Round(time.Microsecond), mibPerSec(shardBytes, writeDur))

	// [2] Stream weights via OpenMapped(NoCache, Sequential) and manage VM pages.
	tStream := time.Now()
	streamSum, fileAdviseNote := streamAndAdvise(livePath)
	streamDur := time.Since(tStream)
	if streamSum != origSum {
		log.Fatalf("stream checksum mismatch: got %016x, want %016x", streamSum, origSum)
	}
	fmt.Printf("[2] Unified-Memory Weight Streaming (F_NOCACHE + MADV_SEQUENTIAL)\n")
	fmt.Printf("    reduced %d MiB in %v (%.1f MiB/s), checksum=%016x\n",
		shardBytes>>20, streamDur.Round(time.Microsecond), mibPerSec(shardBytes, streamDur), streamSum)
	fmt.Printf("    VM reclaim/reuse: file=%s; anon %d MiB scratch=FreeReusable -> FreeReuse ok\n",
		fileAdviseNote, scratchBytes>>20)

	// [3] Instant <1ms CoW checkpoint via CloneFile.
	tCkpt := time.Now()
	must(apfs.CloneFile(livePath, ckptPath, apfs.WithNoOwnerCopy()), "checkpoint clonefile")
	fmt.Printf("[3] Instant CoW Checkpoint\n    apfs.CloneFile(%d MiB): %d µs\n",
		shardBytes>>20, time.Since(tCkpt).Microseconds())

	// [4] Crash-safe CoW atomic update: CloneFile -> mutate layer -> FullSync -> Rename.
	dClone, dMut, dSync, dRen := atomicLayerUpdate(livePath, stagePath)
	fmt.Printf("[4] Crash-Safe CoW Atomic Layer Update (%d MiB slice at +%d MiB)\n",
		layerBytes>>20, layerOffset>>20)
	fmt.Printf("    CloneFile: %5d µs | Mutate: %5d µs | FullSync: %v | Rename: %4d µs\n",
		dClone.Microseconds(), dMut.Microseconds(), dSync.Round(time.Microsecond), dRen.Microseconds())

	// [5] Verify checkpoint still holds v1 weights while live shard holds v2 weights.
	ckptSum, liveSum := checksumMapped(ckptPath), checksumMapped(livePath)
	if ckptSum != origSum || liveSum == origSum {
		log.Fatalf("integrity check failed: orig=%016x ckpt=%016x live=%016x", origSum, ckptSum, liveSum)
	}
	fmt.Printf("[5] Integrity Verified\n")
	fmt.Printf("    checkpoint v1 checksum=%016x (matches pre-update: %v)\n", ckptSum, ckptSum == origSum)
	fmt.Printf("    live shard v2 checksum=%016x (updated atomically: %v)\n", liveSum, liveSum != origSum)
}

func atomicLayerUpdate(livePath, stagePath string) (dClone, dMut, dSync, dRen time.Duration) {
	t0 := time.Now()
	must(apfs.CloneFile(livePath, stagePath, apfs.WithNoOwnerCopy()), "staging clonefile")
	dClone = time.Since(t0)

	t1 := time.Now()
	sm, err := apfs.OpenMapped(stagePath, apfs.MapOptions{Writable: true})
	must(err, "open staging mapped")
	layer := sm.Bytes()[layerOffset : layerOffset+layerBytes]
	for i := 0; i+8 <= len(layer); i += 8 {
		v := binary.LittleEndian.Uint64(layer[i : i+8])
		binary.LittleEndian.PutUint64(layer[i:i+8], v+0xCAFEBABE12345678)
	}
	dMut = time.Since(t1)

	t2 := time.Now()
	must(apfs.FullSync(sm.Fd()), "staging F_FULLFSYNC")
	dSync = time.Since(t2)
	must(sm.Close(), "close staging")

	t3 := time.Now()
	must(os.Rename(stagePath, livePath), "atomic rename")
	dRen = time.Since(t3)
	return
}

func writeShard(path string, size int) uint64 {
	f, err := os.Create(path)
	must(err, "create shard")
	defer f.Close()

	buf := make([]byte, 1<<20)
	var sum uint64
	for off := 0; off < size; off += len(buf) {
		n := min(len(buf), size-off)
		for i := 0; i+8 <= n; i += 8 {
			v := uint64(off+i)*0x9e3779b97f4a7c15 ^ 0x55AA55AA55AA55AA
			binary.LittleEndian.PutUint64(buf[i:i+8], v)
			sum = bits.RotateLeft64(sum, 7) ^ v
		}
		_, err := f.Write(buf[:n])
		must(err, "write shard")
	}
	must(apfs.FullSync(f.Fd()), "F_FULLFSYNC shard")
	return sum
}

func streamAndAdvise(path string) (uint64, string) {
	mf, err := apfs.OpenMapped(path, apfs.MapOptions{NoCache: true, Advice: apfs.Sequential})
	must(err, "open mapped")
	defer mf.Close()

	scratch, err := syscall.Mmap(-1, 0, scratchBytes,
		syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	must(err, "anon mmap")
	defer syscall.Munmap(scratch)

	sum := reduce(mf.Bytes())
	binary.LittleEndian.PutUint64(scratch[:8], sum)

	// XNU restricts MADV_FREE_REUSABLE to writable anonymous memory; fall back
	// to MADV_DONTNEED for read-only file-backed mappings.
	fileNote := "FreeReusable -> FreeReuse"
	if err := mf.Madvise(apfs.FreeReusable); err != nil {
		must(mf.Madvise(apfs.DontNeed), "madvise file DontNeed")
		fileNote = "DontNeed (XNU RO file fallback)"
	} else {
		must(mf.Madvise(apfs.FreeReuse), "madvise file FreeReuse")
	}
	must(apfs.Madvise(scratch, apfs.FreeReusable), "madvise scratch FreeReusable")
	must(apfs.Madvise(scratch, apfs.FreeReuse), "madvise scratch FreeReuse")
	return sum, fileNote
}

func checksumMapped(path string) uint64 {
	mf, err := apfs.OpenMapped(path, apfs.MapOptions{NoCache: true, Advice: apfs.Sequential})
	must(err, "open mapped")
	defer mf.Close()
	return reduce(mf.Bytes())
}

func reduce(b []byte) uint64 {
	var sum uint64
	for i := 0; i+8 <= len(b); i += 8 {
		sum = bits.RotateLeft64(sum, 7) ^ binary.LittleEndian.Uint64(b[i:i+8])
	}
	return sum
}

func mibPerSec(bytes int, d time.Duration) float64 {
	if d <= 0 {
		return 0
	}
	return (float64(bytes) / (1 << 20)) / d.Seconds()
}

func must(err error, op string) {
	if err != nil {
		log.Fatalf("%s: %v", op, err)
	}
}
