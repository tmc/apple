//go:build darwin

package nwquic_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/tmc/apple/x/nwquic"
)

func testConfig() nwquic.Config {
	return nwquic.Config{
		ALPN:            "nwquic-test",
		PSK:             []byte("0123456789abcdef0123456789abcdef"),
		Identity:        []byte("nwquic-test-peer"),
		MaxBidiStreams:  32,
		EnableDatagrams: true,
	}
}

func TestConfigValidation(t *testing.T) {
	ctx := context.Background()
	if _, err := nwquic.Listen("127.0.0.1:0", nwquic.Config{}); err == nil {
		t.Fatal("Listen with empty Config succeeded, want error")
	}
	if _, err := nwquic.Listen("127.0.0.1:0", nwquic.Config{PSK: []byte("secret")}); err == nil {
		t.Fatal("Listen with empty Identity succeeded, want error")
	}
	if _, err := nwquic.Dial(ctx, "127.0.0.1:12345", nwquic.Config{Identity: []byte("id")}); err == nil {
		t.Fatal("Dial with empty PSK succeeded, want error")
	}
}

func TestMultiplexedStreamsAndTransferReport(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	cfg := testConfig()
	ln, err := nwquic.ListenContext(ctx, "127.0.0.1:0", cfg)
	if err != nil {
		t.Fatalf("ListenContext: %v", err)
	}
	defer ln.Close()

	const numStreams = 4
	const payloadSize = 256 << 10 // 256 KiB per stream (1 MiB total)

	serverErrCh := make(chan error, 1)
	go func() {
		srvConn, err := ln.Accept(ctx)
		if err != nil {
			serverErrCh <- fmt.Errorf("Accept: %w", err)
			return
		}
		defer srvConn.Close()

		var wg sync.WaitGroup
		errCh := make(chan error, numStreams)
		for i := 0; i < numStreams; i++ {
			stream, err := srvConn.AcceptStream(ctx)
			if err != nil {
				errCh <- fmt.Errorf("AcceptStream %d: %w", i, err)
				break
			}
			wg.Add(1)
			go func(s *nwquic.Stream) {
				defer wg.Done()
				defer s.Close()
				data, err := io.ReadAll(s)
				if err != nil {
					errCh <- fmt.Errorf("server stream %d read: %w", s.StreamID(), err)
					return
				}
				sum := sha256.Sum256(data)
				if _, err := s.Write(sum[:]); err != nil {
					errCh <- fmt.Errorf("server stream %d write: %w", s.StreamID(), err)
					return
				}
				if err := s.CloseWrite(); err != nil {
					errCh <- fmt.Errorf("server stream %d CloseWrite: %w", s.StreamID(), err)
				}
			}(stream)
		}
		wg.Wait()
		close(errCh)
		for err := range errCh {
			serverErrCh <- err
			return
		}
		serverErrCh <- nil
	}()

	cliConn, err := nwquic.Dial(ctx, ln.Addr().String(), cfg)
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	defer cliConn.Close()

	var (
		wg        sync.WaitGroup
		idMu      sync.Mutex
		streamIDs = make(map[uint64]bool)
		cliErrCh  = make(chan error, numStreams)
	)
	for i := 0; i < numStreams; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			s, err := cliConn.OpenStream(ctx)
			if err != nil {
				cliErrCh <- fmt.Errorf("OpenStream %d: %w", idx, err)
				return
			}
			defer s.Close()

			idMu.Lock()
			streamIDs[s.StreamID()] = true
			idMu.Unlock()

			payload := bytes.Repeat([]byte{byte(idx + 1), byte(idx ^ 0x5a)}, payloadSize/2)
			wantSum := sha256.Sum256(payload)

			if _, err := s.Write(payload); err != nil {
				cliErrCh <- fmt.Errorf("client stream %d write: %w", s.StreamID(), err)
				return
			}
			if err := s.CloseWrite(); err != nil {
				cliErrCh <- fmt.Errorf("client stream %d CloseWrite: %w", s.StreamID(), err)
				return
			}
			gotSum, err := io.ReadAll(s)
			if err != nil {
				cliErrCh <- fmt.Errorf("client stream %d read: %w", s.StreamID(), err)
				return
			}
			if !bytes.Equal(gotSum, wantSum[:]) {
				cliErrCh <- fmt.Errorf("client stream %d sha256 mismatch: got %x want %x", s.StreamID(), gotSum, wantSum)
				return
			}
			if _, err := s.TransferReport(ctx); err != nil {
				cliErrCh <- fmt.Errorf("client stream %d TransferReport: %w", s.StreamID(), err)
				return
			}
		}(i)
	}
	wg.Wait()
	close(cliErrCh)
	for err := range cliErrCh {
		t.Fatal(err)
	}

	rep, err := cliConn.TransferReport(ctx)
	if err != nil {
		t.Fatalf("cliConn.TransferReport: %v", err)
	}
	t.Logf("TransferReport: sentApp=%d recvApp=%d sentWire=%d recvWire=%d minRTT=%v smoothedRTT=%v paths=%d",
		rep.SentAppBytes, rep.ReceivedAppBytes, rep.SentWireBytes, rep.ReceivedWireBytes, rep.MinRTT, rep.SmoothedRTT, rep.PathCount)

	if len(streamIDs) != numStreams {
		t.Fatalf("distinct stream IDs = %d, want %d (ids=%v)", len(streamIDs), numStreams, streamIDs)
	}

	if err := <-serverErrCh; err != nil {
		t.Fatalf("server error: %v", err)
	}
}

