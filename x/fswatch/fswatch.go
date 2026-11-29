//go:build darwin

package fswatch

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coreservices"
	"github.com/tmc/apple/dispatch"
)

// DefaultLatency is the FSEvents kernel coalescing latency used when
// [Options.Latency] is zero.
const DefaultLatency = 50 * time.Millisecond

// Flags is a bitmask of typed FSEvents item and stream flags.
type Flags uint32

const (
	Created Flags = 1 << iota
	Modified
	Removed
	Renamed
	IsFile
	IsDir
	MustScanSubDirs
)

// Has reports whether all bits in other are set in f.
func (f Flags) Has(other Flags) bool {
	return other != 0 && f&other == other
}

// String returns a human-readable pipe-separated representation of f.
func (f Flags) String() string {
	if f == 0 {
		return "None"
	}
	var parts []string
	if f&Created != 0 {
		parts = append(parts, "Created")
	}
	if f&Modified != 0 {
		parts = append(parts, "Modified")
	}
	if f&Removed != 0 {
		parts = append(parts, "Removed")
	}
	if f&Renamed != 0 {
		parts = append(parts, "Renamed")
	}
	if f&IsFile != 0 {
		parts = append(parts, "IsFile")
	}
	if f&IsDir != 0 {
		parts = append(parts, "IsDir")
	}
	if f&MustScanSubDirs != 0 {
		parts = append(parts, "MustScanSubDirs")
	}
	if len(parts) == 0 {
		return fmt.Sprintf("Flags(0x%x)", uint32(f))
	}
	return strings.Join(parts, "|")
}

func flagsFromRaw(raw uint32) Flags {
	var f Flags
	if raw&uint32(coreservices.KFSEventStreamEventFlagItemCreated) != 0 {
		f |= Created
	}
	if raw&uint32(coreservices.KFSEventStreamEventFlagItemModified) != 0 {
		f |= Modified
	}
	if raw&uint32(coreservices.KFSEventStreamEventFlagItemRemoved) != 0 {
		f |= Removed
	}
	if raw&uint32(coreservices.KFSEventStreamEventFlagItemRenamed) != 0 {
		f |= Renamed
	}
	if raw&uint32(coreservices.KFSEventStreamEventFlagItemIsFile) != 0 {
		f |= IsFile
	}
	if raw&uint32(coreservices.KFSEventStreamEventFlagItemIsDir) != 0 {
		f |= IsDir
	}
	if raw&uint32(coreservices.KFSEventStreamEventFlagMustScanSubDirs) != 0 {
		f |= MustScanSubDirs
	}
	return f
}

// Event describes a single filesystem change delivered by FSEvents.
type Event struct {
	Path    string
	Flags   Flags
	EventID uint64
	Time    time.Time
}

// Options configures a [Watcher].
type Options struct {
	// Latency is the FSEvents kernel coalescing window.
	// Zero uses [DefaultLatency].
	Latency time.Duration

	// Debounce is an optional user-space coalescing window for rapid edits
	// to the same path. Zero delivers each coalesced FSEvents batch
	// immediately.
	Debounce time.Duration

	// FileEvents requests per-file events instead of directory-level events.
	FileEvents bool

	// Ignore is a list of gitignore-style patterns to exclude from delivered
	// events (for example, "node_modules/", "build/", "*.tmp", "!keep.tmp").
	Ignore []string

	// IgnoreDotGit excludes .git directories and all files inside them.
	IgnoreDotGit bool
}

// Watcher delivers coalesced filesystem events from a Darwin FSEventStream.
// A zero Watcher is not usable; create one with [Watch].
type Watcher struct {
	api      fseventsAPI
	stream   coreservices.FSEventStreamRef
	queue    dispatch.Queue
	regID    uintptr
	matcher  *ignoreMatcher
	debounce time.Duration

	events chan []Event
	notify chan struct{}
	stopCh chan struct{}
	done   chan struct{}

	mu      sync.Mutex
	pending []Event
	closed  bool

	closeOnce sync.Once
}

