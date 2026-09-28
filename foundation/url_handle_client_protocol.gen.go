// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The interface implemented by URL handle clients.
//
// See: https://developer.apple.com/documentation/Foundation/NSURLHandleClient
type NSURLHandleClient interface {
	objectivec.IObject

	// Sent when an URL handle begins loading resource data.
	//
	// See: https://developer.apple.com/documentation/Foundation/NSURLHandleClient/URLHandleResourceDidBeginLoading:
	URLHandleResourceDidBeginLoading(sender INSURLHandle)

	// Sent when an URL handle has canceled loading resource data in response to a programmatic request.
	//
	// See: https://developer.apple.com/documentation/Foundation/NSURLHandleClient/URLHandleResourceDidCancelLoading:
	URLHandleResourceDidCancelLoading(sender INSURLHandle)

	// Sent when an URL handle finishes loading resource data.
	//
	// See: https://developer.apple.com/documentation/Foundation/NSURLHandleClient/URLHandleResourceDidFinishLoading:
	URLHandleResourceDidFinishLoading(sender INSURLHandle)

	// Sent periodically by an URL handle when new resource data becomes available.
	//
	// See: https://developer.apple.com/documentation/Foundation/NSURLHandleClient/URLHandle:resourceDataDidBecomeAvailable:
	URLHandleResourceDataDidBecomeAvailable(sender INSURLHandle, newBytes INSData)

	// Sent when the URL handle failed to load resource data for some reason other than being canceled.
	//
	// See: https://developer.apple.com/documentation/Foundation/NSURLHandleClient/URLHandle:resourceDidFailLoadingWithReason:
	URLHandleResourceDidFailLoadingWithReason(sender INSURLHandle, reason string)
}

// NSURLHandleClientObject wraps an existing Objective-C object that conforms to the NSURLHandleClient protocol.
type NSURLHandleClientObject struct {
	objectivec.Object
}

func (o NSURLHandleClientObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSURLHandleClientObjectFromID constructs a [NSURLHandleClientObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSURLHandleClientObjectFromID(id objc.ID) NSURLHandleClientObject {
	return NSURLHandleClientObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Sent when an URL handle begins loading resource data.
//
// sender: The URL handle sending the message.
//
// See: https://developer.apple.com/documentation/Foundation/NSURLHandleClient/URLHandleResourceDidBeginLoading:
func (o NSURLHandleClientObject) URLHandleResourceDidBeginLoading(sender INSURLHandle) {
	objc.Send[struct{}](o.ID, objc.Sel("URLHandleResourceDidBeginLoading:"), sender)
}

// Sent when an URL handle has canceled loading resource data in response to a
// programmatic request.
//
// sender: The URL handle sending the message.
//
// See: https://developer.apple.com/documentation/Foundation/NSURLHandleClient/URLHandleResourceDidCancelLoading:
func (o NSURLHandleClientObject) URLHandleResourceDidCancelLoading(sender INSURLHandle) {
	objc.Send[struct{}](o.ID, objc.Sel("URLHandleResourceDidCancelLoading:"), sender)
}

// Sent when an URL handle finishes loading resource data.
//
// sender: The URL handle sending the message.
//
// See: https://developer.apple.com/documentation/Foundation/NSURLHandleClient/URLHandleResourceDidFinishLoading:
func (o NSURLHandleClientObject) URLHandleResourceDidFinishLoading(sender INSURLHandle) {
	objc.Send[struct{}](o.ID, objc.Sel("URLHandleResourceDidFinishLoading:"), sender)
}

// Sent periodically by an URL handle when new resource data becomes
// available.
//
// sender: The URL handle sending the message.
//
// newBytes: The newly available data.
//
// See: https://developer.apple.com/documentation/Foundation/NSURLHandleClient/URLHandle:resourceDataDidBecomeAvailable:
func (o NSURLHandleClientObject) URLHandleResourceDataDidBecomeAvailable(sender INSURLHandle, newBytes INSData) {
	objc.Send[struct{}](o.ID, objc.Sel("URLHandle:resourceDataDidBecomeAvailable:"), sender, newBytes)
}

// Sent when the URL handle failed to load resource data for some reason other
// than being canceled.
//
// sender: The URL handle sending the message.
//
// reason: A human-readable, localized string describing why the load failed.
//
// See: https://developer.apple.com/documentation/Foundation/NSURLHandleClient/URLHandle:resourceDidFailLoadingWithReason:
func (o NSURLHandleClientObject) URLHandleResourceDidFailLoadingWithReason(sender INSURLHandle, reason string) {
	objc.Send[struct{}](o.ID, objc.Sel("URLHandle:resourceDidFailLoadingWithReason:"), sender, objc.String(reason))
}
