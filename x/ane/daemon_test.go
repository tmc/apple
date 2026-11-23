//go:build darwin

package ane

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/tmc/apple/private/appleneuralengine"
)

func TestConnectDaemonClose(t *testing.T) {
	d, err := ConnectDaemon()
	if errors.Is(err, ErrNoANE) {
		t.Skip("no ANE available")
	}
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()

	// Double close should be safe.
	if err := d.Close(); err != nil {
		t.Errorf("second close returned error: %v", err)
	}
}

func TestDaemonClosedErrors(t *testing.T) {
	d, err := ConnectDaemon()
	if errors.Is(err, ErrNoANE) {
		t.Skip("no ANE available")
	}
	if err != nil {
		t.Fatal(err)
	}
	d.Close()

	if err := d.CompileModel(nil, nil); !errors.Is(err, ErrDaemonClosed) {
		t.Errorf("CompileModel after close: got %v, want ErrDaemonClosed", err)
	}
	if err := d.LoadModel(nil, nil); !errors.Is(err, ErrDaemonClosed) {
		t.Errorf("LoadModel after close: got %v, want ErrDaemonClosed", err)
	}
	if _, err := d.CompiledModelExists(nil); !errors.Is(err, ErrDaemonClosed) {
		t.Errorf("CompiledModelExists after close: got %v, want ErrDaemonClosed", err)
	}
	if _, err := d.CompiledModelExistsHash("test"); !errors.Is(err, ErrDaemonClosed) {
		t.Errorf("CompiledModelExistsHash after close: got %v, want ErrDaemonClosed", err)
	}
	if _, err := d.PurgeModel(nil); !errors.Is(err, ErrDaemonClosed) {
		t.Errorf("PurgeModel after close: got %v, want ErrDaemonClosed", err)
	}
	if _, err := d.PurgeModelHash("test"); !errors.Is(err, ErrDaemonClosed) {
		t.Errorf("PurgeModelHash after close: got %v, want ErrDaemonClosed", err)
	}
	if err := d.UnloadModel(nil, nil); !errors.Is(err, ErrDaemonClosed) {
		t.Errorf("UnloadModel after close: got %v, want ErrDaemonClosed", err)
	}
	if err := d.PrepareChainingReq(nil, nil, nil); !errors.Is(err, ErrDaemonClosed) {
		t.Errorf("PrepareChainingReq after close: got %v, want ErrDaemonClosed", err)
	}
}

func TestDaemonOptions(t *testing.T) {
	tests := []struct {
		name string
		opts *DaemonOptions
		want uint32
	}{
		{"nil", nil, 21},
		{"zero", &DaemonOptions{}, 21},
		{"custom", &DaemonOptions{QoS: 42}, 42},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.opts.qos()
			if got != tt.want {
				t.Errorf("qos() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestDaemonRespondsToProtocolSelectors(t *testing.T) {
	d, err := ConnectDaemon()
	if errors.Is(err, ErrNoANE) {
		t.Skip("no ANE available")
	}
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()

	selectors := []string{
		"compileModel:sandboxExtension:options:qos:withReply:",
		"loadModel:sandboxExtension:options:qos:withReply:",
		"compiledModelExistsFor:withReply:",
		"compiledModelExistsMatchingHash:withReply:",
		"purgeCompiledModel:withReply:",
		"purgeCompiledModelMatchingHash:withReply:",
		"unloadModel:options:qos:withReply:",
		"prepareChainingWithModel:options:chainingReq:qos:withReply:",
	}
	for _, sel := range selectors {
		if !respondsToSelector(d.conn, sel) {
			t.Errorf("_ANEDaemonConnection does not respond to %s", sel)
		}
	}
}

func TestDaemonLiveHashRPCs(t *testing.T) {
	d, err := ConnectDaemon()
	if errors.Is(err, ErrNoANE) {
		t.Skip("no ANE available")
	}
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()

	const nonexistentHash = "0000000000000000000000000000000000000000000000000000000000000000"

	// A nonexistent hash must complete cleanly via the reply block and
	// distinguish absent (false, nil) from an RPC error.
	exists, err := d.CompiledModelExistsHash(nonexistentHash)
	if err != nil {
		t.Errorf("CompiledModelExistsHash(%q) err = %v, want nil", nonexistentHash, err)
	}
	if exists {
		t.Errorf("CompiledModelExistsHash(%q) = true, want false", nonexistentHash)
	}

	// PurgeModelHash must also complete cleanly via the reply block.
	purged, err := d.PurgeModelHash(nonexistentHash)
	if err != nil {
		t.Errorf("PurgeModelHash(%q) err = %v, want nil", nonexistentHash, err)
	}
	if purged {
		t.Errorf("PurgeModelHash(%q) = true, want false", nonexistentHash)
	}
}

func TestDaemonInvalidatedConnectionTimesOut(t *testing.T) {
	d, err := ConnectDaemon()
	if errors.Is(err, ErrNoANE) {
		t.Skip("no ANE available")
	}
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()

	d.SetTimeout(100 * time.Millisecond)

	xpc := appleneuralengine.ANEDaemonConnectionFromID(d.conn.ID).DaemonConnection()
	if xpc.GetID() == 0 {
		t.Skip("_ANEDaemonConnection.daemonConnection returned nil")
	}
	xpc.Invalidate()

	start := time.Now()
	exists, err := d.CompiledModelExistsHash("0000000000000000000000000000000000000000000000000000000000000000")
	elapsed := time.Since(start)
	if exists {
		t.Errorf("exists = true on invalidated connection, want false")
	}
	if !errors.Is(err, ErrDaemonTimeout) {
		t.Errorf("err = %v, want ErrDaemonTimeout", err)
	}
	if elapsed > 2*time.Second {
		t.Errorf("RPC took %v after invalidation, want bounded timeout", elapsed)
	}
}

func TestDaemonConcurrentCloseAndRPC(t *testing.T) {
	d, err := ConnectDaemon()
	if errors.Is(err, ErrNoANE) {
		t.Skip("no ANE available")
	}
	if err != nil {
		t.Fatal(err)
	}
	d.SetTimeout(150 * time.Millisecond)

	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = d.CompiledModelExistsHash("0000000000000000000000000000000000000000000000000000000000000000")
		}()
	}
	_ = d.Close()
	wg.Wait()
}
