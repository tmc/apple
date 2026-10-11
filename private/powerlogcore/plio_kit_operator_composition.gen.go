// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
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
//   - [PLIOKitOperatorComposition.PropertiesForKey]
//   - [PLIOKitOperatorComposition.Properties]
//   - [PLIOKitOperatorComposition.PropertiesForKeys]
//   - [PLIOKitOperatorComposition.PropertiesFromIOEntryForKey]
//   - [PLIOKitOperatorComposition.PropertiesFromIOEntry]
//   - [PLIOKitOperatorComposition.Dealloc]
//   - [PLIOKitOperatorComposition.InitWithOperatorForService]
//   - [PLIOKitOperatorComposition.InitWithOperatorForDynamicServiceClassForNotificationTypeWithMatchBlock]
//   - [PLIOKitOperatorComposition.InitWithOperatorForServiceClassWithBlock]
//   - [PLIOKitOperatorComposition.InitWithOperatorForServiceWithBlock]
//   - [PLIOKitOperatorComposition.InitWithOperatorForServiceClass]
//   - [PLIOKitOperatorComposition.Operator]
//   - [PLIOKitOperatorComposition.SetOperator]
//   - [PLIOKitOperatorComposition.IoNotifyPort]
//   - [PLIOKitOperatorComposition.SetIoNotifyPort]
//   - [PLIOKitOperatorComposition.NotificationRef]
//   - [PLIOKitOperatorComposition.SetNotificationRef]
//   - [PLIOKitOperatorComposition.Service]
//   - [PLIOKitOperatorComposition.SetService]
//   - [PLIOKitOperatorComposition.ServiceName]
//   - [PLIOKitOperatorComposition.SetServiceName]
//   - [PLIOKitOperatorComposition.ServiceClassName]
//   - [PLIOKitOperatorComposition.SetServiceClassName]
//   - [PLIOKitOperatorComposition.Iterator]
//   - [PLIOKitOperatorComposition.SetIterator]
//   - [PLIOKitOperatorComposition.Conn]
//   - [PLIOKitOperatorComposition.SetConn]
//   - [PLIOKitOperatorComposition.OperatorBlock]
//   - [PLIOKitOperatorComposition.SetOperatorBlock]
//   - [PLIOKitOperatorComposition.MatchBlock]
//   - [PLIOKitOperatorComposition.SetMatchBlock]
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
//   - [IPLIOKitOperatorComposition.PropertiesForKey]
//   - [IPLIOKitOperatorComposition.Properties]
//   - [IPLIOKitOperatorComposition.PropertiesForKeys]
//   - [IPLIOKitOperatorComposition.PropertiesFromIOEntryForKey]
//   - [IPLIOKitOperatorComposition.PropertiesFromIOEntry]
//   - [IPLIOKitOperatorComposition.Dealloc]
//   - [IPLIOKitOperatorComposition.InitWithOperatorForService]
//   - [IPLIOKitOperatorComposition.InitWithOperatorForDynamicServiceClassForNotificationTypeWithMatchBlock]
//   - [IPLIOKitOperatorComposition.InitWithOperatorForServiceClassWithBlock]
//   - [IPLIOKitOperatorComposition.InitWithOperatorForServiceWithBlock]
//   - [IPLIOKitOperatorComposition.InitWithOperatorForServiceClass]
//   - [IPLIOKitOperatorComposition.Operator]
//   - [IPLIOKitOperatorComposition.SetOperator]
//   - [IPLIOKitOperatorComposition.IoNotifyPort]
//   - [IPLIOKitOperatorComposition.SetIoNotifyPort]
//   - [IPLIOKitOperatorComposition.NotificationRef]
//   - [IPLIOKitOperatorComposition.SetNotificationRef]
//   - [IPLIOKitOperatorComposition.Service]
//   - [IPLIOKitOperatorComposition.SetService]
//   - [IPLIOKitOperatorComposition.ServiceName]
//   - [IPLIOKitOperatorComposition.SetServiceName]
//   - [IPLIOKitOperatorComposition.ServiceClassName]
//   - [IPLIOKitOperatorComposition.SetServiceClassName]
//   - [IPLIOKitOperatorComposition.Iterator]
//   - [IPLIOKitOperatorComposition.SetIterator]
//   - [IPLIOKitOperatorComposition.Conn]
//   - [IPLIOKitOperatorComposition.SetConn]
//   - [IPLIOKitOperatorComposition.OperatorBlock]
//   - [IPLIOKitOperatorComposition.SetOperatorBlock]
//   - [IPLIOKitOperatorComposition.MatchBlock]
//   - [IPLIOKitOperatorComposition.SetMatchBlock]
type IPLIOKitOperatorComposition interface {
	objectivec.IObject

	// Topic: Methods

	PropertiesForKey(key objectivec.IObject) objectivec.IObject
	Properties() objectivec.IObject
	PropertiesForKeys(keys objectivec.IObject) objectivec.IObject
	PropertiesFromIOEntryForKey(ioentry uint32, key objectivec.IObject) objectivec.IObject
	PropertiesFromIOEntry(ioentry uint32) objectivec.IObject
	Dealloc()
	InitWithOperatorForService(_operator objectivec.IObject, service objectivec.IObject) PLIOKitOperatorComposition
	InitWithOperatorForDynamicServiceClassForNotificationTypeWithMatchBlock(_operator objectivec.IObject, _class objectivec.IObject, type_ unsafe.Pointer, block unsafe.Pointer) PLIOKitOperatorComposition
	InitWithOperatorForServiceClassWithBlock(_operator objectivec.IObject, _class objectivec.IObject, block unsafe.Pointer) PLIOKitOperatorComposition
	InitWithOperatorForServiceWithBlock(_operator objectivec.IObject, service objectivec.IObject, block unsafe.Pointer) PLIOKitOperatorComposition
	InitWithOperatorForServiceClass(_operator objectivec.IObject, _class objectivec.IObject) PLIOKitOperatorComposition
	Operator() IPLOperator
	SetOperator(value IPLOperator)
	IoNotifyPort() *iokit.IONotificationPortRef
	SetIoNotifyPort(value *iokit.IONotificationPortRef)
	NotificationRef() uint32
	SetNotificationRef(value uint32)
	Service() uint32
	SetService(value uint32)
	ServiceName() string
	SetServiceName(value string)
	ServiceClassName() string
	SetServiceClassName(value string)
	Iterator() uint32
	SetIterator(value uint32)
	Conn() uint32
	SetConn(value uint32)
	OperatorBlock() unsafe.Pointer
	SetOperatorBlock(value unsafe.Pointer)
	MatchBlock() unsafe.Pointer
	SetMatchBlock(value unsafe.Pointer)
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

func NewPLIOKitOperatorCompositionWithOperatorForDynamicServiceClassForNotificationTypeWithMatchBlock(_operator objectivec.IObject, _class objectivec.IObject, type_ unsafe.Pointer, block unsafe.Pointer) PLIOKitOperatorComposition {
	instance := getPLIOKitOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOperator:forDynamicServiceClass:forNotificationType:withMatchBlock:"), _operator, _class, type_, block)
	return PLIOKitOperatorCompositionFromID(rv)
}

func NewPLIOKitOperatorCompositionWithOperatorForService(_operator objectivec.IObject, service objectivec.IObject) PLIOKitOperatorComposition {
	instance := getPLIOKitOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOperator:forService:"), _operator, service)
	return PLIOKitOperatorCompositionFromID(rv)
}

func NewPLIOKitOperatorCompositionWithOperatorForServiceClass(_operator objectivec.IObject, _class objectivec.IObject) PLIOKitOperatorComposition {
	instance := getPLIOKitOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOperator:forServiceClass:"), _operator, _class)
	return PLIOKitOperatorCompositionFromID(rv)
}

func NewPLIOKitOperatorCompositionWithOperatorForServiceClassWithBlock(_operator objectivec.IObject, _class objectivec.IObject, block unsafe.Pointer) PLIOKitOperatorComposition {
	instance := getPLIOKitOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOperator:forServiceClass:withBlock:"), _operator, _class, block)
	return PLIOKitOperatorCompositionFromID(rv)
}

func NewPLIOKitOperatorCompositionWithOperatorForServiceWithBlock(_operator objectivec.IObject, service objectivec.IObject, block unsafe.Pointer) PLIOKitOperatorComposition {
	instance := getPLIOKitOperatorCompositionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOperator:forService:withBlock:"), _operator, service, block)
	return PLIOKitOperatorCompositionFromID(rv)
}

func (p PLIOKitOperatorComposition) PropertiesForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("propertiesForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (p PLIOKitOperatorComposition) Properties() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("properties"))
	return objectivec.Object{ID: rv}
}
func (p PLIOKitOperatorComposition) PropertiesForKeys(keys objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("propertiesForKeys:"), keys)
	return objectivec.Object{ID: rv}
}
func (p PLIOKitOperatorComposition) PropertiesFromIOEntryForKey(ioentry uint32, key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("propertiesFromIOEntry:forKey:"), ioentry, key)
	return objectivec.Object{ID: rv}
}
func (p PLIOKitOperatorComposition) PropertiesFromIOEntry(ioentry uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("propertiesFromIOEntry:"), ioentry)
	return objectivec.Object{ID: rv}
}
func (p PLIOKitOperatorComposition) Dealloc() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dealloc"))
}
func (p PLIOKitOperatorComposition) InitWithOperatorForService(_operator objectivec.IObject, service objectivec.IObject) PLIOKitOperatorComposition {
	rv := objc.SendIfResponds[PLIOKitOperatorComposition](p.ID, objc.Sel("initWithOperator:forService:"), _operator, service)
	return rv
}
func (p PLIOKitOperatorComposition) InitWithOperatorForDynamicServiceClassForNotificationTypeWithMatchBlock(_operator objectivec.IObject, _class objectivec.IObject, type_ unsafe.Pointer, block unsafe.Pointer) PLIOKitOperatorComposition {
	rv := objc.SendIfResponds[PLIOKitOperatorComposition](p.ID, objc.Sel("initWithOperator:forDynamicServiceClass:forNotificationType:withMatchBlock:"), _operator, _class, type_, block)
	return rv
}
func (p PLIOKitOperatorComposition) InitWithOperatorForServiceClassWithBlock(_operator objectivec.IObject, _class objectivec.IObject, block unsafe.Pointer) PLIOKitOperatorComposition {
	rv := objc.SendIfResponds[PLIOKitOperatorComposition](p.ID, objc.Sel("initWithOperator:forServiceClass:withBlock:"), _operator, _class, block)
	return rv
}
func (p PLIOKitOperatorComposition) InitWithOperatorForServiceWithBlock(_operator objectivec.IObject, service objectivec.IObject, block unsafe.Pointer) PLIOKitOperatorComposition {
	rv := objc.SendIfResponds[PLIOKitOperatorComposition](p.ID, objc.Sel("initWithOperator:forService:withBlock:"), _operator, service, block)
	return rv
}
func (p PLIOKitOperatorComposition) InitWithOperatorForServiceClass(_operator objectivec.IObject, _class objectivec.IObject) PLIOKitOperatorComposition {
	rv := objc.SendIfResponds[PLIOKitOperatorComposition](p.ID, objc.Sel("initWithOperator:forServiceClass:"), _operator, _class)
	return rv
}

