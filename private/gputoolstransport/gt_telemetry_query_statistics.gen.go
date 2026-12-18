// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTelemetryQueryStatistics] class.
var (
	_GTTelemetryQueryStatisticsClass     GTTelemetryQueryStatisticsClass
	_GTTelemetryQueryStatisticsClassOnce sync.Once
)

func getGTTelemetryQueryStatisticsClass() GTTelemetryQueryStatisticsClass {
	_GTTelemetryQueryStatisticsClassOnce.Do(func() {
		_GTTelemetryQueryStatisticsClass = GTTelemetryQueryStatisticsClass{class: objc.GetClass("GTTelemetryQueryStatistics")}
	})
	return _GTTelemetryQueryStatisticsClass
}

// GetGTTelemetryQueryStatisticsClass returns the class object for GTTelemetryQueryStatistics.
func GetGTTelemetryQueryStatisticsClass() GTTelemetryQueryStatisticsClass {
	return getGTTelemetryQueryStatisticsClass()
}

type GTTelemetryQueryStatisticsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTelemetryQueryStatisticsClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTelemetryQueryStatisticsClass) Alloc() GTTelemetryQueryStatistics {
	rv := objc.SendIfResponds[GTTelemetryQueryStatistics](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTelemetryQueryStatistics struct {
	GTTelemetryRequest
}

// GTTelemetryQueryStatisticsFromID constructs a [GTTelemetryQueryStatistics] from an objc.ID.
func GTTelemetryQueryStatisticsFromID(id objc.ID) GTTelemetryQueryStatistics {
	return GTTelemetryQueryStatistics{GTTelemetryRequest: GTTelemetryRequestFromID(id)}
}

// Ensure GTTelemetryQueryStatistics implements IGTTelemetryQueryStatistics.
var _ IGTTelemetryQueryStatistics = GTTelemetryQueryStatistics{}

// An interface definition for the [GTTelemetryQueryStatistics] class.
type IGTTelemetryQueryStatistics interface {
	IGTTelemetryRequest
}

// Init initializes the instance.
func (g GTTelemetryQueryStatistics) Init() GTTelemetryQueryStatistics {
	rv := objc.SendIfResponds[GTTelemetryQueryStatistics](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTelemetryQueryStatistics) Autorelease() GTTelemetryQueryStatistics {
	rv := objc.SendIfResponds[GTTelemetryQueryStatistics](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTelemetryQueryStatistics creates a new GTTelemetryQueryStatistics instance.
func NewGTTelemetryQueryStatistics() GTTelemetryQueryStatistics {
	class := getGTTelemetryQueryStatisticsClass()
	rv := objc.SendIfResponds[GTTelemetryQueryStatistics](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTelemetryQueryStatisticsNoRequestID() GTTelemetryQueryStatistics {
	instance := getGTTelemetryQueryStatisticsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTTelemetryQueryStatistics{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTTelemetryQueryStatisticsFromID(rv)
}

func NewGTTelemetryQueryStatisticsWithCoder(coder objectivec.IObject) GTTelemetryQueryStatistics {
	instance := getGTTelemetryQueryStatisticsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTTelemetryQueryStatistics{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTTelemetryQueryStatisticsFromID(rv)
}
