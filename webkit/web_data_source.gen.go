// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [WebDataSource] class.
var (
	_WebDataSourceClass     WebDataSourceClass
	_WebDataSourceClassOnce sync.Once
)

func getWebDataSourceClass() WebDataSourceClass {
	_WebDataSourceClassOnce.Do(func() {
		_WebDataSourceClass = WebDataSourceClass{class: objc.GetClass("WebDataSource")}
	})
	return _WebDataSourceClass
}

// GetWebDataSourceClass returns the class object for WebDataSource.
func GetWebDataSourceClass() WebDataSourceClass {
	return getWebDataSourceClass()
}

type WebDataSourceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (wc WebDataSourceClass) Class() objc.Class {
	return wc.class
}

// Alloc allocates memory for a new instance of the class.
func (wc WebDataSourceClass) Alloc() WebDataSource {
	rv := objc.Send[WebDataSource](objc.ID(wc.class), objc.Sel("alloc"))
	return rv
}

// [WebDataSource] encapsulates the web content to be displayed in a web frame
// view. A [WebDataSource] object has a representation object, conforming to
// the [WebDocumentRepresentation] protocol, that holds the data in an
// appropriate format depending on the MIME type. You can extend WebKit to
// support new MIME types by implementing your own view and representation
// classes, and specifying the mapping between them using the
// [registerClass(_:representationClass:forMIMEType:)] [WebView] class method.
//
// # Overview
//
// [WebDataSource] objects have an associated initial request, possibly a
// modified request, and a response object. Since the data source may be in
// the process of being loaded, you should check the state of a data source
// using [WebDataSource.Loading] before accessing its data. Use
// [WebDataSource.Data] to get the raw data. Use the
// [WebDataSource.Representation] method to get the actual representation
// object and query it for more details.
//
// # Querying page data and state
//
//   - [WebDataSource.Data]: The raw data that represents the data source’s content.
//   - [WebDataSource.IsLoading]: A Boolean that indicates whether the data source is loading its content.
//   - [WebDataSource.PageTitle]: The title of the data source’s page.
//   - [WebDataSource.Representation]: The data source’s representation depending on its MIME type.
//   - [WebDataSource.TextEncodingName]: The text encoding for the data source’s web view, if set, or the text encoding of the response.
//
// # Getting the request and response
//
//   - [WebDataSource.InitialRequest]: A reference to the original request that was used to load the web content.
//   - [WebDataSource.Request]: The request that was used to create the data source.
//   - [WebDataSource.Response]: The response for this data source.
//
// # Getting the web frame
//
//   - [WebDataSource.WebFrame]: The web frame that represents this data source.
//
// # Getting an unreachable URL
//
//   - [WebDataSource.UnreachableURL]: The data source’s unreachable URL.
//
// # Getting a web archive
//
//   - [WebDataSource.WebArchive]: A web archive representing the data source, its subresources, and subframes.
//
// # Accessing subresources
//
//   - [WebDataSource.MainResource]: A[WebResource] object representing the data source.
//   - [WebDataSource.Subresources]: The data source’s subresources that have finished downloading.
//
// See: https://developer.apple.com/documentation/WebKit/WebDataSource
//
// [registerClass(_:representationClass:forMIMEType:)]: https://developer.apple.com/documentation/WebKit/WebView-swift.class/registerClass(_:representationClass:forMIMEType:)
type WebDataSource struct {
	objectivec.Object
}

// WebDataSourceFromID constructs a [WebDataSource] from an objc.ID.
//
// [WebDataSource] encapsulates the web content to be displayed in a web frame
// view. A [WebDataSource] object has a representation object, conforming to
// the [WebDocumentRepresentation] protocol, that holds the data in an
// appropriate format depending on the MIME type. You can extend WebKit to
// support new MIME types by implementing your own view and representation
// classes, and specifying the mapping between them using the
// [registerClass(_:representationClass:forMIMEType:)] [WebView] class method.
//
// [registerClass(_:representationClass:forMIMEType:)]: https://developer.apple.com/documentation/WebKit/WebView-swift.class/registerClass(_:representationClass:forMIMEType:)
func WebDataSourceFromID(id objc.ID) WebDataSource {
	return WebDataSource{objectivec.Object{ID: id}}
}

