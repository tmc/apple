//go:build darwin

package fswatch

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coreservices"
)

// fseventsAPI holds the FSEvents C functions resolved from the FSEvents
// subframework. On modern macOS releases these symbols live in the FSEvents
// subframework rather than the umbrella CoreServices dylib.
type fseventsAPI struct {
	create          func(corefoundation.CFAllocatorRef, uintptr, unsafe.Pointer, corefoundation.CFArrayRef, coreservices.FSEventStreamEventId, corefoundation.CFTimeInterval, coreservices.FSEventStreamCreateFlags) coreservices.FSEventStreamRef
	setQueue        func(coreservices.FSEventStreamRef, uintptr)
	start           func(coreservices.FSEventStreamRef) bool
	stop            func(coreservices.FSEventStreamRef)
	invalidate      func(coreservices.FSEventStreamRef)
	release         func(coreservices.FSEventStreamRef)
	cfRelease       func(uintptr)
	dispatchRelease func(uintptr)
}

var (
	fsOnce sync.Once
	fsAPI  fseventsAPI
	fsErr  error

	callbackOnce sync.Once
	callbackPtr  uintptr

	registryMu sync.RWMutex
	registry   = make(map[uintptr]*Watcher)
	nextID     atomic.Uintptr
)

// fsEventStreamContext matches C's struct FSEventStreamContext.
type fsEventStreamContext struct {
	version         corefoundation.CFIndex
	info            uintptr
	retain          uintptr
	release         uintptr
	copyDescription uintptr
}

func loadFSEvents() (fseventsAPI, error) {
	fsOnce.Do(func() {
		paths := []string{
			"/System/Library/Frameworks/CoreServices.framework/Frameworks/FSEvents.framework/FSEvents",
			"/System/Library/Frameworks/FSEvents.framework/FSEvents",
			"/System/Library/Frameworks/CoreServices.framework/CoreServices",
		}
		for _, p := range paths {
			lib, err := purego.Dlopen(p, purego.RTLD_LAZY|purego.RTLD_GLOBAL)
			if err != nil {
				continue
			}
			var api fseventsAPI
			purego.RegisterLibFunc(&api.create, lib, "FSEventStreamCreate")
			purego.RegisterLibFunc(&api.setQueue, lib, "FSEventStreamSetDispatchQueue")
			purego.RegisterLibFunc(&api.start, lib, "FSEventStreamStart")
			purego.RegisterLibFunc(&api.stop, lib, "FSEventStreamStop")
			purego.RegisterLibFunc(&api.invalidate, lib, "FSEventStreamInvalidate")
			purego.RegisterLibFunc(&api.release, lib, "FSEventStreamRelease")
			cfLib, cfErr := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
			if cfErr != nil {
				fsErr = fmt.Errorf("fswatch: CoreFoundation unavailable: %w", cfErr)
				return
			}
			purego.RegisterLibFunc(&api.cfRelease, cfLib, "CFRelease")
			if sym, derr := purego.Dlsym(purego.RTLD_DEFAULT, "dispatch_release"); derr == nil && sym != 0 {
				purego.RegisterFunc(&api.dispatchRelease, sym)
			}
			fsAPI = api
			return
		}
		fsErr = errors.New("fswatch: FSEvents framework unavailable")
	})
	return fsAPI, fsErr
}

func getCallbackPtr() uintptr {
	callbackOnce.Do(func() {
		// C signature from <CoreServices/FSEvents.h>:
		// typedef void (*FSEventStreamCallback)(
		//     ConstFSEventStreamRef streamRef,
		//     void *clientCallBackInfo,
		//     size_t numEvents,
		//     void *eventPaths,
		//     const FSEventStreamEventFlags *eventFlags,
		//     const FSEventStreamEventId *eventIds);
		callbackPtr = purego.NewCallback(func(
			_ coreservices.ConstFSEventStreamRef,
			info uintptr,
			numEvents uintptr,
			eventPaths unsafe.Pointer,
			eventFlags unsafe.Pointer,
			eventIDs unsafe.Pointer,
		) {
			if numEvents == 0 || eventPaths == nil || eventFlags == nil || eventIDs == nil {
				return
			}
			registryMu.RLock()
			w := registry[info]
			registryMu.RUnlock()
			if w == nil {
				return
			}

			n := int(numEvents)
			pathPtrs := unsafe.Slice((**byte)(eventPaths), n)
			rawFlags := unsafe.Slice((*uint32)(eventFlags), n)
			rawIDs := unsafe.Slice((*uint64)(eventIDs), n)

			now := time.Now()
			events := make([]Event, 0, n)
			for i := 0; i < n; i++ {
				if pathPtrs[i] == nil {
					continue
				}
				p := cStringToGo(pathPtrs[i])
				if w.matcher.shouldIgnore(p) {
					continue
				}
				events = append(events, Event{
					Path:    p,
					Flags:   flagsFromRaw(rawFlags[i]),
					EventID: rawIDs[i],
					Time:    now,
				})
			}
			if len(events) > 0 {
				w.enqueue(events)
			}
		})
	})
	return callbackPtr
}

func registerWatcher(w *Watcher) uintptr {
	id := nextID.Add(1)
	registryMu.Lock()
	registry[id] = w
	registryMu.Unlock()
	return id
}

func unregisterWatcher(id uintptr) {
	registryMu.Lock()
	delete(registry, id)
	registryMu.Unlock()
}

func cStringToGo(p *byte) string {
	if p == nil {
		return ""
	}
	var n int
	for *(*byte)(unsafe.Add(unsafe.Pointer(p), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(p, n))
}

func makeCFStringArray(api fseventsAPI, paths []string) (corefoundation.CFArrayRef, func(), error) {
	cfStrings := make([]corefoundation.CFStringRef, 0, len(paths))
	releaseStrings := func() {
		for _, s := range cfStrings {
			api.cfRelease(uintptr(s))
		}
	}
	for _, p := range paths {
		s := corefoundation.CFStringCreateWithCString(0, p, uint32(corefoundation.KCFStringEncodingUTF8))
		if s == 0 {
			releaseStrings()
			return 0, nil, fmt.Errorf("fswatch: CFStringCreateWithCString failed for %q", p)
		}
		cfStrings = append(cfStrings, s)
	}
	arr := corefoundation.CFArrayCreate(
		0,
		unsafe.Pointer(&cfStrings[0]),
		corefoundation.CFIndex(len(cfStrings)),
		&corefoundation.KCFTypeArrayCallBacks,
	)
	if arr == 0 {
		releaseStrings()
		return 0, nil, fmt.Errorf("fswatch: CFArrayCreate failed")
	}
	cleanup := func() {
		api.cfRelease(uintptr(arr))
		releaseStrings()
	}
	return arr, cleanup, nil
}
