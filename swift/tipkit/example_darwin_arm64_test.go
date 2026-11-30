//go:build darwin && arm64

package tipkit_test

import (
	"fmt"

	"github.com/tmc/apple/swift/tipkit"
)

func ExampleNewTipsDonationLimitMaximumCount() {
	limit, err := tipkit.NewTipsDonationLimitMaximumCount(3)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer limit.Close()
	count, err := limit.MaximumCount()
	fmt.Println(count, err)
	// Output: 3 <nil>
}
