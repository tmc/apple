// Code generated from Apple documentation for performancecontrolkit. DO NOT EDIT.

package performancecontrolkit

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [CLPCPolicyClient] class.
var (
	_CLPCPolicyClientClass     CLPCPolicyClientClass
	_CLPCPolicyClientClassOnce sync.Once
)

func getCLPCPolicyClientClass() CLPCPolicyClientClass {
	_CLPCPolicyClientClassOnce.Do(func() {
		_CLPCPolicyClientClass = CLPCPolicyClientClass{class: objc.GetClass("CLPCPolicyClient")}
	})
	return _CLPCPolicyClientClass
}

// GetCLPCPolicyClientClass returns the class object for CLPCPolicyClient.
func GetCLPCPolicyClientClass() CLPCPolicyClientClass {
	return getCLPCPolicyClientClass()
}

type CLPCPolicyClientClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CLPCPolicyClientClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CLPCPolicyClientClass) Alloc() CLPCPolicyClient {
	rv := objc.SendIfResponds[CLPCPolicyClient](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CLPCPolicyClient.IsLowPowerModeCandidateError]
//   - [CLPCPolicyClient.SetCLPCTrialIDError]
type CLPCPolicyClient struct {
	CLPCUserClient
}

// CLPCPolicyClientFromID constructs a [CLPCPolicyClient] from an objc.ID.
func CLPCPolicyClientFromID(id objc.ID) CLPCPolicyClient {
	return CLPCPolicyClient{CLPCUserClient: CLPCUserClientFromID(id)}
}

// Ensure CLPCPolicyClient implements ICLPCPolicyClient.
var _ ICLPCPolicyClient = CLPCPolicyClient{}

// An interface definition for the [CLPCPolicyClient] class.
//
// # Methods
//
//   - [ICLPCPolicyClient.IsLowPowerModeCandidateError]
//   - [ICLPCPolicyClient.SetCLPCTrialIDError]
type ICLPCPolicyClient interface {
	ICLPCUserClient

	// Topic: Methods

	IsLowPowerModeCandidateError(candidate uint64) (bool, error)
	SetCLPCTrialIDError(id uint64) (bool, error)
}

// Init initializes the instance.
func (c CLPCPolicyClient) Init() CLPCPolicyClient {
	rv := objc.SendIfResponds[CLPCPolicyClient](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CLPCPolicyClient) Autorelease() CLPCPolicyClient {
	rv := objc.SendIfResponds[CLPCPolicyClient](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCLPCPolicyClient creates a new CLPCPolicyClient instance.
func NewCLPCPolicyClient() CLPCPolicyClient {
	class := getCLPCPolicyClientClass()
	rv := objc.SendIfResponds[CLPCPolicyClient](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCLPCPolicyClientWithValue(init_ *objc.ID) CLPCPolicyClient {
	instance := getCLPCPolicyClientClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("init:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CLPCPolicyClient{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("init:"), unsafe.Pointer(init_))
	return CLPCPolicyClientFromID(rv)
}

func (c CLPCPolicyClient) IsLowPowerModeCandidateError(candidate uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isLowPowerModeCandidate:error:"), candidate, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("isLowPowerModeCandidate:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CLPCPolicyClient) SetCLPCTrialIDError(id uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("setCLPCTrialID:error:"), id, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setCLPCTrialID:error: returned NO with nil NSError")
	}
	return rv, nil

}
