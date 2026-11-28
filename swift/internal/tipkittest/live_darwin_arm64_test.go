//go:build darwin && arm64

package tipkittest_test

import (
	"github.com/tmc/apple/swift/internal/tipkittest"
	"testing"
)

func TestTipKitDonationLimitLive(t *testing.T) {
	lib, err := tipkittest.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer lib.Close()
	limit, err := lib.TipsDonationLimit().NewMaximumCount(3)
	if err != nil {
		t.Fatal(err)
	}
	if limit == nil {
		t.Fatal("Tips.DonationLimit returned nil")
	}
	defer limit.Close()
	got, err := limit.MaximumCount()
	if err != nil {
		t.Fatal(err)
	}
	if got != 3 {
		t.Errorf("maximum count = %v, want 3", got)
	}
}
