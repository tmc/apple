// Code generated from Apple documentation for performancecontrolkit. DO NOT EDIT.

package performancecontrolkit

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CLPCUserClient] class.
var (
	_CLPCUserClientClass     CLPCUserClientClass
	_CLPCUserClientClassOnce sync.Once
)

func getCLPCUserClientClass() CLPCUserClientClass {
	_CLPCUserClientClassOnce.Do(func() {
		_CLPCUserClientClass = CLPCUserClientClass{class: objc.GetClass("CLPCUserClient")}
	})
	return _CLPCUserClientClass
}

// GetCLPCUserClientClass returns the class object for CLPCUserClient.
func GetCLPCUserClientClass() CLPCUserClientClass {
	return getCLPCUserClientClass()
}

type CLPCUserClientClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CLPCUserClientClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CLPCUserClientClass) Alloc() CLPCUserClient {
	rv := objc.SendIfResponds[CLPCUserClient](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CLPCUserClient.IsInContextualPowerMode]
//   - [CLPCUserClient.IsInDockMode]
//   - [CLPCUserClient.IsInGameMode]
//   - [CLPCUserClient.IsInHotInPocketMode]
//   - [CLPCUserClient.IsInIntelligentBatteryLifeMode]
//   - [CLPCUserClient.IsInLowPowerMode]
//   - [CLPCUserClient.IsInSustainableMode]
//   - [CLPCUserClient.IsInTaskingMode]
//   - [CLPCUserClient.ReportingObfuscationData]
//   - [CLPCUserClient.SetContextualPowerModeOptionsError]
//   - [CLPCUserClient.SetDockModeOptionsError]
//   - [CLPCUserClient.SetGameModeOptionsError]
//   - [CLPCUserClient.SetGameModeOnProcessTargetProcessOptionsError]
//   - [CLPCUserClient.SetHotInPocketModeOptionsError]
//   - [CLPCUserClient.SetIntelligentBatteryLifeModeOptionsError]
//   - [CLPCUserClient.SetLowPowerModeOptionsError]
//   - [CLPCUserClient.SetPowerTargetToTargetWattsWithReasonCodeError]
//   - [CLPCUserClient.SetSustainableModeOptionsError]
//   - [CLPCUserClient.SetTaskingModeOptionsError]
//   - [CLPCUserClient.SetWorkloadPowerBudgetOptionsError]
//   - [CLPCUserClient.InitWithValue]
type CLPCUserClient struct {
	objectivec.Object
}

// CLPCUserClientFromID constructs a [CLPCUserClient] from an objc.ID.
func CLPCUserClientFromID(id objc.ID) CLPCUserClient {
	return CLPCUserClient{objectivec.Object{ID: id}}
}

// Ensure CLPCUserClient implements ICLPCUserClient.
var _ ICLPCUserClient = CLPCUserClient{}

// An interface definition for the [CLPCUserClient] class.
//
// # Methods
//
//   - [ICLPCUserClient.IsInContextualPowerMode]
//   - [ICLPCUserClient.IsInDockMode]
//   - [ICLPCUserClient.IsInGameMode]
//   - [ICLPCUserClient.IsInHotInPocketMode]
//   - [ICLPCUserClient.IsInIntelligentBatteryLifeMode]
//   - [ICLPCUserClient.IsInLowPowerMode]
//   - [ICLPCUserClient.IsInSustainableMode]
//   - [ICLPCUserClient.IsInTaskingMode]
//   - [ICLPCUserClient.ReportingObfuscationData]
//   - [ICLPCUserClient.SetContextualPowerModeOptionsError]
//   - [ICLPCUserClient.SetDockModeOptionsError]
//   - [ICLPCUserClient.SetGameModeOptionsError]
//   - [ICLPCUserClient.SetGameModeOnProcessTargetProcessOptionsError]
//   - [ICLPCUserClient.SetHotInPocketModeOptionsError]
//   - [ICLPCUserClient.SetIntelligentBatteryLifeModeOptionsError]
//   - [ICLPCUserClient.SetLowPowerModeOptionsError]
//   - [ICLPCUserClient.SetPowerTargetToTargetWattsWithReasonCodeError]
//   - [ICLPCUserClient.SetSustainableModeOptionsError]
//   - [ICLPCUserClient.SetTaskingModeOptionsError]
//   - [ICLPCUserClient.SetWorkloadPowerBudgetOptionsError]
//   - [ICLPCUserClient.InitWithValue]
type ICLPCUserClient interface {
	objectivec.IObject

	// Topic: Methods

	IsInContextualPowerMode(mode *objc.ID) uint64
	IsInDockMode(mode *objc.ID) uint64
	IsInGameMode(mode *objc.ID) uint64
	IsInHotInPocketMode(mode *objc.ID) uint64
	IsInIntelligentBatteryLifeMode(mode *objc.ID) uint64
	IsInLowPowerMode(mode *objc.ID) uint64
	IsInSustainableMode(mode *objc.ID) uint64
	IsInTaskingMode(mode *objc.ID) uint64
	ReportingObfuscationData(data *objc.ID) objectivec.IObject
	SetContextualPowerModeOptionsError(mode bool, options uint64) (bool, error)
	SetDockModeOptionsError(mode bool, options uint64) (bool, error)
	SetGameModeOptionsError(mode bool, options uint64) (bool, error)
	SetGameModeOnProcessTargetProcessOptionsError(process bool, process2 int32, options uint64) (bool, error)
	SetHotInPocketModeOptionsError(mode bool, options uint64) (bool, error)
	SetIntelligentBatteryLifeModeOptionsError(mode bool, options uint64) (bool, error)
	SetLowPowerModeOptionsError(mode bool, options uint64) (bool, error)
	SetPowerTargetToTargetWattsWithReasonCodeError(target uint64, watts float32, code int32) (bool, error)
	SetSustainableModeOptionsError(mode bool, options uint64) (bool, error)
	SetTaskingModeOptionsError(mode bool, options uint64) (bool, error)
	SetWorkloadPowerBudgetOptionsError(budget float32, options uint64) (bool, error)
	InitWithValue(init_ *objc.ID) CLPCUserClient
}

// Init initializes the instance.
func (c CLPCUserClient) Init() CLPCUserClient {
	rv := objc.SendIfResponds[CLPCUserClient](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CLPCUserClient) Autorelease() CLPCUserClient {
	rv := objc.SendIfResponds[CLPCUserClient](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCLPCUserClient creates a new CLPCUserClient instance.
func NewCLPCUserClient() CLPCUserClient {
	class := getCLPCUserClientClass()
	rv := objc.SendIfResponds[CLPCUserClient](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCLPCUserClientWithValue(init_ *objc.ID) CLPCUserClient {
	instance := getCLPCUserClientClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("init:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CLPCUserClient{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("init:"), unsafe.Pointer(init_))
	return CLPCUserClientFromID(rv)
}

func (c CLPCUserClient) IsInContextualPowerMode(mode *objc.ID) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("isInContextualPowerMode:"), unsafe.Pointer(mode))
	return rv
}
func (c CLPCUserClient) IsInDockMode(mode *objc.ID) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("isInDockMode:"), unsafe.Pointer(mode))
	return rv
}
func (c CLPCUserClient) IsInGameMode(mode *objc.ID) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("isInGameMode:"), unsafe.Pointer(mode))
	return rv
}
func (c CLPCUserClient) IsInHotInPocketMode(mode *objc.ID) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("isInHotInPocketMode:"), unsafe.Pointer(mode))
	return rv
}
func (c CLPCUserClient) IsInIntelligentBatteryLifeMode(mode *objc.ID) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("isInIntelligentBatteryLifeMode:"), unsafe.Pointer(mode))
	return rv
}
func (c CLPCUserClient) IsInLowPowerMode(mode *objc.ID) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("isInLowPowerMode:"), unsafe.Pointer(mode))
	return rv
}
func (c CLPCUserClient) IsInSustainableMode(mode *objc.ID) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("isInSustainableMode:"), unsafe.Pointer(mode))
	return rv
}
func (c CLPCUserClient) IsInTaskingMode(mode *objc.ID) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("isInTaskingMode:"), unsafe.Pointer(mode))
	return rv
}
func (c CLPCUserClient) ReportingObfuscationData(data *objc.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("reportingObfuscationData:"), unsafe.Pointer(data))
	return objectivec.Object{ID: rv}
}
func (c CLPCUserClient) SetContextualPowerModeOptionsError(mode bool, options uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("setContextualPowerMode:options:error:"), mode, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setContextualPowerMode:options:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CLPCUserClient) SetDockModeOptionsError(mode bool, options uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("setDockMode:options:error:"), mode, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setDockMode:options:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CLPCUserClient) SetGameModeOptionsError(mode bool, options uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("setGameMode:options:error:"), mode, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setGameMode:options:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CLPCUserClient) SetGameModeOnProcessTargetProcessOptionsError(process bool, process2 int32, options uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("setGameModeOnProcess:targetProcess:options:error:"), process, process2, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setGameModeOnProcess:targetProcess:options:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CLPCUserClient) SetHotInPocketModeOptionsError(mode bool, options uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("setHotInPocketMode:options:error:"), mode, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setHotInPocketMode:options:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CLPCUserClient) SetIntelligentBatteryLifeModeOptionsError(mode bool, options uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("setIntelligentBatteryLifeMode:options:error:"), mode, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setIntelligentBatteryLifeMode:options:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CLPCUserClient) SetLowPowerModeOptionsError(mode bool, options uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("setLowPowerMode:options:error:"), mode, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setLowPowerMode:options:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CLPCUserClient) SetPowerTargetToTargetWattsWithReasonCodeError(target uint64, watts float32, code int32) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("setPowerTarget:toTargetWatts:withReasonCode:error:"), target, watts, code, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setPowerTarget:toTargetWatts:withReasonCode:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CLPCUserClient) SetSustainableModeOptionsError(mode bool, options uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("setSustainableMode:options:error:"), mode, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setSustainableMode:options:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CLPCUserClient) SetTaskingModeOptionsError(mode bool, options uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("setTaskingMode:options:error:"), mode, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setTaskingMode:options:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CLPCUserClient) SetWorkloadPowerBudgetOptionsError(budget float32, options uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("setWorkloadPowerBudget:options:error:"), budget, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setWorkloadPowerBudget:options:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CLPCUserClient) InitWithValue(init_ *objc.ID) CLPCUserClient {
	rv := objc.SendIfResponds[CLPCUserClient](c.ID, objc.Sel("init:"), unsafe.Pointer(init_))
	return rv
}
