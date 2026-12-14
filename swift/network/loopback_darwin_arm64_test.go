//go:build darwin && arm64

package network_test

import (
	"bytes"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tmc/apple/swift/network"
	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftclosure"
)

const loopbackTimeout = 15 * time.Second

// All Swift callbacks run on one serial queue. They report events and
// return immediately. Only the test goroutine waits for events or fails.
func await[T any](t *testing.T, what string, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(loopbackTimeout):
		t.Fatalf("timed out waiting for %s", what)
	}
	var zero T
	return zero
}

func eventually(t *testing.T, what string, done func() bool) {
	t.Helper()
	end := time.Now().Add(loopbackTimeout)
	tick := time.NewTicker(time.Millisecond)
	defer tick.Stop()
	for !done() {
		if time.Now().After(end) {
			t.Fatalf("timed out waiting for %s", what)
		}
		<-tick.C
	}
}

func checkCallbacks(t *testing.T) {
	live, contexts := swiftclosure.EscapingLive(), swiftclosure.EscapingContextsLive()
	revoked, destroyed := swiftclosure.EscapingRevoked(), swiftclosure.EscapingDestroyed()
	t.Cleanup(func() {
		defer func() {
			t.Logf("callbacks live=%d contexts=%d destroyed=%d revoked=%d",
				swiftclosure.EscapingLive(), swiftclosure.EscapingContextsLive(),
				swiftclosure.EscapingDestroyed()-destroyed, swiftclosure.EscapingRevoked()-revoked)
		}()
		eventually(t, "Swift callback release", func() bool {
			return swiftclosure.EscapingLive() == live && swiftclosure.EscapingContextsLive() == contexts
		})
		if swiftclosure.EscapingRevoked() != revoked {
			t.Error("Swift invoked a revoked callback")
		}
		if swiftclosure.EscapingDestroyed() == destroyed {
			t.Error("no escaping callbacks destroyed")
		}
	})
}

func start(t *testing.T, c *network.NWConnection, q *network.DispatchQueue, cancelled chan<- *network.NWConnectionState) <-chan error {
	t.Helper()
	ready := make(chan error, 1)
	c.SetStateUpdateHandler(func(state *network.NWConnectionState) {
		which, err := state.Case()
		if err == nil {
			switch which {
			case network.NWConnectionStateCaseCancelled:
				select {
				case cancelled <- state:
				default:
				}
				return
			case network.NWConnectionStateCaseReady:
			case network.NWConnectionStateCaseFailed:
				err = fmt.Errorf("connection failed: %s", state)
			default:
				return
			}
		}
		select {
		case ready <- err:
		default:
		}
	})
	c.Start(q)
	t.Cleanup(func() {
		c.SetStateUpdateHandler(nil)
		c.Cancel()
		if err := c.Close(); err != nil {
			t.Error(err)
		}
	})
	return ready
}

