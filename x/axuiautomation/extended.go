//go:build darwin

package axuiautomation

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
)

// Text marker and info-callback types for WebArea and observer APIs.
type (
	AXTextMarkerRef            = uintptr
	AXTextMarkerRangeRef       = uintptr
	AXObserverCallbackWithInfo = uintptr
)

var (
	axExtOnce sync.Once

	axTextMarkerCreate                         func(allocator uintptr, bytes unsafe.Pointer, length int) AXTextMarkerRef
	axTextMarkerGetLength                      func(marker AXTextMarkerRef) int
	axTextMarkerGetBytePtr                     func(marker AXTextMarkerRef) unsafe.Pointer
	axTextMarkerRangeCreate                    func(allocator uintptr, startMarker, endMarker AXTextMarkerRef) AXTextMarkerRangeRef
	axTextMarkerRangeCopyStartMarker           func(textMarkerRange AXTextMarkerRangeRef) AXTextMarkerRef
	axTextMarkerRangeCopyEndMarker             func(textMarkerRange AXTextMarkerRangeRef) AXTextMarkerRef
	axUIElementCopyParameterizedAttributeValue func(element AXUIElementRef, parameterizedAttribute uintptr, parameter uintptr, result *uintptr) AXError
	axUIElementCopyAttributeNames              func(element AXUIElementRef, names *uintptr) AXError
	axObserverCreateWithInfoCallback           func(application int32, callback AXObserverCallbackWithInfo, outObserver *AXObserverRef) AXError
	axObserverRemoveNotification               func(observer AXObserverRef, element AXUIElementRef, notification uintptr) AXError
	axValueGetType                             func(value AXValueRef) AXValueType
	axUIElementCreateWithRemoteToken           func(dataRef uintptr) AXUIElementRef
)

func initAXExt() {
	axExtOnce.Do(func() {
		lib, err := purego.Dlopen("/System/Library/Frameworks/ApplicationServices.framework/ApplicationServices", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		bind := func(fn any, name string) {
			if addr, err := purego.Dlsym(lib, name); err == nil && addr != 0 {
				purego.RegisterFunc(fn, addr)
			}
		}
		bind(&axTextMarkerCreate, "AXTextMarkerCreate")
		bind(&axTextMarkerGetLength, "AXTextMarkerGetLength")
		bind(&axTextMarkerGetBytePtr, "AXTextMarkerGetBytePtr")
		bind(&axTextMarkerRangeCreate, "AXTextMarkerRangeCreate")
		bind(&axTextMarkerRangeCopyStartMarker, "AXTextMarkerRangeCopyStartMarker")
		bind(&axTextMarkerRangeCopyEndMarker, "AXTextMarkerRangeCopyEndMarker")
		bind(&axUIElementCopyParameterizedAttributeValue, "AXUIElementCopyParameterizedAttributeValue")
		bind(&axUIElementCopyAttributeNames, "AXUIElementCopyAttributeNames")
		bind(&axObserverCreateWithInfoCallback, "AXObserverCreateWithInfoCallback")
		bind(&axObserverRemoveNotification, "AXObserverRemoveNotification")
		bind(&axValueGetType, "AXValueGetType")
		bind(&axUIElementCreateWithRemoteToken, "_AXUIElementCreateWithRemoteToken")
	})
}

func AXTextMarkerCreate(allocator uintptr, bytes []byte) AXTextMarkerRef {
	initAXExt()
	if axTextMarkerCreate == nil || len(bytes) == 0 {
		return 0
	}
	return axTextMarkerCreate(allocator, unsafe.Pointer(&bytes[0]), len(bytes))
}

func AXTextMarkerGetLength(marker AXTextMarkerRef) int {
	initAXExt()
	if axTextMarkerGetLength == nil || marker == 0 {
		return 0
	}
	return axTextMarkerGetLength(marker)
}

func AXTextMarkerGetBytePtr(marker AXTextMarkerRef) unsafe.Pointer {
	initAXExt()
	if axTextMarkerGetBytePtr == nil || marker == 0 {
		return nil
	}
	return axTextMarkerGetBytePtr(marker)
}

func AXTextMarkerRangeCreate(allocator uintptr, startMarker, endMarker AXTextMarkerRef) AXTextMarkerRangeRef {
	initAXExt()
	if axTextMarkerRangeCreate == nil {
		return 0
	}
	return axTextMarkerRangeCreate(allocator, startMarker, endMarker)
}

func AXTextMarkerRangeCopyStartMarker(r AXTextMarkerRangeRef) AXTextMarkerRef {
	initAXExt()
	if axTextMarkerRangeCopyStartMarker == nil || r == 0 {
		return 0
	}
	return axTextMarkerRangeCopyStartMarker(r)
}

func AXTextMarkerRangeCopyEndMarker(r AXTextMarkerRangeRef) AXTextMarkerRef {
	initAXExt()
	if axTextMarkerRangeCopyEndMarker == nil || r == 0 {
		return 0
	}
	return axTextMarkerRangeCopyEndMarker(r)
}

func AXUIElementCopyParameterizedAttributeValue(element AXUIElementRef, parameterizedAttribute, parameter uintptr, result *uintptr) AXError {
	initAXExt()
	if axUIElementCopyParameterizedAttributeValue == nil {
		return -25200
	}
	return axUIElementCopyParameterizedAttributeValue(element, parameterizedAttribute, parameter, result)
}

func AXUIElementCopyAttributeNames(element AXUIElementRef, names *uintptr) AXError {
	initAXExt()
	if axUIElementCopyAttributeNames == nil {
		return -25200
	}
	return axUIElementCopyAttributeNames(element, names)
}

func AXObserverCreateWithInfoCallback(pid int32, callback AXObserverCallbackWithInfo, outObserver *AXObserverRef) AXError {
	initAXExt()
	if axObserverCreateWithInfoCallback == nil {
		return -25200
	}
	return axObserverCreateWithInfoCallback(pid, callback, outObserver)
}

func AXObserverRemoveNotification(observer AXObserverRef, element AXUIElementRef, notification uintptr) AXError {
	initAXExt()
	if axObserverRemoveNotification == nil {
		return -25200
	}
	return axObserverRemoveNotification(observer, element, notification)
}

func AXValueGetType(value AXValueRef) AXValueType {
	initAXExt()
	if axValueGetType == nil || value == 0 {
		return 0
	}
	return axValueGetType(value)
}

// AXUIElementCreateWithRemoteToken bridges a remote/XPC-hosted accessibility
// element from its CFData remote token via private _AXUIElementCreateWithRemoteToken.
func AXUIElementCreateWithRemoteToken(dataRef uintptr) AXUIElementRef {
	initAXExt()
	if axUIElementCreateWithRemoteToken == nil || dataRef == 0 {
		return 0
	}
	return axUIElementCreateWithRemoteToken(dataRef)
}

// AttributeNames returns all supported accessibility attribute names on e.
func (e *Element) AttributeNames() ([]string, error) {
	if e == nil || e.ref == 0 {
		return nil, errors.New("axuiautomation: nil element")
	}
	var namesRef uintptr
	if errCode := AXUIElementCopyAttributeNames(e.ref, &namesRef); int(errCode) != axErrorSuccess {
		return nil, axErrorToGo(errCode)
	}
	if namesRef == 0 {
		return nil, nil
	}
	defer cfRelease(namesRef)
	arr := corefoundation.CFArrayRef(namesRef)
	n := corefoundation.CFArrayGetCount(arr)
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		if s := cfStringToGo(uintptr(corefoundation.CFArrayGetValueAtIndex(arr, i))); s != "" {
			out = append(out, s)
		}
	}
	return out, nil
}

