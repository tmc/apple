// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUObjectIdentifierDriverKitSupport] class.
var (
	_DvtVMUObjectIdentifierDriverKitSupportClass     DvtVMUObjectIdentifierDriverKitSupportClass
	_DvtVMUObjectIdentifierDriverKitSupportClassOnce sync.Once
)

func getDvtVMUObjectIdentifierDriverKitSupportClass() DvtVMUObjectIdentifierDriverKitSupportClass {
	_DvtVMUObjectIdentifierDriverKitSupportClassOnce.Do(func() {
		_DvtVMUObjectIdentifierDriverKitSupportClass = DvtVMUObjectIdentifierDriverKitSupportClass{class: objc.GetClass("DVT_VMUObjectIdentifierDriverKitSupport")}
	})
	return _DvtVMUObjectIdentifierDriverKitSupportClass
}

// GetDvtVMUObjectIdentifierDriverKitSupportClass returns the class object for DVT_VMUObjectIdentifierDriverKitSupport.
func GetDvtVMUObjectIdentifierDriverKitSupportClass() DvtVMUObjectIdentifierDriverKitSupportClass {
	return getDvtVMUObjectIdentifierDriverKitSupportClass()
}

type DvtVMUObjectIdentifierDriverKitSupportClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUObjectIdentifierDriverKitSupportClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUObjectIdentifierDriverKitSupportClass) Alloc() DvtVMUObjectIdentifierDriverKitSupport {
	rv := objc.SendIfResponds[DvtVMUObjectIdentifierDriverKitSupport](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUObjectIdentifierDriverKitSupport._fieldsFromStructureLayoutWithOffset]
//   - [DvtVMUObjectIdentifierDriverKitSupport._fieldsOfLegacyOSObject]
//   - [DvtVMUObjectIdentifierDriverKitSupport._fieldsOfLocalDriverKitOSObject]
//   - [DvtVMUObjectIdentifierDriverKitSupport._fieldsOfOSObjectStartOffset]
//   - [DvtVMUObjectIdentifierDriverKitSupport._fieldsOfRemoteDriverKitOSObject]
//   - [DvtVMUObjectIdentifierDriverKitSupport._labelForDriverKitOSClassLoadInformationLengthRemoteAddress]
//   - [DvtVMUObjectIdentifierDriverKitSupport._labelForDriverKitOSMetaClassLengthRemoteAddress]
//   - [DvtVMUObjectIdentifierDriverKitSupport.ClassInfoForDriverKitMemoryLengthAtOffsetTranslatedIsaSymbolRemoteAddress]
//   - [DvtVMUObjectIdentifierDriverKitSupport.ClassInfoForDriverKitOSClassScan]
//   - [DvtVMUObjectIdentifierDriverKitSupport.ClassInfoForDriverKitOSMetaClass]
//   - [DvtVMUObjectIdentifierDriverKitSupport.ClassInfoForDriverKitOSMetaClassPrivate]
//   - [DvtVMUObjectIdentifierDriverKitSupport.DriverKitClassInfoForMemoryLengthRemoteAddress]
//   - [DvtVMUObjectIdentifierDriverKitSupport.LabelForDriverKitMemoryLengthRemoteAddressClass]
//   - [DvtVMUObjectIdentifierDriverKitSupport.InitWithObjectIdentifier]
type DvtVMUObjectIdentifierDriverKitSupport struct {
	objectivec.Object
}

// DvtVMUObjectIdentifierDriverKitSupportFromID constructs a [DvtVMUObjectIdentifierDriverKitSupport] from an objc.ID.
func DvtVMUObjectIdentifierDriverKitSupportFromID(id objc.ID) DvtVMUObjectIdentifierDriverKitSupport {
	return DvtVMUObjectIdentifierDriverKitSupport{objectivec.Object{ID: id}}
}

// DVT_VMUObjectIdentifierDriverKitSupportFromID is an alias for [DvtVMUObjectIdentifierDriverKitSupportFromID] for cross-framework compatibility.
func DVT_VMUObjectIdentifierDriverKitSupportFromID(id objc.ID) DvtVMUObjectIdentifierDriverKitSupport {
	return DvtVMUObjectIdentifierDriverKitSupportFromID(id)
}

// Ensure DvtVMUObjectIdentifierDriverKitSupport implements IDvtVMUObjectIdentifierDriverKitSupport.
var _ IDvtVMUObjectIdentifierDriverKitSupport = DvtVMUObjectIdentifierDriverKitSupport{}

// An interface definition for the [DvtVMUObjectIdentifierDriverKitSupport] class.
//
// # Methods
//
//   - [IDvtVMUObjectIdentifierDriverKitSupport._fieldsFromStructureLayoutWithOffset]
//   - [IDvtVMUObjectIdentifierDriverKitSupport._fieldsOfLegacyOSObject]
//   - [IDvtVMUObjectIdentifierDriverKitSupport._fieldsOfLocalDriverKitOSObject]
//   - [IDvtVMUObjectIdentifierDriverKitSupport._fieldsOfOSObjectStartOffset]
//   - [IDvtVMUObjectIdentifierDriverKitSupport._fieldsOfRemoteDriverKitOSObject]
//   - [IDvtVMUObjectIdentifierDriverKitSupport._labelForDriverKitOSClassLoadInformationLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifierDriverKitSupport._labelForDriverKitOSMetaClassLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifierDriverKitSupport.ClassInfoForDriverKitMemoryLengthAtOffsetTranslatedIsaSymbolRemoteAddress]
//   - [IDvtVMUObjectIdentifierDriverKitSupport.ClassInfoForDriverKitOSClassScan]
//   - [IDvtVMUObjectIdentifierDriverKitSupport.ClassInfoForDriverKitOSMetaClass]
//   - [IDvtVMUObjectIdentifierDriverKitSupport.ClassInfoForDriverKitOSMetaClassPrivate]
//   - [IDvtVMUObjectIdentifierDriverKitSupport.DriverKitClassInfoForMemoryLengthRemoteAddress]
//   - [IDvtVMUObjectIdentifierDriverKitSupport.LabelForDriverKitMemoryLengthRemoteAddressClass]
//   - [IDvtVMUObjectIdentifierDriverKitSupport.InitWithObjectIdentifier]
type IDvtVMUObjectIdentifierDriverKitSupport interface {
	objectivec.IObject

	// Topic: Methods

	_fieldsFromStructureLayoutWithOffset(layout unsafe.Pointer, offset uint64) objectivec.IObject
	_fieldsOfLegacyOSObject(oSObject objectivec.IObject) objectivec.IObject
	_fieldsOfLocalDriverKitOSObject(oSObject objectivec.IObject) objectivec.IObject
	_fieldsOfOSObjectStartOffset(oSObject objectivec.IObject, offset uint64) objectivec.IObject
	_fieldsOfRemoteDriverKitOSObject(oSObject objectivec.IObject) objectivec.IObject
	_labelForDriverKitOSClassLoadInformationLengthRemoteAddress(information unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	_labelForDriverKitOSMetaClassLengthRemoteAddress(class unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	ClassInfoForDriverKitMemoryLengthAtOffsetTranslatedIsaSymbolRemoteAddress(memory unsafe.Pointer, length uint64, offset uint64, isa uint64, symbol CSTypeRef, address uint64) objectivec.IObject
	ClassInfoForDriverKitOSClassScan() objectivec.IObject
	ClassInfoForDriverKitOSMetaClass() objectivec.IObject
	ClassInfoForDriverKitOSMetaClassPrivate() objectivec.IObject
	DriverKitClassInfoForMemoryLengthRemoteAddress(memory unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForDriverKitMemoryLengthRemoteAddressClass(memory unsafe.Pointer, length uint64, address uint64, class objectivec.IObject) objectivec.IObject
	InitWithObjectIdentifier(identifier objectivec.IObject) DvtVMUObjectIdentifierDriverKitSupport
}

// Init initializes the instance.
func (d DvtVMUObjectIdentifierDriverKitSupport) Init() DvtVMUObjectIdentifierDriverKitSupport {
	rv := objc.SendIfResponds[DvtVMUObjectIdentifierDriverKitSupport](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUObjectIdentifierDriverKitSupport) Autorelease() DvtVMUObjectIdentifierDriverKitSupport {
	rv := objc.SendIfResponds[DvtVMUObjectIdentifierDriverKitSupport](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUObjectIdentifierDriverKitSupport creates a new DvtVMUObjectIdentifierDriverKitSupport instance.
func NewDvtVMUObjectIdentifierDriverKitSupport() DvtVMUObjectIdentifierDriverKitSupport {
	class := getDvtVMUObjectIdentifierDriverKitSupportClass()
	rv := objc.SendIfResponds[DvtVMUObjectIdentifierDriverKitSupport](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUObjectIdentifierDriverKitSupportWithObjectIdentifier(identifier objectivec.IObject) DvtVMUObjectIdentifierDriverKitSupport {
	instance := getDvtVMUObjectIdentifierDriverKitSupportClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithObjectIdentifier:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUObjectIdentifierDriverKitSupport{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithObjectIdentifier:"), identifier)
	return DvtVMUObjectIdentifierDriverKitSupportFromID(rv)
}

func (d DvtVMUObjectIdentifierDriverKitSupport) _fieldsFromStructureLayoutWithOffset(layout unsafe.Pointer, offset uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_fieldsFromStructureLayout:withOffset:"), layout, offset)
	return objectivec.Object{ID: rv}
}

// FieldsFromStructureLayoutWithOffset is an exported wrapper for the private method _fieldsFromStructureLayoutWithOffset.
func (d DvtVMUObjectIdentifierDriverKitSupport) FieldsFromStructureLayoutWithOffset(layout unsafe.Pointer, offset uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_fieldsFromStructureLayout:withOffset:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_fieldsFromStructureLayout:withOffset:"}
		return nil, err
	}
	return d._fieldsFromStructureLayoutWithOffset(layout, offset), nil
}

// CanFieldsFromStructureLayoutWithOffset reports whether the receiver responds to the private selector _fieldsFromStructureLayout:withOffset:.
func (d DvtVMUObjectIdentifierDriverKitSupport) CanFieldsFromStructureLayoutWithOffset() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_fieldsFromStructureLayout:withOffset:"))
}
func (d DvtVMUObjectIdentifierDriverKitSupport) _fieldsOfLegacyOSObject(oSObject objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_fieldsOfLegacyOSObject:"), oSObject)
	return objectivec.Object{ID: rv}
}

// FieldsOfLegacyOSObject is an exported wrapper for the private method _fieldsOfLegacyOSObject.
func (d DvtVMUObjectIdentifierDriverKitSupport) FieldsOfLegacyOSObject(oSObject objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_fieldsOfLegacyOSObject:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_fieldsOfLegacyOSObject:"}
		return nil, err
	}
	return d._fieldsOfLegacyOSObject(oSObject), nil
}

// CanFieldsOfLegacyOSObject reports whether the receiver responds to the private selector _fieldsOfLegacyOSObject:.
func (d DvtVMUObjectIdentifierDriverKitSupport) CanFieldsOfLegacyOSObject() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_fieldsOfLegacyOSObject:"))
}
func (d DvtVMUObjectIdentifierDriverKitSupport) _fieldsOfLocalDriverKitOSObject(oSObject objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_fieldsOfLocalDriverKitOSObject:"), oSObject)
	return objectivec.Object{ID: rv}
}

// FieldsOfLocalDriverKitOSObject is an exported wrapper for the private method _fieldsOfLocalDriverKitOSObject.
func (d DvtVMUObjectIdentifierDriverKitSupport) FieldsOfLocalDriverKitOSObject(oSObject objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_fieldsOfLocalDriverKitOSObject:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_fieldsOfLocalDriverKitOSObject:"}
		return nil, err
	}
	return d._fieldsOfLocalDriverKitOSObject(oSObject), nil
}

// CanFieldsOfLocalDriverKitOSObject reports whether the receiver responds to the private selector _fieldsOfLocalDriverKitOSObject:.
func (d DvtVMUObjectIdentifierDriverKitSupport) CanFieldsOfLocalDriverKitOSObject() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_fieldsOfLocalDriverKitOSObject:"))
}
func (d DvtVMUObjectIdentifierDriverKitSupport) _fieldsOfOSObjectStartOffset(oSObject objectivec.IObject, offset uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_fieldsOfOSObject:startOffset:"), oSObject, offset)
	return objectivec.Object{ID: rv}
}

// FieldsOfOSObjectStartOffset is an exported wrapper for the private method _fieldsOfOSObjectStartOffset.
func (d DvtVMUObjectIdentifierDriverKitSupport) FieldsOfOSObjectStartOffset(oSObject objectivec.IObject, offset uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_fieldsOfOSObject:startOffset:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_fieldsOfOSObject:startOffset:"}
		return nil, err
	}
	return d._fieldsOfOSObjectStartOffset(oSObject, offset), nil
}

// CanFieldsOfOSObjectStartOffset reports whether the receiver responds to the private selector _fieldsOfOSObject:startOffset:.
func (d DvtVMUObjectIdentifierDriverKitSupport) CanFieldsOfOSObjectStartOffset() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_fieldsOfOSObject:startOffset:"))
}
func (d DvtVMUObjectIdentifierDriverKitSupport) _fieldsOfRemoteDriverKitOSObject(oSObject objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_fieldsOfRemoteDriverKitOSObject:"), oSObject)
	return objectivec.Object{ID: rv}
}

// FieldsOfRemoteDriverKitOSObject is an exported wrapper for the private method _fieldsOfRemoteDriverKitOSObject.
func (d DvtVMUObjectIdentifierDriverKitSupport) FieldsOfRemoteDriverKitOSObject(oSObject objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_fieldsOfRemoteDriverKitOSObject:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_fieldsOfRemoteDriverKitOSObject:"}
		return nil, err
	}
	return d._fieldsOfRemoteDriverKitOSObject(oSObject), nil
}

// CanFieldsOfRemoteDriverKitOSObject reports whether the receiver responds to the private selector _fieldsOfRemoteDriverKitOSObject:.
func (d DvtVMUObjectIdentifierDriverKitSupport) CanFieldsOfRemoteDriverKitOSObject() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_fieldsOfRemoteDriverKitOSObject:"))
}
func (d DvtVMUObjectIdentifierDriverKitSupport) _labelForDriverKitOSClassLoadInformationLengthRemoteAddress(information unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_labelForDriverKitOSClassLoadInformation:length:remoteAddress:"), information, length, address)
	return objectivec.Object{ID: rv}
}

