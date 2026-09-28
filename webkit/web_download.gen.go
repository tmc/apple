// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [WebDownload] class.
var (
	_WebDownloadClass     WebDownloadClass
	_WebDownloadClassOnce sync.Once
)

func getWebDownloadClass() WebDownloadClass {
	_WebDownloadClassOnce.Do(func() {
		_WebDownloadClass = WebDownloadClass{class: objc.GetClass("WebDownload")}
	})
	return _WebDownloadClass
}

// GetWebDownloadClass returns the class object for WebDownload.
func GetWebDownloadClass() WebDownloadClass {
	return getWebDownloadClass()
}

type WebDownloadClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (wc WebDownloadClass) Class() objc.Class {
	return wc.class
}

// Alloc allocates memory for a new instance of the class.
func (wc WebDownloadClass) Alloc() WebDownload {
	rv := objc.Send[WebDownload](objc.ID(wc.class), objc.Sel("alloc"))
	return rv
}

// [WebDownload] objects initiate download client requests on behalf of a
// delegate. A download request involves loading the data, decoding it (if
// necessary), and saving it to a file. Instances of this class behave similar
// to [NSURLDownload] except delegates of [WebDownload] may implement an
// additional delegate method. The method allows the delegate to specify the
// window to be used for authentication sheets. If the delegate does not
// implement this method, the [WebDownload] object will prompt the user for
// authentication using the standard WebKit authentication panel, as either a
// sheet or window. There are no additional methods defined in this class. See
// [WebDownloadDelegate] for the delegate method.
//
// See: https://developer.apple.com/documentation/WebKit/WebDownload
type WebDownload struct {
	foundation.NSURLDownload
}

// WebDownloadFromID constructs a [WebDownload] from an objc.ID.
//
// [WebDownload] objects initiate download client requests on behalf of a
// delegate. A download request involves loading the data, decoding it (if
// necessary), and saving it to a file. Instances of this class behave similar
// to [NSURLDownload] except delegates of [WebDownload] may implement an
// additional delegate method. The method allows the delegate to specify the
// window to be used for authentication sheets. If the delegate does not
// implement this method, the [WebDownload] object will prompt the user for
// authentication using the standard WebKit authentication panel, as either a
// sheet or window. There are no additional methods defined in this class. See
// [WebDownloadDelegate] for the delegate method.
func WebDownloadFromID(id objc.ID) WebDownload {
	return WebDownload{NSURLDownload: foundation.NSURLDownloadFromID(id)}
}

// NOTE: WebDownload adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [WebDownload] class.
//
// See: https://developer.apple.com/documentation/WebKit/WebDownload
type IWebDownload interface {
	foundation.INSURLDownload
}

// Init initializes the instance.
func (w WebDownload) Init() WebDownload {
	rv := objc.Send[WebDownload](w.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (w WebDownload) Autorelease() WebDownload {
	rv := objc.Send[WebDownload](w.ID, objc.Sel("autorelease"))
	return rv
}

// NewWebDownload creates a new WebDownload instance.
func NewWebDownload() WebDownload {
	class := getWebDownloadClass()
	rv := objc.Send[WebDownload](objc.ID(class.class), objc.Sel("new"))
	return rv
}
