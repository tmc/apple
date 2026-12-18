// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTTapMessageHandlerArchiver] class.
var (
	_DTTapMessageHandlerArchiverClass     DTTapMessageHandlerArchiverClass
	_DTTapMessageHandlerArchiverClassOnce sync.Once
)

func getDTTapMessageHandlerArchiverClass() DTTapMessageHandlerArchiverClass {
	_DTTapMessageHandlerArchiverClassOnce.Do(func() {
		_DTTapMessageHandlerArchiverClass = DTTapMessageHandlerArchiverClass{class: objc.GetClass("DTTapMessageHandlerArchiver")}
	})
	return _DTTapMessageHandlerArchiverClass
}

// GetDTTapMessageHandlerArchiverClass returns the class object for DTTapMessageHandlerArchiver.
func GetDTTapMessageHandlerArchiverClass() DTTapMessageHandlerArchiverClass {
	return getDTTapMessageHandlerArchiverClass()
}

type DTTapMessageHandlerArchiverClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTTapMessageHandlerArchiverClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTTapMessageHandlerArchiverClass) Alloc() DTTapMessageHandlerArchiver {
	rv := objc.SendIfResponds[DTTapMessageHandlerArchiver](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTTapMessageHandlerArchiver._helperConnectionError]
//   - [DTTapMessageHandlerArchiver.InitWithConfigArchiveURL]
//   - [DTTapMessageHandlerArchiver.DebugDescription]
//   - [DTTapMessageHandlerArchiver.Description]
//   - [DTTapMessageHandlerArchiver.Hash]
//   - [DTTapMessageHandlerArchiver.Superclass]
type DTTapMessageHandlerArchiver struct {
	DTTapMessageHandler
}

// DTTapMessageHandlerArchiverFromID constructs a [DTTapMessageHandlerArchiver] from an objc.ID.
func DTTapMessageHandlerArchiverFromID(id objc.ID) DTTapMessageHandlerArchiver {
	return DTTapMessageHandlerArchiver{DTTapMessageHandler: DTTapMessageHandlerFromID(id)}
}

// Ensure DTTapMessageHandlerArchiver implements IDTTapMessageHandlerArchiver.
var _ IDTTapMessageHandlerArchiver = DTTapMessageHandlerArchiver{}

// An interface definition for the [DTTapMessageHandlerArchiver] class.
//
// # Methods
//
//   - [IDTTapMessageHandlerArchiver._helperConnectionError]
//   - [IDTTapMessageHandlerArchiver.InitWithConfigArchiveURL]
//   - [IDTTapMessageHandlerArchiver.DebugDescription]
//   - [IDTTapMessageHandlerArchiver.Description]
//   - [IDTTapMessageHandlerArchiver.Hash]
//   - [IDTTapMessageHandlerArchiver.Superclass]
type IDTTapMessageHandlerArchiver interface {
	IDTTapMessageHandler

	// Topic: Methods

	_helperConnectionError()
	InitWithConfigArchiveURL(config objectivec.IObject, url foundation.NSURL) DTTapMessageHandlerArchiver
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTTapMessageHandlerArchiver) Init() DTTapMessageHandlerArchiver {
	rv := objc.SendIfResponds[DTTapMessageHandlerArchiver](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTTapMessageHandlerArchiver) Autorelease() DTTapMessageHandlerArchiver {
	rv := objc.SendIfResponds[DTTapMessageHandlerArchiver](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTTapMessageHandlerArchiver creates a new DTTapMessageHandlerArchiver instance.
func NewDTTapMessageHandlerArchiver() DTTapMessageHandlerArchiver {
	class := getDTTapMessageHandlerArchiverClass()
	rv := objc.SendIfResponds[DTTapMessageHandlerArchiver](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTTapMessageHandlerArchiverWithConfig(config objectivec.IObject) DTTapMessageHandlerArchiver {
	instance := getDTTapMessageHandlerArchiverClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfig:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTTapMessageHandlerArchiver{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:"), config)
	return DTTapMessageHandlerArchiverFromID(rv)
}

func NewDTTapMessageHandlerArchiverWithConfigArchiveURL(config objectivec.IObject, url foundation.NSURL) DTTapMessageHandlerArchiver {
	instance := getDTTapMessageHandlerArchiverClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfig:archiveURL:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTTapMessageHandlerArchiver{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:archiveURL:"), config, url)
	return DTTapMessageHandlerArchiverFromID(rv)
}

func (d DTTapMessageHandlerArchiver) _helperConnectionError() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_helperConnectionError"))
}

// HelperConnectionError is an exported wrapper for the private method _helperConnectionError.
func (d DTTapMessageHandlerArchiver) HelperConnectionError() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_helperConnectionError")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_helperConnectionError"}
		return err
	}
	d._helperConnectionError()
	return nil
}

// CanHelperConnectionError reports whether the receiver responds to the private selector _helperConnectionError.
func (d DTTapMessageHandlerArchiver) CanHelperConnectionError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_helperConnectionError"))
}
func (d DTTapMessageHandlerArchiver) InitWithConfigArchiveURL(config objectivec.IObject, url foundation.NSURL) DTTapMessageHandlerArchiver {
	rv := objc.SendIfResponds[DTTapMessageHandlerArchiver](d.ID, objc.Sel("initWithConfig:archiveURL:"), config, url)
	return rv
}

func (d DTTapMessageHandlerArchiver) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTTapMessageHandlerArchiver) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTTapMessageHandlerArchiver) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTTapMessageHandlerArchiver) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
