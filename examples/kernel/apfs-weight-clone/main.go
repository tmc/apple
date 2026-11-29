//go:build darwin

// Command apfs-weight-clone demonstrates Darwin APFS copy-on-write cloning
// and controlled unified-memory weight streaming using x/apfs without cgo.
package main

import (
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/tmc/apple/x/apfs"
)

type benchReport struct {
	SizeBytes        int64
	ChunkBytes       int
	CreateDuration   time.Duration
	CloneDuration    time.Duration
	CopyDuration     time.Duration
	CoWIsolationOK   bool
	DefaultStreamDur time.Duration
	NoCacheStreamDur time.Duration
	MappedStreamDur  time.Duration
	DefaultChecksum  uint64
	NoCacheChecksum  uint64
	MappedChecksum   uint64
}

func main() {
	sizeMiB := flag.Int("size-mib", 64, "synthetic weight checkpoint size in MiB")
	chunkMiB := flag.Int("chunk-mib", 4, "streaming layer window size in MiB")
	flag.Parse()

	if *sizeMiB <= 0 {
		log.Fatal("-size-mib must be positive")
	}
	if *chunkMiB <= 0 {
		log.Fatal("-chunk-mib must be positive")
	}

	dir, err := os.MkdirTemp("", "apfs-weight-clone-*")
	if err != nil {
		log.Fatalf("mkdirtemp: %v", err)
	}
	defer os.RemoveAll(dir)

	rep, err := runBenchmark(dir, int64(*sizeMiB)<<20, *chunkMiB<<20)
	if err != nil {
		log.Fatalf("benchmark failed: %v", err)
	}

	sizeF := float64(rep.SizeBytes) / (1 << 20)
	speedup := float64(rep.CopyDuration) / float64(max(rep.CloneDuration, time.Nanosecond))

	fmt.Printf("apfs-weight-clone: size=%.0f MiB, chunk=%d MiB, dir=%s\n\n",
		sizeF, rep.ChunkBytes>>20, dir)

	fmt.Printf("[1] Synthetic checkpoint written & F_FULLFSYNC'd in %v (%.1f MiB/s)\n\n",
		rep.CreateDuration.Round(time.Microsecond), mibPerSec(rep.SizeBytes, rep.CreateDuration))

	fmt.Printf("[2] Checkpoint Clone vs Full Byte Copy\n")
	fmt.Printf("    apfs.CloneFile (CoW):  %10v\n", rep.CloneDuration.Round(time.Microsecond))
	fmt.Printf("    io.Copy + Sync:        %10v (%.1f MiB/s)\n",
		rep.CopyDuration.Round(time.Microsecond), mibPerSec(rep.SizeBytes, rep.CopyDuration))
	fmt.Printf("    CoW speedup:           %9.1fx\n\n", speedup)

	fmt.Printf("[3] CoW Isolation Verification\n")
	fmt.Printf("    mutated clone pages; original checksum intact: %v\n\n", rep.CoWIsolationOK)

	fmt.Printf("[4] Weight Streaming Benchmark (checksum=%016x)\n", rep.DefaultChecksum)
	fmt.Printf("    default read:                          %10v (%7.1f MiB/s)\n",
		rep.DefaultStreamDur.Round(time.Microsecond), mibPerSec(rep.SizeBytes, rep.DefaultStreamDur))
	fmt.Printf("    F_NOCACHE read:                        %10v (%7.1f MiB/s)\n",
		rep.NoCacheStreamDur.Round(time.Microsecond), mibPerSec(rep.SizeBytes, rep.NoCacheStreamDur))
	fmt.Printf("    F_NOCACHE + mmap (WillNeed/Reusable):  %10v (%7.1f MiB/s)\n",
		rep.MappedStreamDur.Round(time.Microsecond), mibPerSec(rep.SizeBytes, rep.MappedStreamDur))
}

func mibPerSec(bytes int64, d time.Duration) float64 {
	if d <= 0 {
		return 0
	}
	return (float64(bytes) / (1 << 20)) / d.Seconds()
}

func runBenchmark(dir string, sizeBytes int64, chunkBytes int) (benchReport, error) {
	if chunkBytes > int(sizeBytes) {
		chunkBytes = int(sizeBytes)
	}
	rep := benchReport{
		SizeBytes:  sizeBytes,
		ChunkBytes: chunkBytes,
	}

	origPath := filepath.Join(dir, "weights-orig.bin")
	clonePath := filepath.Join(dir, "weights-clone.bin")
	copyPath := filepath.Join(dir, "weights-copy.bin")

	// [1] Write synthetic weight file.
	t0 := time.Now()
	origChecksum, err := writeSyntheticWeights(origPath, sizeBytes, chunkBytes)
	if err != nil {
		return rep, fmt.Errorf("write synthetic weights: %w", err)
	}
	rep.CreateDuration = time.Since(t0)

	// [2] Benchmark CoW CloneFile vs full io.Copy.
	tClone := time.Now()
	if err := apfs.CloneFile(origPath, clonePath, apfs.WithNoOwnerCopy()); err != nil {
		return rep, fmt.Errorf("clonefile: %w", err)
	}
	rep.CloneDuration = time.Since(tClone)

	tCopy := time.Now()
	if err := copyFile(origPath, copyPath); err != nil {
		return rep, fmt.Errorf("full copy: %w", err)
	}
	rep.CopyDuration = time.Since(tCopy)

	// [3] Verify CoW isolation: mutate pages in clone, verify original unchanged.
	if err := verifyCoWIsolation(origPath, clonePath, origChecksum); err != nil {
		return rep, fmt.Errorf("CoW isolation: %w", err)
	}
	rep.CoWIsolationOK = true

	// [4] Stream weights using default read, F_NOCACHE read, and F_NOCACHE + mmap + madvise.
	tDef := time.Now()
	defSum, err := streamRead(origPath, chunkBytes, false)
	if err != nil {
		return rep, fmt.Errorf("default stream: %w", err)
	}
	rep.DefaultStreamDur = time.Since(tDef)
	rep.DefaultChecksum = defSum

	tNC := time.Now()
	ncSum, err := streamRead(origPath, chunkBytes, true)
	if err != nil {
		return rep, fmt.Errorf("nocache stream: %w", err)
	}
	rep.NoCacheStreamDur = time.Since(tNC)
	rep.NoCacheChecksum = ncSum

	tMap := time.Now()
	mapSum, err := streamMapped(origPath, chunkBytes)
	if err != nil {
		return rep, fmt.Errorf("mapped stream: %w", err)
	}
	rep.MappedStreamDur = time.Since(tMap)
	rep.MappedChecksum = mapSum

	if defSum != origChecksum || ncSum != origChecksum || mapSum != origChecksum {
		return rep, fmt.Errorf("checksum mismatch: orig=%x default=%x nocache=%x mapped=%x",
			origChecksum, defSum, ncSum, mapSum)
	}
	return rep, nil
}