func TestDatagramRoundTrip(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	cfg := testConfig()
	ln, err := nwquic.ListenContext(ctx, "127.0.0.1:0", cfg)
	if err != nil {
		t.Fatalf("ListenContext: %v", err)
	}
	defer ln.Close()

	srvErrCh := make(chan error, 1)
	go func() {
		srvConn, err := ln.Accept(ctx)
		if err != nil {
			srvErrCh <- fmt.Errorf("Accept: %w", err)
			return
		}
		defer srvConn.Close()

		msg, err := srvConn.ReceiveDatagram(ctx)
		if err != nil {
			srvErrCh <- fmt.Errorf("ReceiveDatagram: %w", err)
			return
		}
		reply := append([]byte("pong:"), msg...)
		if err := srvConn.SendDatagram(ctx, reply); err != nil {
			srvErrCh <- fmt.Errorf("SendDatagram: %w", err)
			return
		}
		// Keep connection alive briefly so client receives the datagram before cancel.
		time.Sleep(150 * time.Millisecond)
		srvErrCh <- nil
	}()

	cliConn, err := nwquic.Dial(ctx, ln.Addr().String(), cfg)
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	defer cliConn.Close()

	want := []byte("ping-tensor-mesh")
	if err := cliConn.SendDatagram(ctx, want); err != nil {
		t.Fatalf("client SendDatagram: %v", err)
	}
	got, err := cliConn.ReceiveDatagram(ctx)
	if err != nil {
		t.Fatalf("client ReceiveDatagram: %v", err)
	}
	wantReply := append([]byte("pong:"), want...)
	if !bytes.Equal(got, wantReply) {
		t.Fatalf("datagram reply = %q, want %q", got, wantReply)
	}
	if err := <-srvErrCh; err != nil {
		t.Fatalf("server error: %v", err)
	}
}

func TestDatagramsDisabledError(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cfg := testConfig()
	cfg.EnableDatagrams = false

	ln, err := nwquic.ListenContext(ctx, "127.0.0.1:0", cfg)
	if err != nil {
		t.Fatalf("ListenContext: %v", err)
	}
	defer ln.Close()

	go func() {
		if c, err := ln.Accept(ctx); err == nil {
			defer c.Close()
			<-ctx.Done()
		}
	}()

	cliConn, err := nwquic.Dial(ctx, ln.Addr().String(), cfg)
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	defer cliConn.Close()

	if err := cliConn.SendDatagram(ctx, []byte("hi")); !errors.Is(err, nwquic.ErrDatagramsDisabled) {
		t.Fatalf("SendDatagram err = %v, want ErrDatagramsDisabled", err)
	}
	if _, err := cliConn.ReceiveDatagram(ctx); !errors.Is(err, nwquic.ErrDatagramsDisabled) {
		t.Fatalf("ReceiveDatagram err = %v, want ErrDatagramsDisabled", err)
	}
}

func TestPSKMismatchRejected(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	srvCfg := testConfig()
	ln, err := nwquic.ListenContext(ctx, "127.0.0.1:0", srvCfg)
	if err != nil {
		t.Fatalf("ListenContext: %v", err)
	}
	defer ln.Close()

	cliCfg := testConfig()
	cliCfg.PSK = []byte("wrong-pre-shared-key-00000000000")

	if conn, err := nwquic.Dial(ctx, ln.Addr().String(), cliCfg); err == nil {
		_ = conn.Close()
		t.Fatal("Dial with mismatched PSK succeeded, want handshake error")
	}
}
