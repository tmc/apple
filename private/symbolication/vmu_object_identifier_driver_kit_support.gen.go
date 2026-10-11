// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/kernel"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUObjectIdentifierDriverKitSupport] class.
var (
	_VMUObjectIdentifierDriverKitSupportClass     VMUObjectIdentifierDriverKitSupportClass
	_VMUObjectIdentifierDriverKitSupportClassOnce sync.Once
)

func getVMUObjectIdentifierDriverKitSupportClass() VMUObjectIdentifierDriverKitSupportClass {
	_VMUObjectIdentifierDriverKitSupportClassOnce.Do(func() {
		_VMUObjectIdentifierDriverKitSupportClass = VMUObjectIdentifierDriverKitSupportClass{class: objc.GetClass("VMUObjectIdentifierDriverKitSupport")}
	})
	return _VMUObjectIdentifierDriverKitSupportClass
}

// GetVMUObjectIdentifierDriverKitSupportClass returns the class object for VMUObjectIdentifierDriverKitSupport.
func GetVMUObjectIdentifierDriverKitSupportClass() VMUObjectIdentifierDriverKitSupportClass {
	return getVMUObjectIdentifierDriverKitSupportClass()
}

type VMUObjectIdentifierDriverKitSupportClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUObjectIdentifierDriverKitSupportClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUObjectIdentifierDriverKitSupportClass) Alloc() VMUObjectIdentifierDriverKitSupport {
	rv := objc.SendIfResponds[VMUObjectIdentifierDriverKitSupport](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUObjectIdentifierDriverKitSupport.Dealloc]
//   - [VMUObjectIdentifierDriverKitSupport._fieldsFromStructureLayoutWithOffset]
//   - [VMUObjectIdentifierDriverKitSupport._fieldsOfLegacyOSObject]
//   - [VMUObjectIdentifierDriverKitSupport._fieldsOfLocalDriverKitOSObject]
//   - [VMUObjectIdentifierDriverKitSupport._fieldsOfOSObjectStartOffset]
//   - [VMUObjectIdentifierDriverKitSupport._fieldsOfRemoteDriverKitOSObject]
//   - [VMUObjectIdentifierDriverKitSupport._labelForDriverKitOSClassLoadInformationLengthRemoteAddress]
//   - [VMUObjectIdentifierDriverKitSupport._labelForDriverKitOSMetaClassLengthRemoteAddress]
//   - [VMUObjectIdentifierDriverKitSupport.ClassInfoForDriverKitMemoryLengthAtOffsetTranslatedIsaSymbolRemoteAddress]
//   - [VMUObjectIdentifierDriverKitSupport.ClassInfoForDriverKitOSClassScan]
//   - [VMUObjectIdentifierDriverKitSupport.ClassInfoForDriverKitOSMetaClass]
//   - [VMUObjectIdentifierDriverKitSupport.ClassInfoForDriverKitOSMetaClassPrivate]
//   - [VMUObjectIdentifierDriverKitSupport.DriverKitClassInfoForMemoryLengthRemoteAddress]
//   - [VMUObjectIdentifierDriverKitSupport.LabelForDriverKitMemoryLengthRemoteAddressClass]
//   - [VMUObjectIdentifierDriverKitSupport.InitWithObjectIdentifier]
type VMUObjectIdentifierDriverKitSupport struct {
	objectivec.Object
}

// VMUObjectIdentifierDriverKitSupportFromID constructs a [VMUObjectIdentifierDriverKitSupport] from an objc.ID.
func VMUObjectIdentifierDriverKitSupportFromID(id objc.ID) VMUObjectIdentifierDriverKitSupport {
	return VMUObjectIdentifierDriverKitSupport{objectivec.Object{ID: id}}
}

// Ensure VMUObjectIdentifierDriverKitSupport implements IVMUObjectIdentifierDriverKitSupport.
var _ IVMUObjectIdentifierDriverKitSupport = VMUObjectIdentifierDriverKitSupport{}

// An interface definition for the [VMUObjectIdentifierDriverKitSupport] class.
//
// # Methods
//
//   - [IVMUObjectIdentifierDriverKitSupport.Dealloc]
//   - [IVMUObjectIdentifierDriverKitSupport._fieldsFromStructureLayoutWithOffset]
//   - [IVMUObjectIdentifierDriverKitSupport._fieldsOfLegacyOSObject]
//   - [IVMUObjectIdentifierDriverKitSupport._fieldsOfLocalDriverKitOSObject]
//   - [IVMUObjectIdentifierDriverKitSupport._fieldsOfOSObjectStartOffset]
//   - [IVMUObjectIdentifierDriverKitSupport._fieldsOfRemoteDriverKitOSObject]
//   - [IVMUObjectIdentifierDriverKitSupport._labelForDriverKitOSClassLoadInformationLengthRemoteAddress]
//   - [IVMUObjectIdentifierDriverKitSupport._labelForDriverKitOSMetaClassLengthRemoteAddress]
//   - [IVMUObjectIdentifierDriverKitSupport.ClassInfoForDriverKitMemoryLengthAtOffsetTranslatedIsaSymbolRemoteAddress]
//   - [IVMUObjectIdentifierDriverKitSupport.ClassInfoForDriverKitOSClassScan]
//   - [IVMUObjectIdentifierDriverKitSupport.ClassInfoForDriverKitOSMetaClass]
//   - [IVMUObjectIdentifierDriverKitSupport.ClassInfoForDriverKitOSMetaClassPrivate]
//   - [IVMUObjectIdentifierDriverKitSupport.DriverKitClassInfoForMemoryLengthRemoteAddress]
//   - [IVMUObjectIdentifierDriverKitSupport.LabelForDriverKitMemoryLengthRemoteAddressClass]
//   - [IVMUObjectIdentifierDriverKitSupport.InitWithObjectIdentifier]
type IVMUObjectIdentifierDriverKitSupport interface {
	objectivec.IObject

	// Topic: Methods

	Dealloc()
	_fieldsFromStructureLayoutWithOffset(layout *kernel.ID, offset uint64) objectivec.IObject
	_fieldsOfLegacyOSObject(osobject objectivec.IObject) objectivec.IObject
	_fieldsOfLocalDriverKitOSObject(osobject objectivec.IObject) objectivec.IObject
	_fieldsOfOSObjectStartOffset(osobject objectivec.IObject, offset uint64) objectivec.IObject
	_fieldsOfRemoteDriverKitOSObject(osobject objectivec.IObject) objectivec.IObject
	_labelForDriverKitOSClassLoadInformationLengthRemoteAddress(information unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	_labelForDriverKitOSMetaClassLengthRemoteAddress(_class unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	ClassInfoForDriverKitMemoryLengthAtOffsetTranslatedIsaSymbolRemoteAddress(memory unsafe.Pointer, length uint64, offset uint64, isa uint64, symbol unsafe.Pointer, address uint64) objectivec.IObject
	ClassInfoForDriverKitOSClassScan() objectivec.IObject
	ClassInfoForDriverKitOSMetaClass() objectivec.IObject
	ClassInfoForDriverKitOSMetaClassPrivate() objectivec.IObject
	DriverKitClassInfoForMemoryLengthRemoteAddress(memory unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForDriverKitMemoryLengthRemoteAddressClass(memory unsafe.Pointer, length uint64, address uint64, _class objectivec.IObject) objectivec.IObject
	InitWithObjectIdentifier(identifier objectivec.IObject) VMUObjectIdentifierDriverKitSupport
}

// Init initializes the instance.
func (v VMUObjectIdentifierDriverKitSupport) Init() VMUObjectIdentifierDriverKitSupport {
	rv := objc.SendIfResponds[VMUObjectIdentifierDriverKitSupport](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUObjectIdentifierDriverKitSupport) Autorelease() VMUObjectIdentifierDriverKitSupport {
	rv := objc.SendIfResponds[VMUObjectIdentifierDriverKitSupport](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUObjectIdentifierDriverKitSupport creates a new VMUObjectIdentifierDriverKitSupport instance.
func NewVMUObjectIdentifierDriverKitSupport() VMUObjectIdentifierDriverKitSupport {
	class := getVMUObjectIdentifierDriverKitSupportClass()
	rv := objc.SendIfResponds[VMUObjectIdentifierDriverKitSupport](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUObjectIdentifierDriverKitSupportWithObjectIdentifier(identifier objectivec.IObject) VMUObjectIdentifierDriverKitSupport {
	instance := getVMUObjectIdentifierDriverKitSupportClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithObjectIdentifier:"), identifier)
	return VMUObjectIdentifierDriverKitSupportFromID(rv)
}

func (v VMUObjectIdentifierDriverKitSupport) Dealloc() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("dealloc"))
}
func (v VMUObjectIdentifierDriverKitSupport) _fieldsFromStructureLayoutWithOffset(layout *kernel.ID, offset uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_fieldsFromStructureLayout:withOffset:"), unsafe.Pointer(layout), offset)
	return objectivec.Object{ID: rv}
}

// FieldsFromStructureLayoutWithOffset is an exported wrapper for the private method _fieldsFromStructureLayoutWithOffset.
func (v VMUObjectIdentifierDriverKitSupport) FieldsFromStructureLayoutWithOffset(layout *kernel.ID, offset uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_fieldsFromStructureLayout:withOffset:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_fieldsFromStructureLayout:withOffset:"}
		return nil, err
	}
	return v._fieldsFromStructureLayoutWithOffset(layout, offset), nil
}

// CanFieldsFromStructureLayoutWithOffset reports whether the receiver responds to the private selector _fieldsFromStructureLayout:withOffset:.
func (v VMUObjectIdentifierDriverKitSupport) CanFieldsFromStructureLayoutWithOffset() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_fieldsFromStructureLayout:withOffset:"))
}
func (v VMUObjectIdentifierDriverKitSupport) _fieldsOfLegacyOSObject(osobject objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_fieldsOfLegacyOSObject:"), osobject)
	return objectivec.Object{ID: rv}
}

// FieldsOfLegacyOSObject is an exported wrapper for the private method _fieldsOfLegacyOSObject.
func (v VMUObjectIdentifierDriverKitSupport) FieldsOfLegacyOSObject(osobject objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_fieldsOfLegacyOSObject:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_fieldsOfLegacyOSObject:"}
		return nil, err
	}
	return v._fieldsOfLegacyOSObject(osobject), nil
}

// CanFieldsOfLegacyOSObject reports whether the receiver responds to the private selector _fieldsOfLegacyOSObject:.
func (v VMUObjectIdentifierDriverKitSupport) CanFieldsOfLegacyOSObject() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_fieldsOfLegacyOSObject:"))
}
func (v VMUObjectIdentifierDriverKitSupport) _fieldsOfLocalDriverKitOSObject(osobject objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_fieldsOfLocalDriverKitOSObject:"), osobject)
	return objectivec.Object{ID: rv}
}

// FieldsOfLocalDriverKitOSObject is an exported wrapper for the private method _fieldsOfLocalDriverKitOSObject.
func (v VMUObjectIdentifierDriverKitSupport) FieldsOfLocalDriverKitOSObject(osobject objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_fieldsOfLocalDriverKitOSObject:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_fieldsOfLocalDriverKitOSObject:"}
		return nil, err
	}
	return v._fieldsOfLocalDriverKitOSObject(osobject), nil
}

// CanFieldsOfLocalDriverKitOSObject reports whether the receiver responds to the private selector _fieldsOfLocalDriverKitOSObject:.
func (v VMUObjectIdentifierDriverKitSupport) CanFieldsOfLocalDriverKitOSObject() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_fieldsOfLocalDriverKitOSObject:"))
}
func (v VMUObjectIdentifierDriverKitSupport) _fieldsOfOSObjectStartOffset(osobject objectivec.IObject, offset uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_fieldsOfOSObject:startOffset:"), osobject, offset)
	return objectivec.Object{ID: rv}
}

// FieldsOfOSObjectStartOffset is an exported wrapper for the private method _fieldsOfOSObjectStartOffset.
func (v VMUObjectIdentifierDriverKitSupport) FieldsOfOSObjectStartOffset(osobject objectivec.IObject, offset uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_fieldsOfOSObject:startOffset:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_fieldsOfOSObject:startOffset:"}
		return nil, err
	}
	return v._fieldsOfOSObjectStartOffset(osobject, offset), nil
}

