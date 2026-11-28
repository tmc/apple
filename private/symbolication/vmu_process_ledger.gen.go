// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUProcessLedger] class.
var (
	_VMUProcessLedgerClass     VMUProcessLedgerClass
	_VMUProcessLedgerClassOnce sync.Once
)

func getVMUProcessLedgerClass() VMUProcessLedgerClass {
	_VMUProcessLedgerClassOnce.Do(func() {
		_VMUProcessLedgerClass = VMUProcessLedgerClass{class: objc.GetClass("VMUProcessLedger")}
	})
	return _VMUProcessLedgerClass
}

// GetVMUProcessLedgerClass returns the class object for VMUProcessLedger.
func GetVMUProcessLedgerClass() VMUProcessLedgerClass {
	return getVMUProcessLedgerClass()
}

type VMUProcessLedgerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUProcessLedgerClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUProcessLedgerClass) Alloc() VMUProcessLedger {
	rv := objc.SendIfResponds[VMUProcessLedger](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

type VMUProcessLedger struct {
	objectivec.Object
}

// VMUProcessLedgerFromID constructs a [VMUProcessLedger] from an objc.ID.
func VMUProcessLedgerFromID(id objc.ID) VMUProcessLedger {
	return VMUProcessLedger{objectivec.Object{ID: id}}
}

// Ensure VMUProcessLedger implements IVMUProcessLedger.
var _ IVMUProcessLedger = VMUProcessLedger{}

// An interface definition for the [VMUProcessLedger] class.
type IVMUProcessLedger interface {
	objectivec.IObject
}

// Init initializes the instance.
func (v VMUProcessLedger) Init() VMUProcessLedger {
	rv := objc.SendIfResponds[VMUProcessLedger](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUProcessLedger) Autorelease() VMUProcessLedger {
	rv := objc.SendIfResponds[VMUProcessLedger](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUProcessLedger creates a new VMUProcessLedger instance.
func NewVMUProcessLedger() VMUProcessLedger {
	class := getVMUProcessLedgerClass()
	rv := objc.SendIfResponds[VMUProcessLedger](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_VMUProcessLedgerClass VMUProcessLedgerClass) _getProcessLedgerDictFromCrashInfoDataSize(info uint64, size uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUProcessLedgerClass.class), objc.Sel("_getProcessLedgerDictFromCrashInfo:DataSize:"), info, size)
	return objectivec.Object{ID: rv}
}

// GetProcessLedgerDictFromCrashInfoDataSize is an exported wrapper for the private method _getProcessLedgerDictFromCrashInfoDataSize.
func (_VMUProcessLedgerClass VMUProcessLedgerClass) GetProcessLedgerDictFromCrashInfoDataSize(info uint64, size uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_VMUProcessLedgerClass.class), objc.Sel("_getProcessLedgerDictFromCrashInfo:DataSize:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_getProcessLedgerDictFromCrashInfo:DataSize:"}
		return nil, err
	}
	return _VMUProcessLedgerClass._getProcessLedgerDictFromCrashInfoDataSize(info, size), nil
}

// CanGetProcessLedgerDictFromCrashInfoDataSize reports whether the receiver responds to the private selector _getProcessLedgerDictFromCrashInfo:DataSize:.
func (_VMUProcessLedgerClass VMUProcessLedgerClass) CanGetProcessLedgerDictFromCrashInfoDataSize() bool {
	return objc.RespondsToSelector(objc.ID(_VMUProcessLedgerClass.class), objc.Sel("_getProcessLedgerDictFromCrashInfo:DataSize:"))
}
func (_VMUProcessLedgerClass VMUProcessLedgerClass) _getProcessLedgerDictFromKernelLedger(ledger int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUProcessLedgerClass.class), objc.Sel("_getProcessLedgerDictFromKernelLedger:"), ledger)
	return objectivec.Object{ID: rv}
}

// GetProcessLedgerDictFromKernelLedger is an exported wrapper for the private method _getProcessLedgerDictFromKernelLedger.
func (_VMUProcessLedgerClass VMUProcessLedgerClass) GetProcessLedgerDictFromKernelLedger(ledger int32) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_VMUProcessLedgerClass.class), objc.Sel("_getProcessLedgerDictFromKernelLedger:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_getProcessLedgerDictFromKernelLedger:"}
		return nil, err
	}
	return _VMUProcessLedgerClass._getProcessLedgerDictFromKernelLedger(ledger), nil
}

// CanGetProcessLedgerDictFromKernelLedger reports whether the receiver responds to the private selector _getProcessLedgerDictFromKernelLedger:.
func (_VMUProcessLedgerClass VMUProcessLedgerClass) CanGetProcessLedgerDictFromKernelLedger() bool {
	return objc.RespondsToSelector(objc.ID(_VMUProcessLedgerClass.class), objc.Sel("_getProcessLedgerDictFromKernelLedger:"))
}
func (_VMUProcessLedgerClass VMUProcessLedgerClass) _getProcessLedgerForCore(core objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUProcessLedgerClass.class), objc.Sel("_getProcessLedgerForCore:"), core)
	return objectivec.Object{ID: rv}
}

// GetProcessLedgerForCore is an exported wrapper for the private method _getProcessLedgerForCore.
func (_VMUProcessLedgerClass VMUProcessLedgerClass) GetProcessLedgerForCore(core objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_VMUProcessLedgerClass.class), objc.Sel("_getProcessLedgerForCore:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_getProcessLedgerForCore:"}
		return nil, err
	}
	return _VMUProcessLedgerClass._getProcessLedgerForCore(core), nil
}

// CanGetProcessLedgerForCore reports whether the receiver responds to the private selector _getProcessLedgerForCore:.
func (_VMUProcessLedgerClass VMUProcessLedgerClass) CanGetProcessLedgerForCore() bool {
	return objc.RespondsToSelector(objc.ID(_VMUProcessLedgerClass.class), objc.Sel("_getProcessLedgerForCore:"))
}
func (_VMUProcessLedgerClass VMUProcessLedgerClass) LedgerForVMUTask(vMUTask objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUProcessLedgerClass.class), objc.Sel("ledgerForVMUTask:"), vMUTask)
	return objectivec.Object{ID: rv}
}
