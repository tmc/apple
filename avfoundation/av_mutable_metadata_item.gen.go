// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [AVMutableMetadataItem] class.
var (
	_AVMutableMetadataItemClass     AVMutableMetadataItemClass
	_AVMutableMetadataItemClassOnce sync.Once
)

func getAVMutableMetadataItemClass() AVMutableMetadataItemClass {
	_AVMutableMetadataItemClassOnce.Do(func() {
		_AVMutableMetadataItemClass = AVMutableMetadataItemClass{class: objc.GetClass("AVMutableMetadataItem")}
	})
	return _AVMutableMetadataItemClass
}

// GetAVMutableMetadataItemClass returns the class object for AVMutableMetadataItem.
func GetAVMutableMetadataItemClass() AVMutableMetadataItemClass {
	return getAVMutableMetadataItemClass()
}

type AVMutableMetadataItemClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVMutableMetadataItemClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVMutableMetadataItemClass) Alloc() AVMutableMetadataItem {
	rv := objc.Send[AVMutableMetadataItem](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// A mutable metadata item for an audiovisual asset or for one of its tracks.
//
// # Overview
//
// You can initialize a mutable metadata item from an existing
// [AVMetadataItem] object or with a one or more of the basic properties of a
// metadata item: a key, a key space, a locale, and a value.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMetadataItem
type AVMutableMetadataItem struct {
	AVMetadataItem
}

// AVMutableMetadataItemFromID constructs a [AVMutableMetadataItem] from an objc.ID.
//
// A mutable metadata item for an audiovisual asset or for one of its tracks.
func AVMutableMetadataItemFromID(id objc.ID) AVMutableMetadataItem {
	return AVMutableMetadataItem{AVMetadataItem: AVMetadataItemFromID(id)}
}

// NOTE: AVMutableMetadataItem adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVMutableMetadataItem] class.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMetadataItem
type IAVMutableMetadataItem interface {
	IAVMetadataItem
}

// Init initializes the instance.
func (m AVMutableMetadataItem) Init() AVMutableMetadataItem {
	rv := objc.Send[AVMutableMetadataItem](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m AVMutableMetadataItem) Autorelease() AVMutableMetadataItem {
	rv := objc.Send[AVMutableMetadataItem](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVMutableMetadataItem creates a new AVMutableMetadataItem instance.
func NewAVMutableMetadataItem() AVMutableMetadataItem {
	class := getAVMutableMetadataItemClass()
	rv := objc.Send[AVMutableMetadataItem](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: use NewAVMutableMetadataItem instead.
var NewMutableMetadataItem = NewAVMutableMetadataItem

// Returns a new mutable metadata item.
//
// # Return Value
//
// A new mutable metadata item.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMetadataItem/metadataItem
func (_AVMutableMetadataItemClass AVMutableMetadataItemClass) MetadataItem() AVMutableMetadataItem {
	rv := objc.Send[objc.ID](objc.ID(_AVMutableMetadataItemClass.class), objc.Sel("metadataItem"))
	return AVMutableMetadataItemFromID(rv)
}