// LabelForDriverKitOSClassLoadInformationLengthRemoteAddress is an exported wrapper for the private method _labelForDriverKitOSClassLoadInformationLengthRemoteAddress.
func (d DvtVMUObjectIdentifierDriverKitSupport) LabelForDriverKitOSClassLoadInformationLengthRemoteAddress(information unsafe.Pointer, length uint64, address uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_labelForDriverKitOSClassLoadInformation:length:remoteAddress:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_labelForDriverKitOSClassLoadInformation:length:remoteAddress:"}
		return nil, err
	}
	return d._labelForDriverKitOSClassLoadInformationLengthRemoteAddress(information, length, address), nil
}

// CanLabelForDriverKitOSClassLoadInformationLengthRemoteAddress reports whether the receiver responds to the private selector _labelForDriverKitOSClassLoadInformation:length:remoteAddress:.
func (d DvtVMUObjectIdentifierDriverKitSupport) CanLabelForDriverKitOSClassLoadInformationLengthRemoteAddress() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_labelForDriverKitOSClassLoadInformation:length:remoteAddress:"))
}
func (d DvtVMUObjectIdentifierDriverKitSupport) _labelForDriverKitOSMetaClassLengthRemoteAddress(class unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_labelForDriverKitOSMetaClass:length:remoteAddress:"), class, length, address)
	return objectivec.Object{ID: rv}
}