// CanFieldsOfOSObjectStartOffset reports whether the receiver responds to the private selector _fieldsOfOSObject:startOffset:.
func (v VMUObjectIdentifierDriverKitSupport) CanFieldsOfOSObjectStartOffset() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_fieldsOfOSObject:startOffset:"))
}
func (v VMUObjectIdentifierDriverKitSupport) _fieldsOfRemoteDriverKitOSObject(osobject objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_fieldsOfRemoteDriverKitOSObject:"), osobject)
	return objectivec.Object{ID: rv}
}

// FieldsOfRemoteDriverKitOSObject is an exported wrapper for the private method _fieldsOfRemoteDriverKitOSObject.
func (v VMUObjectIdentifierDriverKitSupport) FieldsOfRemoteDriverKitOSObject(osobject objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_fieldsOfRemoteDriverKitOSObject:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_fieldsOfRemoteDriverKitOSObject:"}
		return nil, err
	}
	return v._fieldsOfRemoteDriverKitOSObject(osobject), nil
}

// CanFieldsOfRemoteDriverKitOSObject reports whether the receiver responds to the private selector _fieldsOfRemoteDriverKitOSObject:.
func (v VMUObjectIdentifierDriverKitSupport) CanFieldsOfRemoteDriverKitOSObject() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_fieldsOfRemoteDriverKitOSObject:"))
}
func (v VMUObjectIdentifierDriverKitSupport) _labelForDriverKitOSClassLoadInformationLengthRemoteAddress(information unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_labelForDriverKitOSClassLoadInformation:length:remoteAddress:"), information, length, address)
	return objectivec.Object{ID: rv}
}

