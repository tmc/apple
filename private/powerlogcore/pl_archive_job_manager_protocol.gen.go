// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// PLArchiveJobManager protocol.
type PLArchiveJobManager interface {
	objectivec.IObject

	// IsInterrupted protocol.
	IsInterrupted() bool

	// HandleFailureForArchiveEntry protocol.
	HandleFailureForArchiveEntry(failure int64, entry objectivec.IObject)
}

// PLArchiveJobManagerObject wraps an existing Objective-C object that conforms to the PLArchiveJobManager protocol.
type PLArchiveJobManagerObject struct {
	objectivec.Object
}

func (o PLArchiveJobManagerObject) BaseObject() objectivec.Object {
	return o.Object
}

// PLArchiveJobManagerObjectFromID constructs a [PLArchiveJobManagerObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func PLArchiveJobManagerObjectFromID(id objc.ID) PLArchiveJobManagerObject {
	return PLArchiveJobManagerObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o PLArchiveJobManagerObject) IsInterrupted() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isInterrupted"))
	return rv
}
func (o PLArchiveJobManagerObject) HandleFailureForArchiveEntry(failure int64, entry objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("handleFailure:forArchiveEntry:"), failure, entry)
}
