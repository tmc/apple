// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/iokit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLIOKitOperatorComposition] class.
var (
	_PLIOKitOperatorCompositionClass     PLIOKitOperatorCompositionClass
	_PLIOKitOperatorCompositionClassOnce sync.Once
)

func getPLIOKitOperatorCompositionClass() PLIOKitOperatorCompositionClass {
	_PLIOKitOperatorCompositionClassOnce.Do(func() {
		_PLIOKitOperatorCompositionClass = PLIOKitOperatorCompositionClass{class: objc.GetClass("PLIOKitOperatorComposition")}
	})
	return _PLIOKitOperatorCompositionClass
}

// GetPLIOKitOperatorCompositionClass returns the class object for PLIOKitOperatorComposition.
func GetPLIOKitOperatorCompositionClass() PLIOKitOperatorCompositionClass {
	return getPLIOKitOperatorCompositionClass()
}

type PLIOKitOperatorCompositionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLIOKitOperatorCompositionClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLIOKitOperatorCompositionClass) Alloc() PLIOKitOperatorComposition {
	rv := objc.SendIfResponds[PLIOKitOperatorComposition](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLIOKitOperatorComposition.Conn]
//   - [PLIOKitOperatorComposition.SetConn]
//   - [PLIOKitOperatorComposition.IoNotifyPort]
//   - [PLIOKitOperatorComposition.SetIoNotifyPort]
//   - [PLIOKitOperatorComposition.Iterator]
//   - [PLIOKitOperatorComposition.SetIterator]
//   - [PLIOKitOperatorComposition.NotificationRef]
//   - [PLIOKitOperatorComposition.SetNotificationRef]
//   - [PLIOKitOperatorComposition.Operator]
//   - [PLIOKitOperatorComposition.SetOperator]
//   - [PLIOKitOperatorComposition.Properties]
//   - [PLIOKitOperatorComposition.PropertiesForKey]
//   - [PLIOKitOperatorComposition.PropertiesForKeys]
//   - [PLIOKitOperatorComposition.PropertiesFromIOEntry]
//   - [PLIOKitOperatorComposition.PropertiesFromIOEntryForKey]
//   - [PLIOKitOperatorComposition.Service]
//   - [PLIOKitOperatorComposition.SetService]
//   - [PLIOKitOperatorComposition.ServiceClassName]
//   - [PLIOKitOperatorComposition.SetServiceClassName]
//   - [PLIOKitOperatorComposition.ServiceName]
//   - [PLIOKitOperatorComposition.SetServiceName]
//   - [PLIOKitOperatorComposition.SetMatchBlock]
//   - [PLIOKitOperatorComposition.SetOperatorBlock]
//   - [PLIOKitOperatorComposition.InitWithOperatorForDynamicServiceClassForNotificationTypeForAFKRoleWithMatchBlock]
//   - [PLIOKitOperatorComposition.InitWithOperatorForDynamicServiceClassForNotificationTypeWithMatchBlock]
//   - [PLIOKitOperatorComposition.InitWithOperatorForService]
//   - [PLIOKitOperatorComposition.InitWithOperatorForServiceWithBlock]
//   - [PLIOKitOperatorComposition.InitWithOperatorForServiceClass]
//   - [PLIOKitOperatorComposition.InitWithOperatorForServiceClassWithBlock]
type PLIOKitOperatorComposition struct {
	objectivec.Object
}

// PLIOKitOperatorCompositionFromID constructs a [PLIOKitOperatorComposition] from an objc.ID.
func PLIOKitOperatorCompositionFromID(id objc.ID) PLIOKitOperatorComposition {
	return PLIOKitOperatorComposition{objectivec.Object{ID: id}}
}

// Ensure PLIOKitOperatorComposition implements IPLIOKitOperatorComposition.
var _ IPLIOKitOperatorComposition = PLIOKitOperatorComposition{}

// An interface definition for the [PLIOKitOperatorComposition] class.
//
// # Methods
//
//   - [IPLIOKitOperatorComposition.Conn]
//   - [IPLIOKitOperatorComposition.SetConn]
//   - [IPLIOKitOperatorComposition.IoNotifyPort]
//   - [IPLIOKitOperatorComposition.SetIoNotifyPort]
//   - [IPLIOKitOperatorComposition.Iterator]
//   - [IPLIOKitOperatorComposition.SetIterator]
//   - [IPLIOKitOperatorComposition.NotificationRef]
//   - [IPLIOKitOperatorComposition.SetNotificationRef]
//   - [IPLIOKitOperatorComposition.Operator]
//   - [IPLIOKitOperatorComposition.SetOperator]
//   - [IPLIOKitOperatorComposition.Properties]
//   - [IPLIOKitOperatorComposition.PropertiesForKey]
//   - [IPLIOKitOperatorComposition.PropertiesForKeys]
//   - [IPLIOKitOperatorComposition.PropertiesFromIOEntry]
//   - [IPLIOKitOperatorComposition.PropertiesFromIOEntryForKey]
//   - [IPLIOKitOperatorComposition.Service]
//   - [IPLIOKitOperatorComposition.SetService]
//   - [IPLIOKitOperatorComposition.ServiceClassName]
//   - [IPLIOKitOperatorComposition.SetServiceClassName]
//   - [IPLIOKitOperatorComposition.ServiceName]
//   - [IPLIOKitOperatorComposition.SetServiceName]
//   - [IPLIOKitOperatorComposition.SetMatchBlock]
//   - [IPLIOKitOperatorComposition.SetOperatorBlock]
//   - [IPLIOKitOperatorComposition.InitWithOperatorForDynamicServiceClassForNotificationTypeForAFKRoleWithMatchBlock]
//   - [IPLIOKitOperatorComposition.InitWithOperatorForDynamicServiceClassForNotificationTypeWithMatchBlock]
//   - [IPLIOKitOperatorComposition.InitWithOperatorForService]
//   - [IPLIOKitOperatorComposition.InitWithOperatorForServiceWithBlock]
//   - [IPLIOKitOperatorComposition.InitWithOperatorForServiceClass]
//   - [IPLIOKitOperatorComposition.InitWithOperatorForServiceClassWithBlock]
type IPLIOKitOperatorComposition interface {
	objectivec.IObject

	// Topic: Methods

	Conn() uint32
	SetConn(value uint32)
	IoNotifyPort() iokit.IONotificationPortRef
	SetIoNotifyPort(value iokit.IONotificationPortRef)
	Iterator() uint32
	SetIterator(value uint32)
	NotificationRef() uint32
	SetNotificationRef(value uint32)
	Operator() IPLOperator
	SetOperator(value IPLOperator)
	Properties() objectivec.IObject
	PropertiesForKey(key objectivec.IObject) objectivec.IObject
	PropertiesForKeys(keys objectivec.IObject) objectivec.IObject
	PropertiesFromIOEntry(iOEntry uint32) objectivec.IObject
	PropertiesFromIOEntryForKey(iOEntry uint32, key objectivec.IObject) objectivec.IObject
	Service() uint32
	SetService(value uint32)
	ServiceClassName() string
	SetServiceClassName(value string)
	ServiceName() string
	SetServiceName(value string)
	SetMatchBlock(block VoidHandler)
	SetOperatorBlock(block VoidHandler)
	InitWithOperatorForDynamicServiceClassForNotificationTypeForAFKRoleWithMatchBlock(operator objectivec.IObject, class objectivec.IObject, type_ unsafe.Pointer, aFKRole objectivec.IObject, block VoidHandler) PLIOKitOperatorComposition
	InitWithOperatorForDynamicServiceClassForNotificationTypeWithMatchBlock(operator objectivec.IObject, class objectivec.IObject, type_ unsafe.Pointer, block VoidHandler) PLIOKitOperatorComposition
	InitWithOperatorForService(operator objectivec.IObject, service objectivec.IObject) PLIOKitOperatorComposition
	InitWithOperatorForServiceWithBlock(operator objectivec.IObject, service objectivec.IObject, block VoidHandler) PLIOKitOperatorComposition
	InitWithOperatorForServiceClass(operator objectivec.IObject, class objectivec.IObject) PLIOKitOperatorComposition
	InitWithOperatorForServiceClassWithBlock(operator objectivec.IObject, class objectivec.IObject, block VoidHandler) PLIOKitOperatorComposition
}

// Init initializes the instance.
func (p PLIOKitOperatorComposition) Init() PLIOKitOperatorComposition {
	rv := objc.SendIfResponds[PLIOKitOperatorComposition](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLIOKitOperatorComposition) Autorelease() PLIOKitOperatorComposition {
	rv := objc.SendIfResponds[PLIOKitOperatorComposition](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLIOKitOperatorComposition creates a new PLIOKitOperatorComposition instance.
func NewPLIOKitOperatorComposition() PLIOKitOperatorComposition {
	class := getPLIOKitOperatorCompositionClass()
	rv := objc.SendIfResponds[PLIOKitOperatorComposition](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLIOKitOperatorCompositionWithOperatorForService(operator objectivec.IObject, service objectivec.IObject) PLIOKitOperatorComposition {
	instance := getPLIOKitOperatorCompositionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithOperator:forService:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLIOKitOperatorComposition{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOperator:forService:"), operator, service)
	return PLIOKitOperatorCompositionFromID(rv)
}

func NewPLIOKitOperatorCompositionWithOperatorForServiceClass(operator objectivec.IObject, class objectivec.IObject) PLIOKitOperatorComposition {
	instance := getPLIOKitOperatorCompositionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithOperator:forServiceClass:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLIOKitOperatorComposition{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOperator:forServiceClass:"), operator, class)
	return PLIOKitOperatorCompositionFromID(rv)
}

func (p PLIOKitOperatorComposition) Properties() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("properties"))
	return objectivec.Object{ID: rv}
}
func (p PLIOKitOperatorComposition) PropertiesForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("propertiesForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (p PLIOKitOperatorComposition) PropertiesForKeys(keys objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("propertiesForKeys:"), keys)
	return objectivec.Object{ID: rv}
}
func (p PLIOKitOperatorComposition) PropertiesFromIOEntry(iOEntry uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("propertiesFromIOEntry:"), iOEntry)
	return objectivec.Object{ID: rv}
}
func (p PLIOKitOperatorComposition) PropertiesFromIOEntryForKey(iOEntry uint32, key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("propertiesFromIOEntry:forKey:"), iOEntry, key)
	return objectivec.Object{ID: rv}
}

var _pliokitoperatorcomposition_setmatchblock_p0_key byte

func (p PLIOKitOperatorComposition) SetMatchBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setMatchBlock:"), _block0)
}

var _pliokitoperatorcomposition_setoperatorblock_p0_key byte

func (p PLIOKitOperatorComposition) SetOperatorBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOperatorBlock:"), _block0)
}
func (p PLIOKitOperatorComposition) InitWithOperatorForDynamicServiceClassForNotificationTypeForAFKRoleWithMatchBlock(operator objectivec.IObject, class objectivec.IObject, type_ unsafe.Pointer, aFKRole objectivec.IObject, block VoidHandler) PLIOKitOperatorComposition {
	_block4, _cleanup4 := NewVoidBlock(block)
	defer _cleanup4()
	rv := objc.SendIfResponds[PLIOKitOperatorComposition](p.ID, objc.Sel("initWithOperator:forDynamicServiceClass:forNotificationType:forAFKRole:withMatchBlock:"), operator, class, type_, aFKRole, _block4)
	return rv
}
func (p PLIOKitOperatorComposition) InitWithOperatorForDynamicServiceClassForNotificationTypeWithMatchBlock(operator objectivec.IObject, class objectivec.IObject, type_ unsafe.Pointer, block VoidHandler) PLIOKitOperatorComposition {
	_block3, _cleanup3 := NewVoidBlock(block)
	defer _cleanup3()
	rv := objc.SendIfResponds[PLIOKitOperatorComposition](p.ID, objc.Sel("initWithOperator:forDynamicServiceClass:forNotificationType:withMatchBlock:"), operator, class, type_, _block3)
	return rv
}
func (p PLIOKitOperatorComposition) InitWithOperatorForService(operator objectivec.IObject, service objectivec.IObject) PLIOKitOperatorComposition {
	rv := objc.SendIfResponds[PLIOKitOperatorComposition](p.ID, objc.Sel("initWithOperator:forService:"), operator, service)
	return rv
}
func (p PLIOKitOperatorComposition) InitWithOperatorForServiceWithBlock(operator objectivec.IObject, service objectivec.IObject, block VoidHandler) PLIOKitOperatorComposition {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	rv := objc.SendIfResponds[PLIOKitOperatorComposition](p.ID, objc.Sel("initWithOperator:forService:withBlock:"), operator, service, _block2)
	return rv
}
func (p PLIOKitOperatorComposition) InitWithOperatorForServiceClass(operator objectivec.IObject, class objectivec.IObject) PLIOKitOperatorComposition {
	rv := objc.SendIfResponds[PLIOKitOperatorComposition](p.ID, objc.Sel("initWithOperator:forServiceClass:"), operator, class)
	return rv
}
func (p PLIOKitOperatorComposition) InitWithOperatorForServiceClassWithBlock(operator objectivec.IObject, class objectivec.IObject, block VoidHandler) PLIOKitOperatorComposition {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	rv := objc.SendIfResponds[PLIOKitOperatorComposition](p.ID, objc.Sel("initWithOperator:forServiceClass:withBlock:"), operator, class, _block2)
	return rv
}

func (_PLIOKitOperatorCompositionClass PLIOKitOperatorCompositionClass) EnrichSnapshotWithPackSnapshotWithBankSnapshotWithChargerSnapshot(snapshot objectivec.IObject, snapshot2 objectivec.IObject, snapshot3 objectivec.IObject, snapshot4 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLIOKitOperatorCompositionClass.class), objc.Sel("enrichSnapshot:withPackSnapshot:withBankSnapshot:withChargerSnapshot:"), snapshot, snapshot2, snapshot3, snapshot4)
	return objectivec.Object{ID: rv}
}
func (_PLIOKitOperatorCompositionClass PLIOKitOperatorCompositionClass) EnrichedSmartBatterySnapshotFromIOEntry(iOEntry uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLIOKitOperatorCompositionClass.class), objc.Sel("enrichedSmartBatterySnapshotFromIOEntry:"), iOEntry)
	return objectivec.Object{ID: rv}
}
func (_PLIOKitOperatorCompositionClass PLIOKitOperatorCompositionClass) EnrichedSnapshotFromChargerService(service uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLIOKitOperatorCompositionClass.class), objc.Sel("enrichedSnapshotFromChargerService:"), service)
	return objectivec.Object{ID: rv}
}
func (_PLIOKitOperatorCompositionClass PLIOKitOperatorCompositionClass) EnrichedSnapshotFromPackService(service uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLIOKitOperatorCompositionClass.class), objc.Sel("enrichedSnapshotFromPackService:"), service)
	return objectivec.Object{ID: rv}
}
func (_PLIOKitOperatorCompositionClass PLIOKitOperatorCompositionClass) FirstMatchingServiceSnapshotForClassMatcher(class string, matcher VoidHandler) objectivec.IObject {
	_block1, _cleanup1 := NewVoidBlock(matcher)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLIOKitOperatorCompositionClass.class), objc.Sel("firstMatchingServiceSnapshotForClass:matcher:"), unsafe.Pointer(unsafe.StringData(class+"\x00")), _block1)
	return objectivec.Object{ID: rv}
}
func (_PLIOKitOperatorCompositionClass PLIOKitOperatorCompositionClass) LegacyRescuedSnapshot(snapshot objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLIOKitOperatorCompositionClass.class), objc.Sel("legacyRescuedSnapshot:"), snapshot)
	return objectivec.Object{ID: rv}
}
func (_PLIOKitOperatorCompositionClass PLIOKitOperatorCompositionClass) RebuildPerBankArraysInBatteryDataForPackID(data objectivec.IObject, id uint32) {
	objc.SendIfResponds[struct{}](objc.ID(_PLIOKitOperatorCompositionClass.class), objc.Sel("rebuildPerBankArraysInBatteryData:forPackID:"), data, id)
}
func (_PLIOKitOperatorCompositionClass PLIOKitOperatorCompositionClass) SnapshotFromIOEntry(iOEntry uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLIOKitOperatorCompositionClass.class), objc.Sel("snapshotFromIOEntry:"), iOEntry)
	return objectivec.Object{ID: rv}
}
func (_PLIOKitOperatorCompositionClass PLIOKitOperatorCompositionClass) SnapshotFromIOEntryForKey(iOEntry uint32, key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLIOKitOperatorCompositionClass.class), objc.Sel("snapshotFromIOEntry:forKey:"), iOEntry, key)
	return objectivec.Object{ID: rv}
}
func (_PLIOKitOperatorCompositionClass PLIOKitOperatorCompositionClass) SnapshotFromIOEntryForKeys(iOEntry uint32, keys objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLIOKitOperatorCompositionClass.class), objc.Sel("snapshotFromIOEntry:forKeys:"), iOEntry, keys)
	return objectivec.Object{ID: rv}
}

