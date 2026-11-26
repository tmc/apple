//go:build darwin

package daemon_test

import (
	"fmt"
	"log"

	"github.com/tmc/apple/x/daemon"
)

func Example() {
	g, err := daemon.AcquireLatencyCritical("example background worker")
	if err != nil {
		log.Fatal(err)
	}
	defer g.Close()

	fmt.Printf("assertion active: %v\n", g.AssertionID() != 0)
	// Output:
	// assertion active: true
}

func ExampleBeginActivity() {
	act, err := daemon.BeginActivity(
		daemon.UserInitiated|daemon.LatencyCritical|daemon.IdleSystemSleepDisabled,
		"example inference loop",
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(act.Reason())
	if err := act.End(); err != nil {
		log.Fatal(err)
	}
	// Output:
	// example inference loop
}

func ExampleAcquireSleepAssertion() {
	assn, err := daemon.AcquireSleepAssertion(daemon.PreventUserIdleSystemSleep, "example training job")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("kind=%s active=%v\n", assn.Kind(), assn.ID() != 0)
	if err := assn.Release(); err != nil {
		log.Fatal(err)
	}
	// Output:
	// kind=PreventUserIdleSystemSleep active=true
}

func ExampleServiceStatus() {
	st := daemon.ServiceStatus()
	fmt.Println(st)
	// Output:
	// not-found
}
