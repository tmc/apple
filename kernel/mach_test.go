package kernel

import (
	"runtime"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"
)

func TestAbsoluteTimeLayout(t *testing.T) {
	if got := unsafe.Sizeof(AbsoluteTime(0)); got != 8 {
		t.Fatalf("sizeof(AbsoluteTime) = %d, want 8", got)
	}
}

func TestMachPortRoundTrip(t *testing.T) {
	self := Mach_task_self()
	if self == 0 {
		t.Fatal("MachTaskSelf returned 0")
	}

	var port uint32
	if kr := Mach_port_allocate(self, MachPortRightReceive, &port); kr != 0 {
		t.Fatalf("Mach_port_allocate: kr=%d", kr)
	}
	if port == 0 {
		t.Fatal("Mach_port_allocate returned port 0")
	}
	if kr := Mach_port_insert_right(self, port, port, MachMsgTypeMakeSend); kr != 0 {
		t.Fatalf("Mach_port_insert_right: kr=%d", kr)
	}

	// Send a message to ourselves, then receive it back.
	type msg struct {
		hdr MachMsgHdr
		pad [64]byte
	}
	send := msg{hdr: MachMsgHdr{
		Bits:       machMsgBits(MachMsgTypeCopySend, 0),
		Size:       uint32(unsafe.Sizeof(msg{})),
		RemotePort: port,
		ID:         4242,
	}}
	if kr := Mach_msg(unsafe.Pointer(&send.hdr), MachSendMsg|MachSendTimeout,
		uint32(unsafe.Sizeof(msg{})), 0, 0, 1000, 0); kr != 0 {
		t.Fatalf("MachMsg send: kr=%#x", kr)
	}

	// The receive buffer must hold the message plus its trailer.
	var recv struct {
		hdr MachMsgHdr
		pad [256]byte
	}
	if kr := Mach_msg(unsafe.Pointer(&recv.hdr), MachRcvMsg|MachRcvTimeout,
		0, uint32(unsafe.Sizeof(recv)), port, 1000, 0); kr != 0 {
		t.Fatalf("MachMsg recv: kr=%#x", kr)
	}
	if recv.hdr.ID != 4242 {
		t.Errorf("msgh_id = %d, want 4242", recv.hdr.ID)
	}
}

// TestKeventMachPort covers the EVFILT_MACHPORT path end to end. It also
// documents why this cannot be handed to the Go network poller: the wait has
// to happen on a thread this test owns.
func TestKeventMachPort(t *testing.T) {
	self := Mach_task_self()
	var port, pset uint32
	if kr := Mach_port_allocate(self, MachPortRightReceive, &port); kr != 0 {
		t.Fatalf("allocate receive: kr=%d", kr)
	}
	if kr := Mach_port_insert_right(self, port, port, MachMsgTypeMakeSend); kr != 0 {
		t.Fatalf("insert send right: kr=%d", kr)
	}
	if kr := Mach_port_allocate(self, MachPortRightPortSet, &pset); kr != 0 {
		t.Fatalf("allocate port set: kr=%d", kr)
	}
	if kr := Mach_port_insert_member(self, port, pset); kr != 0 {
		t.Fatalf("insert member: kr=%d", kr)
	}

	kq := Kqueue()
	if kq < 0 {
		t.Fatal("Kqueue failed")
	}

	buf := make([]byte, 1024)
	change := Kevent64_s{
		Ident:  uint64(pset),
		Filter: EVFILT_MACHPORT,
		Flags:  EV_ADD | EV_ENABLE,
		Fflags: MachRcvMsgFflag,
		Ext:    [2]uint64{uint64(uintptr(unsafe.Pointer(&buf[0]))), uint64(len(buf))},
	}
	if n := KeventWait(int(kq), []Kevent64_s{change}, nil, 0, &Timespec{}); n < 0 {
		t.Fatalf("Kevent register: n=%d", n)
	}
	runtime.KeepAlive(buf)

	// Nothing queued yet: an immediate wait must time out.
	events := make([]Kevent64_s, 1)
	if n := KeventWait(int(kq), nil, events, 0, &Timespec{}); n != 0 {
		t.Fatalf("expected 0 events before send, got %d (flags=%#x data=%d)",
			n, events[0].Flags, events[0].Data)
	}

	type msg struct {
		hdr MachMsgHdr
		pad [64]byte
	}
	send := msg{hdr: MachMsgHdr{
		Bits:       machMsgBits(MachMsgTypeCopySend, 0),
		Size:       uint32(unsafe.Sizeof(msg{})),
		RemotePort: port,
		ID:         99,
	}}
	if kr := Mach_msg(unsafe.Pointer(&send.hdr), MachSendMsg|MachSendTimeout,
		uint32(unsafe.Sizeof(msg{})), 0, 0, 1000, 0); kr != 0 {
		t.Fatalf("MachMsg send: kr=%#x", kr)
	}

	n := KeventWait(int(kq), nil, events, 0, &Timespec{Tv_sec: 5})
	if n != 1 {
		t.Fatalf("Kevent wait: n=%d, want 1", n)
	}
	if events[0].Flags&EV_ERROR != 0 {
		t.Fatalf("EV_ERROR set, errno=%d", events[0].Data)
	}
	if events[0].Ident != uint64(pset) {
		t.Errorf("ident = %#x, want port set %#x", events[0].Ident, pset)
	}
	runtime.KeepAlive(buf)
}

