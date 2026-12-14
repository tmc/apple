//go:build darwin && arm64

package foundationmodels

import (
	"fmt"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftruntime"
)

// AvailabilityReason identifies why the system language model is unavailable.
// The empty reason means the model is available. Check err before using it.
type AvailabilityReason string

// Known reasons reported by SystemLanguageModel.Availability.
const (
	DeviceNotEligible           AvailabilityReason = "deviceNotEligible"
	AppleIntelligenceNotEnabled AvailabilityReason = "appleIntelligenceNotEnabled"
	ModelNotReady               AvailabilityReason = "modelNotReady"
)

// Available checks the default on-device model. An unavailable model has a
// nonempty reason and a nil error. A framework or runtime failure returns an error.
func Available() (bool, AvailabilityReason, error) {
	m, err := Default().SystemLanguageModel().swiftgenCallDefault()
	if err != nil {
		return false, "", err
	}
	defer m.Close()
	return modelAvailability(m)
}

func modelAvailability(m *SystemLanguageModel) (bool, AvailabilityReason, error) {
	if m == nil || m.val.Closed() {
		return false, "", swiftgo.ErrClosed
	}
	v, err := m.lib.lib.CallValueOn(m.val, true, planSystemLanguageModelAvailability, "$s16FoundationModels19SystemLanguageModelC12AvailabilityOMa", 0)
	if err != nil {
		return false, "", err
	}
	a := &SystemLanguageModelAvailability{lib: m.lib, val: v}
	defer a.Close()
	return availability(a)
}

// Use the loaded framework's enum case symbols. The tags of this resilient
// enum need not follow the order of cases in the Swift interface.
var reasons = []struct {
	reason AvailabilityReason
	symbol string
}{
	{DeviceNotEligible, "$s16FoundationModels19SystemLanguageModelC12AvailabilityO17UnavailableReasonO17deviceNotEligibleyA2GmFWC"},
	{AppleIntelligenceNotEnabled, "$s16FoundationModels19SystemLanguageModelC12AvailabilityO17UnavailableReasonO27appleIntelligenceNotEnabledyA2GmFWC"},
	{ModelNotReady, "$s16FoundationModels19SystemLanguageModelC12AvailabilityO17UnavailableReasonO13modelNotReadyyA2GmFWC"},
}

func availability(a *SystemLanguageModelAvailability) (bool, AvailabilityReason, error) {
	which, err := a.Case()
	if err != nil {
		return false, "", err
	}
	if which == SystemLanguageModelAvailabilityCaseAvailable {
		return true, "", nil
	}
	payload, ok, err := a.AsUnavailable()
	if err != nil {
		return false, "", err
	}
	if !ok {
		return false, "", fmt.Errorf("foundationmodels: missing reason for %v", which)
	}
	defer payload.Close()
	var tag uint32
	err = payload.val.Borrow(func(p unsafe.Pointer) error {
		var err error
		tag, err = payload.val.Type().EnumTag(p)
		return err
	})
	if err != nil {
		return false, "", err
	}
	for _, c := range reasons {
		addr, err := a.lib.lib.Resolve(c.symbol)
		if err != nil {
			return false, "", err
		}
		n, err := swiftruntime.EnumCaseTag(addr)
		if err != nil {
			return false, "", err
		}
		if tag == n {
			return false, c.reason, nil
		}
	}
	return false, AvailabilityReason(fmt.Sprintf("unknown(%d)", tag)), nil
}
