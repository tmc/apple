// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUSymbolStore] class.
var (
	_DvtVMUSymbolStoreClass     DvtVMUSymbolStoreClass
	_DvtVMUSymbolStoreClassOnce sync.Once
)

func getDvtVMUSymbolStoreClass() DvtVMUSymbolStoreClass {
	_DvtVMUSymbolStoreClassOnce.Do(func() {
		_DvtVMUSymbolStoreClass = DvtVMUSymbolStoreClass{class: objc.GetClass("DVT_VMUSymbolStore")}
	})
	return _DvtVMUSymbolStoreClass
}

// GetDvtVMUSymbolStoreClass returns the class object for DVT_VMUSymbolStore.
func GetDvtVMUSymbolStoreClass() DvtVMUSymbolStoreClass {
	return getDvtVMUSymbolStoreClass()
}

type DvtVMUSymbolStoreClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUSymbolStoreClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUSymbolStoreClass) Alloc() DvtVMUSymbolStore {
	rv := objc.SendIfResponds[DvtVMUSymbolStore](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUSymbolStore._createResymbolicatedSignature]
//   - [DvtVMUSymbolStore._createSymbolicatorSignature]
//   - [DvtVMUSymbolStore._extractAddressesFromSymbolicator]
//   - [DvtVMUSymbolStore._flagSymbolOwnersForResymbolication]
//   - [DvtVMUSymbolStore._getDsymPathsForUUIDsAndReportProgress]
//   - [DvtVMUSymbolStore._groupAddressTrackerByUuid]
//   - [DvtVMUSymbolStore._readContentsOfDsymFileError]
//   - [DvtVMUSymbolStore._refillSymbolOwnersWithDataAndReportProgress]
//   - [DvtVMUSymbolStore.AddAddressOrigin]
//   - [DvtVMUSymbolStore.AddBacktraceOrigin]
//   - [DvtVMUSymbolStore.EncodeWithCoder]
//   - [DvtVMUSymbolStore.Graph]
//   - [DvtVMUSymbolStore.SetGraph]
//   - [DvtVMUSymbolStore.ResymbolicateWithDsymPathLibraryNamesAllProgressShowDebugInfoError]
//   - [DvtVMUSymbolStore.Symbolicator]
//   - [DvtVMUSymbolStore.InitWithCoder]
//   - [DvtVMUSymbolStore.InitWithSymbolicatorDebugTimer]
type DvtVMUSymbolStore struct {
	objectivec.Object
}

// DvtVMUSymbolStoreFromID constructs a [DvtVMUSymbolStore] from an objc.ID.
func DvtVMUSymbolStoreFromID(id objc.ID) DvtVMUSymbolStore {
	return DvtVMUSymbolStore{objectivec.Object{ID: id}}
}

// DVT_VMUSymbolStoreFromID is an alias for [DvtVMUSymbolStoreFromID] for cross-framework compatibility.
func DVT_VMUSymbolStoreFromID(id objc.ID) DvtVMUSymbolStore { return DvtVMUSymbolStoreFromID(id) }

// Ensure DvtVMUSymbolStore implements IDvtVMUSymbolStore.
var _ IDvtVMUSymbolStore = DvtVMUSymbolStore{}

// An interface definition for the [DvtVMUSymbolStore] class.
//
// # Methods
//
//   - [IDvtVMUSymbolStore._createResymbolicatedSignature]
//   - [IDvtVMUSymbolStore._createSymbolicatorSignature]
//   - [IDvtVMUSymbolStore._extractAddressesFromSymbolicator]
//   - [IDvtVMUSymbolStore._flagSymbolOwnersForResymbolication]
//   - [IDvtVMUSymbolStore._getDsymPathsForUUIDsAndReportProgress]
//   - [IDvtVMUSymbolStore._groupAddressTrackerByUuid]
//   - [IDvtVMUSymbolStore._readContentsOfDsymFileError]
//   - [IDvtVMUSymbolStore._refillSymbolOwnersWithDataAndReportProgress]
//   - [IDvtVMUSymbolStore.AddAddressOrigin]
//   - [IDvtVMUSymbolStore.AddBacktraceOrigin]
//   - [IDvtVMUSymbolStore.EncodeWithCoder]
//   - [IDvtVMUSymbolStore.Graph]
//   - [IDvtVMUSymbolStore.SetGraph]
//   - [IDvtVMUSymbolStore.ResymbolicateWithDsymPathLibraryNamesAllProgressShowDebugInfoError]
//   - [IDvtVMUSymbolStore.Symbolicator]
//   - [IDvtVMUSymbolStore.InitWithCoder]
//   - [IDvtVMUSymbolStore.InitWithSymbolicatorDebugTimer]
type IDvtVMUSymbolStore interface {
	objectivec.IObject

	// Topic: Methods

	_createResymbolicatedSignature() objectivec.IObject
	_createSymbolicatorSignature() objectivec.IObject
	_extractAddressesFromSymbolicator()
	_flagSymbolOwnersForResymbolication()
	_getDsymPathsForUUIDsAndReportProgress(uUIDs objectivec.IObject, progress objectivec.IObject) bool
	_groupAddressTrackerByUuid()
	_readContentsOfDsymFileError(file objectivec.IObject) (bool, error)
	_refillSymbolOwnersWithDataAndReportProgress(progress objectivec.IObject) bool
	AddAddressOrigin(address uint64, origin int32)
	AddBacktraceOrigin(backtrace objectivec.IObject, origin int32)
	EncodeWithCoder(coder foundation.INSCoder)
	Graph() IDvtVMUProcessObjectGraph
	SetGraph(value IDvtVMUProcessObjectGraph)
	ResymbolicateWithDsymPathLibraryNamesAllProgressShowDebugInfoError(path objectivec.IObject, names objectivec.IObject, all bool, progress objectivec.IObject, info bool) (bool, error)
	Symbolicator() CSTypeRef
	InitWithCoder(coder foundation.INSCoder) DvtVMUSymbolStore
	InitWithSymbolicatorDebugTimer(symbolicator CSTypeRef, timer objectivec.IObject) DvtVMUSymbolStore
}

// Init initializes the instance.
func (d DvtVMUSymbolStore) Init() DvtVMUSymbolStore {
	rv := objc.SendIfResponds[DvtVMUSymbolStore](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUSymbolStore) Autorelease() DvtVMUSymbolStore {
	rv := objc.SendIfResponds[DvtVMUSymbolStore](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUSymbolStore creates a new DvtVMUSymbolStore instance.
func NewDvtVMUSymbolStore() DvtVMUSymbolStore {
	class := getDvtVMUSymbolStoreClass()
	rv := objc.SendIfResponds[DvtVMUSymbolStore](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUSymbolStoreWithCoder(coder objectivec.IObject) DvtVMUSymbolStore {
	instance := getDvtVMUSymbolStoreClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUSymbolStore{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DvtVMUSymbolStoreFromID(rv)
}

func NewDvtVMUSymbolStoreWithSymbolicatorDebugTimer(symbolicator CSTypeRef, timer objectivec.IObject) DvtVMUSymbolStore {
	instance := getDvtVMUSymbolStoreClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSymbolicator:debugTimer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUSymbolStore{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSymbolicator:debugTimer:"), symbolicator, timer)
	return DvtVMUSymbolStoreFromID(rv)
}

func (d DvtVMUSymbolStore) _createResymbolicatedSignature() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_createResymbolicatedSignature"))
	return objectivec.Object{ID: rv}
}

// CreateResymbolicatedSignature is an exported wrapper for the private method _createResymbolicatedSignature.
func (d DvtVMUSymbolStore) CreateResymbolicatedSignature() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_createResymbolicatedSignature")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_createResymbolicatedSignature"}
		return nil, err
	}
	return d._createResymbolicatedSignature(), nil
}

// CanCreateResymbolicatedSignature reports whether the receiver responds to the private selector _createResymbolicatedSignature.
func (d DvtVMUSymbolStore) CanCreateResymbolicatedSignature() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_createResymbolicatedSignature"))
}
func (d DvtVMUSymbolStore) _createSymbolicatorSignature() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_createSymbolicatorSignature"))
	return objectivec.Object{ID: rv}
}

// CreateSymbolicatorSignature is an exported wrapper for the private method _createSymbolicatorSignature.
func (d DvtVMUSymbolStore) CreateSymbolicatorSignature() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_createSymbolicatorSignature")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_createSymbolicatorSignature"}
		return nil, err
	}
	return d._createSymbolicatorSignature(), nil
}

