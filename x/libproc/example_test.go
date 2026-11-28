//go:build darwin

package libproc_test

import (
	"fmt"
	"os"

	"github.com/tmc/apple/x/libproc"
)

func Example() {
	pid := os.Getpid()
	info, err := libproc.BSDInfo(pid)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	path, err := libproc.PIDPath(pid)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(int(info.PID) == pid, !info.StartTime.IsZero(), path != "")

	// Output:
	// true true true
}

func ExamplePIDPath() {
	path, err := libproc.PIDPath(os.Getpid())
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(len(path) > 0)

	// Output:
	// true
}

func ExampleBSDInfo() {
	info, err := libproc.BSDInfo(os.Getpid())
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(int(info.PID) == os.Getpid(), int(info.PPID) == os.Getppid())

	// Output:
	// true true
}

func ExampleListFDs() {
	fds, err := libproc.ListFDs(os.Getpid())
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(len(fds) > 0)

	// Output:
	// true
}
