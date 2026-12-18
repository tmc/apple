// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PPSCollectionOperator] class.
var (
	_PPSCollectionOperatorClass     PPSCollectionOperatorClass
	_PPSCollectionOperatorClassOnce sync.Once
)

func getPPSCollectionOperatorClass() PPSCollectionOperatorClass {
	_PPSCollectionOperatorClassOnce.Do(func() {
		_PPSCollectionOperatorClass = PPSCollectionOperatorClass{class: objc.GetClass("PPSCollectionOperator")}
	})
	return _PPSCollectionOperatorClass
}

// GetPPSCollectionOperatorClass returns the class object for PPSCollectionOperator.
func GetPPSCollectionOperatorClass() PPSCollectionOperatorClass {
	return getPPSCollectionOperatorClass()
}

type PPSCollectionOperatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PPSCollectionOperatorClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PPSCollectionOperatorClass) Alloc() PPSCollectionOperator {
	rv := objc.SendIfResponds[PPSCollectionOperator](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PPSCollectionOperator.AllowlistResponder]
//   - [PPSCollectionOperator.SetAllowlistResponder]
//   - [PPSCollectionOperator.MetricListener]
//   - [PPSCollectionOperator.SetMetricListener]
//   - [PPSCollectionOperator.Monitor]
//   - [PPSCollectionOperator.SetMonitor]
//   - [PPSCollectionOperator.MonitorMetricsForSubsystemCategoryPayload]
//   - [PPSCollectionOperator.MonitoredCategory]
//   - [PPSCollectionOperator.SetMonitoredCategory]
//   - [PPSCollectionOperator.MonitoredSubsystem]
//   - [PPSCollectionOperator.SetMonitoredSubsystem]
//   - [PPSCollectionOperator.StartCollection]
//   - [PPSCollectionOperator.StartMonitor]
//   - [PPSCollectionOperator.SetStartMonitor]
//   - [PPSCollectionOperator.StopMonitor]
//   - [PPSCollectionOperator.SetStopMonitor]
type PPSCollectionOperator struct {
	PLOperator
}

// PPSCollectionOperatorFromID constructs a [PPSCollectionOperator] from an objc.ID.
func PPSCollectionOperatorFromID(id objc.ID) PPSCollectionOperator {
	return PPSCollectionOperator{PLOperator: PLOperatorFromID(id)}
}

// Ensure PPSCollectionOperator implements IPPSCollectionOperator.
var _ IPPSCollectionOperator = PPSCollectionOperator{}

// An interface definition for the [PPSCollectionOperator] class.
//
// # Methods
//
//   - [IPPSCollectionOperator.AllowlistResponder]
//   - [IPPSCollectionOperator.SetAllowlistResponder]
//   - [IPPSCollectionOperator.MetricListener]
//   - [IPPSCollectionOperator.SetMetricListener]
//   - [IPPSCollectionOperator.Monitor]
//   - [IPPSCollectionOperator.SetMonitor]
//   - [IPPSCollectionOperator.MonitorMetricsForSubsystemCategoryPayload]
//   - [IPPSCollectionOperator.MonitoredCategory]
//   - [IPPSCollectionOperator.SetMonitoredCategory]
//   - [IPPSCollectionOperator.MonitoredSubsystem]
//   - [IPPSCollectionOperator.SetMonitoredSubsystem]
//   - [IPPSCollectionOperator.StartCollection]
//   - [IPPSCollectionOperator.StartMonitor]
//   - [IPPSCollectionOperator.SetStartMonitor]
//   - [IPPSCollectionOperator.StopMonitor]
//   - [IPPSCollectionOperator.SetStopMonitor]
type IPPSCollectionOperator interface {
	IPLOperator

	// Topic: Methods

	AllowlistResponder() IPLXPCResponderOperatorComposition
	SetAllowlistResponder(value IPLXPCResponderOperatorComposition)
	MetricListener() IPLXPCListenerOperatorComposition
	SetMetricListener(value IPLXPCListenerOperatorComposition)
	Monitor() bool
	SetMonitor(value bool)
	MonitorMetricsForSubsystemCategoryPayload(subsystem objectivec.IObject, category objectivec.IObject, payload objectivec.IObject)
	MonitoredCategory() string
	SetMonitoredCategory(value string)
	MonitoredSubsystem() string
	SetMonitoredSubsystem(value string)
	StartCollection()
	StartMonitor() IPLCFNotificationOperatorComposition
	SetStartMonitor(value IPLCFNotificationOperatorComposition)
	StopMonitor() IPLCFNotificationOperatorComposition
	SetStopMonitor(value IPLCFNotificationOperatorComposition)
}

// Init initializes the instance.
func (p PPSCollectionOperator) Init() PPSCollectionOperator {
	rv := objc.SendIfResponds[PPSCollectionOperator](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PPSCollectionOperator) Autorelease() PPSCollectionOperator {
	rv := objc.SendIfResponds[PPSCollectionOperator](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPPSCollectionOperator creates a new PPSCollectionOperator instance.
func NewPPSCollectionOperator() PPSCollectionOperator {
	class := getPPSCollectionOperatorClass()
	rv := objc.SendIfResponds[PPSCollectionOperator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPPSCollectionOperatorForTest() PPSCollectionOperator {
	instance := getPPSCollectionOperatorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initForTest")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PPSCollectionOperator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initForTest"))
	return PPSCollectionOperatorFromID(rv)
}

func (p PPSCollectionOperator) MonitorMetricsForSubsystemCategoryPayload(subsystem objectivec.IObject, category objectivec.IObject, payload objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("monitorMetricsForSubsystem:category:payload:"), subsystem, category, payload)
}
func (p PPSCollectionOperator) StartCollection() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("startCollection"))
}

func (p PPSCollectionOperator) AllowlistResponder() IPLXPCResponderOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("allowlistResponder"))
	return PLXPCResponderOperatorCompositionFromID(objc.ID(rv))
}
func (p PPSCollectionOperator) SetAllowlistResponder(value IPLXPCResponderOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setAllowlistResponder:"), value)
}
func (p PPSCollectionOperator) MetricListener() IPLXPCListenerOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("metricListener"))
	return PLXPCListenerOperatorCompositionFromID(objc.ID(rv))
}
func (p PPSCollectionOperator) SetMetricListener(value IPLXPCListenerOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setMetricListener:"), value)
}
func (p PPSCollectionOperator) Monitor() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("monitor"))
	return rv
}
func (p PPSCollectionOperator) SetMonitor(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setMonitor:"), value)
}
func (p PPSCollectionOperator) MonitoredCategory() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("monitoredCategory"))
	return foundation.NSStringFromID(rv).String()
}
func (p PPSCollectionOperator) SetMonitoredCategory(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setMonitoredCategory:"), objc.String(value))
}
func (p PPSCollectionOperator) MonitoredSubsystem() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("monitoredSubsystem"))
	return foundation.NSStringFromID(rv).String()
}
func (p PPSCollectionOperator) SetMonitoredSubsystem(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setMonitoredSubsystem:"), objc.String(value))
}
func (p PPSCollectionOperator) StartMonitor() IPLCFNotificationOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("startMonitor"))
	return PLCFNotificationOperatorCompositionFromID(objc.ID(rv))
}
func (p PPSCollectionOperator) SetStartMonitor(value IPLCFNotificationOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStartMonitor:"), value)
}
func (p PPSCollectionOperator) StopMonitor() IPLCFNotificationOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stopMonitor"))
	return PLCFNotificationOperatorCompositionFromID(objc.ID(rv))
}
func (p PPSCollectionOperator) SetStopMonitor(value IPLCFNotificationOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStopMonitor:"), value)
}