func (_PLIOKitOperatorCompositionClass PLIOKitOperatorCompositionClass) SnapshotFromIOEntryForKey(ioentry uint32, key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLIOKitOperatorCompositionClass.class), objc.Sel("snapshotFromIOEntry:forKey:"), ioentry, key)
	return objectivec.Object{ID: rv}
}
func (_PLIOKitOperatorCompositionClass PLIOKitOperatorCompositionClass) SnapshotFromIOEntry(ioentry uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLIOKitOperatorCompositionClass.class), objc.Sel("snapshotFromIOEntry:"), ioentry)
	return objectivec.Object{ID: rv}
}
func (_PLIOKitOperatorCompositionClass PLIOKitOperatorCompositionClass) SnapshotFromIOEntryForKeys(ioentry uint32, keys objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLIOKitOperatorCompositionClass.class), objc.Sel("snapshotFromIOEntry:forKeys:"), ioentry, keys)
	return objectivec.Object{ID: rv}
}

func (p PLIOKitOperatorComposition) Operator() IPLOperator {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("operator"))
	return PLOperatorFromID(objc.ID(rv))
}
func (p PLIOKitOperatorComposition) SetOperator(value IPLOperator) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOperator:"), value)
}
func (p PLIOKitOperatorComposition) IoNotifyPort() *iokit.IONotificationPortRef {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("ioNotifyPort"))
	return (*iokit.IONotificationPortRef)(rv)
}
func (p PLIOKitOperatorComposition) SetIoNotifyPort(value *iokit.IONotificationPortRef) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setIoNotifyPort:"), value)
}
func (p PLIOKitOperatorComposition) NotificationRef() uint32 {
	rv := objc.SendIfResponds[uint32](p.ID, objc.Sel("notificationRef"))
	return rv
}
func (p PLIOKitOperatorComposition) SetNotificationRef(value uint32) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setNotificationRef:"), value)
}
func (p PLIOKitOperatorComposition) Service() uint32 {
	rv := objc.SendIfResponds[uint32](p.ID, objc.Sel("service"))
	return rv
}
func (p PLIOKitOperatorComposition) SetService(value uint32) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setService:"), value)
}
func (p PLIOKitOperatorComposition) ServiceName() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("serviceName"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLIOKitOperatorComposition) SetServiceName(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setServiceName:"), objc.String(value))
}
func (p PLIOKitOperatorComposition) ServiceClassName() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("serviceClassName"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLIOKitOperatorComposition) SetServiceClassName(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setServiceClassName:"), objc.String(value))
}
func (p PLIOKitOperatorComposition) Iterator() uint32 {
	rv := objc.SendIfResponds[uint32](p.ID, objc.Sel("iterator"))
	return rv
}
func (p PLIOKitOperatorComposition) SetIterator(value uint32) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setIterator:"), value)
}
func (p PLIOKitOperatorComposition) Conn() uint32 {
	rv := objc.SendIfResponds[uint32](p.ID, objc.Sel("conn"))
	return rv
}
func (p PLIOKitOperatorComposition) SetConn(value uint32) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setConn:"), value)
}
func (p PLIOKitOperatorComposition) OperatorBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("operatorBlock"))
	return rv
}
func (p PLIOKitOperatorComposition) SetOperatorBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOperatorBlock:"), value)
}
func (p PLIOKitOperatorComposition) MatchBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("matchBlock"))
	return rv
}
func (p PLIOKitOperatorComposition) SetMatchBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setMatchBlock:"), value)
}