func (p PLIOKitOperatorComposition) Conn() uint32 {
	rv := objc.SendIfResponds[uint32](p.ID, objc.Sel("conn"))
	return rv
}
func (p PLIOKitOperatorComposition) SetConn(value uint32) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setConn:"), value)
}
func (p PLIOKitOperatorComposition) IoNotifyPort() iokit.IONotificationPortRef {
	rv := objc.SendIfResponds[iokit.IONotificationPortRef](p.ID, objc.Sel("ioNotifyPort"))
	return iokit.IONotificationPortRef(rv)
}
func (p PLIOKitOperatorComposition) SetIoNotifyPort(value iokit.IONotificationPortRef) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setIoNotifyPort:"), value)
}
func (p PLIOKitOperatorComposition) Iterator() uint32 {
	rv := objc.SendIfResponds[uint32](p.ID, objc.Sel("iterator"))
	return rv
}
func (p PLIOKitOperatorComposition) SetIterator(value uint32) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setIterator:"), value)
}
func (p PLIOKitOperatorComposition) NotificationRef() uint32 {
	rv := objc.SendIfResponds[uint32](p.ID, objc.Sel("notificationRef"))
	return rv
}
func (p PLIOKitOperatorComposition) SetNotificationRef(value uint32) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setNotificationRef:"), value)
}
func (p PLIOKitOperatorComposition) Operator() IPLOperator {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("operator"))
	return PLOperatorFromID(objc.ID(rv))
}
func (p PLIOKitOperatorComposition) SetOperator(value IPLOperator) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOperator:"), value)
}
func (p PLIOKitOperatorComposition) Service() uint32 {
	rv := objc.SendIfResponds[uint32](p.ID, objc.Sel("service"))
	return rv
}
func (p PLIOKitOperatorComposition) SetService(value uint32) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setService:"), value)
}
func (p PLIOKitOperatorComposition) ServiceClassName() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("serviceClassName"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLIOKitOperatorComposition) SetServiceClassName(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setServiceClassName:"), objc.String(value))
}
func (p PLIOKitOperatorComposition) ServiceName() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("serviceName"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLIOKitOperatorComposition) SetServiceName(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setServiceName:"), objc.String(value))
}

// SetMatchBlockSync is a synchronous wrapper around [PLIOKitOperatorComposition.SetMatchBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLIOKitOperatorComposition) SetMatchBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	p.SetMatchBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetOperatorBlockSync is a synchronous wrapper around [PLIOKitOperatorComposition.SetOperatorBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLIOKitOperatorComposition) SetOperatorBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	p.SetOperatorBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// FirstMatchingServiceSnapshotForClassMatcherSync is a synchronous wrapper around [PLIOKitOperatorComposition.FirstMatchingServiceSnapshotForClassMatcher].
// It blocks until the completion handler fires or the context is cancelled.
func (pc PLIOKitOperatorCompositionClass) FirstMatchingServiceSnapshotForClassMatcherSync(ctx context.Context, class string) error {
	done := objcresult.New(func(*struct{}) {})
	pc.FirstMatchingServiceSnapshotForClassMatcher(class, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
