//go:build darwin && arm64

package weatherkit_test

import (
	"fmt"
	"testing"

	"github.com/tmc/apple/swift/weatherkit"
)

func ExampleNewWeatherConditionRawValue() {
	condition, err := weatherkit.NewWeatherConditionRawValue("clear")
	if err != nil || condition == nil {
		fmt.Println(condition, err)
		return
	}
	fmt.Println(condition.RawValue())
	// Output: clear
}

func TestWeatherConditionRoundTrip(t *testing.T) {
	lib, err := weatherkit.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer lib.Close()
	got, err := lib.WeatherCondition().NewRawValue("clear")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || *got != weatherkit.WeatherConditionClear {
		t.Fatalf("NewRawValue(clear) = %v, want clear", got)
	}
}
