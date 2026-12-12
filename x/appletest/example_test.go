package appletest_test

import (
	"fmt"
	"strings"

	"github.com/tmc/apple/x/appletest"
)

func ExamplePlist() {
	plist := string(appletest.Plist(appletest.Hypervisor))
	fmt.Println(strings.Contains(plist, "<key>com.apple.security.hypervisor</key>"))
	// Output:
	// true
}
