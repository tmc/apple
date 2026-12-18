// Code generated from Apple documentation for diskimages2. DO NOT EDIT.

package diskimages2

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DICreateRAWParams] class.
var (
	_DICreateRAWParamsClass     DICreateRAWParamsClass
	_DICreateRAWParamsClassOnce sync.Once
)

func getDICreateRAWParamsClass() DICreateRAWParamsClass {
	_DICreateRAWParamsClassOnce.Do(func() {
		_DICreateRAWParamsClass = DICreateRAWParamsClass{class: objc.GetClass("DICreateRAWParams")}
	})
	return _DICreateRAWParamsClass
}

// GetDICreateRAWParamsClass returns the class object for DICreateRAWParams.
func GetDICreateRAWParamsClass() DICreateRAWParamsClass {
	return getDICreateRAWParamsClass()
}

type DICreateRAWParamsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DICreateRAWParamsClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DICreateRAWParamsClass) Alloc() DICreateRAWParams {
	rv := objc.SendIfResponds[DICreateRAWParams](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DICreateRAWParams struct {
	DICreateParams
}

// DICreateRAWParamsFromID constructs a [DICreateRAWParams] from an objc.ID.
func DICreateRAWParamsFromID(id objc.ID) DICreateRAWParams {
	return DICreateRAWParams{DICreateParams: DICreateParamsFromID(id)}
}

// Ensure DICreateRAWParams implements IDICreateRAWParams.
var _ IDICreateRAWParams = DICreateRAWParams{}

// An interface definition for the [DICreateRAWParams] class.
type IDICreateRAWParams interface {
	IDICreateParams
}

// Init initializes the instance.
func (d DICreateRAWParams) Init() DICreateRAWParams {
	rv := objc.SendIfResponds[DICreateRAWParams](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DICreateRAWParams) Autorelease() DICreateRAWParams {
	rv := objc.SendIfResponds[DICreateRAWParams](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDICreateRAWParams creates a new DICreateRAWParams instance.
func NewDICreateRAWParams() DICreateRAWParams {
	class := getDICreateRAWParamsClass()
	rv := objc.SendIfResponds[DICreateRAWParams](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDICreateRAWParamsWithCoder(coder objectivec.IObject) DICreateRAWParams {
	instance := getDICreateRAWParamsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DICreateRAWParams{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DICreateRAWParamsFromID(rv)
}

func NewDICreateRAWParamsWithURLError(url foundation.NSURL) (DICreateRAWParams, error) {
	var errorPtr objc.ID
	instance := getDICreateRAWParamsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithURL:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DICreateRAWParams{}, &objc.UnrecognizedSelectorError{Selector: "initWithURL:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DICreateRAWParams{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DICreateRAWParams{}, objc.ErrInitFailed
	}
	return DICreateRAWParamsFromID(rv), nil
}

func NewDICreateRAWParamsWithURLNumBlocksError(url foundation.NSURL, blocks uint64) (DICreateRAWParams, error) {
	var errorPtr objc.ID
	instance := getDICreateRAWParamsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithURL:numBlocks:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DICreateRAWParams{}, &objc.UnrecognizedSelectorError{Selector: "initWithURL:numBlocks:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithURL:numBlocks:error:"), url, blocks, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DICreateRAWParams{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DICreateRAWParams{}, objc.ErrInitFailed
	}
	return DICreateRAWParamsFromID(rv), nil
}
