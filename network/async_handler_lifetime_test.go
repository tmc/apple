package network

import (
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/tmc/apple/dispatch"
)

func newTestBrowser(t testing.TB) NWBrowser {
	t.Helper()

	descriptor := NWBrowseDescriptorCreateBonjourService("_appledocs._tcp", "local")
	if descriptor.ID == 0 {
		t.Fatal("NWBrowseDescriptorCreateBonjourService returned nil")
	}
	t.Cleanup(descriptor.Release)

	parameters := NWParametersCreate()
	if parameters.ID == 0 {
		t.Fatal("NWParametersCreate returned nil")
	}
	t.Cleanup(parameters.Release)

	browser := NWBrowserCreate(descriptor, parameters)
	if browser.ID == 0 {
		t.Fatal("NWBrowserCreate returned nil")
	}
	t.Cleanup(browser.Release)
	return browser
}

// A cleanup on a captured object observes the lifetime of the Go closure
// without making assumptions about native reference counts.
func watchHandler() (*[256]byte, <-chan struct{}) {
	p := new([256]byte)
	done := make(chan struct{})
	runtime.AddCleanup(p, func(ch chan struct{}) { close(ch) }, done)
	return p, done
}

func waitForRelease(t *testing.T, done <-chan struct{}) {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		runtime.GC()
		select {
		case <-done:
			return
		case <-time.After(10 * time.Millisecond):
		case <-deadline:
			t.Fatal("callback capture remained reachable")
		}
	}
}

func installBrowserHandler(b NWBrowser) <-chan struct{} {
	p, done := watchHandler()
	NWBrowserSetStateChangedHandler(b, func(NWBrowserState, NWError) { runtime.KeepAlive(p) })
	return done
}

func TestBrowserHandlerLifetime(t *testing.T) {
	b := newTestBrowser(t)
	first := installBrowserHandler(b)
	runtime.GC()
	select {
	case <-first:
		t.Fatal("handler released before replacement")
	default:
	}
	second := installBrowserHandler(b)
	waitForRelease(t, first)
	NWBrowserSetStateChangedHandler(b, nil)
	waitForRelease(t, second)
}

func TestBrowserReleaseDropsHandler(t *testing.T) {
	var done <-chan struct{}
	t.Run("owner", func(t *testing.T) {
		q := dispatch.QueueCreate("test.browser")
		t.Cleanup(q.Release)
		b := newTestBrowser(t)
		NWBrowserSetQueue(b, q)
		cancelled := make(chan struct{})
		var once sync.Once
		p, d := watchHandler()
		done = d
		NWBrowserSetStateChangedHandler(b, func(state NWBrowserState, _ NWError) {
			runtime.KeepAlive(p)
			if state == NWBrowserStateCancelled {
				once.Do(func() { close(cancelled) })
			}
		})
		NWBrowserStart(b)
		NWBrowserCancel(b)
		select {
		case <-cancelled:
		case <-time.After(5 * time.Second):
			t.Fatal("missing browser cancellation callback")
		}
	})
	waitForRelease(t, done)
}

func TestPathMonitorHandlerLifetime(t *testing.T) {
	q := dispatch.QueueCreate("test.monitor")
	defer q.Release()
	m := NWPathMonitorCreate()
	if m.ID == 0 {
		t.Fatal("nil monitor")
	}
	NWPathMonitorSetQueue(m, q)
	cancelled := make(chan struct{})
	p, done := watchHandler()
	NWPathMonitorSetCancelHandler(m, func() { runtime.KeepAlive(p); close(cancelled) })
	NWPathMonitorSetUpdateHandler(m, func(NWPath) { runtime.KeepAlive(p) })
	runtime.GC()
	NWPathMonitorStart(m)
	NWPathMonitorCancel(m)
	select {
	case <-cancelled:
	case <-time.After(5 * time.Second):
		m.Release()
		t.Fatal("missing cancellation callback")
	}
	m.Release()
	waitForRelease(t, done)
}
