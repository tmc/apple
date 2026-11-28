//go:build darwin

package axuiautomation_test

import (
	"fmt"

	"github.com/tmc/apple/x/axuiautomation"
)

func Example() {
	if !axuiautomation.IsProcessTrusted() {
		fmt.Println("accessibility permission required")
		return
	}
	app, err := axuiautomation.NewApplication("com.apple.finder")
	if err != nil {
		fmt.Println("connect:", err)
		return
	}
	defer app.Close()

	for _, win := range app.WindowList() {
		fmt.Printf("%d: %s\n", win.WindowID(), win.Title())
		win.Release()
	}
}

func ExampleNewApplication() {
	app, err := axuiautomation.NewApplication("com.apple.finder")
	if err != nil {
		return
	}
	defer app.Close()

	window := app.Windows().First()
	if window != nil {
		defer window.Release()
		_ = window.Title()
	}
}

func ExampleElementQuery() {
	app, err := axuiautomation.NewApplication("com.apple.finder")
	if err != nil {
		return
	}
	defer app.Close()

	buttons := app.Buttons().ByTitleContains("OK").AllElements()
	for _, btn := range buttons {
		_ = btn.Title()
		btn.Release()
	}
}
