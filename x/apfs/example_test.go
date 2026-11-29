//go:build darwin

package apfs_test

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/tmc/apple/x/apfs"
)

func Example() {
	dir, err := os.MkdirTemp("", "apfs-example-*")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)

	src := filepath.Join(dir, "weights.bin")
	dst := filepath.Join(dir, "checkpoint.bin")
	if err := os.WriteFile(src, []byte("layer0-weights"), 0o644); err != nil {
		log.Fatal(err)
	}

	if err := apfs.CloneFile(src, dst, apfs.WithNoOwnerCopy()); err != nil {
		log.Fatal(err)
	}

	mf, err := apfs.OpenMapped(dst, apfs.MapOptions{
		NoCache: true,
		Advice:  apfs.Sequential,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer mf.Close()

	fmt.Println(string(mf.Bytes()))
	// Output:
	// layer0-weights
}

func ExampleCloneFile() {
	dir, err := os.MkdirTemp("", "apfs-clone-*")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)

	src := filepath.Join(dir, "model.bin")
	dst := filepath.Join(dir, "model-cow.bin")
	if err := os.WriteFile(src, []byte("checkpoint-v1"), 0o644); err != nil {
		log.Fatal(err)
	}

	if err := apfs.CloneFile(src, dst); err != nil {
		log.Fatal(err)
	}

	got, err := os.ReadFile(dst)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(got))
	// Output:
	// checkpoint-v1
}

func ExampleOpenMapped() {
	dir, err := os.MkdirTemp("", "apfs-map-*")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)

	path := filepath.Join(dir, "shard.bin")
	if err := os.WriteFile(path, []byte("hello-mmap"), 0o644); err != nil {
		log.Fatal(err)
	}

	mf, err := apfs.OpenMapped(path, apfs.MapOptions{
		NoCache: true,
		Advice:  apfs.WillNeed,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer mf.Close()

	if err := mf.Madvise(apfs.DontNeed); err != nil {
		log.Fatal(err)
	}
	fmt.Println(mf.Len(), string(mf.Bytes()))
	// Output:
	// 10 hello-mmap
}

func ExampleSharedExtentBytes() {
	a := []apfs.Extent{{LogicalOffset: 0, PhysicalOffset: 4096, Length: 8192}}
	b := []apfs.Extent{{LogicalOffset: 0, PhysicalOffset: 8192, Length: 8192}}
	fmt.Println(apfs.SharedExtentBytes(a, b))
	// Output:
	// 4096
}

func ExamplePunchHole() {
	dir, err := os.MkdirTemp("", "apfs-punch-*")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)

	f, err := os.Create(filepath.Join(dir, "data.bin"))
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	if _, err := f.Write(make([]byte, 64*1024)); err != nil {
		log.Fatal(err)
	}
	if err := apfs.PunchHole(f, 0, 32*1024); err != nil {
		log.Fatal(err)
	}
	if err := apfs.BarrierSync(f); err != nil {
		log.Fatal(err)
	}
	info, err := f.Stat()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(info.Size())
	// Output:
	// 65536
}