func loopback(t *testing.T) (client, server *network.NWConnection, stopped <-chan *network.NWConnectionState) {
	t.Helper()
	checkCallbacks(t)
	q, err := network.NewDispatchQueue("com.tmc.apple.swift.network.loopback")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := q.Close(); err != nil {
			t.Error(err)
		}
	})
	params := network.NWParametersTCP()
	if params == nil {
		t.Fatal("nil TCP parameters")
	}
	defer params.Close()
	params.SetRequiredInterfaceType(network.NWInterfaceInterfaceTypeLoopback)
	anyPort := network.NWEndpointPortAny()
	if anyPort == nil {
		t.Fatal("nil port")
	}
	defer anyPort.Close()
	l, err := network.NewNWListenerUsing(params, anyPort)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		l.SetNewConnectionHandler(nil)
		l.SetStateUpdateHandler(nil)
		l.Cancel()
		if err := l.Close(); err != nil {
			t.Error(err)
		}
	})

	ready := make(chan error, 1)
	l.SetStateUpdateHandler(func(state *network.NWListenerState) {
		which, err := state.Case()
		if err == nil {
			switch which {
			case network.NWListenerStateCaseReady:
			case network.NWListenerStateCaseFailed:
				err = fmt.Errorf("listener failed: %s", state)
			default:
				return
			}
		}
		select {
		case ready <- err:
		default:
		}
	})
	type accepted struct {
		borrowed, owned *network.NWConnection
		err             error
	}
	connections := make(chan accepted, 1)
	var replaced atomic.Bool
	l.SetNewConnectionHandler(func(c *network.NWConnection) { replaced.Store(true); c.Cancel() })
	l.SetNewConnectionHandler(func(c *network.NWConnection) {
		owned, err := c.Clone()
		select {
		case connections <- accepted{c, owned, err}:
		default:
			c.Cancel()
			owned.Close()
		}
	})
	l.Start(q)
	if err := await(t, "listener", ready); err != nil {
		t.Fatal(err)
	}
	port := l.Port()
	defer port.Close()
	if port == nil || port.RawValue() == 0 {
		t.Fatal("no listener port")
	}

	host := network.NewNWEndpointHost("127.0.0.1")
	if host == nil {
		t.Fatal("nil host")
	}
	defer host.Close()
	cp := network.NWParametersTCP()
	if cp == nil {
		t.Fatal("nil client parameters")
	}
	defer cp.Close()
	cp.SetRequiredInterfaceType(network.NWInterfaceInterfaceTypeLoopback)
	client = network.NewNWConnectionHost(host, port, cp)
	if client == nil {
		t.Fatal("nil client")
	}
	clientReady := start(t, client, q, nil)
	a := await(t, "new connection", connections)
	if a.err != nil {
		t.Fatal(a.err)
	}
	if replaced.Load() {
		t.Fatal("replaced handler ran")
	}
	// Do not start the clone until the generated callback released its copy.
	eventually(t, "borrowed connection close", a.borrowed.SwiftValue().Closed)
	if _, err := a.borrowed.Clone(); !errors.Is(err, swiftgo.ErrClosed) {
		t.Errorf("expired callback clone: %v", err)
	}
	runtime.GC()
	server = a.owned
	cancelled := make(chan *network.NWConnectionState, 1)
	serverReady := start(t, server, q, cancelled)
	if err := await(t, "client ready", clientReady); err != nil {
		t.Fatal(err)
	}
	if err := await(t, "server ready", serverReady); err != nil {
		t.Fatal(err)
	}
	return client, server, cancelled
}

type received struct {
	data     *network.Data
	context  *network.NWConnectionContentContext
	b        []byte
	complete bool
	err      error
}

func receive(t *testing.T, c *network.NWConnection, max int) received {
	t.Helper()
	ch := make(chan received, 1)
	done := func(data *network.Data, ctx *network.NWConnectionContentContext, complete bool, nwErr *network.NWError) {
		r := received{data: data, context: ctx, complete: complete}
		if nwErr != nil {
			r.err = fmt.Errorf("receive: %s", nwErr)
		} else if data != nil {
			r.b, r.err = data.CopyBytes()
		}
		ch <- r
	}
	if max == 0 {
		c.ReceiveMessage(done)
	} else {
		c.Receive(1, max, done)
	}
	r := await(t, "data", ch)
	if r.err != nil {
		t.Fatal(r.err)
	}
	if r.data != nil {
		eventually(t, "borrowed data close", r.data.SwiftValue().Closed)
		if _, err := r.data.CopyBytes(); !errors.Is(err, swiftgo.ErrClosed) {
			t.Errorf("expired callback data: %v", err)
		}
	}
	if r.context != nil {
		eventually(t, "borrowed context close", r.context.SwiftValue().Closed)
	}
	return r
}

