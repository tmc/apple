//go:build darwin

package foundation_test

import (
	"context"
	"fmt"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var nsxpcTestCounter atomic.Uint64

// newLockingXPCObject hand-rolls an Objective-C object via objc.RegisterClass
// conforming to Foundation's Clang-compiled NSLocking protocol (-lock / -unlock).
//
// Note on macOS NSXPCInterface rules:
//  1. Every protocol method exposed over NSXPC must return void (values are
//     delivered asynchronously via reply blocks or a bidirectional peer interface).
//  2. NSXPCInterface requires Clang-emitted extended method type encodings
//     (_protocol_getMethodTypeEncoding). Protocols allocated at runtime via
//     objc_allocateProtocol / protocol_addMethodDescription lack extended
//     encodings and are rejected by Foundation with NSInvalidArgumentException.
//     Callers therefore look up a Clang-compiled protocol via objc.GetProtocol.
func newLockingXPCObject(t *testing.T, className string, proto *objc.Protocol, onLock, onUnlock func()) objectivec.Object {
	t.Helper()
	cls, err := objc.RegisterClass(
		className,
		objc.GetClass("NSObject"),
		[]*objc.Protocol{proto},
		nil,
		[]objc.MethodDef{
			{
				Cmd: objc.RegisterName("lock"),
				Fn: func(self objc.ID, _cmd objc.SEL) {
					if onLock != nil {
						onLock()
					}
				},
			},
			{
				Cmd: objc.RegisterName("unlock"),
				Fn: func(self objc.ID, _cmd objc.SEL) {
					if onUnlock != nil {
						onUnlock()
					}
				},
			},
		},
	)
	if err != nil {
		t.Fatalf("objc.RegisterClass(%s): %v", className, err)
	}
	id := objc.ID(cls).Send(objc.RegisterName("alloc")).Send(objc.RegisterName("init"))
	return objectivec.ObjectFromID(id)
}

// TestNSXPCProtocolUnification verifies F3: objc.GetProtocol and
// foundation.NSProtocolFromString produce the identical *objc.Protocol /
// *objectivec.Protocol type, and NewXPCInterfaceWithProtocol accepts it
// directly without conversion.
func TestNSXPCProtocolUnification(t *testing.T) {
	// Compile-time identity check: objectivec.Protocol must be an alias for objc.Protocol.
	var p1 *objc.Protocol = objc.GetProtocol("NSObject")
	var p2 *objectivec.Protocol = p1
	if p2 == nil {
		t.Fatal("objc.GetProtocol(NSObject) returned nil")
	}

	// NSProtocolFromString returns the same pointer type.
	p3 := foundation.NSProtocolFromString(foundation.NewNSStringWithString("NSObject"))
	if p3 == nil {
		t.Fatal("NSProtocolFromString(NSObject) returned nil")
	}
	if !p3.Equals(p1) {
		t.Fatalf("NSProtocolFromString(NSObject) != objc.GetProtocol(NSObject)")
	}

	// Feed objc.GetProtocol directly into NewXPCInterfaceWithProtocol.
	iface := foundation.NewNSXPCInterfaceWithProtocol(p1)
	if iface.ID == 0 {
		t.Fatal("NewXPCInterfaceWithProtocol returned nil interface")
	}
	gotProto := iface.Protocol()
	if gotProto == nil || !gotProto.Equals(p1) {
		t.Fatalf("NSXPCInterface.Protocol() = %v, want NSObject", gotProto)
	}
}

// TestNSXPCRoundTrip verifies F4 (and exercises F1–F3 live):
//   - Anonymous in-process NSXPCListener + NSXPCConnection
//   - Generated NewNSXPCListenerDelegate accepting the connection
//   - Hand-rolled exported objects via objc.RegisterClass
//   - Direct objc.GetProtocol -> NewXPCInterfaceWithProtocol (F3)
//   - Bidirectional proxy call via RemoteObjectProxyWithErrorHandler (F1)
//   - *Sync(ctx) proxy wrappers return (objectivec.IObject, error) (F2)
//   - Invalidation handler delivery & block cleanup without leaks (F1)
func TestNSXPCRoundTrip(t *testing.T) {
	n := nsxpcTestCounter.Add(1)
	proto := objc.GetProtocol("NSLocking")
	if proto == nil {
		t.Fatal("objc.GetProtocol(NSLocking) returned nil")
	}

	serverIface := foundation.NewNSXPCInterfaceWithProtocol(proto)
	clientIface := foundation.NewNSXPCInterfaceWithProtocol(proto)

	serverReceived := make(chan struct{}, 1)
	clientReceived := make(chan struct{}, 1)
	proxyErrs := make(chan error, 4)
	clientInvalidated := make(chan struct{}, 1)

	var serverConn foundation.NSXPCConnection
	serverObj := newLockingXPCObject(t, fmt.Sprintf("GoNSXPCTestServerObj_%d", n), proto, func() {
		serverReceived <- struct{}{}
		// Reply back to the client's exported object over the accepted connection.
		clientProxy := serverConn.RemoteObjectProxyWithErrorHandler(func(err error) {
			if err != nil {
				proxyErrs <- err
			}
		})
		objc.Send[struct{}](clientProxy.GetID(), objc.Sel("unlock"))
	}, nil)

	clientObj := newLockingXPCObject(t, fmt.Sprintf("GoNSXPCTestClientObj_%d", n), proto, nil, func() {
		clientReceived <- struct{}{}
	})

	listener := foundation.GetNSXPCListenerClass().AnonymousListener()
	delegate := foundation.NewNSXPCListenerDelegate(foundation.NSXPCListenerDelegateConfig{
		ListenerShouldAcceptNewConnection: func(_ foundation.NSXPCListener, newConnection foundation.NSXPCConnection) bool {
			serverConn = newConnection
			newConnection.SetExportedInterface(serverIface)
			newConnection.SetExportedObject(serverObj)
			newConnection.SetRemoteObjectInterface(clientIface)
			newConnection.Resume()
			return true
		},
	})
	listener.SetDelegate(delegate)
	listener.Resume()
	defer listener.Invalidate()

	conn := foundation.NewNSXPCConnectionWithListenerEndpoint(listener.Endpoint())
	conn.SetRemoteObjectInterface(serverIface)
	conn.SetExportedInterface(clientIface)
	conn.SetExportedObject(clientObj)
	conn.SetInvalidationHandler(func() {
		select {
		case clientInvalidated <- struct{}{}:
		default:
		}
	})
	conn.Resume()

	// Verify F2b: *Sync proxy wrappers return (objectivec.IObject, error).
	var _ func(context.Context) (objectivec.IObject, error) = conn.RemoteObjectProxyWithErrorHandlerSync
	var _ func(context.Context) (objectivec.IObject, error) = conn.SynchronousRemoteObjectProxyWithErrorHandlerSync

	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	syncProxy, syncErr := conn.RemoteObjectProxyWithErrorHandlerSync(canceledCtx)
	if syncErr != context.Canceled {
		t.Fatalf("RemoteObjectProxyWithErrorHandlerSync(canceled) err = %v, want context.Canceled", syncErr)
	}
	if syncProxy == nil || syncProxy.GetID() == 0 {
		t.Fatal("RemoteObjectProxyWithErrorHandlerSync returned nil proxy")
	}

	// Send a message from client -> server via RemoteObjectProxyWithErrorHandler.
	proxy := conn.RemoteObjectProxyWithErrorHandler(func(err error) {
		if err != nil {
			proxyErrs <- err
		}
	})
	if proxy == nil || proxy.GetID() == 0 {
		t.Fatal("RemoteObjectProxyWithErrorHandler returned nil proxy")
	}
	objc.Send[struct{}](proxy.GetID(), objc.Sel("lock"))

	select {
	case <-serverReceived:
	case err := <-proxyErrs:
		t.Fatalf("unexpected XPC proxy error before server delivery: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for server to receive XPC message")
	}

	select {
	case <-clientReceived:
	case err := <-proxyErrs:
		t.Fatalf("unexpected XPC proxy error before client reply: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for client to receive XPC reply")
	}

	// Barrier block round-trip.
	barrierCtx, barrierCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer barrierCancel()
	if err := conn.ScheduleSendBarrierBlockSync(barrierCtx); err != nil {
		t.Fatalf("ScheduleSendBarrierBlockSync: %v", err)
	}

	// Verify invalidation handler fires on teardown.
	conn.Invalidate()
	select {
	case <-clientInvalidated:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for NSXPCConnection invalidation handler")
	}

	runtime.KeepAlive(delegate)
	runtime.KeepAlive(serverObj)
	runtime.KeepAlive(clientObj)
}

// TestNSXPCBlockCleanupNoLeak verifies F1: creating error-handler proxies via
// RemoteObjectProxyWithErrorHandler calls defer cleanup() so Go closures and
// their captured objects are not permanently pinned after the proxy is
// released.
func TestNSXPCBlockCleanupNoLeak(t *testing.T) {
	listener := foundation.GetNSXPCListenerClass().AnonymousListener()
	listener.Resume()
	defer listener.Invalidate()

	conn := foundation.NewNSXPCConnectionWithListenerEndpoint(listener.Endpoint())
	conn.Resume()
	defer conn.Invalidate()

	const count = 64
	var finalized atomic.Int32

	for range count {
		pool := foundation.NewNSAutoreleasePool()
		sentinel := new([256]byte)
		runtime.SetFinalizer(sentinel, func(*[256]byte) {
			finalized.Add(1)
		})
		_ = conn.RemoteObjectProxyWithErrorHandler(func(err error) {
			_ = sentinel[0]
		})
		pool.Drain()
	}

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		runtime.GC()
		if finalized.Load() > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if got := finalized.Load(); got == 0 {
		t.Fatalf("0/%d captured closures finalized after RemoteObjectProxyWithErrorHandler; block cleanup leaked", count)
	}
}
