//go:build darwin

// Package nwquic wraps Apple's Network.framework QUIC transport for headless
// pre-shared-key (PSK) authenticated multiplexed streams and datagrams.
//
// Connections authenticate mutually using an ephemeral in-memory ECDSA P-256
// TLS 1.3 identity whose certificate embeds an HMAC-SHA256 proof over the
// shared [Config.PSK], [Config.Identity], and public key, verified during the
// handshake without touching any macOS Keychain or triggering GUI prompts.
// Each [Conn] wraps an [network.NWConnectionGroup] backed by a QUIC multiplex
// descriptor and supports concurrent bidirectional [Stream] channels as well as
// RFC 9221 QUIC datagrams.
//
// Basic usage:
//
//	cfg := nwquic.Config{
//		ALPN:            "demo",
//		PSK:             []byte("0123456789abcdef0123456789abcdef"),
//		Identity:        []byte("node-a"),
//		EnableDatagrams: true,
//	}
//	ln, err := nwquic.Listen("127.0.0.1:0", cfg)
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer ln.Close()
package nwquic
