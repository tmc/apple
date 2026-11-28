// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUProcessLedger] class.
var (
	_DvtVMUProcessLedgerClass     DvtVMUProcessLedgerClass
	_DvtVMUProcessLedgerClassOnce sync.Once
)

func getDvtVMUProcessLedgerClass() DvtVMUProcessLedgerClass {
	_DvtVMUProcessLedgerClassOnce.Do(func() {
		_DvtVMUProcessLedgerClass = DvtVMUProcessLedgerClass{class: objc.GetClass("DVT_VMUProcessLedger")}
	})
	return _DvtVMUProcessLedgerClass
}

// GetDvtVMUProcessLedgerClass returns the class object for DVT_VMUProcessLedger.
func GetDvtVMUProcessLedgerClass() DvtVMUProcessLedgerClass {
	return getDvtVMUProcessLedgerClass()
}

type DvtVMUProcessLedgerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUProcessLedgerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUProcessLedgerClass) Alloc() DvtVMUProcessLedger {
	rv := objc.SendIfResponds[DvtVMUProcessLedger](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DvtVMUProcessLedger struct {
	objectivec.Object
}

// DvtVMUProcessLedgerFromID constructs a [DvtVMUProcessLedger] from an objc.ID.
func DvtVMUProcessLedgerFromID(id objc.ID) DvtVMUProcessLedger {
	return DvtVMUProcessLedger{objectivec.Object{ID: id}}
}

// DVT_VMUProcessLedgerFromID is an alias for [DvtVMUProcessLedgerFromID] for cross-framework compatibility.
func DVT_VMUProcessLedgerFromID(id objc.ID) DvtVMUProcessLedger { return DvtVMUProcessLedgerFromID(id) }

// Ensure DvtVMUProcessLedger implements IDvtVMUProcessLedger.
var _ IDvtVMUProcessLedger = DvtVMUProcessLedger{}

// An interface definition for the [DvtVMUProcessLedger] class.
type IDvtVMUProcessLedger interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d DvtVMUProcessLedger) Init() DvtVMUProcessLedger {
	rv := objc.SendIfResponds[DvtVMUProcessLedger](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUProcessLedger) Autorelease() DvtVMUProcessLedger {
	rv := objc.SendIfResponds[DvtVMUProcessLedger](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUProcessLedger creates a new DvtVMUProcessLedger instance.
func NewDvtVMUProcessLedger() DvtVMUProcessLedger {
	class := getDvtVMUProcessLedgerClass()
	rv := objc.SendIfResponds[DvtVMUProcessLedger](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_DvtVMUProcessLedgerClass DvtVMUProcessLedgerClass) _getProcessLedgerDictFromCrashInfoDataSize(info uint64, size uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUProcessLedgerClass.class), objc.Sel("_getProcessLedgerDictFromCrashInfo:DataSize:"), info, size)
	return objectivec.Object{ID: rv}
}

// GetProcessLedgerDictFromCrashInfoDataSize is an exported wrapper for the private method _getProcessLedgerDictFromCrashInfoDataSize.
func (_DvtVMUProcessLedgerClass DvtVMUProcessLedgerClass) GetProcessLedgerDictFromCrashInfoDataSize(info uint64, size uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_DvtVMUProcessLedgerClass.class), objc.Sel("_getProcessLedgerDictFromCrashInfo:DataSize:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_getProcessLedgerDictFromCrashInfo:DataSize:"}
		return nil, err
	}
	return _DvtVMUProcessLedgerClass._getProcessLedgerDictFromCrashInfoDataSize(info, size), nil
}

// CanGetProcessLedgerDictFromCrashInfoDataSize reports whether the receiver responds to the private selector _getProcessLedgerDictFromCrashInfo:DataSize:.
func (_DvtVMUProcessLedgerClass DvtVMUProcessLedgerClass) CanGetProcessLedgerDictFromCrashInfoDataSize() bool {
	return objc.RespondsToSelector(objc.ID(_DvtVMUProcessLedgerClass.class), objc.Sel("_getProcessLedgerDictFromCrashInfo:DataSize:"))
}
func (_DvtVMUProcessLedgerClass DvtVMUProcessLedgerClass) _getProcessLedgerDictFromKernelLedger(ledger int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUProcessLedgerClass.class), objc.Sel("_getProcessLedgerDictFromKernelLedger:"), ledger)
	return objectivec.Object{ID: rv}
}

// GetProcessLedgerDictFromKernelLedger is an exported wrapper for the private method _getProcessLedgerDictFromKernelLedger.
func (_DvtVMUProcessLedgerClass DvtVMUProcessLedgerClass) GetProcessLedgerDictFromKernelLedger(ledger int32) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_DvtVMUProcessLedgerClass.class), objc.Sel("_getProcessLedgerDictFromKernelLedger:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_getProcessLedgerDictFromKernelLedger:"}
		return nil, err
	}
	return _DvtVMUProcessLedgerClass._getProcessLedgerDictFromKernelLedger(ledger), nil
}

// CanGetProcessLedgerDictFromKernelLedger reports whether the receiver responds to the private selector _getProcessLedgerDictFromKernelLedger:.
func (_DvtVMUProcessLedgerClass DvtVMUProcessLedgerClass) CanGetProcessLedgerDictFromKernelLedger() bool {
	return objc.RespondsToSelector(objc.ID(_DvtVMUProcessLedgerClass.class), objc.Sel("_getProcessLedgerDictFromKernelLedger:"))
}
func (_DvtVMUProcessLedgerClass DvtVMUProcessLedgerClass) _getProcessLedgerForCore(core objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUProcessLedgerClass.class), objc.Sel("_getProcessLedgerForCore:"), core)
	return objectivec.Object{ID: rv}
}

// GetProcessLedgerForCore is an exported wrapper for the private method _getProcessLedgerForCore.
func (_DvtVMUProcessLedgerClass DvtVMUProcessLedgerClass) GetProcessLedgerForCore(core objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_DvtVMUProcessLedgerClass.class), objc.Sel("_getProcessLedgerForCore:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_getProcessLedgerForCore:"}
		return nil, err
	}
	return _DvtVMUProcessLedgerClass._getProcessLedgerForCore(core), nil
}

// CanGetProcessLedgerForCore reports whether the receiver responds to the private selector _getProcessLedgerForCore:.
func (_DvtVMUProcessLedgerClass DvtVMUProcessLedgerClass) CanGetProcessLedgerForCore() bool {
	return objc.RespondsToSelector(objc.ID(_DvtVMUProcessLedgerClass.class), objc.Sel("_getProcessLedgerForCore:"))
}
func (_DvtVMUProcessLedgerClass DvtVMUProcessLedgerClass) LedgerForVMUTask(vMUTask objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUProcessLedgerClass.class), objc.Sel("ledgerForVMUTask:"), vMUTask)
	return objectivec.Object{ID: rv}
}
