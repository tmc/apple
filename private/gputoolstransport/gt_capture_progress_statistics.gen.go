// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTCaptureProgressStatistics] class.
var (
	_GTCaptureProgressStatisticsClass     GTCaptureProgressStatisticsClass
	_GTCaptureProgressStatisticsClassOnce sync.Once
)

func getGTCaptureProgressStatisticsClass() GTCaptureProgressStatisticsClass {
	_GTCaptureProgressStatisticsClassOnce.Do(func() {
		_GTCaptureProgressStatisticsClass = GTCaptureProgressStatisticsClass{class: objc.GetClass("GTCaptureProgressStatistics")}
	})
	return _GTCaptureProgressStatisticsClass
}

// GetGTCaptureProgressStatisticsClass returns the class object for GTCaptureProgressStatistics.
func GetGTCaptureProgressStatisticsClass() GTCaptureProgressStatisticsClass {
	return getGTCaptureProgressStatisticsClass()
}

type GTCaptureProgressStatisticsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTCaptureProgressStatisticsClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTCaptureProgressStatisticsClass) Alloc() GTCaptureProgressStatistics {
	rv := objc.SendIfResponds[GTCaptureProgressStatistics](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTCaptureProgressStatistics.GPUDataDownloaded]
//   - [GTCaptureProgressStatistics.SetGPUDataDownloaded]
//   - [GTCaptureProgressStatistics.GPUDataSize]
//   - [GTCaptureProgressStatistics.SetGPUDataSize]
//   - [GTCaptureProgressStatistics.CommitCount]
//   - [GTCaptureProgressStatistics.SetCommitCount]
//   - [GTCaptureProgressStatistics.CommitOther]
//   - [GTCaptureProgressStatistics.SetCommitOther]
//   - [GTCaptureProgressStatistics.EncodeWithCoder]
//   - [GTCaptureProgressStatistics.FrameCount]
//   - [GTCaptureProgressStatistics.SetFrameCount]
//   - [GTCaptureProgressStatistics.FrameOther]
//   - [GTCaptureProgressStatistics.SetFrameOther]
//   - [GTCaptureProgressStatistics.ResourceCount]
//   - [GTCaptureProgressStatistics.SetResourceCount]
//   - [GTCaptureProgressStatistics.ResourceDownloaded]
//   - [GTCaptureProgressStatistics.SetResourceDownloaded]
//   - [GTCaptureProgressStatistics.InitWithCoder]
type GTCaptureProgressStatistics struct {
	objectivec.Object
}

// GTCaptureProgressStatisticsFromID constructs a [GTCaptureProgressStatistics] from an objc.ID.
func GTCaptureProgressStatisticsFromID(id objc.ID) GTCaptureProgressStatistics {
	return GTCaptureProgressStatistics{objectivec.Object{ID: id}}
}

// Ensure GTCaptureProgressStatistics implements IGTCaptureProgressStatistics.
var _ IGTCaptureProgressStatistics = GTCaptureProgressStatistics{}

// An interface definition for the [GTCaptureProgressStatistics] class.
//
// # Methods
//
//   - [IGTCaptureProgressStatistics.GPUDataDownloaded]
//   - [IGTCaptureProgressStatistics.SetGPUDataDownloaded]
//   - [IGTCaptureProgressStatistics.GPUDataSize]
//   - [IGTCaptureProgressStatistics.SetGPUDataSize]
//   - [IGTCaptureProgressStatistics.CommitCount]
//   - [IGTCaptureProgressStatistics.SetCommitCount]
//   - [IGTCaptureProgressStatistics.CommitOther]
//   - [IGTCaptureProgressStatistics.SetCommitOther]
//   - [IGTCaptureProgressStatistics.EncodeWithCoder]
//   - [IGTCaptureProgressStatistics.FrameCount]
//   - [IGTCaptureProgressStatistics.SetFrameCount]
//   - [IGTCaptureProgressStatistics.FrameOther]
//   - [IGTCaptureProgressStatistics.SetFrameOther]
//   - [IGTCaptureProgressStatistics.ResourceCount]
//   - [IGTCaptureProgressStatistics.SetResourceCount]
//   - [IGTCaptureProgressStatistics.ResourceDownloaded]
//   - [IGTCaptureProgressStatistics.SetResourceDownloaded]
//   - [IGTCaptureProgressStatistics.InitWithCoder]
type IGTCaptureProgressStatistics interface {
	objectivec.IObject

	// Topic: Methods

	GPUDataDownloaded() uint64
	SetGPUDataDownloaded(value uint64)
	GPUDataSize() uint64
	SetGPUDataSize(value uint64)
	CommitCount() uint64
	SetCommitCount(value uint64)
	CommitOther() uint64
	SetCommitOther(value uint64)
	EncodeWithCoder(coder foundation.INSCoder)
	FrameCount() uint64
	SetFrameCount(value uint64)
	FrameOther() uint64
	SetFrameOther(value uint64)
	ResourceCount() uint64
	SetResourceCount(value uint64)
	ResourceDownloaded() uint64
	SetResourceDownloaded(value uint64)
	InitWithCoder(coder foundation.INSCoder) GTCaptureProgressStatistics
}

// Init initializes the instance.
func (g GTCaptureProgressStatistics) Init() GTCaptureProgressStatistics {
	rv := objc.SendIfResponds[GTCaptureProgressStatistics](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTCaptureProgressStatistics) Autorelease() GTCaptureProgressStatistics {
	rv := objc.SendIfResponds[GTCaptureProgressStatistics](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTCaptureProgressStatistics creates a new GTCaptureProgressStatistics instance.
func NewGTCaptureProgressStatistics() GTCaptureProgressStatistics {
	class := getGTCaptureProgressStatisticsClass()
	rv := objc.SendIfResponds[GTCaptureProgressStatistics](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTCaptureProgressStatisticsWithCoder(coder objectivec.IObject) GTCaptureProgressStatistics {
	instance := getGTCaptureProgressStatisticsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCaptureProgressStatistics{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTCaptureProgressStatisticsFromID(rv)
}

func (g GTCaptureProgressStatistics) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTCaptureProgressStatistics) InitWithCoder(coder foundation.INSCoder) GTCaptureProgressStatistics {
	rv := objc.SendIfResponds[GTCaptureProgressStatistics](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTCaptureProgressStatisticsClass GTCaptureProgressStatisticsClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTCaptureProgressStatisticsClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTCaptureProgressStatistics) GPUDataDownloaded() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("GPUDataDownloaded"))
	return rv
}
func (g GTCaptureProgressStatistics) SetGPUDataDownloaded(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setGPUDataDownloaded:"), value)
}
func (g GTCaptureProgressStatistics) GPUDataSize() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("GPUDataSize"))
	return rv
}
func (g GTCaptureProgressStatistics) SetGPUDataSize(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setGPUDataSize:"), value)
}
func (g GTCaptureProgressStatistics) CommitCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("commitCount"))
	return rv
}
func (g GTCaptureProgressStatistics) SetCommitCount(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCommitCount:"), value)
}
func (g GTCaptureProgressStatistics) CommitOther() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("commitOther"))
	return rv
}
func (g GTCaptureProgressStatistics) SetCommitOther(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCommitOther:"), value)
}
func (g GTCaptureProgressStatistics) FrameCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("frameCount"))
	return rv
}
func (g GTCaptureProgressStatistics) SetFrameCount(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFrameCount:"), value)
}
func (g GTCaptureProgressStatistics) FrameOther() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("frameOther"))
	return rv
}
func (g GTCaptureProgressStatistics) SetFrameOther(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFrameOther:"), value)
}
func (g GTCaptureProgressStatistics) ResourceCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("resourceCount"))
	return rv
}
func (g GTCaptureProgressStatistics) SetResourceCount(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setResourceCount:"), value)
}
func (g GTCaptureProgressStatistics) ResourceDownloaded() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("resourceDownloaded"))
	return rv
}
func (g GTCaptureProgressStatistics) SetResourceDownloaded(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setResourceDownloaded:"), value)
}
