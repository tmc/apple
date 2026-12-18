// Code generated from internal/generator/templates/runtime/objc.txtar by applegen. DO NOT EDIT.

// Package objc provides cached Objective-C runtime helpers.
//
// This package wraps purego/objc to provide selector caching for better performance.
package objc

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"unsafe"

	purego "github.com/ebitengine/purego"
	pobjc "github.com/ebitengine/purego/objc"
	"github.com/tmc/apple/internal/appleffi"
)

// Type aliases for convenience
type (
	ID        = pobjc.ID
	SEL       = pobjc.SEL
	Class     = pobjc.Class
	Block     = pobjc.Block
	Protocol  = pobjc.Protocol
	MethodDef = pobjc.MethodDef
	FieldDef  = pobjc.FieldDef
	IMP       = pobjc.IMP
)

// IDGetter is implemented by types that wrap an Objective-C object ID.
// This allows objc.Send to automatically extract the ID from wrapper types.
type IDGetter interface {
	GetID() ID
}

// CArrayArg marks a Go slice argument that should be passed to Objective-C as
// a pointer to contiguous C array storage.
//
// Use CArray at call sites for APIs that take `*T` and a paired `count`
// parameter.
type CArrayArg struct {
	value any
}

// CArray marks a slice argument for C-array pointer conversion in Send.
func CArray(v any) CArrayArg {
	return CArrayArg{value: v}
}

// IDFrom converts a raw pointer to an ID.
func IDFrom(ptr unsafe.Pointer) ID {
	return ID(uintptr(ptr))
}

// IDValueAt loads an Objective-C object ID stored at a symbol address.
//
// Dynamic libraries commonly export Objective-C object constants as pointers to
// storage containing the real object ID. Dlsym returns the storage address, so
// callers must load the pointer-sized value stored there.
func IDValueAt(addr uintptr) ID {
	if addr == 0 {
		return 0
	}
	return *(*ID)(*(*unsafe.Pointer)(unsafe.Pointer(&addr)))
}

// ValueAt loads a value of type T from a symbol address.
//
// Dlsym returns the address of a global in a loaded Mach-O image, so reading an
// exported constant means dereferencing that address at the constant's type.
// The memory is not Go-managed and does not move, which is what makes the
// uintptr round trip safe here — go vet cannot prove that, so it flags the
// conversion. Doing it once, here, keeps the generated packages from repeating
// an unsafe conversion several hundred times.
//
// The zero value is returned for a nil address.
func ValueAt[T any](addr uintptr) T {
	if addr == 0 {
		var zero T
		return zero
	}
	return *(*T)(*(*unsafe.Pointer)(unsafe.Pointer(&addr)))
}

// NewBlock creates an Objective-C block from a Go function.
// The Go function must take a Block as its first argument.
// Use Block.Release() to free the block when it is no longer in use.
//
// Method type encodings from method_getTypeEncoding render block arguments
// as bare "@?", with no inner signature. Extended signatures ("@?<...>")
// carrying parameter types come from protocol extended method types
// (_protocol_getMethodTypeEncoding) or block descriptors.
func NewBlock(fn any) Block {
	return pobjc.NewBlock(fn)
}

var nsErrorBlockSignature = []byte(`v@?@"NSError"` + "\x00")

type blockDescriptorWithSignature struct {
	reserved  uintptr
	size      uintptr
	copy      uintptr
	dispose   uintptr
	signature *byte
}

type blockLayoutWithSignature struct {
	isa        uintptr
	flags      uint32
	_          uint32
	invoke     uintptr
	descriptor *blockDescriptorWithSignature
}

type blockDescriptorKey struct {
	reserved  uintptr
	size      uintptr
	copy      uintptr
	dispose   uintptr
	signature string
}

type blockDescriptorEntry struct {
	desc blockDescriptorWithSignature
	sig  []byte
}

var (
	blockDescriptorsMu sync.Mutex
	blockDescriptors   = make(map[blockDescriptorKey]*blockDescriptorEntry)
)

func blockLayout(block Block) *blockLayoutWithSignature {
	return (*blockLayoutWithSignature)(*(*unsafe.Pointer)(unsafe.Pointer(&block)))
}

