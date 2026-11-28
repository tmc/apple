//go:build darwin

package udpbatch_test

import (
	"fmt"
	"log"
	"net"

	"github.com/tmc/apple/x/udpbatch"
)

func Example() {
	if !udpbatch.Available() {
		log.Fatalf("udpbatch unavailable: %v", udpbatch.SelfTestError())
	}

	rc, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		log.Fatal(err)
	}
	defer rc.Close()

	sc, err := net.DialUDP("udp4", nil, rc.LocalAddr().(*net.UDPAddr))
	if err != nil {
		log.Fatal(err)
	}
	defer sc.Close()

	sraw, err := sc.SyscallConn()
	if err != nil {
		log.Fatal(err)
	}
	rraw, err := rc.SyscallConn()
	if err != nil {
		log.Fatal(err)
	}

	payloads := [][]byte{[]byte("hello"), []byte("world")}
	for len(payloads) > 0 {
		n, err := udpbatch.Send(sraw, payloads)
		if err != nil {
			log.Fatal(err)
		}
		payloads = payloads[n:]
	}

	msgs := []udpbatch.Message{
		{Payload: make([]byte, 64)},
		{Payload: make([]byte, 64)},
	}
	got := 0
	for got < len(msgs) {
		n, err := udpbatch.Recv(rraw, msgs[got:])
		if err != nil {
			log.Fatal(err)
		}
		got += n
	}

	fmt.Println(string(msgs[0].Payload[:msgs[0].N]), string(msgs[1].Payload[:msgs[1].N]))
	// Output:
	// hello world
}
