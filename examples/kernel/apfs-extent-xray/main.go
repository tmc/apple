//go:build darwin

// Command apfs-extent-xray demonstrates APFS physical extent inspection
// (F_LOG2PHYS_EXT), copy-on-write divergence after a single-page mutation,
// and sparse hole punching (F_PUNCHHOLE) using x/apfs with zero cgo.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/tmc/apple/x/apfs"
)

const (
	fileSize   = 2 << 20 // 2 MiB
	pageSize   = 4 << 10 // 4 KiB
	mutateOff  = 1 << 20 // middle of file (1 MiB)
	punchOff   = 0       // first 1 MiB
	punchLen   = 1 << 20
	mapBuckets = 64
)

func main() {
	root, err := os.MkdirTemp("", "apfs-extent-xray-*")
	must(err, "mkdirtemp")
	defer os.RemoveAll(root)

	origPath := filepath.Join(root, "orig.bin")
	clonePath := filepath.Join(root, "clone.bin")

	fmt.Printf("apfs-extent-xray (temp=%s)\n\n", root)

	// 1. Create 2 MiB synthetic file and sync so APFS assigns physical extents.
	orig := createSyncedFile(origPath, fileSize)
	defer orig.Close()

	// 2. Clone via APFS copy-on-write and inspect physical extents.
	must(apfs.CloneFile(origPath, clonePath), "clonefile")
	clone, err := os.OpenFile(clonePath, os.O_RDWR, 0)
	must(err, "open clone")
	defer clone.Close()

	origExt, err := apfs.Extents(orig)
	must(err, "extents orig")
	cloneExt, err := apfs.Extents(clone)
	must(err, "extents clone")
	sharedBefore := apfs.SharedExtentBytes(origExt, cloneExt)

	fmt.Println("[1] After apfs.CloneFile (before mutation)")
	printExtents("orig ", origExt, origExt)
	printExtents("clone", cloneExt, origExt)
	fmt.Printf("    shared physical bytes: %d / %d (%.1f%%)\n",
		sharedBefore, fileSize, pct(sharedBefore, fileSize))
	fmt.Printf("    extent map (64x32KiB): [%s]  (= shared, D diverged, . hole)\n\n",
		renderMap(origExt, cloneExt, fileSize, mapBuckets))

	// 3. Mutate a single 4 KiB page in the middle of the clone and re-query.
	patch := bytes.Repeat([]byte{0xEE}, pageSize)
	_, err = clone.WriteAt(patch, mutateOff)
	must(err, "writeAt clone")
	must(clone.Sync(), "sync clone")

	cloneMutExt, err := apfs.Extents(clone)
	must(err, "extents clone after mutate")
	sharedAfter := apfs.SharedExtentBytes(origExt, cloneMutExt)

	fmt.Printf("[2] After mutating 4 KiB page at logical offset 0x%x\n", mutateOff)
	printExtents("clone", cloneMutExt, origExt)
	fmt.Printf("    shared physical bytes: %d / %d (%.1f%%), diverged: %d KiB\n",
		sharedAfter, fileSize, pct(sharedAfter, fileSize), (fileSize-sharedAfter)/1024)
	fmt.Printf("    extent map (64x32KiB): [%s]  (= shared, D diverged, . hole)\n\n",
		renderMap(origExt, cloneMutExt, fileSize, mapBuckets))

	// 4. Punch a 1 MiB sparse hole in the clone and verify disk blocks + zeros.
	blocksBefore := diskBlocks(clone)
	must(apfs.PunchHole(clone, punchOff, punchLen), "punch hole")
	must(clone.Sync(), "sync after punch")

	blocksAfter := diskBlocks(clone)
	cloneHoleExt, err := apfs.Extents(clone)
	must(err, "extents clone after punch")
	info, err := clone.Stat()
	must(err, "stat clone")

	buf := make([]byte, punchLen)
	_, err = clone.ReadAt(buf, punchOff)
	must(err, "readAt punched range")
	allZero := bytes.Count(buf, []byte{0}) == len(buf)
	if !allZero || info.Size() != fileSize {
		log.Fatalf("punch verification failed: allZero=%v size=%d", allZero, info.Size())
	}

	fmt.Printf("[3] After apfs.PunchHole [%#x, +%d KiB)\n", punchOff, punchLen/1024)
	printExtents("clone", cloneHoleExt, origExt)
	fmt.Printf("    st_blocks: %d (%d KiB) -> %d (%d KiB) on disk\n",
		blocksBefore, blocksBefore/2, blocksAfter, blocksAfter/2)
	fmt.Printf("    logical size unchanged: %d KiB; punched range reads all zeros: %v\n",
		info.Size()/1024, allZero)
	fmt.Printf("    extent map (64x32KiB): [%s]  (= shared, D diverged, . hole)\n",
		renderMap(origExt, cloneHoleExt, fileSize, mapBuckets))
}

func createSyncedFile(path string, size int) *os.File {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0o644)
	must(err, "create file")
	data := make([]byte, size)
	for i := 0; i+8 <= len(data); i += 8 {
		binary.LittleEndian.PutUint64(data[i:i+8], uint64(i)*0x9e3779b97f4a7c15^0xA5A55A5A)
	}
	_, err = f.Write(data)
	must(err, "write orig")
	must(f.Sync(), "sync orig")
	return f
}

func printExtents(label string, exts, ref []apfs.Extent) {
	for i, e := range exts {
		tag := "DIVERGED"
		if apfs.SharedExtentBytes([]apfs.Extent{e}, ref) == e.Length {
			tag = "SHARED"
		}
		fmt.Printf("    %s[%d]: logical 0x%06x..0x%06x (%4d KiB) -> phys 0x%012x  [%s]\n",
			label, i, e.LogicalOffset, e.LogicalOffset+e.Length, e.Length/1024, e.PhysicalOffset, tag)
	}
}

func renderMap(orig, cur []apfs.Extent, total int64, buckets int) string {
	step := total / int64(buckets)
	var b strings.Builder
	b.Grow(buckets)
	for i := range buckets {
		lo, hi := int64(i)*step, int64(i+1)*step
		var hasAlloc, hasDiverged bool
		for _, e := range cur {
			ovLo, ovHi := max(lo, e.LogicalOffset), min(hi, e.LogicalOffset+e.Length)
			if ovHi <= ovLo {
				continue
			}
			hasAlloc = true
			sub := apfs.Extent{
				LogicalOffset:  ovLo,
				PhysicalOffset: e.PhysicalOffset + (ovLo - e.LogicalOffset),
				Length:         ovHi - ovLo,
			}
			if apfs.SharedExtentBytes([]apfs.Extent{sub}, orig) < sub.Length {
				hasDiverged = true
			}
		}
		switch {
		case !hasAlloc:
			b.WriteByte('.')
		case hasDiverged:
			b.WriteByte('D')
		default:
			b.WriteByte('=')
		}
	}
	return b.String()
}

func diskBlocks(f *os.File) int64 {
	var st syscall.Stat_t
	must(syscall.Fstat(int(f.Fd()), &st), "fstat")
	return st.Blocks
}

func pct(n, total int64) float64 {
	return float64(n) * 100 / float64(total)
}

func must(err error, op string) {
	if err != nil {
		log.Fatalf("%s: %v", op, err)
	}
}
