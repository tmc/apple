// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUSymbolStore] class.
var (
	_VMUSymbolStoreClass     VMUSymbolStoreClass
	_VMUSymbolStoreClassOnce sync.Once
)

func getVMUSymbolStoreClass() VMUSymbolStoreClass {
	_VMUSymbolStoreClassOnce.Do(func() {
		_VMUSymbolStoreClass = VMUSymbolStoreClass{class: objc.GetClass("VMUSymbolStore")}
	})
	return _VMUSymbolStoreClass
}

// GetVMUSymbolStoreClass returns the class object for VMUSymbolStore.
func GetVMUSymbolStoreClass() VMUSymbolStoreClass {
	return getVMUSymbolStoreClass()
}

type VMUSymbolStoreClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUSymbolStoreClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUSymbolStoreClass) Alloc() VMUSymbolStore {
	rv := objc.SendIfResponds[VMUSymbolStore](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUSymbolStore._createResymbolicatedSignature]
//   - [VMUSymbolStore._createSymbolicatorSignature]
//   - [VMUSymbolStore._extractAddressesFromSymbolicator]
//   - [VMUSymbolStore._flagSymbolOwnersForResymbolication]
//   - [VMUSymbolStore._getDsymPathsForUUIDsAndReportProgress]
//   - [VMUSymbolStore._groupAddressTrackerByUuid]
//   - [VMUSymbolStore._readContentsOfDsymFileError]
//   - [VMUSymbolStore._refillSymbolOwnersWithDataAndReportProgress]
//   - [VMUSymbolStore.AddAddressOrigin]
//   - [VMUSymbolStore.AddBacktraceOrigin]
//   - [VMUSymbolStore.EncodeWithCoder]
//   - [VMUSymbolStore.Graph]
//   - [VMUSymbolStore.SetGraph]
//   - [VMUSymbolStore.ResymbolicateWithDsymPathLibraryNamesAllProgressShowDebugInfoError]
//   - [VMUSymbolStore.Symbolicator]
//   - [VMUSymbolStore.InitWithCoder]
//   - [VMUSymbolStore.InitWithSymbolicatorDebugTimer]
type VMUSymbolStore struct {
	objectivec.Object
}

// VMUSymbolStoreFromID constructs a [VMUSymbolStore] from an objc.ID.
func VMUSymbolStoreFromID(id objc.ID) VMUSymbolStore {
	return VMUSymbolStore{objectivec.Object{ID: id}}
}

// Ensure VMUSymbolStore implements IVMUSymbolStore.
var _ IVMUSymbolStore = VMUSymbolStore{}

// An interface definition for the [VMUSymbolStore] class.
//
// # Methods
//
//   - [IVMUSymbolStore._createResymbolicatedSignature]
//   - [IVMUSymbolStore._createSymbolicatorSignature]
//   - [IVMUSymbolStore._extractAddressesFromSymbolicator]
//   - [IVMUSymbolStore._flagSymbolOwnersForResymbolication]
//   - [IVMUSymbolStore._getDsymPathsForUUIDsAndReportProgress]
//   - [IVMUSymbolStore._groupAddressTrackerByUuid]
//   - [IVMUSymbolStore._readContentsOfDsymFileError]
//   - [IVMUSymbolStore._refillSymbolOwnersWithDataAndReportProgress]
//   - [IVMUSymbolStore.AddAddressOrigin]
//   - [IVMUSymbolStore.AddBacktraceOrigin]
//   - [IVMUSymbolStore.EncodeWithCoder]
//   - [IVMUSymbolStore.Graph]
//   - [IVMUSymbolStore.SetGraph]
//   - [IVMUSymbolStore.ResymbolicateWithDsymPathLibraryNamesAllProgressShowDebugInfoError]
//   - [IVMUSymbolStore.Symbolicator]
//   - [IVMUSymbolStore.InitWithCoder]
//   - [IVMUSymbolStore.InitWithSymbolicatorDebugTimer]
type IVMUSymbolStore interface {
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
	Graph() IVMUProcessObjectGraph
	SetGraph(value IVMUProcessObjectGraph)
	ResymbolicateWithDsymPathLibraryNamesAllProgressShowDebugInfoError(path objectivec.IObject, names objectivec.IObject, all bool, progress objectivec.IObject, info bool) (bool, error)
	Symbolicator() CSTypeRef
	InitWithCoder(coder foundation.INSCoder) VMUSymbolStore
	InitWithSymbolicatorDebugTimer(symbolicator CSTypeRef, timer objectivec.IObject) VMUSymbolStore
}

// Init initializes the instance.
func (v VMUSymbolStore) Init() VMUSymbolStore {
	rv := objc.SendIfResponds[VMUSymbolStore](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUSymbolStore) Autorelease() VMUSymbolStore {
	rv := objc.SendIfResponds[VMUSymbolStore](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUSymbolStore creates a new VMUSymbolStore instance.
func NewVMUSymbolStore() VMUSymbolStore {
	class := getVMUSymbolStoreClass()
	rv := objc.SendIfResponds[VMUSymbolStore](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUSymbolStoreWithCoder(coder objectivec.IObject) VMUSymbolStore {
	instance := getVMUSymbolStoreClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUSymbolStore{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return VMUSymbolStoreFromID(rv)
}

func NewVMUSymbolStoreWithSymbolicatorDebugTimer(symbolicator CSTypeRef, timer objectivec.IObject) VMUSymbolStore {
	instance := getVMUSymbolStoreClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSymbolicator:debugTimer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUSymbolStore{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSymbolicator:debugTimer:"), symbolicator, timer)
	return VMUSymbolStoreFromID(rv)
}

func (v VMUSymbolStore) _createResymbolicatedSignature() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_createResymbolicatedSignature"))
	return objectivec.Object{ID: rv}
}

// CreateResymbolicatedSignature is an exported wrapper for the private method _createResymbolicatedSignature.
func (v VMUSymbolStore) CreateResymbolicatedSignature() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_createResymbolicatedSignature")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_createResymbolicatedSignature"}
		return nil, err
	}
	return v._createResymbolicatedSignature(), nil
}

// CanCreateResymbolicatedSignature reports whether the receiver responds to the private selector _createResymbolicatedSignature.
func (v VMUSymbolStore) CanCreateResymbolicatedSignature() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_createResymbolicatedSignature"))
}
func (v VMUSymbolStore) _createSymbolicatorSignature() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_createSymbolicatorSignature"))
	return objectivec.Object{ID: rv}
}

// CreateSymbolicatorSignature is an exported wrapper for the private method _createSymbolicatorSignature.
func (v VMUSymbolStore) CreateSymbolicatorSignature() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_createSymbolicatorSignature")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_createSymbolicatorSignature"}
		return nil, err
	}
	return v._createSymbolicatorSignature(), nil
}