// machMsgBits builds msgh_bits from the remote and local type names, matching
// the MACH_MSGH_BITS macro.
func machMsgBits(remote, local uint32) uint32 {
	return remote | local<<8
}

func TestMachExceptionConstants(t *testing.T) {
	if EXC_MASK_BAD_ACCESS != 1<<1 {
		t.Errorf("EXC_MASK_BAD_ACCESS = %#x, want 0x2", EXC_MASK_BAD_ACCESS)
	}
	if EXCEPTION_STATE_IDENTITY != 3 {
		t.Errorf("EXCEPTION_STATE_IDENTITY = %d, want 3", EXCEPTION_STATE_IDENTITY)
	}
	codes := MACH_EXCEPTION_CODES
	if uint32(codes) != 0x80000000 {
		t.Errorf("uint32(MACH_EXCEPTION_CODES) = %#x, want 0x80000000", uint32(codes))
	}
	var behavior Exception_behavior_t = EXCEPTION_STATE_IDENTITY | MACH_EXCEPTION_CODES
	if uint32(behavior) != 0x80000003 {
		t.Errorf("EXCEPTION_STATE_IDENTITY|MACH_EXCEPTION_CODES = %#x, want 0x80000003", uint32(behavior))
	}
	if MACH_RCV_LARGE != 0x4 {
		t.Errorf("MACH_RCV_LARGE = %#x, want 0x4", MACH_RCV_LARGE)
	}
	var rcvOpt Mach_msg_option_t = MachRcvMsg | MACH_RCV_LARGE
	if rcvOpt != 0x6 {
		t.Errorf("MachRcvMsg|MACH_RCV_LARGE = %#x, want 0x6", rcvOpt)
	}
	if ARM_THREAD_STATE64 != 6 {
		t.Errorf("ARM_THREAD_STATE64 = %d, want 6", ARM_THREAD_STATE64)
	}
	if ARM_THREAD_STATE64_COUNT != 68 {
		t.Errorf("ARM_THREAD_STATE64_COUNT = %d, want 68", ARM_THREAD_STATE64_COUNT)
	}
	wantNDR := NDR_record_t{0, 0, 0, 0, 1, 0, 0, 0}
	if NDR_record != wantNDR {
		t.Errorf("NDR_record = %v, want %v", NDR_record, wantNDR)
	}
	// Cross-check NDR_record against the live symbol exported by libSystem.
	if sym, err := purego.Dlsym(purego.RTLD_DEFAULT, "NDR_record"); err == nil && sym != 0 {
		got := *(*NDR_record_t)(*(*unsafe.Pointer)(unsafe.Pointer(&sym)))
		if NDR_record != got {
			t.Errorf("NDR_record = %v, live libSystem NDR_record = %v", NDR_record, got)
		}
	}
}
