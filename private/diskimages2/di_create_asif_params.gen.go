// Code generated from Apple documentation for diskimages2. DO NOT EDIT.

package diskimages2

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DICreateASIFParams] class.
var (
	_DICreateASIFParamsClass     DICreateASIFParamsClass
	_DICreateASIFParamsClassOnce sync.Once
)

func getDICreateASIFParamsClass() DICreateASIFParamsClass {
	_DICreateASIFParamsClassOnce.Do(func() {
		_DICreateASIFParamsClass = DICreateASIFParamsClass{class: objc.GetClass("DICreateASIFParams")}
	})
	return _DICreateASIFParamsClass
}

// GetDICreateASIFParamsClass returns the class object for DICreateASIFParams.
func GetDICreateASIFParamsClass() DICreateASIFParamsClass {
	return getDICreateASIFParamsClass()
}

type DICreateASIFParamsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DICreateASIFParamsClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DICreateASIFParamsClass) Alloc() DICreateASIFParams {
	rv := objc.SendIfResponds[DICreateASIFParams](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DICreateASIFParams.CacheImage]
//   - [DICreateASIFParams.SetCacheImage]
//   - [DICreateASIFParams.ParentUUID]
//   - [DICreateASIFParams.SetParentUUID]
type DICreateASIFParams struct {
	DICreateParams
}

// DICreateASIFParamsFromID constructs a [DICreateASIFParams] from an objc.ID.
func DICreateASIFParamsFromID(id objc.ID) DICreateASIFParams {
	return DICreateASIFParams{DICreateParams: DICreateParamsFromID(id)}
}

// Ensure DICreateASIFParams implements IDICreateASIFParams.
var _ IDICreateASIFParams = DICreateASIFParams{}

// An interface definition for the [DICreateASIFParams] class.
//
// # Methods
//
//   - [IDICreateASIFParams.CacheImage]
//   - [IDICreateASIFParams.SetCacheImage]
//   - [IDICreateASIFParams.ParentUUID]
//   - [IDICreateASIFParams.SetParentUUID]
type IDICreateASIFParams interface {
	IDICreateParams

	// Topic: Methods

	CacheImage() bool
	SetCacheImage(value bool)
	ParentUUID() foundation.NSUUID
	SetParentUUID(value foundation.NSUUID)
}

// Init initializes the instance.
func (d DICreateASIFParams) Init() DICreateASIFParams {
	rv := objc.SendIfResponds[DICreateASIFParams](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DICreateASIFParams) Autorelease() DICreateASIFParams {
	rv := objc.SendIfResponds[DICreateASIFParams](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDICreateASIFParams creates a new DICreateASIFParams instance.
func NewDICreateASIFParams() DICreateASIFParams {
	class := getDICreateASIFParamsClass()
	rv := objc.SendIfResponds[DICreateASIFParams](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDICreateASIFParamsWithCoder(coder objectivec.IObject) DICreateASIFParams {
	instance := getDICreateASIFParamsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DICreateASIFParams{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DICreateASIFParamsFromID(rv)
}

func NewDICreateASIFParamsWithURLError(url foundation.NSURL) (DICreateASIFParams, error) {
	var errorPtr objc.ID
	instance := getDICreateASIFParamsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithURL:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DICreateASIFParams{}, &objc.UnrecognizedSelectorError{Selector: "initWithURL:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return DICreateASIFParams{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DICreateASIFParams{}, objc.ErrInitFailed
	}
	return DICreateASIFParamsFromID(rv), nil
}

func NewDICreateASIFParamsWithURLNumBlocksError(url foundation.NSURL, numBlocks uint64) (DICreateASIFParams, error) {
	var errorPtr objc.ID
	instance := getDICreateASIFParamsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithURL:numBlocks:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DICreateASIFParams{}, &objc.UnrecognizedSelectorError{Selector: "initWithURL:numBlocks:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithURL:numBlocks:error:"), url, numBlocks, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return DICreateASIFParams{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DICreateASIFParams{}, objc.ErrInitFailed
	}
	return DICreateASIFParamsFromID(rv), nil
}

func (d DICreateASIFParams) CacheImage() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("cacheImage"))
	return rv
}
func (d DICreateASIFParams) SetCacheImage(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCacheImage:"), value)
}
func (d DICreateASIFParams) ParentUUID() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("parentUUID"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}
func (d DICreateASIFParams) SetParentUUID(value foundation.NSUUID) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setParentUUID:"), value)
}
