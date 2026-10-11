// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTFileWriterSession protocol.
type GTFileWriterSession interface {
	objectivec.IObject

	// SessionWithFileEntriesRelativeToURLOptionsError protocol.
	SessionWithFileEntriesRelativeToURLOptionsError(entries objectivec.IObject, url foundation.NSURL, options objectivec.IObject) (objectivec.IObject, error)

	// Finish protocol.
	Finish(finish []objectivec.IObject) bool

	// WriteFileDataCompletionHandler protocol.
	WriteFileDataCompletionHandler(data objectivec.IObject, handler unsafe.Pointer)
}

// GTFileWriterSessionObject wraps an existing Objective-C object that conforms to the GTFileWriterSession protocol.
type GTFileWriterSessionObject struct {
	objectivec.Object
}

func (o GTFileWriterSessionObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTFileWriterSessionObjectFromID constructs a [GTFileWriterSessionObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTFileWriterSessionObjectFromID(id objc.ID) GTFileWriterSessionObject {
	return GTFileWriterSessionObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTFileWriterSessionObject) SessionWithFileEntriesRelativeToURLOptionsError(entries objectivec.IObject, url foundation.NSURL, options objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("sessionWithFileEntries:relativeToURL:options:error:"), entries, url, options)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o GTFileWriterSessionObject) Finish(finish []objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("finish:"), objectivec.IObjectSliceToNSArray(finish))
	return rv
}
func (o GTFileWriterSessionObject) WriteFileDataCompletionHandler(data objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("writeFileData:completionHandler:"), data, handler)
}
