//go:build darwin && arm64

package network_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/swift/foundation"
	"github.com/tmc/apple/swift/network"
)

func newTestDispatchQueue(t *testing.T, label string) *network.DispatchQueue {
	t.Helper()
	sym, err := purego.Dlsym(purego.RTLD_DEFAULT, "dispatch_queue_create")
	if err != nil {
		t.Fatalf("dlsym dispatch_queue_create: %v", err)
	}
	var create func(label string, attr uintptr) uintptr
	purego.RegisterFunc(&create, sym)
	raw := create(label, 0)
	if raw == 0 {
		t.Fatal("dispatch_queue_create returned nil")
	}
	lib := network.Default()
	qType, err := lib.DispatchQueue().SwiftType()
	if err != nil {
		t.Fatalf("DispatchQueue.SwiftType: %v", err)
	}
	val, err := lib.SwiftLibrary().NewValue(qType, func(dst unsafe.Pointer) error {
		*(*uintptr)(dst) = raw
		return nil
	})
	if err != nil {
		t.Fatalf("NewValue(DispatchQueue): %v", err)
	}
	q, err := lib.DispatchQueue().AdoptSwiftValue(val)
	if err != nil {
		_ = val.Close()
		t.Fatalf("AdoptSwiftValue(DispatchQueue): %v", err)
	}
	return q
}

func cloneConnection(conn *network.NWConnection) (*network.NWConnection, error) {
	lib := network.Default()
	cType, err := lib.NWConnection().SwiftType()
	if err != nil {
		return nil, err
	}
	srcPtr, err := conn.SwiftValue().PointerFor(lib.SwiftLibrary())
	if err != nil {
		return nil, err
	}
	val, err := lib.SwiftLibrary().NewValue(cType, func(dst unsafe.Pointer) error {
		return cType.Copy(dst, srcPtr)
	})
	if err != nil {
		return nil, err
	}
	owned, err := lib.NWConnection().AdoptSwiftValue(val)
	if err != nil {
		_ = val.Close()
		return nil, err
	}
	return owned, nil
}

func foundationDataFromBytes(b []byte) *foundation.Data {
	d := foundation.NewDataEmpty()
	if len(b) > 0 {
		d.AppendContentsOf(b)
	}
	return d
}

func bytesFromNetworkData(d *network.Data) ([]byte, error) {
	if d == nil {
		return nil, nil
	}
	flib := foundation.Default()
	dType, err := flib.Data().SwiftType()
	if err != nil {
		return nil, err
	}
	srcPtr, err := d.SwiftValue().PointerFor(flib.SwiftLibrary())
	if err != nil {
		return nil, err
	}
	val, err := flib.SwiftLibrary().NewValue(dType, func(dst unsafe.Pointer) error {
		return dType.Copy(dst, srcPtr)
	})
	if err != nil {
		return nil, err
	}
	fd, err := flib.Data().AdoptSwiftValue(val)
	if err != nil {
		_ = val.Close()
		return nil, err
	}
	defer fd.Close()
	n := fd.Count()
	out := make([]byte, n)
	for i := 0; i < n; i++ {
		out[i] = fd.GetAt(i)
	}
	return out, nil
}

