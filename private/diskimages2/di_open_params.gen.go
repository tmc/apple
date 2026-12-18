// Code generated from Apple documentation for diskimages2. DO NOT EDIT.

package diskimages2

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DIOpenParams] class.
var (
	_DIOpenParamsClass     DIOpenParamsClass
	_DIOpenParamsClassOnce sync.Once
)

func getDIOpenParamsClass() DIOpenParamsClass {
	_DIOpenParamsClassOnce.Do(func() {
		_DIOpenParamsClass = DIOpenParamsClass{class: objc.GetClass("DIOpenParams")}
	})
	return _DIOpenParamsClass
}

// GetDIOpenParamsClass returns the class object for DIOpenParams.
func GetDIOpenParamsClass() DIOpenParamsClass {
	return getDIOpenParamsClass()
}

type DIOpenParamsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DIOpenParamsClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DIOpenParamsClass) Alloc() DIOpenParams {
	rv := objc.SendIfResponds[DIOpenParams](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DIOpenParams.UIOOpenMode]
//   - [DIOpenParams.OpenWithError]
//   - [DIOpenParams.InitWithURLOpenModeError]
type DIOpenParams struct {
	DIBaseParams
}

// DIOpenParamsFromID constructs a [DIOpenParams] from an objc.ID.
func DIOpenParamsFromID(id objc.ID) DIOpenParams {
	return DIOpenParams{DIBaseParams: DIBaseParamsFromID(id)}
}

// Ensure DIOpenParams implements IDIOpenParams.
var _ IDIOpenParams = DIOpenParams{}

// An interface definition for the [DIOpenParams] class.
//
// # Methods
//
//   - [IDIOpenParams.UIOOpenMode]
//   - [IDIOpenParams.OpenWithError]
//   - [IDIOpenParams.InitWithURLOpenModeError]
type IDIOpenParams interface {
	IDIBaseParams

	// Topic: Methods

	UIOOpenMode() int32
	OpenWithError() (objectivec.IObject, error)
	InitWithURLOpenModeError(url foundation.NSURL, mode int64) (DIOpenParams, error)
}

// Init initializes the instance.
func (d DIOpenParams) Init() DIOpenParams {
	rv := objc.SendIfResponds[DIOpenParams](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DIOpenParams) Autorelease() DIOpenParams {
	rv := objc.SendIfResponds[DIOpenParams](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDIOpenParams creates a new DIOpenParams instance.
func NewDIOpenParams() DIOpenParams {
	class := getDIOpenParamsClass()
	rv := objc.SendIfResponds[DIOpenParams](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDIOpenParamsWithCoder(coder objectivec.IObject) DIOpenParams {
	instance := getDIOpenParamsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DIOpenParams{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DIOpenParamsFromID(rv)
}

func NewDIOpenParamsWithURLError(url foundation.NSURL) (DIOpenParams, error) {
	var errorPtr objc.ID
	instance := getDIOpenParamsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithURL:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DIOpenParams{}, &objc.UnrecognizedSelectorError{Selector: "initWithURL:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DIOpenParams{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DIOpenParams{}, objc.ErrInitFailed
	}
	return DIOpenParamsFromID(rv), nil
}

func NewDIOpenParamsWithURLOpenModeError(url foundation.NSURL, mode int64) (DIOpenParams, error) {
	var errorPtr objc.ID
	instance := getDIOpenParamsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithURL:openMode:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DIOpenParams{}, &objc.UnrecognizedSelectorError{Selector: "initWithURL:openMode:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithURL:openMode:error:"), url, mode, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DIOpenParams{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DIOpenParams{}, objc.ErrInitFailed
	}
	return DIOpenParamsFromID(rv), nil
}

func (d DIOpenParams) OpenWithError() (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("openWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (d DIOpenParams) InitWithURLOpenModeError(url foundation.NSURL, mode int64) (DIOpenParams, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("initWithURL:openMode:error:"), url, mode, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DIOpenParams{}, foundation.NSErrorFrom(errorPtr)
	}
	return DIOpenParamsFromID(rv), nil

}

func (d DIOpenParams) UIOOpenMode() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("UIOOpenMode"))
	return rv
}