// CanCreateSymbolicatorSignature reports whether the receiver responds to the private selector _createSymbolicatorSignature.
func (d DvtVMUSymbolStore) CanCreateSymbolicatorSignature() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_createSymbolicatorSignature"))
}
func (d DvtVMUSymbolStore) _extractAddressesFromSymbolicator() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_extractAddressesFromSymbolicator"))
}

// ExtractAddressesFromSymbolicator is an exported wrapper for the private method _extractAddressesFromSymbolicator.
func (d DvtVMUSymbolStore) ExtractAddressesFromSymbolicator() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_extractAddressesFromSymbolicator")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_extractAddressesFromSymbolicator"}
		return err
	}
	d._extractAddressesFromSymbolicator()
	return nil
}

// CanExtractAddressesFromSymbolicator reports whether the receiver responds to the private selector _extractAddressesFromSymbolicator.
func (d DvtVMUSymbolStore) CanExtractAddressesFromSymbolicator() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_extractAddressesFromSymbolicator"))
}
func (d DvtVMUSymbolStore) _flagSymbolOwnersForResymbolication() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_flagSymbolOwnersForResymbolication"))
}

// FlagSymbolOwnersForResymbolication is an exported wrapper for the private method _flagSymbolOwnersForResymbolication.
func (d DvtVMUSymbolStore) FlagSymbolOwnersForResymbolication() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_flagSymbolOwnersForResymbolication")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_flagSymbolOwnersForResymbolication"}
		return err
	}
	d._flagSymbolOwnersForResymbolication()
	return nil
}

