// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTTapLocal] class.
var (
	_DTTapLocalClass     DTTapLocalClass
	_DTTapLocalClassOnce sync.Once
)

func getDTTapLocalClass() DTTapLocalClass {
	_DTTapLocalClassOnce.Do(func() {
		_DTTapLocalClass = DTTapLocalClass{class: objc.GetClass("DTTapLocal")}
	})
	return _DTTapLocalClass
}

// GetDTTapLocalClass returns the class object for DTTapLocal.
func GetDTTapLocalClass() DTTapLocalClass {
	return getDTTapLocalClass()
}

type DTTapLocalClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTTapLocalClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTTapLocalClass) Alloc() DTTapLocal {
	rv := objc.SendIfResponds[DTTapLocal](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTTapLocal._handleStatusMemo]
//   - [DTTapLocal.Delegate]
//   - [DTTapLocal.InitWithConfigMemoHandlerDelegate]
type DTTapLocal struct {
	DTTap
}

// DTTapLocalFromID constructs a [DTTapLocal] from an objc.ID.
func DTTapLocalFromID(id objc.ID) DTTapLocal {
	return DTTapLocal{DTTap: DTTapFromID(id)}
}

// Ensure DTTapLocal implements IDTTapLocal.
var _ IDTTapLocal = DTTapLocal{}

// An interface definition for the [DTTapLocal] class.
//
// # Methods
//
//   - [IDTTapLocal._handleStatusMemo]
//   - [IDTTapLocal.Delegate]
//   - [IDTTapLocal.InitWithConfigMemoHandlerDelegate]
type IDTTapLocal interface {
	IDTTap

	// Topic: Methods

	_handleStatusMemo(memo objectivec.IObject) objectivec.IObject
	Delegate() unsafe.Pointer
	InitWithConfigMemoHandlerDelegate(config objectivec.IObject, handler objectivec.IObject, delegate objectivec.IObject) DTTapLocal
}

// Init initializes the instance.
func (d DTTapLocal) Init() DTTapLocal {
	rv := objc.SendIfResponds[DTTapLocal](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTTapLocal) Autorelease() DTTapLocal {
	rv := objc.SendIfResponds[DTTapLocal](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTTapLocal creates a new DTTapLocal instance.
func NewDTTapLocal() DTTapLocal {
	class := getDTTapLocalClass()
	rv := objc.SendIfResponds[DTTapLocal](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTTapLocalWithConfig(config objectivec.IObject) DTTapLocal {
	instance := getDTTapLocalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfig:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTTapLocal{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:"), config)
	return DTTapLocalFromID(rv)
}

func NewDTTapLocalWithConfigMemoHandler(config objectivec.IObject, handler objectivec.IObject) DTTapLocal {
	instance := getDTTapLocalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfig:memoHandler:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTTapLocal{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:memoHandler:"), config, handler)
	return DTTapLocalFromID(rv)
}

func NewDTTapLocalWithConfigMemoHandlerDelegate(config objectivec.IObject, handler objectivec.IObject, delegate objectivec.IObject) DTTapLocal {
	instance := getDTTapLocalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfig:memoHandler:delegate:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTTapLocal{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:memoHandler:delegate:"), config, handler, delegate)
	return DTTapLocalFromID(rv)
}

func (d DTTapLocal) _handleStatusMemo(memo objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_handleStatusMemo:"), memo)
	return objectivec.Object{ID: rv}
}

// HandleStatusMemo is an exported wrapper for the private method _handleStatusMemo.
func (d DTTapLocal) HandleStatusMemo(memo objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_handleStatusMemo:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleStatusMemo:"}
		return nil, err
	}
	return d._handleStatusMemo(memo), nil
}

// CanHandleStatusMemo reports whether the receiver responds to the private selector _handleStatusMemo:.
func (d DTTapLocal) CanHandleStatusMemo() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_handleStatusMemo:"))
}
func (d DTTapLocal) InitWithConfigMemoHandlerDelegate(config objectivec.IObject, handler objectivec.IObject, delegate objectivec.IObject) DTTapLocal {
	rv := objc.SendIfResponds[DTTapLocal](d.ID, objc.Sel("initWithConfig:memoHandler:delegate:"), config, handler, delegate)
	return rv
}

func (d DTTapLocal) Delegate() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("delegate"))
	return rv
}