// SetBlockSignature sets the Objective-C runtime signature for block without
// mutating the descriptor shared by other blocks of the same Go function type.
//
// See NewBlock for details on standard ("@?") vs extended ("@?<...>")
// block type encodings.
func SetBlockSignature(block Block, signature []byte) bool {
	if block == 0 || len(signature) == 0 {
		return false
	}
	layout := blockLayout(block)
	orig := layout.descriptor
	if orig == nil {
		return false
	}
	sigKey := string(signature)
	if signature[len(signature)-1] != 0 {
		sigKey += "\x00"
	}
	key := blockDescriptorKey{
		reserved:  orig.reserved,
		size:      orig.size,
		copy:      orig.copy,
		dispose:   orig.dispose,
		signature: sigKey,
	}

	blockDescriptorsMu.Lock()
	entry := blockDescriptors[key]
	if entry == nil {
		sigBuf := []byte(sigKey)
		entry = &blockDescriptorEntry{
			desc: blockDescriptorWithSignature{
				reserved:  orig.reserved,
				size:      orig.size,
				copy:      orig.copy,
				dispose:   orig.dispose,
				signature: &sigBuf[0],
			},
			sig: sigBuf,
		}
		blockDescriptors[key] = entry
	}
	blockDescriptorsMu.Unlock()

	layout.descriptor = &entry.desc
	return true
}

// SetNSErrorBlockSignature sets block's signature to a single NSError argument.
func SetNSErrorBlockSignature(block Block) bool {
	return SetBlockSignature(block, nsErrorBlockSignature)
}

// GoString converts a C string (*byte from UTF8String) to a Go string.
// This is needed because UTF8String returns const char*, not an ObjC object.
func GoString(cstr *byte) string {
	if cstr == nil {
		return ""
	}
	// Find the length by scanning for null terminator
	ptr := unsafe.Pointer(cstr)
	length := 0
	for *(*byte)(unsafe.Add(ptr, length)) != 0 {
		length++
	}
	// Convert to Go string
	return string(unsafe.Slice(cstr, length))
}

// BytesPointer returns a C pointer to b's backing array, or nil when b is
// empty.
//
// unsafe.SliceData returns a non-nil pointer for an empty but non-nil slice,
// and for a nil slice it returns nil only by accident of the current
// implementation. Callees that take a byte buffer treat NULL as "no bytes";
// handing them a pointer to zero-sized storage instead makes them read past
// the end of it. Every generated call site that passes a []byte to
// Objective-C goes through here so the empty case is spelled NULL exactly
// once.
func BytesPointer(b []byte) unsafe.Pointer {
	if len(b) == 0 {
		return nil
	}
	return unsafe.Pointer(unsafe.SliceData(b))
}

// ErrInitFailed reports that an Objective-C initializer returned nil without
// filling in its NSError out-parameter. Wrapping that nil would hand the
// caller an object that only fails once it is used, far from the cause.
var ErrInitFailed = errors.New("objc: initializer returned nil")

// GoStringPtr converts a nullable C string to a heap-backed *string.
func GoStringPtr(cstr *byte) *string {
	if cstr == nil {
		return nil
	}
	s := GoString(cstr)
	return &s
}

var (
	selCache sync.Map // map[string]pobjc.SEL
)

// Sel returns a cached selector for the given name.
// This avoids the global lock in pobjc.RegisterName on repeated calls.
func Sel(name string) SEL {
	if sel, ok := selCache.Load(name); ok {
		return sel.(SEL)
	}
	sel := pobjc.RegisterName(name)
	selCache.Store(name, sel)
	return sel
}

// NSArrayToSlice converts an NSArray ID into a []ID by calling count and objectAtIndex:.
func NSArrayToSlice(array ID) []ID {
	if array == 0 {
		return nil
	}
	count := Send[uint](array, Sel("count"))
	if count == 0 {
		return nil
	}
	sel := Sel("objectAtIndex:")
	result := make([]ID, count)
	if objcMsgSendAddr != 0 {
		for i := uint(0); i < count; i++ {
			result[i] = ID(appleffi.Call3(objcMsgSendAddr, uintptr(array), uintptr(sel), uintptr(i)))
		}
		return result
	}
	for i := uint(0); i < count; i++ {
		result[i] = pobjc.Send[ID](array, sel, i)
	}
	return result
}

// ConvertSlice maps []ID to []T using a converter function.
func ConvertSlice[T any](ids []ID, convert func(ID) T) []T {
	if len(ids) == 0 {
		return nil
	}
	result := make([]T, len(ids))
	for i, id := range ids {
		result[i] = convert(id)
	}
	return result
}

// ConvertSliceToStrings maps []ID to []string via IDToString.
func ConvertSliceToStrings(ids []ID) []string {
	return ConvertSlice(ids, IDToString)
}