// NOTE: WebDataSource adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [WebDataSource] class.
//
// # Querying page data and state
//
//   - [IWebDataSource.Data]: The raw data that represents the data source’s content.
//   - [IWebDataSource.IsLoading]: A Boolean that indicates whether the data source is loading its content.
//   - [IWebDataSource.PageTitle]: The title of the data source’s page.
//   - [IWebDataSource.Representation]: The data source’s representation depending on its MIME type.
//   - [IWebDataSource.TextEncodingName]: The text encoding for the data source’s web view, if set, or the text encoding of the response.
//
// # Getting the request and response
//
//   - [IWebDataSource.InitialRequest]: A reference to the original request that was used to load the web content.
//   - [IWebDataSource.Request]: The request that was used to create the data source.
//   - [IWebDataSource.Response]: The response for this data source.
//
// # Getting the web frame
//
//   - [IWebDataSource.WebFrame]: The web frame that represents this data source.
//
// # Getting an unreachable URL
//
//   - [IWebDataSource.UnreachableURL]: The data source’s unreachable URL.
//
// # Getting a web archive
//
//   - [IWebDataSource.WebArchive]: A web archive representing the data source, its subresources, and subframes.
//
// # Accessing subresources
//
//   - [IWebDataSource.MainResource]: A[WebResource] object representing the data source.
//   - [IWebDataSource.Subresources]: The data source’s subresources that have finished downloading.
//
// See: https://developer.apple.com/documentation/WebKit/WebDataSource
type IWebDataSource interface {
	objectivec.IObject

	// Topic: Querying page data and state

	// The raw data that represents the data source’s content.
	Data() foundation.NSData
	// A Boolean that indicates whether the data source is loading its content.
	IsLoading() bool
	// The title of the data source’s page.
	PageTitle() string
	// The data source’s representation depending on its MIME type.
	Representation() WebDocumentRepresentation
	// The text encoding for the data source’s web view, if set, or the text encoding of the response.
	TextEncodingName() string

	// Topic: Getting the request and response

	// A reference to the original request that was used to load the web content.
	InitialRequest() foundation.NSURLRequest
	// The request that was used to create the data source.
	Request() foundation.NSMutableURLRequest
	// The response for this data source.
	Response() foundation.URLResponse

	// Topic: Getting the web frame

	// The web frame that represents this data source.
	WebFrame() IWebFrame

	// Topic: Getting an unreachable URL

	// The data source’s unreachable URL.
	UnreachableURL() foundation.NSURL

	// Topic: Getting a web archive

	// A web archive representing the data source, its subresources, and subframes.
	WebArchive() IWebArchive

	// Topic: Accessing subresources

	// A[WebResource] object representing the data source.
	MainResource() IWebResource
	// The data source’s subresources that have finished downloading.
	Subresources() foundation.INSArray
}

// Init initializes the instance.
func (w WebDataSource) Init() WebDataSource {
	rv := objc.Send[WebDataSource](w.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (w WebDataSource) Autorelease() WebDataSource {
	rv := objc.Send[WebDataSource](w.ID, objc.Sel("autorelease"))
	return rv
}

// NewWebDataSource creates a new WebDataSource instance.
func NewWebDataSource() WebDataSource {
	class := getWebDataSourceClass()
	rv := objc.Send[WebDataSource](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// initializes a data source with a URL request.
//
// request: The URL request used to load the web content.
//
// # Return Value
//
// The initialized web data source.
//
// # Discussion
//
// This method is the designated initializer for [WebDataSource] objects.
// Normally, [WebFrame] objects create their data sources, so you should not
// invoke this method directly.
//
// See: https://developer.apple.com/documentation/WebKit/WebDataSource/init(request:)
func NewWebDataSourceWithRequest(request foundation.NSURLRequest) WebDataSource {
	instance := getWebDataSourceClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithRequest:"), request)
	return WebDataSourceFromID(rv)
}

// The raw data that represents the data source’s content.
//
// # Discussion
//
// The format of the data is dependent on the data source’s MIME type
// (obtained from the response).
//
// See: https://developer.apple.com/documentation/WebKit/WebDataSource/data
func (w WebDataSource) Data() foundation.NSData {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("data"))
	return foundation.NSDataFromID(objc.ID(rv))
}

// A Boolean that indicates whether the data source is loading its content.
//
// # Discussion
//
// true if the data source is in the process of loading its content;
// otherwise, false.
//
// See: https://developer.apple.com/documentation/WebKit/WebDataSource/isLoading
func (w WebDataSource) IsLoading() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("isLoading"))
	return rv
}

// The title of the data source’s page.
//
// # Discussion
//
// The associated web view notifies its frame load delegate when the page
// title is loaded by invoking the “ delegate method.
//
// `nil` if the page has no title or the page title hasn’t been loaded yet.
//
// See: https://developer.apple.com/documentation/WebKit/WebDataSource/pageTitle
func (w WebDataSource) PageTitle() string {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("pageTitle"))
	return foundation.NSStringFromID(rv).String()
}

