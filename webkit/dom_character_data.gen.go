// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMCharacterData] class.
var (
	_DOMCharacterDataClass     DOMCharacterDataClass
	_DOMCharacterDataClassOnce sync.Once
)

func getDOMCharacterDataClass() DOMCharacterDataClass {
	_DOMCharacterDataClassOnce.Do(func() {
		_DOMCharacterDataClass = DOMCharacterDataClass{class: objc.GetClass("DOMCharacterData")}
	})
	return _DOMCharacterDataClass
}

// GetDOMCharacterDataClass returns the class object for DOMCharacterData.
func GetDOMCharacterDataClass() DOMCharacterDataClass {
	return getDOMCharacterDataClass()
}

type DOMCharacterDataClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMCharacterDataClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMCharacterDataClass) Alloc() DOMCharacterData {
	rv := objc.Send[DOMCharacterData](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMCharacterData.Data]
//   - [DOMCharacterData.SetData]
//   - [DOMCharacterData.Length]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCharacterData
type DOMCharacterData struct {
	DOMNode
}

// DOMCharacterDataFromID constructs a [DOMCharacterData] from an objc.ID.
func DOMCharacterDataFromID(id objc.ID) DOMCharacterData {
	return DOMCharacterData{DOMNode: DOMNodeFromID(id)}
}

// NOTE: DOMCharacterData adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMCharacterData] class.
//
// # Instance Properties
//
//   - [IDOMCharacterData.Data]
//   - [IDOMCharacterData.SetData]
//   - [IDOMCharacterData.Length]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCharacterData
type IDOMCharacterData interface {
	IDOMNode

	// Topic: Instance Properties

	Data() string
	SetData(value string)
	Length() uint32
}

// Init initializes the instance.
func (d DOMCharacterData) Init() DOMCharacterData {
	rv := objc.Send[DOMCharacterData](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMCharacterData) Autorelease() DOMCharacterData {
	rv := objc.Send[DOMCharacterData](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMCharacterData creates a new DOMCharacterData instance.
func NewDOMCharacterData() DOMCharacterData {
	class := getDOMCharacterDataClass()
	rv := objc.Send[DOMCharacterData](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMCharacterData/data
func (d DOMCharacterData) Data() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("data"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMCharacterData) SetData(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setData:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCharacterData/length
func (d DOMCharacterData) Length() uint32 {
	rv := objc.Send[uint32](d.ID, objc.Sel("length"))
	return rv
}