// Send calls objc_msgSend with the given arguments.
//
// When T is a scalar, pointer, float, or empty struct and all arguments are
// scalar, pointer, float, nil, or IDGetter values (up to appleffi.MaxArgs-2
// arguments and at most 8 floating-point arguments), Send dispatches directly
// through internal/appleffi using a stack argument array without purego's
// reflection overhead. Narrow stack arguments past the eighth integer register
// on darwin/arm64 are packed via appleffi.CallWidths / CallFloatWidths.
//
// Otherwise Send falls back to purego/objc with full argument processing:
// CArrayArg conversion, count-paired slices, Go string conversion, multi-word
// struct arguments/returns, and NSArray→[]ID slice interception.
//
// Send keeps values in args alive until the Objective-C call returns, and
// pins non-nil Go pointers across the foreign call. That reaches through
// unsafe.Pointer arguments: an unsafe.Pointer is a reference the garbage
// collector can see, so keeping one alive also keeps alive the storage it
// points into, including when it points into the interior of a larger object.
// A caller passing unsafe.Pointer(unsafe.SliceData(b)) — which is what
// BytesPointer returns — therefore does not need its own runtime.KeepAlive(b);
// the backing array survives the call.
// TestSendKeepsSliceAliveThroughDerivedPointer holds this property down, and
// fails if the KeepAlive below is removed.
//
// What Send cannot protect is storage behind a uintptr. A uintptr is a plain
// integer that the collector does not trace, so a caller must never convert a
// pointer to uintptr before handing it to Send; pass the unsafe.Pointer.
func Send[T any](id ID, sel SEL, args ...any) T {
	// Fast path: dispatch directly through appleffi without purego reflection.
	if objcMsgSendAddr != 0 && len(args) <= appleffi.MaxArgs-2 {
		var zero T
		tType := reflect.TypeOf(&zero).Elem()
		if retKind, tKind := classifyFastReturn(tType); retKind != fastRetNone {
			var uargs [appleffi.MaxArgs]uintptr
			var pinner runtime.Pinner
			if floatMask, widths, intCount, pinned, ok := fillFastArgs(id, sel, args, &uargs, &pinner); ok {
				if pinned {
					defer pinner.Unpin()
				}
				r1, rf1 := fastSend(2+len(args), &uargs, floatMask, widths, intCount, retKind == fastRetFloat32 || retKind == fastRetFloat64)
				// Keep args alive through the msgSend call so GC does not
				// collect backing storage behind unsafe.Pointer arguments
				// (e.g. []byte → unsafe.SliceData, string → unsafe.StringData).
				runtime.KeepAlive(args)
				switch retKind {
				case fastRetVoid:
					return zero
				case fastRetFloat32:
					v := math.Float32frombits(uint32(rf1))
					return *(*T)(unsafe.Pointer(&v))
				case fastRetFloat64:
					v := math.Float64frombits(uint64(rf1))
					return *(*T)(unsafe.Pointer(&v))
				default:
					return decodeFastInt[T](tKind, r1)
				}
			}
		}
	}

	// Slow path: full argument processing.
	selector := selName(sel)
	cArrayArgs := cArrayArgIndexes(selector, len(args))
	keepAlive := make([]any, 0, len(args))

	// Process args to extract IDs from object wrappers and handle nil
	for i, arg := range args {
		if arg == nil {
			// Convert nil to objc nil (ID 0)
			args[i] = ID(0)
		} else if carray, ok := arg.(CArrayArg); ok {
			if converted, holder, ok := toCArrayArg(carray.value); ok {
				args[i] = converted
				if holder != nil {
					keepAlive = append(keepAlive, holder)
				}
			} else {
				panic(fmt.Sprintf("objc.CArray: unsupported argument type %T", carray.value))
			}
		} else if _, ok := cArrayArgs[i]; ok {
			// Compatibility fallback for generated methods that still pass
			// count-paired slices directly without objc.CArray(...).
			if converted, holder, ok := toCArrayArg(arg); ok {
				args[i] = converted
				if holder != nil {
					keepAlive = append(keepAlive, holder)
				}
			}
		} else if getter, ok := arg.(IDGetter); ok {
			args[i] = getter.GetID()
		}
	}
	var zero T
	if reflect.TypeOf(&zero).Elem().Kind() == reflect.Slice {
		arrayID := pobjc.Send[ID](id, sel, args...)
		runtime.KeepAlive(keepAlive)
		var result any = NSArrayToSlice(arrayID)
		return result.(T)
	}
	ret := pobjc.Send[T](id, sel, args...)
	runtime.KeepAlive(keepAlive)
	return ret
}

type fastRetKind uint8

const (
	fastRetNone fastRetKind = iota
	fastRetVoid
	fastRetInt
	fastRetFloat32
	fastRetFloat64
)

func classifyFastReturn(t reflect.Type) (fastRetKind, reflect.Kind) {
	k := t.Kind()
	switch k {
	case reflect.Struct:
		if t.Size() == 0 {
			return fastRetVoid, k
		}
	case reflect.Uintptr, reflect.UnsafePointer, reflect.Pointer,
		reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return fastRetInt, k
	case reflect.Float32:
		return fastRetFloat32, k
	case reflect.Float64:
		return fastRetFloat64, k
	}
	return fastRetNone, k
}