// LabelForDriverKitOSClassLoadInformationLengthRemoteAddress is an exported wrapper for the private method _labelForDriverKitOSClassLoadInformationLengthRemoteAddress.
func (v VMUObjectIdentifierDriverKitSupport) LabelForDriverKitOSClassLoadInformationLengthRemoteAddress(information unsafe.Pointer, length uint64, address uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_labelForDriverKitOSClassLoadInformation:length:remoteAddress:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_labelForDriverKitOSClassLoadInformation:length:remoteAddress:"}
		return nil, err
	}
	return v._labelForDriverKitOSClassLoadInformationLengthRemoteAddress(information, length, address), nil
}

// CanLabelForDriverKitOSClassLoadInformationLengthRemoteAddress reports whether the receiver responds to the private selector _labelForDriverKitOSClassLoadInformation:length:remoteAddress:.
func (v VMUObjectIdentifierDriverKitSupport) CanLabelForDriverKitOSClassLoadInformationLengthRemoteAddress() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_labelForDriverKitOSClassLoadInformation:length:remoteAddress:"))
}
func (v VMUObjectIdentifierDriverKitSupport) _labelForDriverKitOSMetaClassLengthRemoteAddress(_class unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_labelForDriverKitOSMetaClass:length:remoteAddress:"), _class, length, address)
	return objectivec.Object{ID: rv}
}