func TestLoopbackTCPLive(t *testing.T) {
	client, server, _ := loopback(t)
	want := bytes.Repeat([]byte("Swift\x00Network\xff"), 32)
	payload := bytes.Clone(want)
	msg := network.NWConnectionContentContextDefaultMessage()
	if msg == nil {
		t.Fatal("nil message context")
	}
	defer msg.Close()
	var sent bool
	var sendErr error
	if err := client.Batch(func() {
		sendErr = client.SendBytes(payload, msg)
		sent = true
	}); err != nil {
		t.Fatal(err)
	}
	if !sent || sendErr != nil {
		t.Fatalf("batch executed=%t send=%v", sent, sendErr)
	}
	clear(payload)
	msg.Close()

	var input []byte
	fragments := 0
	for len(input) < len(want) {
		r := receive(t, server, 37)
		if len(r.b) == 0 || len(r.b) > 37 {
			t.Fatalf("unexpected fragment length %d", len(r.b))
		}
		input = append(input, r.b...)
		fragments++
	}
	if fragments < 2 || !bytes.Equal(input, want) {
		t.Fatalf("received %d bytes in %d fragments", len(input), fragments)
	}
	final := network.NWConnectionContentContextFinalMessage()
	if final == nil {
		t.Fatal("nil final message context")
	}
	defer final.Close()
	if err := server.SendBytes(input, final); err != nil {
		t.Fatal(err)
	}
	clear(input)
	final.Close()
	echo := receive(t, client, 0)
	runtime.GC()
	if !echo.complete || !bytes.Equal(echo.b, want) {
		t.Fatalf("echo length=%d complete=%t", len(echo.b), echo.complete)
	}
	t.Logf("%d bytes received in %d fragments, echo complete", len(want), fragments)
}

func TestLoopbackCancelReceive(t *testing.T) {
	var calls atomic.Int32
	t.Cleanup(func() {
		if n := calls.Load(); n != 1 {
			t.Errorf("receive completions %d, want 1", n)
		}
	})
	_, server, stopped := loopback(t)
	type completion struct {
		data     *network.Data
		complete bool
		problem  *network.NWError
	}
	result := make(chan completion, 1)
	server.Receive(1, 64, func(data *network.Data, _ *network.NWConnectionContentContext, complete bool, err *network.NWError) {
		if calls.Add(1) == 1 {
			result <- completion{data, complete, err}
		}
	})
	runtime.GC()
	if calls.Load() != 0 {
		t.Fatal("receive completed before cancellation")
	}
	server.Cancel()
	state := await(t, "cancelled state", stopped)
	eventually(t, "borrowed state close", state.SwiftValue().Closed)
	r := await(t, "cancelled receive", result)
	if r.data != nil {
		t.Fatal("cancelled receive delivered data")
	}
	// Both EOF and a cancellation error are terminal. Neither may
	// deliver bytes, and both require the connection's cancelled state.
	if !r.complete && r.problem == nil {
		t.Fatal("receive returned neither completion nor error")
	}
	if r.problem != nil {
		eventually(t, "borrowed error close", r.problem.SwiftValue().Closed)
	}
	t.Logf("connection cancelled, receive complete=%t error=%t", r.complete, r.problem != nil)
}

func TestLoopbackBatchError(t *testing.T) {
	client, server, _ := loopback(t)
	before := swiftclosure.Loans()
	if err := client.Batch(nil); err == nil {
		t.Error("accepted nil batch")
	}
	// A panic in a borrowed closure must return through Batch's error
	// result. It must not unwind through Swift or poison the connection.
	const message = "test batch stopped"
	err := client.Batch(func() { panic(message) })
	if err == nil || !strings.Contains(err.Error(), message) {
		t.Fatalf("batch panic returned %v", err)
	}
	final := network.NWConnectionContentContextFinalMessage()
	if final == nil {
		t.Fatal("nil final message context")
	}
	defer final.Close()
	var sendErr error
	if err := client.Batch(func() {
		sendErr = client.SendBytes([]byte("ready"), final)
	}); err != nil {
		t.Fatal(err)
	}
	if sendErr != nil {
		t.Fatal(sendErr)
	}
	if n := swiftclosure.Loans(); n != before {
		t.Errorf("live closure loans = %d, want %d", n, before)
	}
	if got := receive(t, server, 0); !got.complete || string(got.b) != "ready" {
		t.Fatalf("after panic: %q, complete=%t", got.b, got.complete)
	}
}
