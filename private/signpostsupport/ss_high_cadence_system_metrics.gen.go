// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSHighCadenceSystemMetrics] class.
var (
	_SSHighCadenceSystemMetricsClass     SSHighCadenceSystemMetricsClass
	_SSHighCadenceSystemMetricsClassOnce sync.Once
)

func getSSHighCadenceSystemMetricsClass() SSHighCadenceSystemMetricsClass {
	_SSHighCadenceSystemMetricsClassOnce.Do(func() {
		_SSHighCadenceSystemMetricsClass = SSHighCadenceSystemMetricsClass{class: objc.GetClass("SSHighCadenceSystemMetrics")}
	})
	return _SSHighCadenceSystemMetricsClass
}

// GetSSHighCadenceSystemMetricsClass returns the class object for SSHighCadenceSystemMetrics.
func GetSSHighCadenceSystemMetricsClass() SSHighCadenceSystemMetricsClass {
	return getSSHighCadenceSystemMetricsClass()
}

type SSHighCadenceSystemMetricsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSHighCadenceSystemMetricsClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSHighCadenceSystemMetricsClass) Alloc() SSHighCadenceSystemMetrics {
	rv := objc.SendIfResponds[SSHighCadenceSystemMetrics](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSHighCadenceSystemMetrics.AveragePstrMilliWatts]
//   - [SSHighCadenceSystemMetrics.ClusterEntries]
//   - [SSHighCadenceSystemMetrics.EcpuUtilControllerEngagedMilliSeconds]
//   - [SSHighCadenceSystemMetrics.EcpuUtilControllerEngagedPercentage]
//   - [SSHighCadenceSystemMetrics.HighCadenceBuffer]
//   - [SSHighCadenceSystemMetrics.PackageStats]
//   - [SSHighCadenceSystemMetrics.PstrMilliJoules]
//   - [SSHighCadenceSystemMetrics.SampledTcmbCelsius]
//   - [SSHighCadenceSystemMetrics.SampledXpptMilliWatts]
type SSHighCadenceSystemMetrics struct {
	SSPSMMetrics
}

// SSHighCadenceSystemMetricsFromID constructs a [SSHighCadenceSystemMetrics] from an objc.ID.
func SSHighCadenceSystemMetricsFromID(id objc.ID) SSHighCadenceSystemMetrics {
	return SSHighCadenceSystemMetrics{SSPSMMetrics: SSPSMMetricsFromID(id)}
}

// Ensure SSHighCadenceSystemMetrics implements ISSHighCadenceSystemMetrics.
var _ ISSHighCadenceSystemMetrics = SSHighCadenceSystemMetrics{}

// An interface definition for the [SSHighCadenceSystemMetrics] class.
//
// # Methods
//
//   - [ISSHighCadenceSystemMetrics.AveragePstrMilliWatts]
//   - [ISSHighCadenceSystemMetrics.ClusterEntries]
//   - [ISSHighCadenceSystemMetrics.EcpuUtilControllerEngagedMilliSeconds]
//   - [ISSHighCadenceSystemMetrics.EcpuUtilControllerEngagedPercentage]
//   - [ISSHighCadenceSystemMetrics.HighCadenceBuffer]
//   - [ISSHighCadenceSystemMetrics.PackageStats]
//   - [ISSHighCadenceSystemMetrics.PstrMilliJoules]
//   - [ISSHighCadenceSystemMetrics.SampledTcmbCelsius]
//   - [ISSHighCadenceSystemMetrics.SampledXpptMilliWatts]
type ISSHighCadenceSystemMetrics interface {
	ISSPSMMetrics

	// Topic: Methods

	AveragePstrMilliWatts() foundation.NSNumber
	ClusterEntries() foundation.INSArray
	EcpuUtilControllerEngagedMilliSeconds() foundation.NSNumber
	EcpuUtilControllerEngagedPercentage() foundation.NSNumber
	HighCadenceBuffer() ISSPSMHighCadenceBuffer
	PackageStats() ISSCLPCPackageStats
	PstrMilliJoules() foundation.NSNumber
	SampledTcmbCelsius() foundation.NSNumber
	SampledXpptMilliWatts() foundation.NSNumber
}

// Init initializes the instance.
func (s SSHighCadenceSystemMetrics) Init() SSHighCadenceSystemMetrics {
	rv := objc.SendIfResponds[SSHighCadenceSystemMetrics](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSHighCadenceSystemMetrics) Autorelease() SSHighCadenceSystemMetrics {
	rv := objc.SendIfResponds[SSHighCadenceSystemMetrics](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSHighCadenceSystemMetrics creates a new SSHighCadenceSystemMetrics instance.
func NewSSHighCadenceSystemMetrics() SSHighCadenceSystemMetrics {
	class := getSSHighCadenceSystemMetricsClass()
	rv := objc.SendIfResponds[SSHighCadenceSystemMetrics](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSHighCadenceSystemMetricsWithEventErrorOut(event objectivec.IObject, out *objc.ID) SSHighCadenceSystemMetrics {
	instance := getSSHighCadenceSystemMetricsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEvent:errorOut:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSHighCadenceSystemMetrics{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEvent:errorOut:"), event, unsafe.Pointer(out))
	return SSHighCadenceSystemMetricsFromID(rv)
}

func (s SSHighCadenceSystemMetrics) AveragePstrMilliWatts() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("averagePstrMilliWatts"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSHighCadenceSystemMetrics) ClusterEntries() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("clusterEntries"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSHighCadenceSystemMetrics) EcpuUtilControllerEngagedMilliSeconds() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("ecpuUtilControllerEngagedMilliSeconds"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSHighCadenceSystemMetrics) EcpuUtilControllerEngagedPercentage() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("ecpuUtilControllerEngagedPercentage"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSHighCadenceSystemMetrics) HighCadenceBuffer() ISSPSMHighCadenceBuffer {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("highCadenceBuffer"))
	return SSPSMHighCadenceBufferFromID(objc.ID(rv))
}
func (s SSHighCadenceSystemMetrics) PackageStats() ISSCLPCPackageStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("packageStats"))
	return SSCLPCPackageStatsFromID(objc.ID(rv))
}
func (s SSHighCadenceSystemMetrics) PstrMilliJoules() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("pstrMilliJoules"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSHighCadenceSystemMetrics) SampledTcmbCelsius() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("sampledTcmbCelsius"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSHighCadenceSystemMetrics) SampledXpptMilliWatts() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("sampledXpptMilliWatts"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
