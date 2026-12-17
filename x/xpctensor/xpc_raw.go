//go:build darwin

package xpctensor

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/dispatch"
)

const xpcBlockIsGlobal = 1 << 28

type xpcBlockDescriptor struct {
	reserved uint64
	size     uint64
}

type xpcBlockLiteral struct {
	isa        uintptr
	flags      int32
	reserved   int32
	invoke     uintptr
	descriptor *xpcBlockDescriptor
}

type eventBlock struct {
	xpcBlockLiteral
	token uint64
}

var (
	rawOnce sync.Once
	rawErr  error

	xpcTypeConnection uintptr
	xpcTypeDictionary uintptr
	xpcTypeError      uintptr
	xpcTypeArray      uintptr
	xpcTypeString     uintptr
	xpcTypeInt64      uintptr
	xpcTypeMachSend   uintptr
	nsGlobalBlock     uintptr

	fnCFRelease func(uintptr)

	fnXPCRelease                         func(uintptr)
	fnXPCRetain                          func(uintptr) uintptr
	fnXPCGetType                         func(uintptr) uintptr
	fnXPCDictionaryCreateEmpty           func() uintptr
	fnXPCDictionaryCreateReply           func(uintptr) uintptr
	fnXPCDictionarySetString             func(uintptr, string, string)
	fnXPCDictionaryGetString             func(uintptr, string) *byte
	fnXPCDictionarySetInt64              func(uintptr, string, int64)
	fnXPCDictionaryGetInt64              func(uintptr, string) int64
	fnXPCDictionarySetUint64             func(uintptr, string, uint64)
	fnXPCDictionaryGetUint64             func(uintptr, string) uint64
	fnXPCDictionarySetValue              func(uintptr, string, uintptr)
	fnXPCDictionaryGetValue              func(uintptr, string) uintptr
	fnXPCArrayCreateEmpty                func() uintptr
	fnXPCArrayAppendValue                func(uintptr, uintptr)
	fnXPCArrayGetCount                   func(uintptr) uintptr
	fnXPCArrayGetValue                   func(uintptr, uintptr) uintptr
	fnXPCInt64Create                     func(int64) uintptr
	fnXPCInt64GetValue                   func(uintptr) int64
	fnXPCConnectionCreate                func(uintptr, uintptr) uintptr
	fnXPCConnectionCreateFromEndpoint    func(uintptr) uintptr
	fnXPCConnectionSetEventHandler       func(uintptr, unsafe.Pointer)
	fnXPCConnectionActivate              func(uintptr)
	fnXPCConnectionCancel                func(uintptr)
	fnXPCConnectionSendMessage          func(uintptr, uintptr)
	fnXPCConnectionSendMessageWithReply func(uintptr, uintptr, uintptr, unsafe.Pointer)
	fnXPCConnectionSendMessageReplySync func(uintptr, uintptr) uintptr
	fnXPCConnectionGetPID                func(uintptr) int32
	fnXPCConnectionSetTargetQueue        func(uintptr, uintptr)
	fnXPCConnectionSetPeerRequirement    func(uintptr, uintptr)
	fnXPCEndpointCreate                  func(uintptr) uintptr
	fnXPCSessionSendMessage              func(uintptr, uintptr) uintptr
	fnXPCRichErrorCopyDescription        func(uintptr) *byte
	fnFree                               func(unsafe.Pointer)

	eventDispatchOnce sync.Once
	eventDispatchFn   uintptr

	eventHandlersMu sync.RWMutex
	eventHandlers   = map[uint64]func(uintptr){}
	eventNextToken  atomic.Uint64

	replyDispatchOnce sync.Once
	replyDispatchFn   uintptr

	replyHandlersMu sync.Mutex
	replyHandlers   = map[uint64]replyEntry{}
	replyNextToken  atomic.Uint64
)

type replyEntry struct {
	fn  func(uintptr)
	blk *eventBlock
}