func decodeFastInt[T any](k reflect.Kind, rv uintptr) T {
	switch k {
	case reflect.Bool:
		v := byte(rv) != 0
		return *(*T)(unsafe.Pointer(&v))
	case reflect.Int8:
		v := int8(rv)
		return *(*T)(unsafe.Pointer(&v))
	case reflect.Int16:
		v := int16(rv)
		return *(*T)(unsafe.Pointer(&v))
	case reflect.Int32:
		v := int32(rv)
		return *(*T)(unsafe.Pointer(&v))
	case reflect.Uint8:
		v := uint8(rv)
		return *(*T)(unsafe.Pointer(&v))
	case reflect.Uint16:
		v := uint16(rv)
		return *(*T)(unsafe.Pointer(&v))
	case reflect.Uint32:
		v := uint32(rv)
		return *(*T)(unsafe.Pointer(&v))
	default:
		// uintptr, int, int64, uint, uint64, unsafe.Pointer, *U (all 8 bytes on 64-bit).
		// Reinterpreting the raw word avoids interface boxing panics for named types
		// (SEL, Class, uintptr, enums) and keeps go vet unsafeptr clean for pointers.
		return *(*T)(unsafe.Pointer(&rv))
	}
}

// fillFastArgs packs (id, sel, args...) into uargs without heap allocation.
// If any argument requires the slow path, any pointers pinned so far are unpinned
// before returning ok=false.
func fillFastArgs(id ID, sel SEL, args []any, uargs *[appleffi.MaxArgs]uintptr, pinner *runtime.Pinner) (floatMask uint32, widths uint64, intCount int, pinned bool, ok bool) {
	uargs[0] = uintptr(id)
	uargs[1] = uintptr(sel)
	intCount = 2
	floatCount := 0
	for i, arg := range args {
		pos := uint(i + 2)
		switch v := arg.(type) {
		case nil:
			intCount++
		case ID:
			uargs[pos] = uintptr(v)
			intCount++
		case SEL:
			uargs[pos] = uintptr(v)
			intCount++
		case Class:
			uargs[pos] = uintptr(v)
			intCount++
		case uintptr:
			uargs[pos] = v
			intCount++
		case bool:
			if v {
				uargs[pos] = 1
			}
			widths |= appleffi.Width1 << (2 * pos)
			intCount++
		case int:
			uargs[pos] = uintptr(v)
			intCount++
		case int8:
			uargs[pos] = uintptr(v)
			widths |= appleffi.Width1 << (2 * pos)
			intCount++
		case int16:
			uargs[pos] = uintptr(v)
			widths |= appleffi.Width2 << (2 * pos)
			intCount++
		case int32:
			uargs[pos] = uintptr(v)
			widths |= appleffi.Width4 << (2 * pos)
			intCount++
		case int64:
			uargs[pos] = uintptr(v)
			intCount++
		case uint:
			uargs[pos] = uintptr(v)
			intCount++
		case uint8:
			uargs[pos] = uintptr(v)
			widths |= appleffi.Width1 << (2 * pos)
			intCount++
		case uint16:
			uargs[pos] = uintptr(v)
			widths |= appleffi.Width2 << (2 * pos)
			intCount++
		case uint32:
			uargs[pos] = uintptr(v)
			widths |= appleffi.Width4 << (2 * pos)
			intCount++
		case uint64:
			uargs[pos] = uintptr(v)
			intCount++
		case float32:
			if floatCount >= 8 {
				if pinned {
					pinner.Unpin()
				}
				return 0, 0, 0, false, false
			}
			uargs[pos] = uintptr(math.Float32bits(v))
			floatMask |= 1 << pos
			floatCount++
		case float64:
			if floatCount >= 8 {
				if pinned {
					pinner.Unpin()
				}
				return 0, 0, 0, false, false
			}
			uargs[pos] = uintptr(math.Float64bits(v))
			floatMask |= 1 << pos
			floatCount++
		case unsafe.Pointer:
			if v != nil {
				pinner.Pin(v)
				pinned = true
			}
			uargs[pos] = uintptr(v)
			intCount++
		case IDGetter:
			uargs[pos] = uintptr(v.GetID())
			intCount++
		default:
			rv := reflect.ValueOf(arg)
			switch rv.Kind() {
			case reflect.Bool:
				if rv.Bool() {
					uargs[pos] = 1
				}
				widths |= appleffi.Width1 << (2 * pos)
				intCount++
			case reflect.Int8:
				uargs[pos] = uintptr(rv.Int())
				widths |= appleffi.Width1 << (2 * pos)
				intCount++
			case reflect.Int16:
				uargs[pos] = uintptr(rv.Int())
				widths |= appleffi.Width2 << (2 * pos)
				intCount++
			case reflect.Int32:
				uargs[pos] = uintptr(rv.Int())
				widths |= appleffi.Width4 << (2 * pos)
				intCount++
			case reflect.Int, reflect.Int64:
				uargs[pos] = uintptr(rv.Int())
				intCount++
			case reflect.Uint8:
				uargs[pos] = uintptr(rv.Uint())
				widths |= appleffi.Width1 << (2 * pos)
				intCount++
			case reflect.Uint16:
				uargs[pos] = uintptr(rv.Uint())
				widths |= appleffi.Width2 << (2 * pos)
				intCount++
			case reflect.Uint32:
				uargs[pos] = uintptr(rv.Uint())
				widths |= appleffi.Width4 << (2 * pos)
				intCount++
			case reflect.Uint, reflect.Uint64, reflect.Uintptr:
				uargs[pos] = uintptr(rv.Uint())
				intCount++
			case reflect.Float32:
				if floatCount >= 8 {
					if pinned {
						pinner.Unpin()
					}
					return 0, 0, 0, false, false
				}
				uargs[pos] = uintptr(math.Float32bits(float32(rv.Float())))
				floatMask |= 1 << pos
				floatCount++
			case reflect.Float64:
				if floatCount >= 8 {
					if pinned {
						pinner.Unpin()
					}
					return 0, 0, 0, false, false
				}
				uargs[pos] = uintptr(math.Float64bits(rv.Float()))
				floatMask |= 1 << pos
				floatCount++
			case reflect.Pointer, reflect.UnsafePointer:
				if !rv.IsNil() {
					p := rv.UnsafePointer()
					pinner.Pin(p)
					pinned = true
					uargs[pos] = uintptr(p)
				}
				intCount++
			default:
				if pinned {
					pinner.Unpin()
				}
				return 0, 0, 0, false, false
			}
		}
	}
	return floatMask, widths, intCount, pinned, true
}

