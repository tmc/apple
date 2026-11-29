package rdma

import (
	"errors"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

type savedRDMAFuncs struct {
	allocPD        func(RDMAContext) RDMAPD
	ackCQEvents    func(RDMACQ, uint32)
	closeDevice    func(RDMAContext) int32
	createChannel  func(RDMAContext) RDMACompChannel
	createCQ       func(RDMAContext, int32, uintptr, uintptr, int32) RDMACQ
	createQP       func(RDMAPD, uintptr) RDMAQP
	deallocPD      func(RDMAPD) int32
	deregMR        func(RDMAMR) int32
	destroyChannel func(RDMACompChannel) int
	destroyCQ      func(RDMACQ) int32
	destroyQP      func(RDMAQP) int32
	freeDeviceList func(RDMADeviceList)
	getCQEvent     func(RDMACompChannel, uintptr, uintptr) int
	modifyQP       func(RDMAQP, uintptr, int32) int32
	openDevice     func(RDMADevice) RDMAContext
	queryDevice    func(RDMAContext, uintptr) int32
	queryGID       func(RDMAContext, uint8, int32, uintptr) int32
	queryPort      func(RDMAContext, uint8, uintptr) int32
	regMR          func(RDMAPD, uintptr, uintptr, int32) RDMAMR
}

func saveRDMAFuncs(t *testing.T) {
	t.Helper()
	saved := savedRDMAFuncs{
		allocPD:        _ibvAllocPd,
		ackCQEvents:    _ibvAckCqEvents,
		closeDevice:    _ibvCloseDevice,
		createChannel:  _ibvCreateCompChannel,
		createCQ:       _ibvCreateCq,
		createQP:       _ibvCreateQp,
		deallocPD:      _ibvDeallocPd,
		deregMR:        _ibvDeregMr,
		destroyChannel: _ibvDestroyCompChannel,
		destroyCQ:      _ibvDestroyCq,
		destroyQP:      _ibvDestroyQp,
		freeDeviceList: _ibvFreeDeviceList,
		getCQEvent:     _ibvGetCqEvent,
		modifyQP:       _ibvModifyQp,
		openDevice:     _ibvOpenDevice,
		queryDevice:    _ibvQueryDevice,
		queryGID:       _ibvQueryGid,
		queryPort:      _ibvQueryPort,
		regMR:          _ibvRegMr,
	}
	t.Cleanup(func() {
		_ibvAllocPd = saved.allocPD
		_ibvAckCqEvents = saved.ackCQEvents
		_ibvCloseDevice = saved.closeDevice
		_ibvCreateCompChannel = saved.createChannel
		_ibvCreateCq = saved.createCQ
		_ibvCreateQp = saved.createQP
		_ibvDeallocPd = saved.deallocPD
		_ibvDeregMr = saved.deregMR
		_ibvDestroyCompChannel = saved.destroyChannel
		_ibvDestroyCq = saved.destroyCQ
		_ibvDestroyQp = saved.destroyQP
		_ibvFreeDeviceList = saved.freeDeviceList
		_ibvGetCqEvent = saved.getCQEvent
		_ibvModifyQp = saved.modifyQP
		_ibvOpenDevice = saved.openDevice
		_ibvQueryDevice = saved.queryDevice
		_ibvQueryGid = saved.queryGID
		_ibvQueryPort = saved.queryPort
		_ibvRegMr = saved.regMR
	})
}

func TestZeroHandleTeardownRefusesProviderCall(t *testing.T) {
	saveRDMAFuncs(t)
	var calls int
	_ibvCloseDevice = func(RDMAContext) int32 { calls++; return 0 }
	_ibvDeallocPd = func(RDMAPD) int32 { calls++; return 0 }
	_ibvDeregMr = func(RDMAMR) int32 { calls++; return 0 }
	_ibvDestroyCq = func(RDMACQ) int32 { calls++; return 0 }
	_ibvDestroyQp = func(RDMAQP) int32 { calls++; return 0 }
	_ibvFreeDeviceList = func(RDMADeviceList) { calls++ }

	tests := []struct {
		name string
		call func() error
	}{
		{"close device", func() error { _, err := IbvCloseDevice(0); return err }},
		{"dealloc pd", func() error { _, err := IbvDeallocPd(0); return err }},
		{"dereg mr", func() error { _, err := IbvDeregMr(0); return err }},
		{"destroy cq", func() error { _, err := IbvDestroyCq(0); return err }},
		{"destroy qp", func() error { _, err := IbvDestroyQp(0); return err }},
	}
	for _, tt := range tests {
		if err := tt.call(); err == nil {
			t.Fatalf("%s returned nil error", tt.name)
		}
	}
	if err := IbvFreeDeviceList(0); err != nil {
		t.Fatalf("free nil device list: %v", err)
	}
	if calls != 0 {
		t.Fatalf("provider called %d times for nil teardown handles", calls)
	}
}

func BenchmarkProviderCallNoop(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if got := rdmaProviderCall(func() int { return 1 }); got != 1 {
			b.Fatalf("rdmaProviderCall = %d, want 1", got)
		}
	}
}