// CanCreateSymbolicatorSignature reports whether the receiver responds to the private selector _createSymbolicatorSignature.
func (v VMUSymbolStore) CanCreateSymbolicatorSignature() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_createSymbolicatorSignature"))
}
func (v VMUSymbolStore) _extractAddressesFromSymbolicator() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_extractAddressesFromSymbolicator"))
}

// ExtractAddressesFromSymbolicator is an exported wrapper for the private method _extractAddressesFromSymbolicator.
func (v VMUSymbolStore) ExtractAddressesFromSymbolicator() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_extractAddressesFromSymbolicator")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_extractAddressesFromSymbolicator"}
		return err
	}
	v._extractAddressesFromSymbolicator()
	return nil
}

// CanExtractAddressesFromSymbolicator reports whether the receiver responds to the private selector _extractAddressesFromSymbolicator.
func (v VMUSymbolStore) CanExtractAddressesFromSymbolicator() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_extractAddressesFromSymbolicator"))
}
func (v VMUSymbolStore) _flagSymbolOwnersForResymbolication() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_flagSymbolOwnersForResymbolication"))
}

// FlagSymbolOwnersForResymbolication is an exported wrapper for the private method _flagSymbolOwnersForResymbolication.
func (v VMUSymbolStore) FlagSymbolOwnersForResymbolication() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_flagSymbolOwnersForResymbolication")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_flagSymbolOwnersForResymbolication"}
		return err
	}
	v._flagSymbolOwnersForResymbolication()
	return nil
}

// CanFlagSymbolOwnersForResymbolication reports whether the receiver responds to the private selector _flagSymbolOwnersForResymbolication.
func (v VMUSymbolStore) CanFlagSymbolOwnersForResymbolication() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_flagSymbolOwnersForResymbolication"))
}
func (v VMUSymbolStore) _getDsymPathsForUUIDsAndReportProgress(uUIDs objectivec.IObject, progress objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_getDsymPathsForUUIDs:andReportProgress:"), uUIDs, progress)
	return rv
}

// GetDsymPathsForUUIDsAndReportProgress is an exported wrapper for the private method _getDsymPathsForUUIDsAndReportProgress.
func (v VMUSymbolStore) GetDsymPathsForUUIDsAndReportProgress(uUIDs objectivec.IObject, progress objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_getDsymPathsForUUIDs:andReportProgress:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_getDsymPathsForUUIDs:andReportProgress:"}
		return false, err
	}
	return v._getDsymPathsForUUIDsAndReportProgress(uUIDs, progress), nil
}