// fastSend dispatches objc_msgSend through internal/appleffi.
func fastSend(n int, uargs *[appleffi.MaxArgs]uintptr, floatMask uint32, widths uint64, intCount int, isFloatRet bool) (r1, rf1 uintptr) {
	if isFloatRet {
		if intCount > 8 && widths != 0 {
			return appleffi.CallFloatWidths(objcMsgSendAddr, n, uargs, floatMask, widths)
		}
		return appleffi.CallFloat(objcMsgSendAddr, n, uargs, floatMask)
	}
	if intCount > 8 && widths != 0 {
		r1, _, _ = appleffi.CallWidths(objcMsgSendAddr, n, uargs, floatMask, widths)
		return r1, 0
	}
	r1, _, _ = appleffi.Call(objcMsgSendAddr, n, uargs, floatMask)
	return r1, 0
}

// objcMsgSendAddr holds the resolved address of objc_msgSend when the fast path
// is armed by fastsend_enabled.gen.go (default darwin builds). It stays zero
// under -tags objc_slowpath so Send falls back to purego/objc.
var objcMsgSendAddr uintptr

func initFastSend() {
	libobjcHandle, err := purego.Dlopen("/usr/lib/libobjc.A.dylib", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	if err != nil {
		return // non-darwin or libobjc unavailable
	}
	addr, err := purego.Dlsym(libobjcHandle, "objc_msgSend")
	if err != nil {
		return
	}
	objcMsgSendAddr = addr
}

func cArrayArgIndexes(selector string, argc int) map[int]struct{} {
	if selector == "" || !strings.Contains(selector, "count:") || argc < 2 {
		return nil
	}
	parts := strings.Split(strings.TrimSuffix(selector, ":"), ":")
	out := map[int]struct{}{}
	for i, part := range parts {
		if part != "count" || i == 0 || i > argc {
			continue
		}
		out[i-1] = struct{}{}
	}
	return out
}

func toCArrayArg(arg any) (converted any, holder any, ok bool) {
	switch v := arg.(type) {
	case unsafe.Pointer:
		return v, nil, true
	case []ID:
		if len(v) == 0 {
			return unsafe.Pointer(nil), nil, true
		}
		return unsafe.Pointer(unsafe.SliceData(v)), v, true
	case []Class:
		if len(v) == 0 {
			return unsafe.Pointer(nil), nil, true
		}
		return unsafe.Pointer(unsafe.SliceData(v)), v, true
	case []string:
		if len(v) == 0 {
			return unsafe.Pointer(nil), nil, true
		}
		ids := make([]ID, len(v))
		for i := range v {
			ids[i] = String(v[i])
		}
		return unsafe.Pointer(unsafe.SliceData(ids)), ids, true
	}

	rv := reflect.ValueOf(arg)
	if !rv.IsValid() {
		return nil, nil, false
	}
	if rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return unsafe.Pointer(nil), nil, true
		}
		return unsafe.Pointer(rv.Pointer()), arg, true
	}
	if rv.Kind() != reflect.Slice {
		return nil, nil, false
	}
	if rv.Len() == 0 {
		return unsafe.Pointer(nil), nil, true
	}

	ids := make([]ID, rv.Len())
	allIDGetters := true
	for i := range ids {
		elem := rv.Index(i).Interface()
		if elem == nil {
			ids[i] = 0
			continue
		}
		getter, ok := elem.(IDGetter)
		if !ok {
			allIDGetters = false
			break
		}
		ids[i] = getter.GetID()
	}
	if allIDGetters {
		return unsafe.Pointer(unsafe.SliceData(ids)), ids, true
	}

	ptr := unsafe.Pointer(rv.Pointer())
	if ptr == nil {
		return nil, nil, false
	}
	return ptr, arg, true
}

