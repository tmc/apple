//go:build darwin

package ane

import (
	"os"
	"testing"

	"github.com/tmc/apple/x/ane/internal/anetest"
)

func TestMain(m *testing.M) {
	if os.Getenv("ANE_TEST_ANALYTICS_FUZZ_CHILD") == "1" || os.Getenv("ANE_TEST_SUBPROCESS") == "1" {
		os.Exit(m.Run())
	}
	anetest.Run(m)
}
