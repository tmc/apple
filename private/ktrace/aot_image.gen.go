// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AOTImage] class.
var (
	_AOTImageClass     AOTImageClass
	_AOTImageClassOnce sync.Once
)

func getAOTImageClass() AOTImageClass {
	_AOTImageClassOnce.Do(func() {
		_AOTImageClass = AOTImageClass{class: objc.GetClass("AOTImage")}
	})
	return _AOTImageClass
}

// GetAOTImageClass returns the class object for AOTImage.
func GetAOTImageClass() AOTImageClass {
	return getAOTImageClass()
}

type AOTImageClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AOTImageClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AOTImageClass) Alloc() AOTImage {
	rv := objc.SendIfResponds[AOTImage](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [AOTImage.Key]
//   - [AOTImage.SetKey]
//   - [AOTImage.X86LoadAddress]
//   - [AOTImage.SetX86LoadAddress]
//   - [AOTImage.AotLoadAddress]
//   - [AOTImage.SetAotLoadAddress]
//   - [AOTImage.AotSize]
//   - [AOTImage.SetAotSize]
type AOTImage struct {
	objectivec.Object
}

// AOTImageFromID constructs a [AOTImage] from an objc.ID.
func AOTImageFromID(id objc.ID) AOTImage {
	return AOTImage{objectivec.Object{ID: id}}
}

// Ensure AOTImage implements IAOTImage.
var _ IAOTImage = AOTImage{}

// An interface definition for the [AOTImage] class.
//
// # Methods
//
//   - [IAOTImage.Key]
//   - [IAOTImage.SetKey]
//   - [IAOTImage.X86LoadAddress]
//   - [IAOTImage.SetX86LoadAddress]
//   - [IAOTImage.AotLoadAddress]
//   - [IAOTImage.SetAotLoadAddress]
//   - [IAOTImage.AotSize]
//   - [IAOTImage.SetAotSize]
type IAOTImage interface {
	objectivec.IObject

	// Topic: Methods

	Key() unsafe.Pointer
	SetKey(value unsafe.Pointer)
	X86LoadAddress() uint64
	SetX86LoadAddress(value uint64)
	AotLoadAddress() uint64
	SetAotLoadAddress(value uint64)
	AotSize() uint64
	SetAotSize(value uint64)
}

// Init initializes the instance.
func (a AOTImage) Init() AOTImage {
	rv := objc.SendIfResponds[AOTImage](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a AOTImage) Autorelease() AOTImage {
	rv := objc.SendIfResponds[AOTImage](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewAOTImage creates a new AOTImage instance.
func NewAOTImage() AOTImage {
	class := getAOTImageClass()
	rv := objc.SendIfResponds[AOTImage](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (a AOTImage) Key() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](a.ID, objc.Sel("key"))
	return rv
}
func (a AOTImage) SetKey(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setKey:"), value)
}
func (a AOTImage) X86LoadAddress() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("x86LoadAddress"))
	return rv
}
func (a AOTImage) SetX86LoadAddress(value uint64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setX86LoadAddress:"), value)
}
func (a AOTImage) AotLoadAddress() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("aotLoadAddress"))
	return rv
}
func (a AOTImage) SetAotLoadAddress(value uint64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setAotLoadAddress:"), value)
}
func (a AOTImage) AotSize() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("aotSize"))
	return rv
}
func (a AOTImage) SetAotSize(value uint64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setAotSize:"), value)
}