// LabelForDriverKitOSMetaClassLengthRemoteAddress is an exported wrapper for the private method _labelForDriverKitOSMetaClassLengthRemoteAddress.
func (v VMUObjectIdentifierDriverKitSupport) LabelForDriverKitOSMetaClassLengthRemoteAddress(_class unsafe.Pointer, length uint64, address uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_labelForDriverKitOSMetaClass:length:remoteAddress:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_labelForDriverKitOSMetaClass:length:remoteAddress:"}
		return nil, err
	}
	return v._labelForDriverKitOSMetaClassLengthRemoteAddress(_class, length, address), nil
}

// CanLabelForDriverKitOSMetaClassLengthRemoteAddress reports whether the receiver responds to the private selector _labelForDriverKitOSMetaClass:length:remoteAddress:.
func (v VMUObjectIdentifierDriverKitSupport) CanLabelForDriverKitOSMetaClassLengthRemoteAddress() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_labelForDriverKitOSMetaClass:length:remoteAddress:"))
}
func (v VMUObjectIdentifierDriverKitSupport) ClassInfoForDriverKitMemoryLengthAtOffsetTranslatedIsaSymbolRemoteAddress(memory unsafe.Pointer, length uint64, offset uint64, isa uint64, symbol unsafe.Pointer, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfoForDriverKitMemory:length:atOffset:translatedIsa:symbol:remoteAddress:"), memory, length, offset, isa, symbol, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifierDriverKitSupport) ClassInfoForDriverKitOSClassScan() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfoForDriverKitOSClassScan"))
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifierDriverKitSupport) ClassInfoForDriverKitOSMetaClass() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfoForDriverKitOSMetaClass"))
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifierDriverKitSupport) ClassInfoForDriverKitOSMetaClassPrivate() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfoForDriverKitOSMetaClassPrivate"))
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifierDriverKitSupport) DriverKitClassInfoForMemoryLengthRemoteAddress(memory unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("driverKitClassInfoForMemory:length:remoteAddress:"), memory, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifierDriverKitSupport) LabelForDriverKitMemoryLengthRemoteAddressClass(memory unsafe.Pointer, length uint64, address uint64, _class objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForDriverKitMemory:length:remoteAddress:class:"), memory, length, address, _class)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifierDriverKitSupport) InitWithObjectIdentifier(identifier objectivec.IObject) VMUObjectIdentifierDriverKitSupport {
	rv := objc.SendIfResponds[VMUObjectIdentifierDriverKitSupport](v.ID, objc.Sel("initWithObjectIdentifier:"), identifier)
	return rv
}
