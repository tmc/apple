// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [AVAggregateAssetDownloadTask] class.
var (
	_AVAggregateAssetDownloadTaskClass     AVAggregateAssetDownloadTaskClass
	_AVAggregateAssetDownloadTaskClassOnce sync.Once
)

func getAVAggregateAssetDownloadTaskClass() AVAggregateAssetDownloadTaskClass {
	_AVAggregateAssetDownloadTaskClassOnce.Do(func() {
		_AVAggregateAssetDownloadTaskClass = AVAggregateAssetDownloadTaskClass{class: objc.GetClass("AVAggregateAssetDownloadTask")}
	})
	return _AVAggregateAssetDownloadTaskClass
}

// GetAVAggregateAssetDownloadTaskClass returns the class object for AVAggregateAssetDownloadTask.
func GetAVAggregateAssetDownloadTaskClass() AVAggregateAssetDownloadTaskClass {
	return getAVAggregateAssetDownloadTaskClass()
}

type AVAggregateAssetDownloadTaskClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVAggregateAssetDownloadTaskClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVAggregateAssetDownloadTaskClass) Alloc() AVAggregateAssetDownloadTask {
	rv := objc.Send[AVAggregateAssetDownloadTask](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// A task that downloads multiple media selections for an asset.
//
// # Accessing the asset
//
//   - [AVAggregateAssetDownloadTask.URLAsset]: The asset the parent task downloads.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAggregateAssetDownloadTask
type AVAggregateAssetDownloadTask struct {
	foundation.URLSessionTask
}

// AVAggregateAssetDownloadTaskFromID constructs a [AVAggregateAssetDownloadTask] from an objc.ID.
//
// A task that downloads multiple media selections for an asset.
func AVAggregateAssetDownloadTaskFromID(id objc.ID) AVAggregateAssetDownloadTask {
	return AVAggregateAssetDownloadTask{URLSessionTask: foundation.URLSessionTaskFromID(id)}
}

// NOTE: AVAggregateAssetDownloadTask adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVAggregateAssetDownloadTask] class.
//
// # Accessing the asset
//
//   - [IAVAggregateAssetDownloadTask.URLAsset]: The asset the parent task downloads.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAggregateAssetDownloadTask
type IAVAggregateAssetDownloadTask interface {
	foundation.IURLSessionTask

	// Topic: Accessing the asset

	// The asset the parent task downloads.
	URLAsset() IAVURLAsset
}

// Init initializes the instance.
func (a AVAggregateAssetDownloadTask) Init() AVAggregateAssetDownloadTask {
	rv := objc.Send[AVAggregateAssetDownloadTask](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a AVAggregateAssetDownloadTask) Autorelease() AVAggregateAssetDownloadTask {
	rv := objc.Send[AVAggregateAssetDownloadTask](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVAggregateAssetDownloadTask creates a new AVAggregateAssetDownloadTask instance.
func NewAVAggregateAssetDownloadTask() AVAggregateAssetDownloadTask {
	class := getAVAggregateAssetDownloadTaskClass()
	rv := objc.Send[AVAggregateAssetDownloadTask](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewAVAggregateAssetDownloadTask] instead.
//
//go:fix inline
func NewAggregateAssetDownloadTask() AVAggregateAssetDownloadTask {
	return NewAVAggregateAssetDownloadTask()
}

// The asset the parent task downloads.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAggregateAssetDownloadTask/urlAsset
func (a AVAggregateAssetDownloadTask) URLAsset() IAVURLAsset {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("URLAsset"))
	return AVURLAssetFromID(objc.ID(rv))
}