func BenchmarkProviderCallWithErrnoNoop(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		got, _, _ := rdmaProviderCallWithErrno(func() int { return 1 })
		if got != 1 {
			b.Fatalf("rdmaProviderCallWithErrno = %d, want 1", got)
		}
	}
}

func TestDeviceListCloseIdempotent(t *testing.T) {
	saveRDMAFuncs(t)
	var calls int
	_ibvFreeDeviceList = func(RDMADeviceList) { calls++ }

	list := &DeviceList{
		list:    99,
		devices: []Device{{Handle: 1, Name: "rdma0"}},
	}
	if err := list.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := list.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if calls != 1 {
		t.Fatalf("free device list calls = %d, want 1", calls)
	}
	if got := list.Devices(); len(got) != 0 {
		t.Fatalf("Devices after Close length = %d, want 0", len(got))
	}
}

func TestDeviceListEntriesScansZeroCountList(t *testing.T) {
	// Allocate backing memory outside the Go heap via mmap, matching the C
	// memory returned by ibv_get_device_list, so -race checkptr validates
	// pointer arithmetic against non-Go memory.
	mem, err := syscall.Mmap(-1, 0, syscall.Getpagesize(), syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		t.Fatalf("mmap: %v", err)
	}
	t.Cleanup(func() { _ = syscall.Munmap(mem) })

	want := [...]RDMADevice{11, 22, 33, 0}
	raw := unsafe.Slice((*RDMADevice)(unsafe.Pointer(&mem[0])), len(want))
	copy(raw, want[:])

	got, err := rdmaDeviceListEntries(RDMADeviceList(uintptr(unsafe.Pointer(&raw[0]))), 0)
	if err != nil {
		t.Fatalf("rdmaDeviceListEntries: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("len = %d, want 3", len(got))
	}
	for i, w := range want[:3] {
		if got[i] != w {
			t.Fatalf("got[%d] = %d, want %d", i, got[i], w)
		}
	}
}

func TestTypedHelpersRejectNilPointers(t *testing.T) {
	saveRDMAFuncs(t)
	var calls int
	_ibvCreateQp = func(RDMAPD, uintptr) RDMAQP { calls++; return 0 }
	_ibvModifyQp = func(RDMAQP, uintptr, int32) int32 { calls++; return 0 }
	_ibvQueryPort = func(RDMAContext, uint8, uintptr) int32 { calls++; return 0 }
	_ibvQueryGid = func(RDMAContext, uint8, int32, uintptr) int32 { calls++; return 0 }
	_ibvQueryDevice = func(RDMAContext, uintptr) int32 { calls++; return 0 }

	tests := []struct {
		name string
		call func() error
	}{
		{"create qp", func() error { _, err := IbvCreateQpAttr(1, nil); return err }},
		{"modify qp", func() error { _, err := IbvModifyQpAttr(1, nil, 0); return err }},
		{"query port", func() error { _, err := IbvQueryPortAttr(1, 1, nil); return err }},
		{"query gid", func() error { _, err := IbvQueryGidInto(1, 1, 0, nil); return err }},
		{"query device", func() error { _, err := IbvQueryDeviceBytes(1, nil); return err }},
	}
	for _, tt := range tests {
		if err := tt.call(); err == nil {
			t.Fatalf("%s returned nil error", tt.name)
		}
	}
	if calls != 0 {
		t.Fatalf("provider called %d times for nil typed helper pointers", calls)
	}
}

func TestNilProviderResultClassified(t *testing.T) {
	saveRDMAFuncs(t)
	_ibvAllocPd = func(RDMAContext) RDMAPD { return 0 }
	rdmaRememberContext(123, "rdma_en_test")
	t.Cleanup(func() { rdmaForgetContext(123) })

	pd, err := IbvAllocPd(123)
	if pd != 0 {
		t.Fatalf("IbvAllocPd pd = %#x, want 0", uintptr(pd))
	}
	if !errors.Is(err, ErrNilProviderResult) {
		t.Fatalf("IbvAllocPd error = %v, want ErrNilProviderResult", err)
	}
	var pe *ProviderError
	if !errors.As(err, &pe) {
		t.Fatalf("IbvAllocPd error type = %T, want *ProviderError", err)
	}
	if pe.Operation != "ibv_alloc_pd" || pe.Device != "rdma_en_test" || !pe.ContextOpen {
		t.Fatalf("provider error = %#v", pe)
	}
	if pe.Result != "protection domain" || !pe.ReturnSet || pe.Return != 0 {
		t.Fatalf("provider result fields = %#v", pe)
	}
}

func TestNegativeProviderReturnClassified(t *testing.T) {
	saveRDMAFuncs(t)
	_ibvQueryPort = func(RDMAContext, uint8, uintptr) int32 { return -1 }
	rdmaRememberContext(123, "rdma_en_test")
	t.Cleanup(func() { rdmaForgetContext(123) })

	var port IbvPortAttr
	rc, err := IbvQueryPortAttr(123, 1, &port)
	if rc != -1 {
		t.Fatalf("IbvQueryPortAttr rc = %d, want -1", rc)
	}
	if !errors.Is(err, ErrNegativeProviderReturn) {
		t.Fatalf("IbvQueryPortAttr error = %v, want ErrNegativeProviderReturn", err)
	}
	var pe *ProviderError
	if !errors.As(err, &pe) {
		t.Fatalf("IbvQueryPortAttr error type = %T, want *ProviderError", err)
	}
	if pe.Operation != "ibv_query_port" || pe.Device != "rdma_en_test" || pe.Return != -1 || !pe.ContextOpen {
		t.Fatalf("provider error = %#v", pe)
	}
}

func TestNilInputClassified(t *testing.T) {
	var port IbvPortAttr
	rc, err := IbvQueryPortAttr(0, 1, &port)
	if rc != 0 {
		t.Fatalf("IbvQueryPortAttr rc = %d, want 0", rc)
	}
	if !errors.Is(err, ErrNilInput) {
		t.Fatalf("IbvQueryPortAttr error = %v, want ErrNilInput", err)
	}
	var pe *ProviderError
	if !errors.As(err, &pe) {
		t.Fatalf("IbvQueryPortAttr error type = %T, want *ProviderError", err)
	}
	if pe.Operation != "ibv_query_port" || pe.Input != "context handle" || pe.ContextOpen {
		t.Fatalf("provider error = %#v", pe)
	}
}

func TestDeviceOpenAttachesDeviceToProviderError(t *testing.T) {
	saveRDMAFuncs(t)
	_ibvOpenDevice = func(RDMADevice) RDMAContext { return 0 }

	ctx, err := (Device{Handle: 44, Name: "rdma_en_test"}).Open()
	if ctx != 0 {
		t.Fatalf("Device.Open ctx = %#x, want 0", uintptr(ctx))
	}
	if !errors.Is(err, ErrNilProviderResult) {
		t.Fatalf("Device.Open error = %v, want ErrNilProviderResult", err)
	}
	var pe *ProviderError
	if !errors.As(err, &pe) {
		t.Fatalf("Device.Open error type = %T, want *ProviderError", err)
	}
	if pe.Operation != "ibv_open_device" || pe.Device != "rdma_en_test" || pe.ContextOpen {
		t.Fatalf("provider error = %#v", pe)
	}
}

func TestZeroPollerPosterRefuseNilCalls(t *testing.T) {
	if got := (IbvCQPoller{}).Poll(1, &IbvWC{}); got != -1 {
		t.Fatalf("zero poller Poll = %d, want -1", got)
	}
	if got := (IbvCQPoller{}).Poll(1, nil); got != -1 {
		t.Fatalf("zero poller nil Poll = %d, want -1", got)
	}
	if got := (IbvQPPoster{}).PostSend(&IbvSendWR{}, new(*IbvSendWR)); got != -1 {
		t.Fatalf("zero poster PostSend = %d, want -1", got)
	}
	if got := (IbvQPPoster{}).PostRecv(&IbvRecvWR{}, new(*IbvRecvWR)); got != -1 {
		t.Fatalf("zero poster PostRecv = %d, want -1", got)
	}
}

func TestProviderCallsAreSerialized(t *testing.T) {
	saveRDMAFuncs(t)
	var active atomic.Int32
	var maxActive atomic.Int32
	_ibvOpenDevice = func(device RDMADevice) RDMAContext {
		now := active.Add(1)
		for {
			max := maxActive.Load()
			if now <= max || maxActive.CompareAndSwap(max, now) {
				break
			}
		}
		time.Sleep(5 * time.Millisecond)
		active.Add(-1)
		return RDMAContext(device + 100)
	}

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			ctx, err := IbvOpenDevice(RDMADevice(i + 1))
			if err != nil {
				t.Errorf("IbvOpenDevice: %v", err)
			}
			if ctx == 0 {
				t.Errorf("IbvOpenDevice returned nil context")
			}
		}(i)
	}
	wg.Wait()
	if got := maxActive.Load(); got != 1 {
		t.Fatalf("max concurrent provider calls = %d, want 1", got)
	}
}
