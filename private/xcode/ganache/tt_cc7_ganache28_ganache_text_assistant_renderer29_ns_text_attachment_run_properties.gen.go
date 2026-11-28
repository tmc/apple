// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NSTextAttachmentRunProperties] class.
var (
	_NSTextAttachmentRunPropertiesClass     NSTextAttachmentRunPropertiesClass
	_NSTextAttachmentRunPropertiesClassOnce sync.Once
)

func getNSTextAttachmentRunPropertiesClass() NSTextAttachmentRunPropertiesClass {
	_NSTextAttachmentRunPropertiesClassOnce.Do(func() {
		_NSTextAttachmentRunPropertiesClass = NSTextAttachmentRunPropertiesClass{class: objc.GetClass("_TtCC7Ganache28GanacheTextAssistantRenderer29NSTextAttachmentRunProperties")}
	})
	return _NSTextAttachmentRunPropertiesClass
}

// GetNSTextAttachmentRunPropertiesClass returns the class object for _TtCC7Ganache28GanacheTextAssistantRenderer29NSTextAttachmentRunProperties.
func GetNSTextAttachmentRunPropertiesClass() NSTextAttachmentRunPropertiesClass {
	return getNSTextAttachmentRunPropertiesClass()
}

type NSTextAttachmentRunPropertiesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSTextAttachmentRunPropertiesClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSTextAttachmentRunPropertiesClass) Alloc() NSTextAttachmentRunProperties {
	rv := objc.SendIfResponds[NSTextAttachmentRunProperties](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

type NSTextAttachmentRunProperties struct {
	objectivec.Object
}

// NSTextAttachmentRunPropertiesFromID constructs a [NSTextAttachmentRunProperties] from an objc.ID.
func NSTextAttachmentRunPropertiesFromID(id objc.ID) NSTextAttachmentRunProperties {
	return NSTextAttachmentRunProperties{objectivec.Object{ID: id}}
}

// Ensure NSTextAttachmentRunProperties implements INSTextAttachmentRunProperties.
var _ INSTextAttachmentRunProperties = NSTextAttachmentRunProperties{}

// An interface definition for the [NSTextAttachmentRunProperties] class.
type INSTextAttachmentRunProperties interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (n NSTextAttachmentRunProperties) Autorelease() NSTextAttachmentRunProperties {
	rv := objc.SendIfResponds[NSTextAttachmentRunProperties](n.ID, objc.Sel("autorelease"))
	return rv
}
