package vsock_test

import (
	"fmt"

	"github.com/tmc/apple/x/guest/vsock"
)

func ExampleAddr() {
	addr := vsock.Addr{ContextID: vsock.CIDHost, Port: 1024}
	fmt.Println(addr.Network(), addr.String())

	// Output:
	// vsock 2:1024
}

func ExampleListen() {
	ln, err := vsock.Listen(1024)
	if err != nil {
		return
	}
	defer ln.Close()
}

func ExampleDial() {
	conn, err := vsock.Dial(vsock.CIDHost, 1024)
	if err != nil {
		return
	}
	defer conn.Close()
}