// CopyParameterizedAttribute queries a parameterized accessibility attribute
// (such as AXAttributedStringForTextMarkerRange) on e. Callers must release
// non-zero returned CFTypeRef values.
func (e *Element) CopyParameterizedAttribute(attr string, param uintptr) (uintptr, error) {
	if e == nil || e.ref == 0 {
		return 0, errors.New("axuiautomation: nil element")
	}
	var result uintptr
	if errCode := AXUIElementCopyParameterizedAttributeValue(e.ref, axAttr(attr), param, &result); int(errCode) != axErrorSuccess {
		return 0, axErrorToGo(errCode)
	}
	return result, nil
}

// SetAttribute sets a raw CFTypeRef attribute value on e.
func (e *Element) SetAttribute(attr string, value uintptr) error {
	if e == nil || e.ref == 0 {
		return errors.New("axuiautomation: nil element")
	}
	if errCode := AXUIElementSetAttributeValue(e.ref, axAttr(attr), value); int(errCode) != axErrorSuccess {
		return axErrorToGo(errCode)
	}
	return nil
}

// RemoveNotification unregisters a single notification from o without closing it.
func (o *Observer) RemoveNotification(elem *Element, notification string) error {
	if o == nil || o.ref == 0 || elem == nil || elem.ref == 0 {
		return errors.New("axuiautomation: nil observer or element")
	}
	if errCode := AXObserverRemoveNotification(o.ref, elem.ref, axAttr(notification)); int(errCode) != axErrorSuccess {
		return axErrorToGo(errCode)
	}
	return nil
}

// IsTrustedForTarget performs a live TCC query for accessibility permission,
// optionally scoped to targetBundleID (macOS 26+ per-target accessibility).
func IsTrustedForTarget(prompt bool, targetBundleID string) bool {
	if targetBundleID == "" {
		return IsTrustedFresh(prompt)
	}
	dict := objc.Send[objc.ID](objc.ID(objc.GetClass("NSMutableDictionary")), objc.Sel("dictionaryWithCapacity:"), 2)
	promptKey := objc.Send[objc.ID](objc.ID(objc.GetClass("NSString")), objc.Sel("stringWithUTF8String:"), "AXTrustedCheckOptionPrompt\x00")
	promptVal := objc.Send[objc.ID](objc.ID(objc.GetClass("NSNumber")), objc.Sel("numberWithBool:"), prompt)
	objc.Send[objc.ID](dict, objc.Sel("setObject:forKey:"), promptVal, promptKey)

	targetKey := objc.Send[objc.ID](objc.ID(objc.GetClass("NSString")), objc.Sel("stringWithUTF8String:"), "AXTrustedCheckOptionTargetBundleIdentifier\x00")
	targetVal := objc.Send[objc.ID](objc.ID(objc.GetClass("NSString")), objc.Sel("stringWithUTF8String:"), targetBundleID+"\x00")
	objc.Send[objc.ID](dict, objc.Sel("setObject:forKey:"), targetVal, targetKey)
	return AXIsProcessTrustedWithOptions(uintptr(dict))
}