func initRaw() error {
	rawOnce.Do(func() {
		cfLib, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			rawErr = fmt.Errorf("xpctensor: dlopen CoreFoundation: %w", err)
			return
		}
		purego.RegisterLibFunc(&fnCFRelease, cfLib, "CFRelease")

		xpcLib, err := purego.Dlopen("/usr/lib/system/libxpc.dylib", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			rawErr = fmt.Errorf("xpctensor: dlopen libxpc: %w", err)
			return
		}

		var symErr error
		resolve := func(name string) uintptr {
			if symErr != nil {
				return 0
			}
			sym, err := purego.Dlsym(xpcLib, name)
			if err != nil {
				symErr = fmt.Errorf("xpctensor: dlsym %s: %w", name, err)
				return 0
			}
			return sym
		}

		xpcTypeConnection = resolve("_xpc_type_connection")
		xpcTypeDictionary = resolve("_xpc_type_dictionary")
		xpcTypeError = resolve("_xpc_type_error")
		xpcTypeArray = resolve("_xpc_type_array")
		xpcTypeString = resolve("_xpc_type_string")
		xpcTypeInt64 = resolve("_xpc_type_int64")
		if sym, err := purego.Dlsym(xpcLib, "_xpc_type_mach_send"); err == nil {
			xpcTypeMachSend = sym
		}
		if symErr != nil {
			rawErr = symErr
			return
		}

		nsGlobalBlock, err = purego.Dlsym(purego.RTLD_DEFAULT, "_NSConcreteGlobalBlock")
		if err != nil || nsGlobalBlock == 0 {
			rawErr = fmt.Errorf("xpctensor: dlsym _NSConcreteGlobalBlock: %v", err)
			return
		}

		purego.RegisterLibFunc(&fnXPCRelease, xpcLib, "xpc_release")
		purego.RegisterLibFunc(&fnXPCRetain, xpcLib, "xpc_retain")
		purego.RegisterLibFunc(&fnXPCGetType, xpcLib, "xpc_get_type")
		purego.RegisterLibFunc(&fnXPCDictionaryCreateEmpty, xpcLib, "xpc_dictionary_create_empty")
		purego.RegisterLibFunc(&fnXPCDictionaryCreateReply, xpcLib, "xpc_dictionary_create_reply")
		purego.RegisterLibFunc(&fnXPCDictionarySetString, xpcLib, "xpc_dictionary_set_string")
		purego.RegisterLibFunc(&fnXPCDictionaryGetString, xpcLib, "xpc_dictionary_get_string")
		purego.RegisterLibFunc(&fnXPCDictionarySetInt64, xpcLib, "xpc_dictionary_set_int64")
		purego.RegisterLibFunc(&fnXPCDictionaryGetInt64, xpcLib, "xpc_dictionary_get_int64")
		purego.RegisterLibFunc(&fnXPCDictionarySetUint64, xpcLib, "xpc_dictionary_set_uint64")
		purego.RegisterLibFunc(&fnXPCDictionaryGetUint64, xpcLib, "xpc_dictionary_get_uint64")
		purego.RegisterLibFunc(&fnXPCDictionarySetValue, xpcLib, "xpc_dictionary_set_value")
		purego.RegisterLibFunc(&fnXPCDictionaryGetValue, xpcLib, "xpc_dictionary_get_value")
		purego.RegisterLibFunc(&fnXPCArrayCreateEmpty, xpcLib, "xpc_array_create_empty")
		purego.RegisterLibFunc(&fnXPCArrayAppendValue, xpcLib, "xpc_array_append_value")
		purego.RegisterLibFunc(&fnXPCArrayGetCount, xpcLib, "xpc_array_get_count")
		purego.RegisterLibFunc(&fnXPCArrayGetValue, xpcLib, "xpc_array_get_value")
		purego.RegisterLibFunc(&fnXPCInt64Create, xpcLib, "xpc_int64_create")
		purego.RegisterLibFunc(&fnXPCInt64GetValue, xpcLib, "xpc_int64_get_value")
		purego.RegisterLibFunc(&fnXPCConnectionCreate, xpcLib, "xpc_connection_create")
		purego.RegisterLibFunc(&fnXPCConnectionCreateFromEndpoint, xpcLib, "xpc_connection_create_from_endpoint")
		purego.RegisterLibFunc(&fnXPCConnectionSetEventHandler, xpcLib, "xpc_connection_set_event_handler")
		purego.RegisterLibFunc(&fnXPCConnectionActivate, xpcLib, "xpc_connection_activate")
		purego.RegisterLibFunc(&fnXPCConnectionCancel, xpcLib, "xpc_connection_cancel")
		purego.RegisterLibFunc(&fnXPCConnectionSendMessage, xpcLib, "xpc_connection_send_message")
		purego.RegisterLibFunc(&fnXPCConnectionSendMessageWithReply, xpcLib, "xpc_connection_send_message_with_reply")
		purego.RegisterLibFunc(&fnXPCConnectionSendMessageReplySync, xpcLib, "xpc_connection_send_message_with_reply_sync")
		purego.RegisterLibFunc(&fnXPCConnectionGetPID, xpcLib, "xpc_connection_get_pid")
		purego.RegisterLibFunc(&fnXPCConnectionSetTargetQueue, xpcLib, "xpc_connection_set_target_queue")
		purego.RegisterLibFunc(&fnXPCEndpointCreate, xpcLib, "xpc_endpoint_create")

		if _, err := purego.Dlsym(xpcLib, "xpc_connection_set_peer_requirement"); err == nil {
			purego.RegisterLibFunc(&fnXPCConnectionSetPeerRequirement, xpcLib, "xpc_connection_set_peer_requirement")
		}
		if _, err := purego.Dlsym(xpcLib, "xpc_session_send_message"); err == nil {
			purego.RegisterLibFunc(&fnXPCSessionSendMessage, xpcLib, "xpc_session_send_message")
		}
		if _, err := purego.Dlsym(xpcLib, "xpc_rich_error_copy_description"); err == nil {
			purego.RegisterLibFunc(&fnXPCRichErrorCopyDescription, xpcLib, "xpc_rich_error_copy_description")
		}
		if _, err := purego.Dlsym(purego.RTLD_DEFAULT, "free"); err == nil {
			purego.RegisterLibFunc(&fnFree, purego.RTLD_DEFAULT, "free")
		}
	})
	return rawErr
}

