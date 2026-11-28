//go:build darwin

package swiftui_test

import (
	"fmt"

	"github.com/tmc/apple/x/swiftui"
)

func Example() {
	bridge, err := swiftui.Open(swiftui.Config{
		Dir:          "./ui",
		Product:      "ExampleAppUI",
		FactoryClass: "ExampleAppUIBridge",
	})
	if err != nil {
		fmt.Println("open:", err)
		return
	}
	vc, err := bridge.NewViewController()
	if err != nil {
		fmt.Println("view controller:", err)
		return
	}
	defer vc.Release()
	fmt.Println("loaded:", bridge.ProductPath())
}

func ExampleOpen() {
	_, err := swiftui.Open(swiftui.Config{
		Product:      "ExampleAppUI",
		FactoryClass: "ExampleAppUIBridge",
	})
	fmt.Println(err)
	// Output:
	// swiftui: Dir or EmbeddedLibrary is required
}