// The data source’s representation depending on its MIME type.
//
// # Discussion
//
// `nil` if the data source is in the process of being loaded and this method
// is invoked before loading is complete.
//
// You can specify the mapping between a representation and MIME type using
// the “WebView/registerClass(_:representationClass:forMIMEType:)```WebView`
// class method.
//
// See: https://developer.apple.com/documentation/WebKit/WebDataSource/representation
func (w WebDataSource) Representation() WebDocumentRepresentation {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("representation"))
	return WebDocumentRepresentationObjectFromID(rv)
}

// The text encoding for the data source’s web view, if set, or the text
// encoding of the response.
//
// See: https://developer.apple.com/documentation/WebKit/WebDataSource/textEncodingName
func (w WebDataSource) TextEncodingName() string {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("textEncodingName"))
	return foundation.NSStringFromID(rv).String()
}

// A reference to the original request that was used to load the web content.
//
// See: https://developer.apple.com/documentation/WebKit/WebDataSource/initialRequest
func (w WebDataSource) InitialRequest() foundation.NSURLRequest {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("initialRequest"))
	return foundation.NSURLRequestFromID(objc.ID(rv))
}

// The request that was used to create the data source.
//
// # Discussion
//
// This URL may be different from the original request from
// [WebDataSource.InitialRequest].
//
// A web view’s resource load delegate may modify requests by implementing
// the webView:resource:willSendRequest:redirectResponse:fromDataSource:
// method.
//
// See: https://developer.apple.com/documentation/WebKit/WebDataSource/request
func (w WebDataSource) Request() foundation.NSMutableURLRequest {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("request"))
	return foundation.NSMutableURLRequestFromID(objc.ID(rv))
}

// The response for this data source.
//
// See: https://developer.apple.com/documentation/WebKit/WebDataSource/response
func (w WebDataSource) Response() foundation.URLResponse {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("response"))
	return foundation.URLResponseFromID(objc.ID(rv))
}

// The web frame that represents this data source.
//
// See: https://developer.apple.com/documentation/WebKit/WebDataSource/webFrame
func (w WebDataSource) WebFrame() IWebFrame {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("webFrame"))
	return WebFrameFromID(objc.ID(rv))
}

// The data source’s unreachable URL.
//
// # Discussion
//
// The data source has an unreachable URL if it was created using the
// “WebFrame/loadAlternateHTMLString(_:baseURL:forUnreachableURL:)```WebFrame`
// method.
//
// See: https://developer.apple.com/documentation/WebKit/WebDataSource/unreachableURL
func (w WebDataSource) UnreachableURL() foundation.NSURL {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("unreachableURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// A web archive representing the data source, its subresources, and
// subframes.
//
// # Discussion
//
// In the case of HTML, if the current content is preferred, then send
// [WebDataSource.WebArchive] to the appropriate DOM object.
//
// See: https://developer.apple.com/documentation/WebKit/WebDataSource/webArchive
func (w WebDataSource) WebArchive() IWebArchive {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("webArchive"))
	return WebArchiveFromID(objc.ID(rv))
}

// A[WebResource] object representing the data source.
//
// See: https://developer.apple.com/documentation/WebKit/WebDataSource/mainResource
func (w WebDataSource) MainResource() IWebResource {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("mainResource"))
	return WebResourceFromID(objc.ID(rv))
}

// The data source’s subresources that have finished downloading.
//
// See: https://developer.apple.com/documentation/WebKit/WebDataSource/subresources
func (w WebDataSource) Subresources() foundation.INSArray {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("subresources"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
