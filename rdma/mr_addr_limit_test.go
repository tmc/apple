package rdma

import (
	"os"
	"runtime"
	"syscall"
	"testing"
	"unsafe"
)

// TestRegMrAddressLimit records which memory Apple's RDMA provider will
// register: mmap memory below 1 TiB, but not Go heap memory, which on
// darwin/arm64 lives far above that. x/jaccl documents the limit, so a macOS
// release that moves it should fail here.
func TestRegMrAddressLimit(t *testing.T) {
	name := os.Getenv("APPLE_RDMA_DEVICE")
	if os.Getenv("APPLE_RDMA_MR_LIMIT") != "1" || name == "" {
		t.Skip("set APPLE_RDMA_MR_LIMIT=1 and APPLE_RDMA_DEVICE to probe ibv_reg_mr address limits")
	}
	list, err := OpenDeviceList()
	if err != nil {
		t.Fatalf("OpenDeviceList: %v", err)
	}
	defer list.Close()
	var dev Device
	for _, d := range list.Devices() {
		if d.Name == name {
			dev = d
		}
	}
	if dev.Handle == 0 {
		t.Fatalf("APPLE_RDMA_DEVICE=%q not found", name)
	}
	ctx, err := IbvOpenDevice(dev.Handle)
	if err != nil {
		t.Fatalf("ibv_open_device: %v", err)
	}
	defer IbvCloseDevice(ctx)
	pd, err := IbvAllocPd(ctx)
	if err != nil {
		t.Fatalf("ibv_alloc_pd: %v", err)
	}
	defer IbvDeallocPd(pd)

	reg := func(b []byte) error {
		mr, err := IbvRegMr(pd, uintptr(unsafe.Pointer(unsafe.SliceData(b))), uintptr(len(b)), IBV_ACCESS_LOCAL_WRITE)
		runtime.KeepAlive(b)
		if err == nil {
			IbvDeregMr(mr)
		}
		return err
	}
	const n = 1 << 20
	fixed := func(addr uintptr) []byte {
		p, _, errno := syscall.Syscall6(syscall.SYS_MMAP, addr, n, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON|syscall.MAP_FIXED, ^uintptr(0), 0)
		if errno != 0 {
			t.Fatalf("mmap at %#x: %v", addr, errno)
		}
		t.Cleanup(func() { syscall.Syscall(syscall.SYS_MUNMAP, p, n, 0) })
		return unsafe.Slice((*byte)(unsafe.Pointer(p)), n)
	}

	tests := []struct {
		name string
		buf  []byte
		ok   bool
	}{
		{"mmap", mustMmap(t, n), true},
		{"mmap below 1 TiB", fixed(1<<40 - 16<<20), true},
		{"mmap at 1 TiB", fixed(1 << 40), false},
		{"go heap", make([]byte, n), false},
	}
	for _, tt := range tests {
		addr := uintptr(unsafe.Pointer(unsafe.SliceData(tt.buf)))
		err := reg(tt.buf)
		if (err == nil) != tt.ok {
			t.Errorf("%s at %#x: ibv_reg_mr err = %v, want ok=%v", tt.name, addr, err, tt.ok)
		}
	}
}

func mustMmap(t *testing.T, n int) []byte {
	b, err := syscall.Mmap(-1, 0, n, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		t.Fatalf("mmap: %v", err)
	}
	t.Cleanup(func() { syscall.Munmap(b) })
	return b
}
