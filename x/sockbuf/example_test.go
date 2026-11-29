//go:build darwin

package sockbuf_test

import (
	"fmt"
	"log"
	"net"

	"github.com/tmc/apple/x/sockbuf"
)

func Example() {
	max, err := sockbuf.MaxSockBuf()
	if err != nil {
		log.Fatal(err)
	}

	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	actual, err := sockbuf.SetRecvBufferConn(conn, 64<<10)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(max > 0, actual >= 64<<10)
	// Output:
	// true true
}
