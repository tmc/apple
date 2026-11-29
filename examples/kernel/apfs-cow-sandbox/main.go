//go:build darwin

// Command apfs-cow-sandbox demonstrates instant APFS copy-on-write directory
// tree sandboxes and a zero-copy content-addressed artifact store using x/apfs.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/tmc/apple/x/apfs"
)

const (
	numSandboxes = 4
	dbSizeBytes  = 8 << 20 // 8 MiB synthetic SQLite/data blob
	casBlobBytes = 4 << 20 // 4 MiB synthetic build artifact
)

func main() {
	root, err := os.MkdirTemp("", "apfs-cow-sandbox-*")
	must(err, "mkdirtemp")
	defer os.RemoveAll(root)

	fmt.Printf("apfs-cow-sandbox (temp=%s)\n\n", root)
	runTreeSandboxes(root)
	fmt.Println()
	runCASDemo(root)
}

func runTreeSandboxes(root string) {
	baseDir := filepath.Join(root, "base-workspace")
	seedWorkspace(baseDir)
	baseDBHash := hashFile(filepath.Join(baseDir, "data", "state.db"))
	baseCfgHash := hashFile(filepath.Join(baseDir, "config.json"))

	fmt.Printf("[Part A] Instant CoW Directory-Tree Sandboxes (base: 4 files, %d MiB data blob)\n", dbSizeBytes>>20)
	sandboxes := make([]string, numSandboxes)
	var totalClone time.Duration
	for i := range numSandboxes {
		dst := filepath.Join(root, fmt.Sprintf("sandbox-%d", i+1))
		sandboxes[i] = dst
		t0 := time.Now()
		must(apfs.CloneFile(baseDir, dst, apfs.WithNoOwnerCopy()), "clone sandbox")
		d := time.Since(t0)
		totalClone += d
		fmt.Printf("  fork sandbox-%d: clonefile(dir) = %6d µs\n", i+1, d.Microseconds())
	}
	fmt.Printf("  mean full-tree clone latency: %d µs across %d sandboxes\n",
		(totalClone / numSandboxes).Microseconds(), numSandboxes)

	// Mutate all sandboxes concurrently (config + multi-MB data blob).
	errs := make([]error, numSandboxes)
	markers := make([][]byte, numSandboxes)
	var wg sync.WaitGroup
	for i, sb := range sandboxes {
		markers[i] = fmt.Appendf(nil, "SANDBOX-%d-MUTATION", i+1)
		wg.Add(1)
		go func(idx int, dir string, tag []byte) {
			defer wg.Done()
			cfg := fmt.Sprintf("{\"sandbox\":%d,\"status\":\"mutated\"}\n", idx+1)
			if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(cfg), 0o644); err != nil {
				errs[idx] = err
				return
			}
			errs[idx] = writeAt(filepath.Join(dir, "data", "state.db"), int64(idx)*4096, tag)
		}(i, sb, markers[i])
	}
	wg.Wait()
	for _, err := range errs {
		must(err, "concurrent sandbox mutation")
	}

	// Verify base workspace is byte-identical and sandboxes are mutually isolated.
	if hashFile(filepath.Join(baseDir, "data", "state.db")) != baseDBHash ||
		hashFile(filepath.Join(baseDir, "config.json")) != baseCfgHash {
		log.Fatal("base workspace mutated by sandbox writes")
	}
	for i, sb := range sandboxes {
		dbPath := filepath.Join(sb, "data", "state.db")
		if !bytes.Equal(readAt(dbPath, int64(i)*4096, len(markers[i])), markers[i]) {
			log.Fatalf("sandbox-%d missing own mutation", i+1)
		}
		peer := (i + 1) % numSandboxes
		if bytes.Equal(readAt(dbPath, int64(peer)*4096, len(markers[peer])), markers[peer]) {
			log.Fatalf("sandbox-%d leaked sibling sandbox-%d mutation", i+1, peer+1)
		}
	}
	fmt.Printf("  isolation verified: base byte-identical (sha256=%s…), %d/%d sandboxes isolated\n",
		baseDBHash[:12], numSandboxes, numSandboxes)
}

func runCASDemo(root string) {
	casDir, wsDir := filepath.Join(root, "cas"), filepath.Join(root, "workspace-cas")
	must(os.MkdirAll(casDir, 0o755), "mkdir cas")
	must(os.MkdirAll(wsDir, 0o755), "mkdir workspace")

	blob := makeSyntheticBlob(casBlobBytes, 0xA5A55A5A)
	sum := sha256.Sum256(blob)
	digest := hex.EncodeToString(sum[:])
	casPath := filepath.Join(casDir, digest)
	must(os.WriteFile(casPath, blob, 0o444), "write cas object")

	matPath := filepath.Join(wsDir, "artifact.bin")
	t0 := time.Now()
	must(apfs.CloneFile(casPath, matPath, apfs.WithNoOwnerCopy()), "materialize cas object")
	matDur := time.Since(t0)

	must(os.Chmod(matPath, 0o644), "chmod materialized")
	must(writeAt(matPath, 0, []byte("WORKSPACE-LOCAL-PATCH")), "patch materialized")

	casAfter, matAfter := hashFile(casPath), hashFile(matPath)
	if casAfter != digest || matAfter == digest {
		log.Fatalf("CAS isolation failed: cas=%s mat=%s", casAfter, matAfter)
	}
	fmt.Printf("[Part B] Zero-Copy SHA-256 Content-Addressed Artifact Store (%d MiB object)\n", casBlobBytes>>20)
	fmt.Printf("  stored cas/%s…\n", digest[:16])
	fmt.Printf("  materialized via apfs.CloneFile in %d µs\n", matDur.Microseconds())
	fmt.Printf("  mutated workspace copy (sha256=%s…); CAS object intact: %v\n",
		matAfter[:12], casAfter == digest)
}

func seedWorkspace(dir string) {
	for _, sub := range []string{"src", "data"} {
		must(os.MkdirAll(filepath.Join(dir, sub), 0o755), "mkdir workspace")
	}
	files := map[string][]byte{
		"main.go":       []byte("package main\nfunc main() {}\n"),
		"config.json":   []byte("{\"sandbox\":0,\"status\":\"clean\"}\n"),
		"src/worker.go": []byte("package src\nconst Version = 1\n"),
		"data/state.db": makeSyntheticBlob(dbSizeBytes, 0x517CC1B7),
	}
	for rel, data := range files {
		must(os.WriteFile(filepath.Join(dir, rel), data, 0o644), "seed "+rel)
	}
}

func makeSyntheticBlob(size int, seed uint64) []byte {
	b := make([]byte, size)
	for i := 0; i+8 <= len(b); i += 8 {
		binary.LittleEndian.PutUint64(b[i:i+8], seed^uint64(i)*0x9e3779b97f4a7c15)
	}
	return b
}

func writeAt(path string, off int64, data []byte) error {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteAt(data, off)
	return err
}

func readAt(path string, off int64, n int) []byte {
	f, err := os.Open(path)
	must(err, "open")
	defer f.Close()
	buf := make([]byte, n)
	_, err = f.ReadAt(buf, off)
	must(err, "readAt")
	return buf
}

func hashFile(path string) string {
	f, err := os.Open(path)
	must(err, "open")
	defer f.Close()
	h := sha256.New()
	_, err = io.Copy(h, f)
	must(err, "hash")
	return hex.EncodeToString(h.Sum(nil))
}

func must(err error, op string) {
	if err != nil {
		log.Fatalf("%s: %v", op, err)
	}
}
