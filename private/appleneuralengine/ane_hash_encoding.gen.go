// Code generated from Apple documentation for appleneuralengine. DO NOT EDIT.

package appleneuralengine

import (
	"context"
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ANEHashEncoding] class.
var (
	_ANEHashEncodingClass     ANEHashEncodingClass
	_ANEHashEncodingClassOnce sync.Once
)

func getANEHashEncodingClass() ANEHashEncodingClass {
	_ANEHashEncodingClassOnce.Do(func() {
		_ANEHashEncodingClass = ANEHashEncodingClass{class: objc.GetClass("_ANEHashEncoding")}
	})
	return _ANEHashEncodingClass
}

// GetANEHashEncodingClass returns the class object for _ANEHashEncoding.
func GetANEHashEncodingClass() ANEHashEncodingClass {
	return getANEHashEncodingClass()
}

type ANEHashEncodingClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac ANEHashEncodingClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac ANEHashEncodingClass) Alloc() ANEHashEncoding {
	rv := objc.SendIfResponds[ANEHashEncoding](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

type ANEHashEncoding struct {
	objectivec.Object
}

// ANEHashEncodingFromID constructs a [ANEHashEncoding] from an objc.ID.
func ANEHashEncodingFromID(id objc.ID) ANEHashEncoding {
	return ANEHashEncoding{objectivec.Object{ID: id}}
}

// Ensure ANEHashEncoding implements IANEHashEncoding.
var _ IANEHashEncoding = ANEHashEncoding{}

// An interface definition for the [ANEHashEncoding] class.
type IANEHashEncoding interface {
	objectivec.IObject
}

// Init initializes the instance.
func (a ANEHashEncoding) Init() ANEHashEncoding {
	rv := objc.SendIfResponds[ANEHashEncoding](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a ANEHashEncoding) Autorelease() ANEHashEncoding {
	rv := objc.SendIfResponds[ANEHashEncoding](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewANEHashEncoding creates a new ANEHashEncoding instance.
func NewANEHashEncoding() ANEHashEncoding {
	class := getANEHashEncodingClass()
	rv := objc.SendIfResponds[ANEHashEncoding](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_ANEHashEncodingClass ANEHashEncodingClass) ConvertToHexStringLength(string_ string, length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_ANEHashEncodingClass.class), objc.Sel("convertToHexString:length:"), unsafe.Pointer(unsafe.StringData(string_+"\x00")), length)
	return objectivec.Object{ID: rv}
}
func (_ANEHashEncodingClass ANEHashEncodingClass) CopySHA256ForToBuffer(sHA256For objectivec.IObject, buffer string) {
	objc.SendIfResponds[struct{}](objc.ID(_ANEHashEncodingClass.class), objc.Sel("copySHA256For:toBuffer:"), sHA256For, unsafe.Pointer(unsafe.StringData(buffer+"\x00")))
}
func (_ANEHashEncodingClass ANEHashEncodingClass) HashForStringSeed(string_ objectivec.IObject, seed uint32) uint32 {
	rv := objc.SendIfResponds[uint32](objc.ID(_ANEHashEncodingClass.class), objc.Sel("hashForString:seed:"), string_, seed)
	return rv
}
func (_ANEHashEncodingClass ANEHashEncodingClass) HexStringForBytesLength(bytes string, length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_ANEHashEncodingClass.class), objc.Sel("hexStringForBytes:length:"), unsafe.Pointer(unsafe.StringData(bytes+"\x00")), length)
	return objectivec.Object{ID: rv}
}
func (_ANEHashEncodingClass ANEHashEncodingClass) HexStringForData(data objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_ANEHashEncodingClass.class), objc.Sel("hexStringForData:"), data)
	return objectivec.Object{ID: rv}
}
func (_ANEHashEncodingClass ANEHashEncodingClass) HexStringForDataArray(array objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_ANEHashEncodingClass.class), objc.Sel("hexStringForDataArray:"), array)
	return objectivec.Object{ID: rv}
}
func (_ANEHashEncodingClass ANEHashEncodingClass) HexStringForString(string_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_ANEHashEncodingClass.class), objc.Sel("hexStringForString:"), string_)
	return objectivec.Object{ID: rv}
}
func (_ANEHashEncodingClass ANEHashEncodingClass) _hexStringByFeeding(feeding VoidHandler) objectivec.IObject {
	_block0, _cleanup0 := NewVoidBlock(feeding)
	defer _cleanup0()
	rv := objc.SendIfResponds[objc.ID](objc.ID(_ANEHashEncodingClass.class), objc.Sel("_hexStringByFeeding:"), _block0)
	return objectivec.Object{ID: rv}
}

// HexStringByFeeding is an exported wrapper for the private method _hexStringByFeeding.
func (_ANEHashEncodingClass ANEHashEncodingClass) HexStringByFeeding(feeding VoidHandler) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_ANEHashEncodingClass.class), objc.Sel("_hexStringByFeeding:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_hexStringByFeeding:"}
		return nil, err
	}
	return _ANEHashEncodingClass._hexStringByFeeding(feeding), nil
}

// CanHexStringByFeeding reports whether the receiver responds to the private selector _hexStringByFeeding:.
func (_ANEHashEncodingClass ANEHashEncodingClass) CanHexStringByFeeding() bool {
	return objc.RespondsToSelector(objc.ID(_ANEHashEncodingClass.class), objc.Sel("_hexStringByFeeding:"))
}
func (_ANEHashEncodingClass ANEHashEncodingClass) HexStringForFileAtPath(path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_ANEHashEncodingClass.class), objc.Sel("hexStringForFileAtPath:"), path)
	return objectivec.Object{ID: rv}
}
func (_ANEHashEncodingClass ANEHashEncodingClass) VerifyBundleAtPathExpectedHashesError(path objectivec.IObject, hashes objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_ANEHashEncodingClass.class), objc.Sel("verifyBundleAtPath:expectedHashes:error:"), path, hashes, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("verifyBundleAtPath:expectedHashes:error: returned NO with nil NSError")
	}
	return rv, nil

}

// _hexStringByFeedingSync is a synchronous wrapper around [ANEHashEncoding._hexStringByFeeding].
// It blocks until the completion handler fires or the context is cancelled.
func (ac ANEHashEncodingClass) _hexStringByFeedingSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	ac._hexStringByFeeding(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
