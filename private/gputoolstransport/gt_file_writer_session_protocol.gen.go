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

	// Finish protocol.
	Finish(finish *objc.ID) bool

	// SessionWithFileEntriesRelativeToURLOptionsError protocol.
	SessionWithFileEntriesRelativeToURLOptionsError(entries objectivec.IObject, url foundation.NSURL, options objectivec.IObject) (objectivec.IObject, error)

	// WriteFileDataCompletionHandler protocol.
	WriteFileDataCompletionHandler(data objectivec.IObject, handler ErrorHandler)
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

func (o GTFileWriterSessionObject) Finish(finish *objc.ID) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("finish:"), unsafe.Pointer(finish))
	return rv
}
func (o GTFileWriterSessionObject) SessionWithFileEntriesRelativeToURLOptionsError(entries objectivec.IObject, url foundation.NSURL, options objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("sessionWithFileEntries:relativeToURL:options:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "sessionWithFileEntries:relativeToURL:options:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("sessionWithFileEntries:relativeToURL:options:error:"), entries, url, options)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o GTFileWriterSessionObject) WriteFileDataCompletionHandler(data objectivec.IObject, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("writeFileData:completionHandler:"), data, _block1)
}