// GetClass returns the class with the exact given name.
func GetClass(name string) Class {
	return pobjc.GetClass(name)
}

// GetProtocol returns the protocol with the given name, or nil if not found.
func GetProtocol(name string) *Protocol {
	return pobjc.GetProtocol(name)
}

// RegisterName registers a selector with the Objective-C runtime.
// This is the same as Sel but without caching - use Sel for repeated calls.
func RegisterName(name string) SEL {
	return pobjc.RegisterName(name)
}

// RegisterClass registers a new Objective-C class with the runtime.
// The class inherits from superClass and implements the given protocols.
// ivars defines instance variables, methods defines the class methods.
func RegisterClass(name string, superClass Class, protocols []*Protocol, ivars []FieldDef, methods []MethodDef) (Class, error) {
	return pobjc.RegisterClass(name, superClass, protocols, ivars, methods)
}

// SendSuper sends sel to the superclass of id's class.
//
// SendSuper derives the starting class from id's dynamic class, so it is only
// correct for methods on leaf classes. A method inherited by a further
// subclass would recurse into itself.
func SendSuper[T any](id ID, sel SEL, args ...any) T {
	return pobjc.SendSuper[T](id, sel, args...)
}

var (
	nsStringClass     Class
	selStringWithUTF8 SEL
	initOnce          sync.Once
)

func initStringHelpers() {
	nsStringClass = GetClass("NSString")
	selStringWithUTF8 = Sel("stringWithUTF8String:")
}

// String converts a Go string to an autoreleased NSString object.
//
// Callers on a thread without a run loop should enclose work that creates
// strings in AutoreleasePool. Otherwise autoreleased strings can accumulate
// for the lifetime of the thread.
func String(s string) ID {
	initOnce.Do(initStringHelpers)
	return Send[ID](ID(nsStringClass), selStringWithUTF8, s)
}

// IDToString converts an NSString ID to a Go string.
func IDToString(id ID) string {
	if id == 0 {
		return ""
	}
	// Call UTF8String
	cstr := Send[*byte](id, Sel("UTF8String"))
	return GoString(cstr)
}

// IDToStringPtr converts a nullable NSString ID to a heap-backed *string.
func IDToStringPtr(id ID) *string {
	if id == 0 {
		return nil
	}
	s := IDToString(id)
	return &s
}

// ErrUnrecognizedSelector is the sentinel error for an unavailable selector.
var ErrUnrecognizedSelector = errors.New("unrecognized selector")

// UnrecognizedSelectorError records a selector an object does not respond to.
type UnrecognizedSelectorError struct {
	Selector string
}

func (e *UnrecognizedSelectorError) Error() string {
	if e.Selector != "" {
		return ErrUnrecognizedSelector.Error() + ": " + e.Selector
	}
	return ErrUnrecognizedSelector.Error()
}

func (e *UnrecognizedSelectorError) Unwrap() error {
	return ErrUnrecognizedSelector
}

// RespondsToSelector checks if an object responds to the given selector.
// This is the safe way to check before calling a method.
func RespondsToSelector(id ID, sel SEL) bool {
	if id == 0 {
		return false
	}
	return Send[bool](id, Sel("respondsToSelector:"), sel)
}

