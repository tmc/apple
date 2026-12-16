//go:build !darwin

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "hybriddecode requires darwin (Apple Neural Engine and Metal)")
	os.Exit(1)
}
