//go:build !darwin

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "reloadprobe requires darwin (Apple Neural Engine)")
	os.Exit(1)
}