// CanFlagSymbolOwnersForResymbolication reports whether the receiver responds to the private selector _flagSymbolOwnersForResymbolication.
func (d DvtVMUSymbolStore) CanFlagSymbolOwnersForResymbolication() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_flagSymbolOwnersForResymbolication"))
}
func (d DvtVMUSymbolStore) _getDsymPathsForUUIDsAndReportProgress(uUIDs objectivec.IObject, progress objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_getDsymPathsForUUIDs:andReportProgress:"), uUIDs, progress)
	return rv
}

// GetDsymPathsForUUIDsAndReportProgress is an exported wrapper for the private method _getDsymPathsForUUIDsAndReportProgress.
func (d DvtVMUSymbolStore) GetDsymPathsForUUIDsAndReportProgress(uUIDs objectivec.IObject, progress objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_getDsymPathsForUUIDs:andReportProgress:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_getDsymPathsForUUIDs:andReportProgress:"}
		return false, err
	}
	return d._getDsymPathsForUUIDsAndReportProgress(uUIDs, progress), nil
}

// CanGetDsymPathsForUUIDsAndReportProgress reports whether the receiver responds to the private selector _getDsymPathsForUUIDs:andReportProgress:.
func (d DvtVMUSymbolStore) CanGetDsymPathsForUUIDsAndReportProgress() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_getDsymPathsForUUIDs:andReportProgress:"))
}
func (d DvtVMUSymbolStore) _groupAddressTrackerByUuid() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_groupAddressTrackerByUuid"))
}

// GroupAddressTrackerByUuid is an exported wrapper for the private method _groupAddressTrackerByUuid.
func (d DvtVMUSymbolStore) GroupAddressTrackerByUuid() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_groupAddressTrackerByUuid")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_groupAddressTrackerByUuid"}
		return err
	}
	d._groupAddressTrackerByUuid()
	return nil
}

