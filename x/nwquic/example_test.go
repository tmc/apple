//go:build darwin

package nwquic_test

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/tmc/apple/x/nwquic"
)

func Example() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cfg := nwquic.Config{
		ALPN:     "nwquic-example",
		PSK:      []byte("0123456789abcdef0123456789abcdef"),
		Identity: []byte("example-peer"),
	}

	ln, err := nwquic.ListenContext(ctx, "127.0.0.1:0", cfg)
	if err != nil {
		panic(err)
	}
	defer ln.Close()

	go func() {
		conn, err := ln.Accept(ctx)
		if err != nil {
			return
		}
		defer conn.Close()
		s, err := conn.AcceptStream(ctx)
		if err != nil {
			return
		}
		defer s.Close()
		msg, _ := io.ReadAll(s)
		_, _ = s.Write(msg)
		_ = s.CloseWrite()
	}()

	conn, err := nwquic.Dial(ctx, ln.Addr().String(), cfg)
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	s, err := conn.OpenStream(ctx)
	if err != nil {
		panic(err)
	}
	defer s.Close()

	_, _ = s.Write([]byte("hello quic"))
	_ = s.CloseWrite()
	reply, _ := io.ReadAll(s)
	fmt.Println(string(reply))
	// Output:
	// hello quic
}
