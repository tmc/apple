// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTSysmonCPUUsageEntry] class.
var (
	_DTSysmonCPUUsageEntryClass     DTSysmonCPUUsageEntryClass
	_DTSysmonCPUUsageEntryClassOnce sync.Once
)

func getDTSysmonCPUUsageEntryClass() DTSysmonCPUUsageEntryClass {
	_DTSysmonCPUUsageEntryClassOnce.Do(func() {
		_DTSysmonCPUUsageEntryClass = DTSysmonCPUUsageEntryClass{class: objc.GetClass("DTSysmonCPUUsageEntry")}
	})
	return _DTSysmonCPUUsageEntryClass
}

// GetDTSysmonCPUUsageEntryClass returns the class object for DTSysmonCPUUsageEntry.
func GetDTSysmonCPUUsageEntryClass() DTSysmonCPUUsageEntryClass {
	return getDTSysmonCPUUsageEntryClass()
}

type DTSysmonCPUUsageEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTSysmonCPUUsageEntryClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTSysmonCPUUsageEntryClass) Alloc() DTSysmonCPUUsageEntry {
	rv := objc.SendIfResponds[DTSysmonCPUUsageEntry](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTSysmonCPUUsageEntry.NiceLoad]
//   - [DTSysmonCPUUsageEntry.SetNiceLoad]
//   - [DTSysmonCPUUsageEntry.SystemLoad]
//   - [DTSysmonCPUUsageEntry.SetSystemLoad]
//   - [DTSysmonCPUUsageEntry.TotalLoad]
//   - [DTSysmonCPUUsageEntry.SetTotalLoad]
//   - [DTSysmonCPUUsageEntry.UserLoad]
//   - [DTSysmonCPUUsageEntry.SetUserLoad]
//   - [DTSysmonCPUUsageEntry.InitWithTotalUserSystemNice]
type DTSysmonCPUUsageEntry struct {
	objectivec.Object
}

// DTSysmonCPUUsageEntryFromID constructs a [DTSysmonCPUUsageEntry] from an objc.ID.
func DTSysmonCPUUsageEntryFromID(id objc.ID) DTSysmonCPUUsageEntry {
	return DTSysmonCPUUsageEntry{objectivec.Object{ID: id}}
}

// Ensure DTSysmonCPUUsageEntry implements IDTSysmonCPUUsageEntry.
var _ IDTSysmonCPUUsageEntry = DTSysmonCPUUsageEntry{}

// An interface definition for the [DTSysmonCPUUsageEntry] class.
//
// # Methods
//
//   - [IDTSysmonCPUUsageEntry.NiceLoad]
//   - [IDTSysmonCPUUsageEntry.SetNiceLoad]
//   - [IDTSysmonCPUUsageEntry.SystemLoad]
//   - [IDTSysmonCPUUsageEntry.SetSystemLoad]
//   - [IDTSysmonCPUUsageEntry.TotalLoad]
//   - [IDTSysmonCPUUsageEntry.SetTotalLoad]
//   - [IDTSysmonCPUUsageEntry.UserLoad]
//   - [IDTSysmonCPUUsageEntry.SetUserLoad]
//   - [IDTSysmonCPUUsageEntry.InitWithTotalUserSystemNice]
type IDTSysmonCPUUsageEntry interface {
	objectivec.IObject

	// Topic: Methods

	NiceLoad() float64
	SetNiceLoad(value float64)
	SystemLoad() float64
	SetSystemLoad(value float64)
	TotalLoad() float64
	SetTotalLoad(value float64)
	UserLoad() float64
	SetUserLoad(value float64)
	InitWithTotalUserSystemNice(total float64, user float64, system float64, nice float64) DTSysmonCPUUsageEntry
}

// Init initializes the instance.
func (d DTSysmonCPUUsageEntry) Init() DTSysmonCPUUsageEntry {
	rv := objc.SendIfResponds[DTSysmonCPUUsageEntry](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTSysmonCPUUsageEntry) Autorelease() DTSysmonCPUUsageEntry {
	rv := objc.SendIfResponds[DTSysmonCPUUsageEntry](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTSysmonCPUUsageEntry creates a new DTSysmonCPUUsageEntry instance.
func NewDTSysmonCPUUsageEntry() DTSysmonCPUUsageEntry {
	class := getDTSysmonCPUUsageEntryClass()
	rv := objc.SendIfResponds[DTSysmonCPUUsageEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTSysmonCPUUsageEntryWithTotalUserSystemNice(total float64, user float64, system float64, nice float64) DTSysmonCPUUsageEntry {
	instance := getDTSysmonCPUUsageEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTotal:user:system:nice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTSysmonCPUUsageEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTotal:user:system:nice:"), total, user, system, nice)
	return DTSysmonCPUUsageEntryFromID(rv)
}

func (d DTSysmonCPUUsageEntry) InitWithTotalUserSystemNice(total float64, user float64, system float64, nice float64) DTSysmonCPUUsageEntry {
	rv := objc.SendIfResponds[DTSysmonCPUUsageEntry](d.ID, objc.Sel("initWithTotal:user:system:nice:"), total, user, system, nice)
	return rv
}

func (d DTSysmonCPUUsageEntry) NiceLoad() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("niceLoad"))
	return rv
}
func (d DTSysmonCPUUsageEntry) SetNiceLoad(value float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setNiceLoad:"), value)
}
func (d DTSysmonCPUUsageEntry) SystemLoad() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("systemLoad"))
	return rv
}
func (d DTSysmonCPUUsageEntry) SetSystemLoad(value float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSystemLoad:"), value)
}
func (d DTSysmonCPUUsageEntry) TotalLoad() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("totalLoad"))
	return rv
}
func (d DTSysmonCPUUsageEntry) SetTotalLoad(value float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTotalLoad:"), value)
}
func (d DTSysmonCPUUsageEntry) UserLoad() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("userLoad"))
	return rv
}
func (d DTSysmonCPUUsageEntry) SetUserLoad(value float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setUserLoad:"), value)
}