// SendIfResponds calls a selector if the receiver responds to it and returns
// the zero value if it does not.
//
// It exists for bindings to private frameworks, where a selector may simply be
// absent: Apple ships no compatibility guarantee for them, and a selector that
// exists on one macOS build can be gone on the next. Sending to a receiver that
// does not respond raises NSInvalidArgumentException, which for a Go process is
// not an exception but an abort -- there is no recover, and the process dies
// inside the Objective-C runtime with a stack that does not name the caller.
//
// Returning the zero value is deliberately quiet, and that is a real tradeoff:
// a caller cannot tell "the selector is missing" from "the call returned zero".
// Use [SafeSend] where the caller can act on the difference. This variant is
// for generated bindings, whose signatures are fixed by the Objective-C method
// and have nowhere to put an error, and where the alternative is not a better
// error but a dead process.
//
// The receiver may be an instance or a class: NSObject implements
// respondsToSelector: on both, so a class object correctly reports its class
// methods.
func SendIfResponds[T any](id ID, sel SEL, args ...any) T {
	var zero T
	if !RespondsToSelector(id, sel) {
		return zero
	}
	return Send[T](id, sel, args...)
}

// SafeSend calls a selector only if the object responds to it.
// Returns the zero value and an error matching ErrUnrecognizedSelector if the
// selector is not recognized.
// This prevents NSInvalidArgumentException crashes from unrecognized selectors.
func SafeSend[T any](id ID, sel SEL, args ...any) (T, error) {
	var zero T
	if !RespondsToSelector(id, sel) {
		return zero, &UnrecognizedSelectorError{Selector: selName(sel)}
	}
	return Send[T](id, sel, args...), nil
}

// MustSend calls a selector and panics with a clear error if the object doesn't respond.
// Use this when you expect the selector to always exist but want a clearer panic message
// than the NSInvalidArgumentException.
func MustSend[T any](id ID, sel SEL, args ...any) T {
	if !RespondsToSelector(id, sel) {
		panic(&UnrecognizedSelectorError{Selector: selName(sel)})
	}
	return Send[T](id, sel, args...)
}

// selName returns the cached name of sel for error messages.
// Selectors not previously passed to Sel have no cached name.
func selName(sel SEL) string {
	// Iterate through cache to find the name
	var name string
	selCache.Range(func(key, value any) bool {
		if value.(SEL) == sel {
			name = key.(string)
			return false
		}
		return true
	})
	return name
}

var (
	libObjCOnce                 sync.Once
	class_addMethod             func(Class, SEL, uintptr, string) bool
	objcRegisterClassPairAddr   uintptr
	objcAutoreleasePoolPushAddr uintptr
	objcAutoreleasePoolPopAddr  uintptr
	libobjc                     uintptr
)

func ensureLibObjC() {
	libObjCOnce.Do(func() {
		var err error
		libobjc, err = purego.Dlopen("libobjc.A.dylib", purego.RTLD_GLOBAL)
		if err != nil {
			panic(err)
		}
		purego.RegisterLibFunc(&class_addMethod, libobjc, "class_addMethod")
		objcRegisterClassPairAddr, err = purego.Dlsym(libobjc, "objc_registerClassPair")
		if err != nil {
			panic(err)
		}
		objcAutoreleasePoolPushAddr, err = purego.Dlsym(libobjc, "objc_autoreleasePoolPush")
		if err != nil {
			panic(err)
		}
		objcAutoreleasePoolPopAddr, err = purego.Dlsym(libobjc, "objc_autoreleasePoolPop")
		if err != nil {
			panic(err)
		}
	})
}

func objc_autoreleasePoolPush() uintptr {
	return appleffi.Call0(objcAutoreleasePoolPushAddr)
}

func objc_autoreleasePoolPop(pool uintptr) {
	appleffi.Call1(objcAutoreleasePoolPopAddr, pool)
}

// MethodTypeEncoding returns the Objective-C type encoding for a Go method
// implementation. The function must not be variadic and may return at most
// one value.
func MethodTypeEncoding(fn any) (string, error) {
	typ := reflect.TypeOf(fn)
	if typ == nil || typ.Kind() != reflect.Func || reflect.ValueOf(fn).IsNil() {
		return "", errors.New("method implementation is not a function")
	}
	if typ.IsVariadic() {
		return "", errors.New("method implementation is variadic")
	}
	if typ.NumIn() < 2 || typ.In(0) != reflect.TypeFor[ID]() || typ.In(1) != reflect.TypeFor[SEL]() {
		return "", errors.New("method implementation must start with objc.ID and objc.SEL")
	}
	if typ.NumOut() > 1 {
		return "", errors.New("method implementation has more than one result")
	}
	var encoding strings.Builder
	if typ.NumOut() == 0 {
		encoding.WriteByte('v')
	} else {
		value, err := objcTypeEncoding(typ.Out(0), false)
		if err != nil {
			return "", err
		}
		encoding.WriteString(value)
	}
	for i := range typ.NumIn() {
		value, err := objcTypeEncoding(typ.In(i), false)
		if err != nil {
			return "", err
		}
		encoding.WriteString(value)
	}
	return encoding.String(), nil
}

