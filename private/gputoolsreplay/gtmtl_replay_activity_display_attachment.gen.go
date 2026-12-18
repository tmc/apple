// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLReplayActivityDisplayAttachment] class.
var (
	_GTMTLReplayActivityDisplayAttachmentClass     GTMTLReplayActivityDisplayAttachmentClass
	_GTMTLReplayActivityDisplayAttachmentClassOnce sync.Once
)

func getGTMTLReplayActivityDisplayAttachmentClass() GTMTLReplayActivityDisplayAttachmentClass {
	_GTMTLReplayActivityDisplayAttachmentClassOnce.Do(func() {
		_GTMTLReplayActivityDisplayAttachmentClass = GTMTLReplayActivityDisplayAttachmentClass{class: objc.GetClass("GTMTLReplayActivityDisplayAttachment")}
	})
	return _GTMTLReplayActivityDisplayAttachmentClass
}

// GetGTMTLReplayActivityDisplayAttachmentClass returns the class object for GTMTLReplayActivityDisplayAttachment.
func GetGTMTLReplayActivityDisplayAttachmentClass() GTMTLReplayActivityDisplayAttachmentClass {
	return getGTMTLReplayActivityDisplayAttachmentClass()
}

type GTMTLReplayActivityDisplayAttachmentClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLReplayActivityDisplayAttachmentClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLReplayActivityDisplayAttachmentClass) Alloc() GTMTLReplayActivityDisplayAttachment {
	rv := objc.SendIfResponds[GTMTLReplayActivityDisplayAttachment](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTMTLReplayActivityDisplayAttachment struct {
	GTMTLReplayActivity
}

// GTMTLReplayActivityDisplayAttachmentFromID constructs a [GTMTLReplayActivityDisplayAttachment] from an objc.ID.
func GTMTLReplayActivityDisplayAttachmentFromID(id objc.ID) GTMTLReplayActivityDisplayAttachment {
	return GTMTLReplayActivityDisplayAttachment{GTMTLReplayActivity: GTMTLReplayActivityFromID(id)}
}

// Ensure GTMTLReplayActivityDisplayAttachment implements IGTMTLReplayActivityDisplayAttachment.
var _ IGTMTLReplayActivityDisplayAttachment = GTMTLReplayActivityDisplayAttachment{}

// An interface definition for the [GTMTLReplayActivityDisplayAttachment] class.
type IGTMTLReplayActivityDisplayAttachment interface {
	IGTMTLReplayActivity
}

// Init initializes the instance.
func (g GTMTLReplayActivityDisplayAttachment) Init() GTMTLReplayActivityDisplayAttachment {
	rv := objc.SendIfResponds[GTMTLReplayActivityDisplayAttachment](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLReplayActivityDisplayAttachment) Autorelease() GTMTLReplayActivityDisplayAttachment {
	rv := objc.SendIfResponds[GTMTLReplayActivityDisplayAttachment](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLReplayActivityDisplayAttachment creates a new GTMTLReplayActivityDisplayAttachment instance.
func NewGTMTLReplayActivityDisplayAttachment() GTMTLReplayActivityDisplayAttachment {
	class := getGTMTLReplayActivityDisplayAttachmentClass()
	rv := objc.SendIfResponds[GTMTLReplayActivityDisplayAttachment](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLReplayActivityDisplayAttachmentWithType(type_ objectivec.IObject) GTMTLReplayActivityDisplayAttachment {
	instance := getGTMTLReplayActivityDisplayAttachmentClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithType:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLReplayActivityDisplayAttachment{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithType:"), type_)
	return GTMTLReplayActivityDisplayAttachmentFromID(rv)
}