// Watch starts watching paths with macOS FSEvents and returns a [Watcher].
// Canceling ctx stops the watcher and closes [Watcher.Events].
func Watch(ctx context.Context, paths []string, opts Options) (*Watcher, error) {
	if ctx == nil {
		return nil, errors.New("fswatch: nil context")
	}
	if len(paths) == 0 {
		return nil, errors.New("fswatch: at least one path is required")
	}
	if opts.Latency < 0 {
		return nil, errors.New("fswatch: latency must be non-negative")
	}
	if opts.Debounce < 0 {
		return nil, errors.New("fswatch: debounce must be non-negative")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	resolved := make([]string, 0, len(paths))
	for _, p := range paths {
		if p == "" {
			return nil, errors.New("fswatch: empty path")
		}
		abs, err := resolveWatchPath(p)
		if err != nil {
			return nil, fmt.Errorf("fswatch: resolve %q: %w", p, err)
		}
		resolved = append(resolved, abs)
	}

	api, err := loadFSEvents()
	if err != nil {
		return nil, err
	}

	cfPaths, cleanupPaths, err := makeCFStringArray(api, resolved)
	if err != nil {
		return nil, err
	}
	defer cleanupPaths()

	latency := opts.Latency
	if latency == 0 {
		latency = DefaultLatency
	}

	createFlags := coreservices.FSEventStreamCreateFlags(coreservices.KFSEventStreamCreateFlagNoDefer)
	if opts.FileEvents {
		createFlags |= coreservices.FSEventStreamCreateFlags(coreservices.KFSEventStreamCreateFlagFileEvents)
	}

	w := &Watcher{
		api:      api,
		matcher:  newIgnoreMatcher(resolved, opts.Ignore, opts.IgnoreDotGit),
		debounce: opts.Debounce,
		events:   make(chan []Event, 16),
		notify:   make(chan struct{}, 1),
		stopCh:   make(chan struct{}),
		done:     make(chan struct{}),
	}

	w.regID = registerWatcher(w)
	streamCtx := fsEventStreamContext{
		version: 0,
		info:    w.regID,
	}

	cb := getCallbackPtr()
	stream := api.create(
		0,
		cb,
		unsafe.Pointer(&streamCtx),
		cfPaths,
		coreservices.FSEventStreamEventId(coreservices.KFSEventStreamEventIdSinceNow),
		corefoundation.CFTimeInterval(latency.Seconds()),
		createFlags,
	)
	if stream == 0 {
		unregisterWatcher(w.regID)
		return nil, errors.New("fswatch: FSEventStreamCreate failed")
	}

	queue := dispatch.QueueCreate(fmt.Sprintf("github.com/tmc/apple.x.fswatch.%d", w.regID))
	api.setQueue(stream, queue.Handle())
	if !api.start(stream) {
		api.invalidate(stream)
		queue.Sync(func() {})
		api.release(stream)
		if api.dispatchRelease != nil && queue.Handle() != 0 {
			api.dispatchRelease(queue.Handle())
		}
		unregisterWatcher(w.regID)
		return nil, errors.New("fswatch: FSEventStreamStart failed")
	}

	w.stream = stream
	w.queue = queue

	go w.loop(ctx)
	return w, nil
}

// Events returns the channel on which coalesced event batches are delivered.
// The channel is closed after the watcher stops.
func (w *Watcher) Events() <-chan []Event {
	return w.events
}

// Close stops the watcher, releases its FSEvents stream, and closes
// [Watcher.Events]. Close is safe to call multiple times and concurrently.
func (w *Watcher) Close() error {
	if w == nil {
		return nil
	}
	w.shutdown()
	<-w.done
	return nil
}

func (w *Watcher) shutdown() {
	w.closeOnce.Do(func() {
		w.mu.Lock()
		w.closed = true
		w.mu.Unlock()

		w.api.stop(w.stream)
		w.api.invalidate(w.stream)
		// Drain any callback already queued on the serial dispatch queue
		// before releasing the stream, the queue, and unregistering the watcher.
		w.queue.Sync(func() {})
		w.api.release(w.stream)
		if w.api.dispatchRelease != nil && w.queue.Handle() != 0 {
			w.api.dispatchRelease(w.queue.Handle())
		}
		unregisterWatcher(w.regID)

		close(w.stopCh)
	})
}

func (w *Watcher) enqueue(events []Event) {
	w.mu.Lock()
	if w.closed {
		w.mu.Unlock()
		return
	}
	w.pending = append(w.pending, events...)
	w.mu.Unlock()

	select {
	case w.notify <- struct{}{}:
	default:
	}
}

func (w *Watcher) drainPending() []Event {
	w.mu.Lock()
	if len(w.pending) == 0 {
		w.mu.Unlock()
		return nil
	}
	batch := w.pending
	w.pending = nil
	w.mu.Unlock()
	return batch
}

func (w *Watcher) loop(ctx context.Context) {
	defer close(w.done)
	defer close(w.events)

	var (
		timer   *time.Timer
		timerCh <-chan time.Time
		buf     []Event
	)
	stopTimer := func() {
		if timer == nil {
			return
		}
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		timerCh = nil
	}
	defer stopTimer()

	deliver := func(batch []Event) bool {
		if len(batch) == 0 {
			return true
		}
		select {
		case w.events <- batch:
			return true
		case <-w.stopCh:
			return false
		case <-ctx.Done():
			go w.shutdown()
			return false
		}
	}

	for {
		select {
		case <-ctx.Done():
			go w.shutdown()
			<-w.stopCh
			return
		case <-w.stopCh:
			return
		case <-w.notify:
			raw := w.drainPending()
			if len(raw) == 0 {
				continue
			}
			if w.debounce == 0 {
				if !deliver(coalesceEvents(raw)) {
					return
				}
				continue
			}
			buf = append(buf, raw...)
			if timer == nil {
				timer = time.NewTimer(w.debounce)
			} else {
				stopTimer()
				timer.Reset(w.debounce)
			}
			timerCh = timer.C
		case <-timerCh:
			timerCh = nil
			batch := coalesceEvents(buf)
			buf = nil
			if !deliver(batch) {
				return
			}
		}
	}
}

// coalesceEvents merges multiple events for the same path within a batch,
// preserving first-seen path order, OR-ing flags, and keeping the latest
// EventID and Time.
func coalesceEvents(in []Event) []Event {
	if len(in) <= 1 {
		return in
	}
	out := make([]Event, 0, len(in))
	index := make(map[string]int, len(in))
	for _, ev := range in {
		if i, ok := index[ev.Path]; ok {
			out[i].Flags |= ev.Flags
			if ev.EventID > out[i].EventID {
				out[i].EventID = ev.EventID
			}
			if ev.Time.After(out[i].Time) {
				out[i].Time = ev.Time
			}
			continue
		}
		index[ev.Path] = len(out)
		out = append(out, ev)
	}
	return out
}

func resolveWatchPath(p string) (string, error) {
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		return resolved, nil
	}
	return abs, nil
}
