// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [WebArchive] class.
var (
	_WebArchiveClass     WebArchiveClass
	_WebArchiveClassOnce sync.Once
)

func getWebArchiveClass() WebArchiveClass {
	_WebArchiveClassOnce.Do(func() {
		_WebArchiveClass = WebArchiveClass{class: objc.GetClass("WebArchive")}
	})
	return _WebArchiveClass
}

// GetWebArchiveClass returns the class object for WebArchive.
func GetWebArchiveClass() WebArchiveClass {
	return getWebArchiveClass()
}

type WebArchiveClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (wc WebArchiveClass) Class() objc.Class {
	return wc.class
}

// Alloc allocates memory for a new instance of the class.
func (wc WebArchiveClass) Alloc() WebArchive {
	rv := objc.Send[WebArchive](objc.ID(wc.class), objc.Sel("alloc"))
	return rv
}

// A WebArchive object represents a webpage that can be archived—for
// example, archived on disk or on the pasteboard. A WebArchive object
// contains the main resource, as well as the subresources and subframes of
// the main resource. The main resource can be an entire webpage, a portion of
// a webpage, or some other kind of data such as an image. Use this class to
// archive webpages, or place a portion of a webpage on the pasteboard, or to
// represent rich web content in any application.
//
// # Getting attributes
//
//   - [WebArchive.MainResource]: The receiver’s main resource.
//   - [WebArchive.Subresources]: The receiver’s subresources, or `nil` if there are none.
//   - [WebArchive.SubframeArchives]: Archives representing the receiver’s subresources or `nil` if there are none.
//   - [WebArchive.Data]: The data representation of the receiver.
//
// See: https://developer.apple.com/documentation/WebKit/WebArchive
type WebArchive struct {
	objectivec.Object
}

// WebArchiveFromID constructs a [WebArchive] from an objc.ID.
//
// A WebArchive object represents a webpage that can be archived—for
// example, archived on disk or on the pasteboard. A WebArchive object
// contains the main resource, as well as the subresources and subframes of
// the main resource. The main resource can be an entire webpage, a portion of
// a webpage, or some other kind of data such as an image. Use this class to
// archive webpages, or place a portion of a webpage on the pasteboard, or to
// represent rich web content in any application.
func WebArchiveFromID(id objc.ID) WebArchive {
	return WebArchive{objectivec.Object{ID: id}}
}

// NOTE: WebArchive adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [WebArchive] class.
//
// # Getting attributes
//
//   - [IWebArchive.MainResource]: The receiver’s main resource.
//   - [IWebArchive.Subresources]: The receiver’s subresources, or `nil` if there are none.
//   - [IWebArchive.SubframeArchives]: Archives representing the receiver’s subresources or `nil` if there are none.
//   - [IWebArchive.Data]: The data representation of the receiver.
//
// See: https://developer.apple.com/documentation/WebKit/WebArchive
type IWebArchive interface {
	objectivec.IObject

	// Topic: Getting attributes

	// The receiver’s main resource.
	MainResource() IWebResource
	// The receiver’s subresources, or `nil` if there are none.
	Subresources() foundation.INSArray
	// Archives representing the receiver’s subresources or `nil` if there are none.
	SubframeArchives() foundation.INSArray
	// The data representation of the receiver.
	Data() foundation.NSData

	EncodeWithCoder(coder foundation.INSCoder)
}

// Init initializes the instance.
func (w WebArchive) Init() WebArchive {
	rv := objc.Send[WebArchive](w.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (w WebArchive) Autorelease() WebArchive {
	rv := objc.Send[WebArchive](w.ID, objc.Sel("autorelease"))
	return rv
}

// NewWebArchive creates a new WebArchive instance.
func NewWebArchive() WebArchive {
	class := getWebArchiveClass()
	rv := objc.Send[WebArchive](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/WebArchive/init(coder:)
func NewWebArchiveWithCoder(coder foundation.INSCoder) WebArchive {
	instance := getWebArchiveClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return WebArchiveFromID(rv)
}

// Initializes and returns the receiver, specifying the initial content data.
//
// # Discussion
//
// Use the [WebArchive.Data] method to get the receiver’s data.
//
// See: https://developer.apple.com/documentation/WebKit/WebArchive/init(data:)
func NewWebArchiveWithData(data foundation.NSData) WebArchive {
	instance := getWebArchiveClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithData:"), data)
	return WebArchiveFromID(rv)
}

// Initializes the receiver with a resource and optional subresources and
// subframe archives..
//
// # Discussion
//
// This method initializes and returns the receiver by setting the main
// resource to `mainResource`, and setting the subresources and subframe
// archives if supplied. The `subresources` argument should be an array of
// WebResource objects or `nil` if none are specified. The `subframeArchives`
// should be and array of WebArchive objects used by the subframes or `nil` if
// none are specified.
//
// See: https://developer.apple.com/documentation/WebKit/WebArchive/init(mainResource:subresources:subframeArchives:)
func NewWebArchiveWithMainResourceSubresourcesSubframeArchives(mainResource IWebResource, subresources foundation.INSArray, subframeArchives foundation.INSArray) WebArchive {
	instance := getWebArchiveClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithMainResource:subresources:subframeArchives:"), mainResource, subresources, subframeArchives)
	return WebArchiveFromID(rv)
}

func (w WebArchive) EncodeWithCoder(coder foundation.INSCoder) {
	objc.Send[struct{}](w.ID, objc.Sel("encodeWithCoder:"), coder)
}

// The receiver’s main resource.
//
// See: https://developer.apple.com/documentation/WebKit/WebArchive/mainResource
func (w WebArchive) MainResource() IWebResource {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("mainResource"))
	return WebResourceFromID(objc.ID(rv))
}

// The receiver’s subresources, or `nil` if there are none.
//
// See: https://developer.apple.com/documentation/WebKit/WebArchive/subresources
func (w WebArchive) Subresources() foundation.INSArray {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("subresources"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// Archives representing the receiver’s subresources or `nil` if there are
// none.
//
// See: https://developer.apple.com/documentation/WebKit/WebArchive/subframeArchives
func (w WebArchive) SubframeArchives() foundation.INSArray {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("subframeArchives"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// The data representation of the receiver.
//
// # Discussion
//
// Can be used to save the web archive to a file, to put it on the pasteboard
// using the [WebArchivePboardType] type, or used to initialize another web
// archive using the [WebArchive.InitWithData] method.
//
// See: https://developer.apple.com/documentation/WebKit/WebArchive/data
//
// [WebArchivePboardType]: https://developer.apple.com/documentation/WebKit/WebArchivePboardType
func (w WebArchive) Data() foundation.NSData {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("data"))
	return foundation.NSDataFromID(objc.ID(rv))
}
