//go:build darwin

package axscript_test

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/tmc/apple/x/axscript"
	"rsc.io/script"
)

func ExampleNewEngine() {
	e, err := axscript.NewEngine(axscript.Config{App: "com.apple.finder"})
	if err != nil {
		panic(err)
	}
	defer e.Close()
	fmt.Println(e.Cmds["window-wait"].Usage().Args)
	// Output: text [timeout]
}

func Example() {
	e, err := axscript.NewEngine(axscript.Config{App: "com.apple.finder"})
	if err != nil {
		panic(err)
	}
	defer e.Close()

	dir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	s, err := script.NewState(context.Background(), dir, []string{})
	if err != nil {
		panic(err)
	}
	defer s.CloseAndWait(io.Discard)

	// A script can mix standard commands and accessibility commands.
	input := bufio.NewReader(strings.NewReader("echo ready\nstdout ready\n"))
	if err := e.Execute(s, "example", input, io.Discard); err != nil {
		panic(err)
	}
	fmt.Println("ok")
	// Output: ok
}