func writeSyntheticWeights(path string, sizeBytes int64, chunkBytes int) (uint64, error) {
	f, err := os.Create(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	buf := make([]byte, chunkBytes)
	var sum uint64
	var offset uint64
	for remaining := sizeBytes; remaining > 0; {
		n := len(buf)
		if int64(n) > remaining {
			n = int(remaining)
		}
		// Fill with deterministic 64-bit pattern simulating quantized weight blocks.
		for i := 0; i+8 <= n; i += 8 {
			v := (offset + uint64(i)) * 0x9e3779b97f4a7c15
			binary.LittleEndian.PutUint64(buf[i:i+8], v)
			sum ^= v
		}
		if _, err := f.Write(buf[:n]); err != nil {
			return 0, err
		}
		offset += uint64(n)
		remaining -= int64(n)
	}
	if err := apfs.FullSync(f.Fd()); err != nil {
		return 0, err
	}
	return sum, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}

func verifyCoWIsolation(origPath, clonePath string, origChecksum uint64) error {
	// Mutate first and middle pages in the clone via writable mmap.
	cm, err := apfs.OpenMapped(clonePath, apfs.MapOptions{Writable: true})
	if err != nil {
		return fmt.Errorf("open clone mapped: %w", err)
	}
	data := cm.Bytes()
	if len(data) < 16 {
		cm.Close()
		return errors.New("clone too small")
	}
	mid := (len(data) / 2) &^ 7
	origFirst := binary.LittleEndian.Uint64(data[0:8])
	origMid := binary.LittleEndian.Uint64(data[mid : mid+8])
	binary.LittleEndian.PutUint64(data[0:8], ^origFirst)
	binary.LittleEndian.PutUint64(data[mid:mid+8], origMid^0xdeadbeefcafebabe)
	if err := cm.Close(); err != nil {
		return fmt.Errorf("close clone: %w", err)
	}

	// Verify original file checksum is completely untouched.
	gotOrigSum, err := streamRead(origPath, 1<<20, false)
	if err != nil {
		return fmt.Errorf("verify original: %w", err)
	}
	if gotOrigSum != origChecksum {
		return fmt.Errorf("original checksum changed after clone mutation: got %x, want %x", gotOrigSum, origChecksum)
	}

	// Verify clone checksum actually changed.
	gotCloneSum, err := streamRead(clonePath, 1<<20, false)
	if err != nil {
		return fmt.Errorf("verify clone: %w", err)
	}
	if gotCloneSum == origChecksum {
		return errors.New("clone checksum unchanged after mutation")
	}
	return nil
}

func streamRead(path string, chunkBytes int, noCache bool) (uint64, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	if noCache {
		if err := apfs.SetNoCache(f.Fd(), true); err != nil {
			return 0, err
		}
		if err := apfs.SetReadAhead(f.Fd(), false); err != nil {
			return 0, err
		}
	}

	buf := make([]byte, chunkBytes)
	var sum uint64
	for {
		n, err := io.ReadFull(f, buf)
		if n > 0 {
			sum ^= checksumChunk(buf[:n])
		}
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			break
		}
		if err != nil {
			return 0, err
		}
	}
	return sum, nil
}

func streamMapped(path string, chunkBytes int) (uint64, error) {
	mf, err := apfs.OpenMapped(path, apfs.MapOptions{
		NoCache:          true,
		DisableReadAhead: true,
		Advice:           apfs.Sequential,
	})
	if err != nil {
		return 0, err
	}
	defer mf.Close()

	data := mf.Bytes()
	total := len(data)
	var sum uint64

	for off := 0; off < total; off += chunkBytes {
		end := min(off+chunkBytes, total)
		// Prefetch the next layer window before consuming the current one.
		if end < total {
			nextEnd := min(end+chunkBytes, total)
			_ = mf.MadviseRange(end, nextEnd-end, apfs.WillNeed)
		}
		sum ^= checksumChunk(data[off:end])
		// Release consumed layer pages so unified memory can reclaim them.
		// XNU restricts MADV_FREE_REUSABLE to writable/anonymous mappings,
		// so fall back to MADV_DONTNEED on read-only file-backed mappings.
		if err := mf.MadviseRange(off, end-off, apfs.FreeReusable); err != nil {
			_ = mf.MadviseRange(off, end-off, apfs.DontNeed)
		}
	}
	return sum, nil
}

func checksumChunk(b []byte) uint64 {
	var sum uint64
	for i := 0; i+8 <= len(b); i += 8 {
		sum ^= binary.LittleEndian.Uint64(b[i : i+8])
	}
	return sum
}
