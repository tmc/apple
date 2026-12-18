//go:build darwin

package vsock

import (
	"fmt"
	"net"
	"sync/atomic"
	"syscall"
	"testing"

	"github.com/tmc/apple/objc"
	vz "github.com/tmc/apple/virtualization"
)

var socketClassID atomic.Uint64

// Use one NSObject as both the device and the connection. Its descriptor
// belongs to a local socket pair, so NewConn can wrap it without a guest.
func TestConnectOwnership(t *testing.T) {
	pair, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.Close(pair[0])
	defer syscall.Close(pair[1])

	var fd atomic.Int32
	fd.Store(int32(pair[0]))
	name := fmt.Sprintf("VZKitTestSocket%d", socketClassID.Add(1))
	class, err := objc.RegisterClass(name, objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: objc.Sel("fileDescriptor"), Fn: func(objc.ID, objc.SEL) int32 { return fd.Load() }},
		{Cmd: objc.Sel("sourcePort"), Fn: func(objc.ID, objc.SEL) uint32 { return 1 }},
		{Cmd: objc.Sel("destinationPort"), Fn: func(objc.ID, objc.SEL) uint32 { return 2 }},
		{Cmd: objc.Sel("close"), Fn: func(objc.ID, objc.SEL) {}},
		{Cmd: objc.Sel("connectToPort:completionHandler:"), Fn: func(self objc.ID, _ objc.SEL, _ uint32, block objc.ID) {
			objc.Block(block).Invoke(self, objc.ID(0))
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	id := objc.Send[objc.ID](objc.ID(class), objc.Sel("new"))
	if id == 0 {
		t.Fatal("could not create socket")
	}
	defer objc.Send[struct{}](id, objc.Sel("release"))
	refs := func() int { return objc.Send[int](id, objc.Sel("retainCount")) }
	base := refs()
	m := Manager{device: vz.VZVirtioSocketDeviceFromID(id)}

	// NewConn borrows its argument. Connect receives an owned result.
	// Either path must leave exactly one reference in the open Conn.
	for _, path := range []string{"borrowed", "outbound"} {
		t.Run(path, func(t *testing.T) {
			var c net.Conn
			var err error
			if path == "borrowed" {
				c, err = NewConn(vz.VZVirtioSocketConnectionFromID(id))
			} else {
				c, err = m.Connect(2)
			}
			if err != nil {
				t.Fatal(err)
			}
			if n := refs() - base; n != 1 {
				t.Errorf("open connection holds %d references, want 1", n)
			}
			if err := c.Close(); err != nil {
				t.Fatal(err)
			}
			if n := refs() - base; n != 0 {
				t.Errorf("closed connection holds %d references, want 0", n)
			}
		})
	}

	fd.Store(-1)
	c, err := m.Connect(2)
	if err == nil || c != nil {
		t.Fatalf("Connect with invalid descriptor = (%v, %v), want nil connection and error", c, err)
	}
	if n := refs() - base; n != 0 {
		t.Errorf("failed connection holds %d references, want 0", n)
	}
}
