// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTURLAccessProvider protocol.
type GTURLAccessProvider interface {
	objectivec.IObject

	// CopyIdentifierToDeviceCompletionHandler protocol.
	CopyIdentifierToDeviceCompletionHandler(identifier objectivec.IObject, device objectivec.IObject, handler URLErrorHandler)

	// CopyIdentifierToDeviceDirectoryCompletionHandler protocol.
	CopyIdentifierToDeviceDirectoryCompletionHandler(identifier objectivec.IObject, device objectivec.IObject, directory objectivec.IObject, handler URLErrorHandler)

	// MakeURL protocol.
	MakeURL(url foundation.NSURL) objectivec.IObject

	// SecurityScopedURLFromSandboxIDCompletionHandler protocol.
	SecurityScopedURLFromSandboxIDCompletionHandler(id objectivec.IObject, handler URLHandler)

	// TransferIdentifierToDeviceCompletionHandler protocol.
	TransferIdentifierToDeviceCompletionHandler(identifier objectivec.IObject, device objectivec.IObject, handler URLHandler)

	// UrlForPath protocol.
	UrlForPath(path objectivec.IObject) objectivec.IObject
}

// GTURLAccessProviderObject wraps an existing Objective-C object that conforms to the GTURLAccessProvider protocol.
type GTURLAccessProviderObject struct {
	objectivec.Object
}

func (o GTURLAccessProviderObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTURLAccessProviderObjectFromID constructs a [GTURLAccessProviderObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTURLAccessProviderObjectFromID(id objc.ID) GTURLAccessProviderObject {
	return GTURLAccessProviderObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTURLAccessProviderObject) CopyIdentifierToDeviceCompletionHandler(identifier objectivec.IObject, device objectivec.IObject, handler URLErrorHandler) {
	_block2, _cleanup2 := NewURLErrorBlock(handler)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("copyIdentifier:toDevice:completionHandler:"), identifier, device, _block2)
}
func (o GTURLAccessProviderObject) CopyIdentifierToDeviceDirectoryCompletionHandler(identifier objectivec.IObject, device objectivec.IObject, directory objectivec.IObject, handler URLErrorHandler) {
	_block3, _cleanup3 := NewURLErrorBlock(handler)
	defer _cleanup3()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("copyIdentifier:toDevice:directory:completionHandler:"), identifier, device, directory, _block3)
}
func (o GTURLAccessProviderObject) MakeURL(url foundation.NSURL) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("makeURL:"), url)
	return objectivec.Object{ID: rv}
}
func (o GTURLAccessProviderObject) SecurityScopedURLFromSandboxIDCompletionHandler(id objectivec.IObject, handler URLHandler) {
	_block1, _cleanup1 := NewURLBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("securityScopedURLFromSandboxID:completionHandler:"), id, _block1)
}
func (o GTURLAccessProviderObject) TransferIdentifierToDeviceCompletionHandler(identifier objectivec.IObject, device objectivec.IObject, handler URLHandler) {
	_block2, _cleanup2 := NewURLBlock(handler)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("transferIdentifier:toDevice:completionHandler:"), identifier, device, _block2)
}
func (o GTURLAccessProviderObject) UrlForPath(path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("urlForPath:"), path)
	return objectivec.Object{ID: rv}
}
