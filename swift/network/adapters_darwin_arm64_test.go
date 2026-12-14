//go:build darwin && arm64

package network_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/tmc/apple/swift/foundation"
	"github.com/tmc/apple/swift/network"
	"github.com/tmc/swiftgo"
)

func TestAdapterErrors(t *testing.T) {
	if q, err := network.NewDispatchQueue("before\x00after"); q != nil || err == nil {
		q.Close()
		t.Fatalf("accepted NUL queue label: %v", err)
	}
	for _, data := range []*network.Data{nil, {}} {
		if b, err := data.CopyBytes(); b != nil || !errors.Is(err, swiftgo.ErrClosed) {
			t.Errorf("invalid Data: %v, %v", b, err)
		}
	}
	for _, c := range []*network.NWConnection{nil, {}} {
		if clone, err := c.Clone(); clone != nil || !errors.Is(err, swiftgo.ErrClosed) {
			clone.Close()
			t.Errorf("invalid clone: %v", err)
		}
		if err := c.SendBytes(nil, nil); !errors.Is(err, swiftgo.ErrClosed) {
			t.Errorf("invalid send: %v", err)
		}
	}
}

func TestDataCopyBytes(t *testing.T) {
	for _, want := range [][]byte{nil, {}, {0, 1, 2, 0xff}, bytes.Repeat([]byte("data"), 128)} {
		original, err := foundation.NewData(want)
		if err != nil {
			t.Fatal(err)
		}
		v, err := original.SwiftValue().Clone()
		original.Close()
		if err != nil {
			t.Fatal(err)
		}
		data, err := network.Default().Data().AdoptSwiftValue(v)
		if err != nil {
			v.Close()
			t.Fatal(err)
		}
		a, err := data.CopyBytes()
		if err != nil {
			data.Close()
			t.Fatal(err)
		}
		clear(a)
		b, err := data.CopyBytes()
		data.Close()
		if err != nil || !bytes.Equal(b, want) {
			t.Errorf("copy of %d bytes: got %d bytes, %v", len(want), len(b), err)
		}
		if _, err := data.CopyBytes(); !errors.Is(err, swiftgo.ErrClosed) {
			t.Fatalf("closed Data: %v", err)
		}
	}
}

func TestSendBytesClosed(t *testing.T) {
	client, _, _ := loopback(t)
	msg := network.NWConnectionContentContextDefaultMessage()
	if msg == nil {
		t.Fatal("nil message context")
	}
	defer msg.Close()
	if err := client.SendBytes(nil, nil); !errors.Is(err, swiftgo.ErrClosed) {
		t.Errorf("nil context: %v", err)
	}
	closed, err := client.Clone()
	if err != nil {
		t.Fatal(err)
	}
	if err := closed.Close(); err != nil {
		t.Fatal(err)
	}
	if err := closed.SendBytes(nil, msg); !errors.Is(err, swiftgo.ErrClosed) {
		t.Errorf("closed connection: %v", err)
	}
	msg.Close()
	if err := client.SendBytes(nil, msg); !errors.Is(err, swiftgo.ErrClosed) {
		t.Errorf("closed context: %v", err)
	}
}