// LabelForDriverKitOSMetaClassLengthRemoteAddress is an exported wrapper for the private method _labelForDriverKitOSMetaClassLengthRemoteAddress.
func (d DvtVMUObjectIdentifierDriverKitSupport) LabelForDriverKitOSMetaClassLengthRemoteAddress(class unsafe.Pointer, length uint64, address uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_labelForDriverKitOSMetaClass:length:remoteAddress:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_labelForDriverKitOSMetaClass:length:remoteAddress:"}
		return nil, err
	}
	return d._labelForDriverKitOSMetaClassLengthRemoteAddress(class, length, address), nil
}

// CanLabelForDriverKitOSMetaClassLengthRemoteAddress reports whether the receiver responds to the private selector _labelForDriverKitOSMetaClass:length:remoteAddress:.
func (d DvtVMUObjectIdentifierDriverKitSupport) CanLabelForDriverKitOSMetaClassLengthRemoteAddress() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_labelForDriverKitOSMetaClass:length:remoteAddress:"))
}
func (d DvtVMUObjectIdentifierDriverKitSupport) ClassInfoForDriverKitMemoryLengthAtOffsetTranslatedIsaSymbolRemoteAddress(memory unsafe.Pointer, length uint64, offset uint64, isa uint64, symbol CSTypeRef, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfoForDriverKitMemory:length:atOffset:translatedIsa:symbol:remoteAddress:"), memory, length, offset, isa, symbol, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifierDriverKitSupport) ClassInfoForDriverKitOSClassScan() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfoForDriverKitOSClassScan"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifierDriverKitSupport) ClassInfoForDriverKitOSMetaClass() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfoForDriverKitOSMetaClass"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifierDriverKitSupport) ClassInfoForDriverKitOSMetaClassPrivate() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfoForDriverKitOSMetaClassPrivate"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifierDriverKitSupport) DriverKitClassInfoForMemoryLengthRemoteAddress(memory unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("driverKitClassInfoForMemory:length:remoteAddress:"), memory, length, address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifierDriverKitSupport) LabelForDriverKitMemoryLengthRemoteAddressClass(memory unsafe.Pointer, length uint64, address uint64, class objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForDriverKitMemory:length:remoteAddress:class:"), memory, length, address, class)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectIdentifierDriverKitSupport) InitWithObjectIdentifier(identifier objectivec.IObject) DvtVMUObjectIdentifierDriverKitSupport {
	rv := objc.SendIfResponds[DvtVMUObjectIdentifierDriverKitSupport](d.ID, objc.Sel("initWithObjectIdentifier:"), identifier)
	return rv
}