func eventDispatcher() uintptr {
	eventDispatchOnce.Do(func() {
		eventDispatchFn = purego.NewCallback(func(blk *eventBlock, event uintptr) {
			if blk == nil {
				return
			}
			eventHandlersMu.RLock()
			fn := eventHandlers[blk.token]
			eventHandlersMu.RUnlock()
			if fn != nil {
				fn(event)
			}
		})
	})
	return eventDispatchFn
}

func newEventBlock(fn func(uintptr)) (*eventBlock, uint64, error) {
	if err := initRaw(); err != nil {
		return nil, 0, err
	}
	token := eventNextToken.Add(1)
	eventHandlersMu.Lock()
	eventHandlers[token] = fn
	eventHandlersMu.Unlock()

	desc := &xpcBlockDescriptor{
		size: uint64(unsafe.Sizeof(eventBlock{})),
	}
	blk := &eventBlock{
		xpcBlockLiteral: xpcBlockLiteral{
			isa:        nsGlobalBlock,
			flags:      xpcBlockIsGlobal,
			invoke:     eventDispatcher(),
			descriptor: desc,
		},
		token: token,
	}
	return blk, token, nil
}

func releaseEventBlock(token uint64) {
	if token == 0 {
		return
	}
	eventHandlersMu.Lock()
	delete(eventHandlers, token)
	eventHandlersMu.Unlock()
}

func replyDispatcher() uintptr {
	replyDispatchOnce.Do(func() {
		replyDispatchFn = purego.NewCallback(func(blk *eventBlock, reply uintptr) {
			if blk == nil {
				return
			}
			replyHandlersMu.Lock()
			entry, ok := replyHandlers[blk.token]
			delete(replyHandlers, blk.token)
			replyHandlersMu.Unlock()
			if ok && entry.fn != nil {
				entry.fn(reply)
			}
		})
	})
	return replyDispatchFn
}