// CanGroupAddressTrackerByUuid reports whether the receiver responds to the private selector _groupAddressTrackerByUuid.
func (d DvtVMUSymbolStore) CanGroupAddressTrackerByUuid() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_groupAddressTrackerByUuid"))
}
func (d DvtVMUSymbolStore) _readContentsOfDsymFileError(file objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_readContentsOfDsymFile:error:"), file, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_readContentsOfDsymFile:error: returned NO with nil NSError")
	}
	return rv, nil

}

// ReadContentsOfDsymFileError is an exported wrapper for the private method _readContentsOfDsymFileError.
func (d DvtVMUSymbolStore) ReadContentsOfDsymFileError(file objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_readContentsOfDsymFile:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_readContentsOfDsymFile:error:"}
		return false, err
	}
	return d._readContentsOfDsymFileError(file)
}

// CanReadContentsOfDsymFileError reports whether the receiver responds to the private selector _readContentsOfDsymFile:error:.
func (d DvtVMUSymbolStore) CanReadContentsOfDsymFileError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_readContentsOfDsymFile:error:"))
}
func (d DvtVMUSymbolStore) _refillSymbolOwnersWithDataAndReportProgress(progress objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_refillSymbolOwnersWithDataAndReportProgress:"), progress)
	return rv
}

// RefillSymbolOwnersWithDataAndReportProgress is an exported wrapper for the private method _refillSymbolOwnersWithDataAndReportProgress.
func (d DvtVMUSymbolStore) RefillSymbolOwnersWithDataAndReportProgress(progress objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_refillSymbolOwnersWithDataAndReportProgress:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_refillSymbolOwnersWithDataAndReportProgress:"}
		return false, err
	}
	return d._refillSymbolOwnersWithDataAndReportProgress(progress), nil
}

// CanRefillSymbolOwnersWithDataAndReportProgress reports whether the receiver responds to the private selector _refillSymbolOwnersWithDataAndReportProgress:.
func (d DvtVMUSymbolStore) CanRefillSymbolOwnersWithDataAndReportProgress() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_refillSymbolOwnersWithDataAndReportProgress:"))
}
func (d DvtVMUSymbolStore) AddAddressOrigin(address uint64, origin int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addAddress:origin:"), address, origin)
}
func (d DvtVMUSymbolStore) AddBacktraceOrigin(backtrace objectivec.IObject, origin int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addBacktrace:origin:"), backtrace, origin)
}
func (d DvtVMUSymbolStore) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DvtVMUSymbolStore) ResymbolicateWithDsymPathLibraryNamesAllProgressShowDebugInfoError(path objectivec.IObject, names objectivec.IObject, all bool, progress objectivec.IObject, info bool) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("resymbolicateWithDsymPath:libraryNames:all:progress:showDebugInfo:error:"), path, names, all, progress, info, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("resymbolicateWithDsymPath:libraryNames:all:progress:showDebugInfo:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DvtVMUSymbolStore) InitWithCoder(coder foundation.INSCoder) DvtVMUSymbolStore {
	rv := objc.SendIfResponds[DvtVMUSymbolStore](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (d DvtVMUSymbolStore) InitWithSymbolicatorDebugTimer(symbolicator CSTypeRef, timer objectivec.IObject) DvtVMUSymbolStore {
	rv := objc.SendIfResponds[DvtVMUSymbolStore](d.ID, objc.Sel("initWithSymbolicator:debugTimer:"), symbolicator, timer)
	return rv
}

func (_DvtVMUSymbolStoreClass DvtVMUSymbolStoreClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DvtVMUSymbolStoreClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DvtVMUSymbolStore) Graph() IDvtVMUProcessObjectGraph {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("graph"))
	return DvtVMUProcessObjectGraphFromID(objc.ID(rv))
}
func (d DvtVMUSymbolStore) SetGraph(value IDvtVMUProcessObjectGraph) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setGraph:"), value)
}
func (d DvtVMUSymbolStore) Symbolicator() CSTypeRef {
	rv := objc.SendIfResponds[CSTypeRef](d.ID, objc.Sel("symbolicator"))
	return CSTypeRef(rv)
}