// CanGetDsymPathsForUUIDsAndReportProgress reports whether the receiver responds to the private selector _getDsymPathsForUUIDs:andReportProgress:.
func (v VMUSymbolStore) CanGetDsymPathsForUUIDsAndReportProgress() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_getDsymPathsForUUIDs:andReportProgress:"))
}
func (v VMUSymbolStore) _groupAddressTrackerByUuid() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_groupAddressTrackerByUuid"))
}

// GroupAddressTrackerByUuid is an exported wrapper for the private method _groupAddressTrackerByUuid.
func (v VMUSymbolStore) GroupAddressTrackerByUuid() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_groupAddressTrackerByUuid")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_groupAddressTrackerByUuid"}
		return err
	}
	v._groupAddressTrackerByUuid()
	return nil
}

// CanGroupAddressTrackerByUuid reports whether the receiver responds to the private selector _groupAddressTrackerByUuid.
func (v VMUSymbolStore) CanGroupAddressTrackerByUuid() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_groupAddressTrackerByUuid"))
}
func (v VMUSymbolStore) _readContentsOfDsymFileError(file objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_readContentsOfDsymFile:error:"), file, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_readContentsOfDsymFile:error: returned NO with nil NSError")
	}
	return rv, nil

}

// ReadContentsOfDsymFileError is an exported wrapper for the private method _readContentsOfDsymFileError.
func (v VMUSymbolStore) ReadContentsOfDsymFileError(file objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_readContentsOfDsymFile:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_readContentsOfDsymFile:error:"}
		return false, err
	}
	return v._readContentsOfDsymFileError(file)
}

// CanReadContentsOfDsymFileError reports whether the receiver responds to the private selector _readContentsOfDsymFile:error:.
func (v VMUSymbolStore) CanReadContentsOfDsymFileError() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_readContentsOfDsymFile:error:"))
}
func (v VMUSymbolStore) _refillSymbolOwnersWithDataAndReportProgress(progress objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_refillSymbolOwnersWithDataAndReportProgress:"), progress)
	return rv
}

// RefillSymbolOwnersWithDataAndReportProgress is an exported wrapper for the private method _refillSymbolOwnersWithDataAndReportProgress.
func (v VMUSymbolStore) RefillSymbolOwnersWithDataAndReportProgress(progress objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_refillSymbolOwnersWithDataAndReportProgress:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_refillSymbolOwnersWithDataAndReportProgress:"}
		return false, err
	}
	return v._refillSymbolOwnersWithDataAndReportProgress(progress), nil
}

// CanRefillSymbolOwnersWithDataAndReportProgress reports whether the receiver responds to the private selector _refillSymbolOwnersWithDataAndReportProgress:.
func (v VMUSymbolStore) CanRefillSymbolOwnersWithDataAndReportProgress() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_refillSymbolOwnersWithDataAndReportProgress:"))
}
func (v VMUSymbolStore) AddAddressOrigin(address uint64, origin int32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("addAddress:origin:"), address, origin)
}
func (v VMUSymbolStore) AddBacktraceOrigin(backtrace objectivec.IObject, origin int32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("addBacktrace:origin:"), backtrace, origin)
}
func (v VMUSymbolStore) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (v VMUSymbolStore) ResymbolicateWithDsymPathLibraryNamesAllProgressShowDebugInfoError(path objectivec.IObject, names objectivec.IObject, all bool, progress objectivec.IObject, info bool) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("resymbolicateWithDsymPath:libraryNames:all:progress:showDebugInfo:error:"), path, names, all, progress, info, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("resymbolicateWithDsymPath:libraryNames:all:progress:showDebugInfo:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (v VMUSymbolStore) InitWithCoder(coder foundation.INSCoder) VMUSymbolStore {
	rv := objc.SendIfResponds[VMUSymbolStore](v.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (v VMUSymbolStore) InitWithSymbolicatorDebugTimer(symbolicator CSTypeRef, timer objectivec.IObject) VMUSymbolStore {
	rv := objc.SendIfResponds[VMUSymbolStore](v.ID, objc.Sel("initWithSymbolicator:debugTimer:"), symbolicator, timer)
	return rv
}

func (_VMUSymbolStoreClass VMUSymbolStoreClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_VMUSymbolStoreClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (v VMUSymbolStore) Graph() IVMUProcessObjectGraph {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("graph"))
	return VMUProcessObjectGraphFromID(objc.ID(rv))
}
func (v VMUSymbolStore) SetGraph(value IVMUProcessObjectGraph) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setGraph:"), value)
}
func (v VMUSymbolStore) Symbolicator() CSTypeRef {
	rv := objc.SendIfResponds[CSTypeRef](v.ID, objc.Sel("symbolicator"))
	return CSTypeRef(rv)
}
