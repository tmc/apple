//go:build darwin && arm64

package network_test

import (
	"fmt"
	"io"
	"net"
	"time"

	"github.com/tmc/apple/swift/foundation"
	"github.com/tmc/apple/swift/network"
)

func ExampleNWEndpointPortHTTPS() {
	port := network.NWEndpointPortHTTPS()
	defer port.Close()

	fmt.Println(port.RawValue())
	// Output: 443
}

func ExampleNewDispatchQueue() {
	q, err := network.NewDispatchQueue("app.example.callbacks")
	if err != nil {
		panic(err)
	}
	defer q.Close()
	fmt.Println(q.SwiftValue().Closed())
	// Output: false
}

func exampleClient(port uint16) *network.NWConnection {
	host := network.NewNWEndpointHost("127.0.0.1")
	defer host.Close()
	p, err := network.NewNWEndpointPortRawValue(port)
	if err != nil {
		panic(err)
	}
	defer p.Close()
	params := network.NWParametersTCP()
	defer params.Close()
	params.SetRequiredInterfaceType(network.NWInterfaceInterfaceTypeLoopback)
	c := network.NewNWConnectionHost(host, p, params)
	if c == nil {
		panic("could not create loopback connection")
	}
	return c
}

func ExampleNWConnection_Clone() {
	original := exampleClient(443)
	owned, err := original.Clone()
	original.Close()
	if err != nil {
		panic(err)
	}
	defer owned.Close()
	state := owned.State()
	defer state.Close()
	which, err := state.Case()
	if err != nil {
		panic(err)
	}
	fmt.Println(which)
	// Output: setup
}

func ExampleNWConnection_SendBytes() {
	ln, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		panic(err)
	}
	defer ln.Close()
	deadline := time.Now().Add(15 * time.Second)
	if err := ln.SetDeadline(deadline); err != nil {
		panic(err)
	}

	q, err := network.NewDispatchQueue("app.example.send")
	if err != nil {
		panic(err)
	}
	defer q.Close()
	c := exampleClient(uint16(ln.Addr().(*net.TCPAddr).Port))
	defer c.Close()
	c.Start(q)
	defer c.Cancel()
	final := network.NWConnectionContentContextFinalMessage()
	defer final.Close()
	if err := c.SendBytes([]byte("hello"), final); err != nil {
		panic(err)
	}

	peer, err := ln.Accept()
	if err != nil {
		panic(err)
	}
	defer peer.Close()
	if err := peer.SetReadDeadline(deadline); err != nil {
		panic(err)
	}
	b, err := io.ReadAll(peer)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(b))
	// Output: hello
}

func ExampleData_CopyBytes() {
	// Receive callbacks already supply *network.Data. Here we use the
	// same Swift Foundation.Data type to demonstrate its lifetime locally.
	source, err := foundation.NewData([]byte("received"))
	if err != nil {
		panic(err)
	}
	defer source.Close()
	v, err := source.SwiftValue().Clone()
	if err != nil {
		panic(err)
	}
	data, err := network.Default().Data().AdoptSwiftValue(v)
	if err != nil {
		v.Close()
		panic(err)
	}

	b, err := data.CopyBytes()
	data.Close()
	if err != nil {
		panic(err)
	}
	fmt.Println(string(b))
	// Output: received
}

func Example() {
	params := network.NWParametersTCP()
	defer params.Close()
	params.SetRequiredInterfaceType(network.NWInterfaceInterfaceTypeLoopback)
	port := network.NWEndpointPortAny()
	defer port.Close()
	listener, err := network.NewNWListenerUsing(params, port)
	if err != nil {
		panic(err)
	}
	defer listener.Close()
	state := listener.State()
	defer state.Close()
	which, err := state.Case()
	if err != nil {
		panic(err)
	}
	fmt.Println(which)
	// Output: setup
}