func TestLoopbackTCPLive(t *testing.T) {
	queue := newTestDispatchQueue(t, "com.tmc.swift.network.loopback")
	defer queue.Close()

	serverParams := network.NWParametersTCP()
	if serverParams == nil {
		t.Fatal("NWParametersTCP returned nil")
	}
	defer serverParams.Close()

	anyPort := network.NWEndpointPortAny()
	if anyPort == nil {
		t.Fatal("NWEndpointPortAny returned nil")
	}
	defer anyPort.Close()

	listener, err := network.NewNWListenerUsing(serverParams, anyPort)
	if err != nil {
		t.Fatalf("NewNWListenerUsing: %v", err)
	}
	defer func() {
		listener.SetNewConnectionHandler(nil)
		listener.SetStateUpdateHandler(nil)
		listener.Cancel()
		listener.Close()
	}()

	listenerReady := make(chan error, 1)
	listener.SetStateUpdateHandler(func(state *network.NWListenerState) {
		if ok, _ := state.IsReady(); ok {
			select {
			case listenerReady <- nil:
			default:
			}
			return
		}
		if ok, _ := state.IsFailed(); ok {
			select {
			case listenerReady <- fmt.Errorf("listener failed: %s", state.String()):
			default:
			}
		}
	})

	serverDone := make(chan error, 1)
	acceptedConnCh := make(chan *network.NWConnection, 1)
	listener.SetNewConnectionHandler(func(conn *network.NWConnection) {
		owned, err := cloneConnection(conn)
		if err != nil {
			select {
			case serverDone <- fmt.Errorf("clone accepted connection: %w", err):
			default:
			}
			return
		}
		select {
		case acceptedConnCh <- owned:
		default:
			owned.Cancel()
			owned.Close()
			return
		}
		owned.SetStateUpdateHandler(func(state *network.NWConnectionState) {
			if ok, _ := state.IsFailed(); ok {
				select {
				case serverDone <- fmt.Errorf("server connection failed: %s", state.String()):
				default:
				}
			}
		})
		owned.Start(queue)
		owned.Receive(1, 4096, func(data *network.Data, ctx *network.NWConnectionContentContext, isComplete bool, nwErr *network.NWError) {
			if nwErr != nil {
				select {
				case serverDone <- fmt.Errorf("server receive error: %s", nwErr.String()):
				default:
				}
				return
			}
			got, err := bytesFromNetworkData(data)
			if err != nil {
				select {
				case serverDone <- fmt.Errorf("decode received data: %w", err):
				default:
				}
				return
			}
			reply := foundationDataFromBytes(got)
			defer reply.Close()
			finalCtx := network.NWConnectionContentContextFinalMessage()
			defer finalCtx.Close()
			if err := owned.Send(
				network.SwiftOptional[*foundation.Data]{Value: reply, Present: true},
				finalCtx,
				true,
				network.NWConnectionSendCompletionIdempotent,
			); err != nil {
				select {
				case serverDone <- fmt.Errorf("server send echo: %w", err):
				default:
				}
				return
			}
			select {
			case serverDone <- nil:
			default:
			}
		})
	})

	listener.Start(queue)
	select {
	case err := <-listenerReady:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for NWListener ready")
	}

	boundPort := listener.Port()
	if boundPort == nil {
		t.Fatal("listener.Port() returned nil after ready")
	}
	defer boundPort.Close()
	if boundPort.RawValue() == 0 {
		t.Fatal("listener.Port().RawValue() == 0 after ready")
	}

	host := network.NewNWEndpointHost("127.0.0.1")
	if host == nil {
		t.Fatal("NewNWEndpointHost returned nil")
	}
	defer host.Close()

	clientParams := network.NWParametersTCP()
	if clientParams == nil {
		t.Fatal("client NWParametersTCP returned nil")
	}
	defer clientParams.Close()

	client := network.NewNWConnectionHost(host, boundPort, clientParams)
	if client == nil {
		t.Fatal("NewNWConnectionHost returned nil")
	}
	defer func() {
		client.SetStateUpdateHandler(nil)
		client.Cancel()
		client.Close()
	}()

	clientReady := make(chan error, 1)
	client.SetStateUpdateHandler(func(state *network.NWConnectionState) {
		if ok, _ := state.IsReady(); ok {
			select {
			case clientReady <- nil:
			default:
			}
			return
		}
		if ok, _ := state.IsFailed(); ok {
			select {
			case clientReady <- fmt.Errorf("client failed: %s", state.String()):
			default:
			}
		}
	})

	client.Start(queue)
	select {
	case err := <-clientReady:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for client NWConnection ready")
	}

	want := []byte("hello pure swift network loopback")
	batchRan := false
	if err := client.Batch(func() {
		batchRan = true
		payload := foundationDataFromBytes(want)
		defer payload.Close()
		msgCtx := network.NWConnectionContentContextDefaultMessage()
		defer msgCtx.Close()
		if err := client.Send(
			network.SwiftOptional[*foundation.Data]{Value: payload, Present: true},
			msgCtx,
			true,
			network.NWConnectionSendCompletionIdempotent,
		); err != nil {
			t.Errorf("client.Send: %v", err)
		}
	}); err != nil {
		t.Fatalf("client.Batch: %v", err)
	}
	if !batchRan {
		t.Fatal("client.Batch closure did not execute")
	}

	type recvResult struct {
		data []byte
		err  error
	}
	echoCh := make(chan recvResult, 1)
	client.ReceiveMessage(func(data *network.Data, ctx *network.NWConnectionContentContext, isComplete bool, nwErr *network.NWError) {
		if nwErr != nil {
			echoCh <- recvResult{err: fmt.Errorf("client ReceiveMessage error: %s", nwErr.String())}
			return
		}
		got, err := bytesFromNetworkData(data)
		echoCh <- recvResult{data: got, err: err}
	})

	select {
	case err := <-serverDone:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for server echo")
	}

	select {
	case res := <-echoCh:
		if res.err != nil {
			t.Fatal(res.err)
		}
		if !bytes.Equal(res.data, want) {
			t.Fatalf("echoed bytes = %q, want %q", res.data, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for client ReceiveMessage")
	}

	select {
	case srvConn := <-acceptedConnCh:
		srvConn.SetStateUpdateHandler(nil)
		srvConn.Cancel()
		srvConn.Close()
	default:
	}
}
