// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// This protocol is adopted by document representation classes that handle specific MIME types. You can implement your own document view classes and document representation classes to render data for specific MIME types, and register those classes using the [WebFrame] [registerClass(_:representationClass:forMIMEType:)](<https://developer.apple.com/documentation/WebKit/WebView-swift.class/registerClass(_:representationClass:forMIMEType:)>) method.
//
// See: https://developer.apple.com/documentation/WebKit/WebDocumentRepresentation
type WebDocumentRepresentation interface {
	objectivec.IObject

	// Sets the receiver’s data source.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebDocumentRepresentation/setDataSource(_:)
	SetDataSource(dataSource IWebDataSource)

	// Invoked when a data source has received some data.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebDocumentRepresentation/receivedData(_:with:)
	ReceivedDataWithDataSource(data foundation.NSData, dataSource IWebDataSource)

	// Invoked when a data source receives an error loading its content.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebDocumentRepresentation/receivedError(_:with:)
	ReceivedErrorWithDataSource(error_ foundation.NSError, dataSource IWebDataSource)

	// Invoked when a data source finishes loading its content.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebDocumentRepresentation/finishedLoading(with:)
	FinishedLoadingWithDataSource(dataSource IWebDataSource)

	// Returns whether the receiver can provide content source.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebDocumentRepresentation/canProvideDocumentSource()
	CanProvideDocumentSource() bool

	// Returns the receiver’s source as text.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebDocumentRepresentation/documentSource()
	DocumentSource() string

	// Returns the receiver’s document title.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebDocumentRepresentation/title()
	Title() string
}

// WebDocumentRepresentationObject wraps an existing Objective-C object that conforms to the WebDocumentRepresentation protocol.
type WebDocumentRepresentationObject struct {
	objectivec.Object
}

func (o WebDocumentRepresentationObject) BaseObject() objectivec.Object {
	return o.Object
}

// WebDocumentRepresentationObjectFromID constructs a [WebDocumentRepresentationObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func WebDocumentRepresentationObjectFromID(id objc.ID) WebDocumentRepresentationObject {
	return WebDocumentRepresentationObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Sets the receiver’s data source.
//
// dataSource: The data source to associate with the object.
//
// # Discussion
//
// This method is invoked soon after the document representation is created.
//
// See: https://developer.apple.com/documentation/WebKit/WebDocumentRepresentation/setDataSource(_:)
func (o WebDocumentRepresentationObject) SetDataSource(dataSource IWebDataSource) {
	objc.Send[struct{}](o.ID, objc.Sel("setDataSource:"), dataSource)
}

// Invoked when a data source has received some data.
//
// data: An [NSData] object containing the data received.
//
// dataSource: A [WebDataSource] object that identifies the request that generated this
// data.
//
// # Discussion
//
// Data is loaded incrementally, so this method may be invoked multiple times.
// The receiver is responsible for accumulating this data.
//
// See: https://developer.apple.com/documentation/WebKit/WebDocumentRepresentation/receivedData(_:with:)
func (o WebDocumentRepresentationObject) ReceivedDataWithDataSource(data foundation.NSData, dataSource IWebDataSource) {
	objc.Send[struct{}](o.ID, objc.Sel("receivedData:withDataSource:"), data, dataSource)
}

// Invoked when a data source receives an error loading its content.
//
// error: An [NSError] object that indicates what error occurred.
//
// dataSource: A [WebDataSource] object that identifies the request that caused this
// error.
//
// # Discussion
//
// The `error` argument contains details on the error that occurred.
//
// See: https://developer.apple.com/documentation/WebKit/WebDocumentRepresentation/receivedError(_:with:)
func (o WebDocumentRepresentationObject) ReceivedErrorWithDataSource(error_ foundation.NSError, dataSource IWebDataSource) {
	objc.Send[struct{}](o.ID, objc.Sel("receivedError:withDataSource:"), error_, dataSource)
}

// Invoked when a data source finishes loading its content.
//
// dataSource: A [WebDataSource] object that identifies the request that finished loading.
//
// See: https://developer.apple.com/documentation/WebKit/WebDocumentRepresentation/finishedLoading(with:)
func (o WebDocumentRepresentationObject) FinishedLoadingWithDataSource(dataSource IWebDataSource) {
	objc.Send[struct{}](o.ID, objc.Sel("finishedLoadingWithDataSource:"), dataSource)
}

// Returns whether the receiver can provide content source.
//
// # Return Value
//
// true if the receiver can provide source for the document content (for
// example, HTML source), false otherwise.
//
// # Discussion
//
// The receiver should return true only if it makes sense for someone to view
// the source of the document in question. For example, a web view returns
// false if the content is an image, was produced by a plug-in, or contains
// text content already.
//
// See: https://developer.apple.com/documentation/WebKit/WebDocumentRepresentation/canProvideDocumentSource()
func (o WebDocumentRepresentationObject) CanProvideDocumentSource() bool {
	rv := objc.Send[bool](o.ID, objc.Sel("canProvideDocumentSource"))
	return rv
}

// Returns the receiver’s source as text.
//
// # Return Value
//
// Returns the document source associated with the receiver or `nil` if the
// source cannot be provided.
//
// # Discussion
//
// For example, for HTML documents, the receiver should return the HTML
// source.
//
// See: https://developer.apple.com/documentation/WebKit/WebDocumentRepresentation/documentSource()
func (o WebDocumentRepresentationObject) DocumentSource() string {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("documentSource"))
	return foundation.NSStringFromID(rv).String()
}

// Returns the receiver’s document title.
//
// # Return Value
//
// The title associated with the receiving document object.
//
// See: https://developer.apple.com/documentation/WebKit/WebDocumentRepresentation/title()
func (o WebDocumentRepresentationObject) Title() string {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("title"))
	return foundation.NSStringFromID(rv).String()
}
