// Code generated from Apple documentation for diskimages2. DO NOT EDIT.

package diskimages2

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DIVerifyParams] class.
var (
	_DIVerifyParamsClass     DIVerifyParamsClass
	_DIVerifyParamsClassOnce sync.Once
)

func getDIVerifyParamsClass() DIVerifyParamsClass {
	_DIVerifyParamsClassOnce.Do(func() {
		_DIVerifyParamsClass = DIVerifyParamsClass{class: objc.GetClass("DIVerifyParams")}
	})
	return _DIVerifyParamsClass
}

// GetDIVerifyParamsClass returns the class object for DIVerifyParams.
func GetDIVerifyParamsClass() DIVerifyParamsClass {
	return getDIVerifyParamsClass()
}

type DIVerifyParamsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DIVerifyParamsClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DIVerifyParamsClass) Alloc() DIVerifyParams {
	rv := objc.SendIfResponds[DIVerifyParams](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DIVerifyParams.ShouldValidateShadows]
//   - [DIVerifyParams.SetShouldValidateShadows]
//   - [DIVerifyParams.VerifyWithError]
//   - [DIVerifyParams.InitWithURLShadowURLsError]
type DIVerifyParams struct {
	DIBaseParams
}

// DIVerifyParamsFromID constructs a [DIVerifyParams] from an objc.ID.
func DIVerifyParamsFromID(id objc.ID) DIVerifyParams {
	return DIVerifyParams{DIBaseParams: DIBaseParamsFromID(id)}
}

// Ensure DIVerifyParams implements IDIVerifyParams.
var _ IDIVerifyParams = DIVerifyParams{}

// An interface definition for the [DIVerifyParams] class.
//
// # Methods
//
//   - [IDIVerifyParams.ShouldValidateShadows]
//   - [IDIVerifyParams.SetShouldValidateShadows]
//   - [IDIVerifyParams.VerifyWithError]
//   - [IDIVerifyParams.InitWithURLShadowURLsError]
type IDIVerifyParams interface {
	IDIBaseParams

	// Topic: Methods

	ShouldValidateShadows() bool
	SetShouldValidateShadows(value bool)
	VerifyWithError() (bool, error)
	InitWithURLShadowURLsError(url foundation.NSURL, uRLs objectivec.IObject) (DIVerifyParams, error)
}

// Init initializes the instance.
func (d DIVerifyParams) Init() DIVerifyParams {
	rv := objc.SendIfResponds[DIVerifyParams](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DIVerifyParams) Autorelease() DIVerifyParams {
	rv := objc.SendIfResponds[DIVerifyParams](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDIVerifyParams creates a new DIVerifyParams instance.
func NewDIVerifyParams() DIVerifyParams {
	class := getDIVerifyParamsClass()
	rv := objc.SendIfResponds[DIVerifyParams](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDIVerifyParamsWithCoder(coder objectivec.IObject) DIVerifyParams {
	instance := getDIVerifyParamsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DIVerifyParams{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DIVerifyParamsFromID(rv)
}

func NewDIVerifyParamsWithURLError(url foundation.NSURL) (DIVerifyParams, error) {
	var errorPtr objc.ID
	instance := getDIVerifyParamsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithURL:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DIVerifyParams{}, &objc.UnrecognizedSelectorError{Selector: "initWithURL:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DIVerifyParams{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DIVerifyParams{}, objc.ErrInitFailed
	}
	return DIVerifyParamsFromID(rv), nil
}

func NewDIVerifyParamsWithURLShadowURLsError(url foundation.NSURL, uRLs objectivec.IObject) (DIVerifyParams, error) {
	var errorPtr objc.ID
	instance := getDIVerifyParamsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithURL:shadowURLs:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DIVerifyParams{}, &objc.UnrecognizedSelectorError{Selector: "initWithURL:shadowURLs:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithURL:shadowURLs:error:"), url, uRLs, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DIVerifyParams{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DIVerifyParams{}, objc.ErrInitFailed
	}
	return DIVerifyParamsFromID(rv), nil
}

func (d DIVerifyParams) VerifyWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("verifyWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("verifyWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DIVerifyParams) InitWithURLShadowURLsError(url foundation.NSURL, uRLs objectivec.IObject) (DIVerifyParams, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("initWithURL:shadowURLs:error:"), url, uRLs, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DIVerifyParams{}, foundation.NSErrorFrom(errorPtr)
	}
	return DIVerifyParamsFromID(rv), nil

}

func (d DIVerifyParams) ShouldValidateShadows() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("shouldValidateShadows"))
	return rv
}
func (d DIVerifyParams) SetShouldValidateShadows(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShouldValidateShadows:"), value)
}