func objcTypeEncoding(typ reflect.Type, insidePointer bool) (string, error) {
	switch typ {
	case reflect.TypeFor[Class]():
		return "#", nil
	case reflect.TypeFor[ID]():
		return "@", nil
	case reflect.TypeFor[Block]():
		return "@?", nil
	case reflect.TypeFor[SEL]():
		return ":", nil
	}
	switch typ.Kind() {
	case reflect.Bool:
		return "B", nil
	case reflect.Int, reflect.Int64:
		return "q", nil
	case reflect.Int8:
		return "c", nil
	case reflect.Int16:
		return "s", nil
	case reflect.Int32:
		return "i", nil
	case reflect.Uint, reflect.Uint64, reflect.Uintptr:
		return "Q", nil
	case reflect.Uint8:
		return "C", nil
	case reflect.Uint16:
		return "S", nil
	case reflect.Uint32:
		return "I", nil
	case reflect.Float32:
		return "f", nil
	case reflect.Float64:
		return "d", nil
	case reflect.UnsafePointer:
		return "^v", nil
	case reflect.String:
		return "*", nil
	case reflect.Pointer:
		value, err := objcTypeEncoding(typ.Elem(), true)
		return "^" + value, err
	case reflect.Struct:
		if insidePointer {
			return "{" + typ.Name() + "}", nil
		}
		var encoding strings.Builder
		encoding.WriteString("{" + typ.Name() + "=")
		for i := range typ.NumField() {
			value, err := objcTypeEncoding(typ.Field(i).Type, false)
			if err != nil {
				return "", err
			}
			encoding.WriteString(value)
		}
		encoding.WriteByte('}')
		return encoding.String(), nil
	default:
		return "", fmt.Errorf("unsupported method type %v", typ)
	}
}

// AutoreleasePool executes fn within an Objective-C autorelease pool.
// Any autoreleased objects created during fn are released when fn returns.
//
// AutoreleasePool pins the calling goroutine to its OS thread (via
// runtime.LockOSThread) for the duration of fn because Objective-C
// autorelease pools are thread-affine and must be popped on the thread
// that pushed them.
func AutoreleasePool(fn func()) {
	ensureLibObjC()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := objc_autoreleasePoolPush()
	defer objc_autoreleasePoolPop(pool)
	fn()
}

// RegisterClassPair registers a class pair with the runtime.
func RegisterClassPair(cls Class) {
	ensureLibObjC()
	appleffi.Call1(objcRegisterClassPairAddr, uintptr(cls))
}

func objc_registerClassPair(cls Class) {
	RegisterClassPair(cls)
}

// NewIMP returns an Objective-C method implementation for fn.
//
// fn must take (ID, SEL) as its first two arguments, because that is how the
// runtime calls every method: the receiver and the selector arrive in the
// first two registers whether or not the Go function declares them. A function
// missing that prefix reads the receiver as its first declared argument and
// every later argument shifts, which corrupts the call silently rather than
// failing. NewIMP panics instead.
//
// The returned implementation is never deallocated.
func NewIMP(fn any) IMP {
	return pobjc.NewIMP(fn)
}

// AddMethod adds a new method to a class.
// impl is an Objective-C method implementation, such as the result of NewIMP.
func AddMethod(cls Class, sel SEL, impl IMP, types string) bool {
	ensureLibObjC()
	return class_addMethod(cls, sel, uintptr(impl), types)
}

// ObjCError is an Objective-C error returned through an NSError** parameter.
// ID is the underlying NSError object.
type ObjCError struct {
	ID ID
}

// Error returns the localized error description with its domain and code.
func (e ObjCError) Error() string {
	if e.ID == 0 {
		return "Objective-C error"
	}
	description := IDToString(Send[ID](e.ID, Sel("localizedDescription")))
	domain := IDToString(Send[ID](e.ID, Sel("domain")))
	code := Send[int](e.ID, Sel("code"))
	if domain == "" {
		if description != "" {
			return description
		}
		return "Objective-C error"
	}
	if description == "" {
		return fmt.Sprintf("%s error %d", domain, code)
	}
	return fmt.Sprintf("%s (%s error %d)", description, domain, code)
}

// SendWithError calls a selector that uses the NSError** pattern.
// It assumes the method accepts an NSError** as its last argument.
// It automatically appends the error pointer to the arguments.
func SendWithError[T any](id ID, sel SEL, args ...any) (T, error) {
	var err ID
	args = append(args, &err)
	ret := Send[T](id, sel, args...)
	if err != 0 {
		return ret, ObjCError{ID: err}
	}
	return ret, nil
}

// CallWithError calls a void-returning selector and handles the NSError** pattern.
func CallWithError(id ID, sel SEL, args ...any) error {
	_, err := SendWithError[ID](id, sel, args...)
	return err
}
