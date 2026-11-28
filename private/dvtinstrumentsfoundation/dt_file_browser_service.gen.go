// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTFileBrowserService] class.
var (
	_DTFileBrowserServiceClass     DTFileBrowserServiceClass
	_DTFileBrowserServiceClassOnce sync.Once
)

func getDTFileBrowserServiceClass() DTFileBrowserServiceClass {
	_DTFileBrowserServiceClassOnce.Do(func() {
		_DTFileBrowserServiceClass = DTFileBrowserServiceClass{class: objc.GetClass("DTFileBrowserService")}
	})
	return _DTFileBrowserServiceClass
}

// GetDTFileBrowserServiceClass returns the class object for DTFileBrowserService.
func GetDTFileBrowserServiceClass() DTFileBrowserServiceClass {
	return getDTFileBrowserServiceClass()
}

type DTFileBrowserServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTFileBrowserServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTFileBrowserServiceClass) Alloc() DTFileBrowserService {
	rv := objc.SendIfResponds[DTFileBrowserService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTFileBrowserService.ContentsOfDirectoryAtPath]
//   - [DTFileBrowserService.DataFromFileAtPath]
//   - [DTFileBrowserService.EntriesAtPath]
//   - [DTFileBrowserService.EntriesInPathsArray]
//   - [DTFileBrowserService.FileExistsAtPath]
//   - [DTFileBrowserService.UpdateAttributesForItem]
//   - [DTFileBrowserService.DebugDescription]
//   - [DTFileBrowserService.Description]
//   - [DTFileBrowserService.Hash]
//   - [DTFileBrowserService.Superclass]
type DTFileBrowserService struct {
	objectivec.Object
}

// DTFileBrowserServiceFromID constructs a [DTFileBrowserService] from an objc.ID.
func DTFileBrowserServiceFromID(id objc.ID) DTFileBrowserService {
	return DTFileBrowserService{objectivec.Object{ID: id}}
}

// NOTE: DTFileBrowserService embeds objectivec.Object because the parent type is
// unavailable, but IDTFileBrowserService embeds IDTXService, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DTFileBrowserService] class.
//
// # Methods
//
//   - [IDTFileBrowserService.ContentsOfDirectoryAtPath]
//   - [IDTFileBrowserService.DataFromFileAtPath]
//   - [IDTFileBrowserService.EntriesAtPath]
//   - [IDTFileBrowserService.EntriesInPathsArray]
//   - [IDTFileBrowserService.FileExistsAtPath]
//   - [IDTFileBrowserService.UpdateAttributesForItem]
//   - [IDTFileBrowserService.DebugDescription]
//   - [IDTFileBrowserService.Description]
//   - [IDTFileBrowserService.Hash]
//   - [IDTFileBrowserService.Superclass]
type IDTFileBrowserService interface {
	IDTXService

	// Topic: Methods

	ContentsOfDirectoryAtPath(path objectivec.IObject) objectivec.IObject
	DataFromFileAtPath(path objectivec.IObject) objectivec.IObject
	EntriesAtPath(path objectivec.IObject) objectivec.IObject
	EntriesInPathsArray(array objectivec.IObject) objectivec.IObject
	FileExistsAtPath(path objectivec.IObject) objectivec.IObject
	UpdateAttributesForItem(item objectivec.IObject) objectivec.IObject
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTFileBrowserService) Init() DTFileBrowserService {
	rv := objc.SendIfResponds[DTFileBrowserService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTFileBrowserService) Autorelease() DTFileBrowserService {
	rv := objc.SendIfResponds[DTFileBrowserService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTFileBrowserService creates a new DTFileBrowserService instance.
func NewDTFileBrowserService() DTFileBrowserService {
	class := getDTFileBrowserServiceClass()
	rv := objc.SendIfResponds[DTFileBrowserService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTFileBrowserService) ContentsOfDirectoryAtPath(path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("contentsOfDirectoryAtPath:"), path)
	return objectivec.Object{ID: rv}
}
func (d DTFileBrowserService) DataFromFileAtPath(path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dataFromFileAtPath:"), path)
	return objectivec.Object{ID: rv}
}
func (d DTFileBrowserService) EntriesAtPath(path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("entriesAtPath:"), path)
	return objectivec.Object{ID: rv}
}
func (d DTFileBrowserService) EntriesInPathsArray(array objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("entriesInPathsArray:"), array)
	return objectivec.Object{ID: rv}
}
func (d DTFileBrowserService) FileExistsAtPath(path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("fileExistsAtPath:"), path)
	return objectivec.Object{ID: rv}
}
func (d DTFileBrowserService) UpdateAttributesForItem(item objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("updateAttributesForItem:"), item)
	return objectivec.Object{ID: rv}
}

func (_DTFileBrowserServiceClass DTFileBrowserServiceClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTFileBrowserServiceClass.class), objc.Sel("registerCapabilities:"), capabilities)
}

func (d DTFileBrowserService) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTFileBrowserService) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTFileBrowserService) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTFileBrowserService) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
