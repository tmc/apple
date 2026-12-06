package main

import (
	"reflect"
	"testing"

	"github.com/tmc/apple/networkextension"
)

// These tests build configurations in memory only. They never load, save,
// or remove system preferences.

func TestApply(t *testing.T) {
	identity := []byte("opaque pkcs12 bytes")
	tests := []struct {
		name string
		c    config
		want summary
	}{
		{
			name: "http2 with identity",
			c: config{
				Description:      "Tailnet relay",
				RelayURL:         "https://relay.relay-test.invalid",
				MatchDomains:     []string{"tail0000.relay-test.invalid"},
				Identity:         identity,
				IdentityPassword: "not-a-secret",
			},
			want: summary{
				Description:  "Tailnet relay",
				Enabled:      true,
				HTTP2URL:     "https://relay.relay-test.invalid",
				MatchDomains: []string{"tail0000.relay-test.invalid"},
				IdentityLen:  len(identity),
			},
		},
		{
			name: "http3 without identity",
			c: config{
				Description:  "h3",
				RelayURL:     "https://relay.relay-test.invalid:8443",
				HTTP3:        true,
				MatchDomains: []string{"a.relay-test.invalid", "b.relay-test.invalid"},
			},
			want: summary{
				Description:  "h3",
				Enabled:      true,
				HTTP3URL:     "https://relay.relay-test.invalid:8443",
				MatchDomains: []string{"a.relay-test.invalid", "b.relay-test.invalid"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := networkextension.NewNERelayManager()
			tt.c.apply(m)
			if got := summarize(m); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("summary:\n%v\nwant:\n%v", got, tt.want)
			}
			if n := len(m.Relays()); n != 1 {
				t.Errorf("relays = %d, want 1", n)
			}
		})
	}
}

// TestRenew checks that applying a renewed identity replaces the old one.
func TestRenew(t *testing.T) {
	m := networkextension.NewNERelayManager()
	c := config{
		RelayURL:     "https://relay.relay-test.invalid",
		MatchDomains: []string{"relay-test.invalid"},
		Identity:     []byte("old"),
	}
	c.apply(m)
	c.Identity = []byte("renewed identity")
	c.apply(m)
	if n := len(m.Relays()); n != 1 {
		t.Fatalf("relays = %d, want 1", n)
	}
	if got := summarize(m).IdentityLen; got != len(c.Identity) {
		t.Errorf("identity length = %d, want %d", got, len(c.Identity))
	}
}

func TestCheck(t *testing.T) {
	ok := config{RelayURL: "https://relay.relay-test.invalid", MatchDomains: []string{"relay-test.invalid"}}
	tests := []struct {
		name    string
		edit    func(*config)
		wantErr bool
	}{
		{"valid", func(*config) {}, false},
		{"no match domains", func(c *config) { c.MatchDomains = nil }, true},
		{"empty match domain", func(c *config) { c.MatchDomains = []string{""} }, true},
		{"http url", func(c *config) { c.RelayURL = "http://relay.relay-test.invalid" }, true},
		{"no host", func(c *config) { c.RelayURL = "https://" }, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := ok
			tt.edit(&c)
			if err := c.check(); (err != nil) != tt.wantErr {
				t.Errorf("check() = %v, want error %v", err, tt.wantErr)
			}
		})
	}
}