func newReplyBlock(fn func(uintptr)) (*eventBlock, error) {
	if err := initRaw(); err != nil {
		return nil, err
	}
	token := replyNextToken.Add(1)
	desc := &xpcBlockDescriptor{
		size: uint64(unsafe.Sizeof(eventBlock{})),
	}
	blk := &eventBlock{
		xpcBlockLiteral: xpcBlockLiteral{
			isa:        nsGlobalBlock,
			flags:      xpcBlockIsGlobal,
			invoke:     replyDispatcher(),
			descriptor: desc,
		},
		token: token,
	}
	replyHandlersMu.Lock()
	replyHandlers[token] = replyEntry{fn: fn, blk: blk}
	replyHandlersMu.Unlock()
	return blk, nil
}

func queuePtr(q dispatch.Queue) uintptr {
	return uintptr(q.Handle())
}

func cString(p *byte) string {
	if p == nil {
		return ""
	}
	var n int
	for *(*byte)(unsafe.Add(unsafe.Pointer(p), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(p, n))
}

func richErrorString(richErr uintptr) string {
	if richErr == 0 {
		return ""
	}
	defer fnXPCRelease(richErr)
	if fnXPCRichErrorCopyDescription == nil {
		return "xpc error"
	}
	p := fnXPCRichErrorCopyDescription(richErr)
	if p == nil {
		return "xpc error"
	}
	s := cString(p)
	if fnFree != nil {
		fnFree(unsafe.Pointer(p))
	}
	return s
}

func dictGetString(dict uintptr, key string) string {
	if dict == 0 {
		return ""
	}
	return cString(fnXPCDictionaryGetString(dict, key))
}

func dictSetShape(dict uintptr, key string, shape []int64) {
	if dict == 0 || len(shape) == 0 {
		return
	}
	arr := fnXPCArrayCreateEmpty()
	if arr == 0 {
		return
	}
	defer fnXPCRelease(arr)
	for _, dim := range shape {
		v := fnXPCInt64Create(dim)
		if v != 0 {
			fnXPCArrayAppendValue(arr, v)
			fnXPCRelease(v)
		}
	}
	fnXPCDictionarySetValue(dict, key, arr)
}

func dictGetShape(dict uintptr, key string) []int64 {
	if dict == 0 {
		return nil
	}
	arr := fnXPCDictionaryGetValue(dict, key)
	if arr == 0 || fnXPCGetType(arr) != xpcTypeArray {
		return nil
	}
	n := int(fnXPCArrayGetCount(arr))
	if n == 0 {
		return nil
	}
	out := make([]int64, n)
	for i := 0; i < n; i++ {
		v := fnXPCArrayGetValue(arr, uintptr(i))
		if v != 0 && fnXPCGetType(v) == xpcTypeInt64 {
			out[i] = fnXPCInt64GetValue(v)
		}
	}
	return out
}

func dictEncodeDesc(dict uintptr, d TensorDesc) {
	fnXPCDictionarySetString(dict, "name", d.Name)
	fnXPCDictionarySetString(dict, "dtype", string(d.DType))
	fnXPCDictionarySetInt64(dict, "byte_length", d.ByteLength)
	dictSetShape(dict, "shape", d.Shape)
}

func dictDecodeDesc(dict uintptr) TensorDesc {
	return TensorDesc{
		Name:       dictGetString(dict, "name"),
		Shape:      dictGetShape(dict, "shape"),
		DType:      DType(dictGetString(dict, "dtype")),
		ByteLength: fnXPCDictionaryGetInt64(dict, "byte_length"),
	}
}

func dictGetError(dict uintptr) error {
	if dict == 0 {
		return errors.New("xpctensor: empty reply")
	}
	if msg := dictGetString(dict, "error"); msg != "" {
		if msg == ErrNotFound.Error() {
			return ErrNotFound
		}
		return errors.New(msg)
	}
	return nil
}
