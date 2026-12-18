// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PowerlogCore] class.
var (
	_PowerlogCoreClass     PowerlogCoreClass
	_PowerlogCoreClassOnce sync.Once
)

func getPowerlogCoreClass() PowerlogCoreClass {
	_PowerlogCoreClassOnce.Do(func() {
		_PowerlogCoreClass = PowerlogCoreClass{class: objc.GetClass("PowerlogCore")}
	})
	return _PowerlogCoreClass
}

// GetPowerlogCoreClass returns the class object for PowerlogCore.
func GetPowerlogCoreClass() PowerlogCoreClass {
	return getPowerlogCoreClass()
}

type PowerlogCoreClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PowerlogCoreClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PowerlogCoreClass) Alloc() PowerlogCore {
	rv := objc.SendIfResponds[PowerlogCore](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PowerlogCore.Agents]
//   - [PowerlogCore.Collection]
//   - [PowerlogCore.CoreStorage]
//   - [PowerlogCore.DidRecieveMemoryPressureWarning]
//   - [PowerlogCore.FireSBCListener]
//   - [PowerlogCore.SetFireSBCListener]
//   - [PowerlogCore.FireSignificantBatteryChangeNotification]
//   - [PowerlogCore.LaunchDate]
//   - [PowerlogCore.Services]
//   - [PowerlogCore.SetupForPreUnlockTelemetry]
//   - [PowerlogCore.StartCore]
//   - [PowerlogCore.StartCoreForTest]
//   - [PowerlogCore.StopCore]
//   - [PowerlogCore.Storage]
//   - [PowerlogCore.UserRequestTransaction]
//   - [PowerlogCore.SetUserRequestTransaction]
type PowerlogCore struct {
	objectivec.Object
}

// PowerlogCoreFromID constructs a [PowerlogCore] from an objc.ID.
func PowerlogCoreFromID(id objc.ID) PowerlogCore {
	return PowerlogCore{objectivec.Object{ID: id}}
}

// Ensure PowerlogCore implements IPowerlogCore.
var _ IPowerlogCore = PowerlogCore{}

// An interface definition for the [PowerlogCore] class.
//
// # Methods
//
//   - [IPowerlogCore.Agents]
//   - [IPowerlogCore.Collection]
//   - [IPowerlogCore.CoreStorage]
//   - [IPowerlogCore.DidRecieveMemoryPressureWarning]
//   - [IPowerlogCore.FireSBCListener]
//   - [IPowerlogCore.SetFireSBCListener]
//   - [IPowerlogCore.FireSignificantBatteryChangeNotification]
//   - [IPowerlogCore.LaunchDate]
//   - [IPowerlogCore.Services]
//   - [IPowerlogCore.SetupForPreUnlockTelemetry]
//   - [IPowerlogCore.StartCore]
//   - [IPowerlogCore.StartCoreForTest]
//   - [IPowerlogCore.StopCore]
//   - [IPowerlogCore.Storage]
//   - [IPowerlogCore.UserRequestTransaction]
//   - [IPowerlogCore.SetUserRequestTransaction]
type IPowerlogCore interface {
	objectivec.IObject

	// Topic: Methods

	Agents() IPLCoreAgent
	Collection() IPPSCollectionOperator
	CoreStorage() IPPSCoreStorage
	DidRecieveMemoryPressureWarning()
	FireSBCListener() IPLCFNotificationOperatorComposition
	SetFireSBCListener(value IPLCFNotificationOperatorComposition)
	FireSignificantBatteryChangeNotification()
	LaunchDate() foundation.NSDate
	Services() IPLCoreService
	SetupForPreUnlockTelemetry()
	StartCore()
	StartCoreForTest()
	StopCore()
	Storage() IPLCoreStorage
	UserRequestTransaction() objectivec.Object
	SetUserRequestTransaction(value objectivec.Object)
}

// Init initializes the instance.
func (p PowerlogCore) Init() PowerlogCore {
	rv := objc.SendIfResponds[PowerlogCore](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PowerlogCore) Autorelease() PowerlogCore {
	rv := objc.SendIfResponds[PowerlogCore](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPowerlogCore creates a new PowerlogCore instance.
func NewPowerlogCore() PowerlogCore {
	class := getPowerlogCoreClass()
	rv := objc.SendIfResponds[PowerlogCore](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PowerlogCore) DidRecieveMemoryPressureWarning() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("didRecieveMemoryPressureWarning"))
}
func (p PowerlogCore) FireSignificantBatteryChangeNotification() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("fireSignificantBatteryChangeNotification"))
}
func (p PowerlogCore) SetupForPreUnlockTelemetry() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setupForPreUnlockTelemetry"))
}
func (p PowerlogCore) StartCore() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("startCore"))
}
func (p PowerlogCore) StartCoreForTest() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("startCoreForTest"))
}
func (p PowerlogCore) StopCore() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("stopCore"))
}

func (_PowerlogCoreClass PowerlogCoreClass) AllowRun() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PowerlogCoreClass.class), objc.Sel("allowRun"))
	return rv
}
func (_PowerlogCoreClass PowerlogCoreClass) DeprecateOldFullMode() {
	objc.SendIfResponds[struct{}](objc.ID(_PowerlogCoreClass.class), objc.Sel("deprecateOldFullMode"))
}
func (_PowerlogCoreClass PowerlogCoreClass) IsDebugEnabled() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PowerlogCoreClass.class), objc.Sel("isDebugEnabled"))
	return rv
}
func (_PowerlogCoreClass PowerlogCoreClass) SetupCore() {
	objc.SendIfResponds[struct{}](objc.ID(_PowerlogCoreClass.class), objc.Sel("setupCore"))
}
func (_PowerlogCoreClass PowerlogCoreClass) SharedCore() PowerlogCore {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PowerlogCoreClass.class), objc.Sel("sharedCore"))
	return PowerlogCoreFromID(rv)
}
func (_PowerlogCoreClass PowerlogCoreClass) SharedCoreStarted() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PowerlogCoreClass.class), objc.Sel("sharedCoreStarted"))
	return rv
}

func (p PowerlogCore) Agents() IPLCoreAgent {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("agents"))
	return PLCoreAgentFromID(objc.ID(rv))
}
func (p PowerlogCore) Collection() IPPSCollectionOperator {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("collection"))
	return PPSCollectionOperatorFromID(objc.ID(rv))
}
func (p PowerlogCore) CoreStorage() IPPSCoreStorage {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("coreStorage"))
	return PPSCoreStorageFromID(objc.ID(rv))
}
func (p PowerlogCore) FireSBCListener() IPLCFNotificationOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("fireSBCListener"))
	return PLCFNotificationOperatorCompositionFromID(objc.ID(rv))
}
func (p PowerlogCore) SetFireSBCListener(value IPLCFNotificationOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setFireSBCListener:"), value)
}
func (p PowerlogCore) LaunchDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("launchDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PowerlogCore) Services() IPLCoreService {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("services"))
	return PLCoreServiceFromID(objc.ID(rv))
}
func (p PowerlogCore) Storage() IPLCoreStorage {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("storage"))
	return PLCoreStorageFromID(objc.ID(rv))
}
func (p PowerlogCore) UserRequestTransaction() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("userRequestTransaction"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PowerlogCore) SetUserRequestTransaction(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setUserRequestTransaction:"), value)
}
