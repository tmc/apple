// Command networkrelay-tailnet-demo configures an Apple network relay from Go,
// so that connections to chosen domains reach a tailnet through a relay such
// as github.com/lstoll/networkrelay2tailscale, without the Tailscale app.
//
// The relay holds one TLS 1.3 connection per device, authenticated by the
// device's client certificate, and serves one HTTP/2 CONNECT host:port per
// destination, which it dials through tsnet. This command builds the matching
// NERelay configuration: an HTTP/2 relay URL, the match domains that should
// use it, and the client identity as PKCS#12 data. It then loads, saves, or
// removes that configuration through NERelayManager.
//
// Because the configuration is written by a program instead of a hand-installed
// profile, renewal is a re-save: run save again with the renewed identity and
// the system replaces the old one in place.
//
// Usage:
//
//	networkrelay-tailnet-demo [flags] load|save|remove
//
// By default save and remove are dry runs: save checks the configuration
// built from the flags and prints what it would write, remove prints what it
// would remove, and neither touches system networking preferences. The -apply
// flag makes them write; that needs a signed app with the Network Extension
// relay entitlement. The load command reads the saved configuration. The
// PKCS#12 password is read from the NR_P12_PASSWORD environment variable.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/networkextension"
)

func init() {
	// NetworkExtension may deliver completion handlers on the main queue,
	// which only runs while the main thread spins its run loop.
	runtime.LockOSThread()
}

// A config is a relay configuration for one tailnet.
type config struct {
	Description      string
	RelayURL         string   // https URL of the relay
	HTTP3            bool     // use the relay over HTTP/3 instead of HTTP/2
	MatchDomains     []string // domains whose connections use the relay
	Identity         []byte   // PKCS#12 client identity
	IdentityPassword string
}

// check reports whether c is safe to save. A relay with no match domains
// would carry all of the system's traffic, so check rejects it.
func (c config) check() error {
	u, err := url.Parse(c.RelayURL)
	if err != nil {
		return fmt.Errorf("parse relay url: %w", err)
	}
	if u.Scheme != "https" || u.Host == "" {
		return fmt.Errorf("relay url %q: want https://host[:port]", c.RelayURL)
	}
	if len(c.MatchDomains) == 0 {
		return errors.New("no match domains: the relay would carry all traffic")
	}
	for _, d := range c.MatchDomains {
		if d == "" || strings.ContainsAny(d, " /:") {
			return fmt.Errorf("bad match domain %q", d)
		}
	}
	return nil
}

// relay returns c as an NERelay.
func (c config) relay() networkextension.NERelay {
	r := networkextension.NewNERelay()
	u := foundation.NewURLWithString(c.RelayURL)
	if c.HTTP3 {
		r.SetHTTP3RelayURL(u)
	} else {
		r.SetHTTP2RelayURL(u)
	}
	if len(c.Identity) > 0 {
		r.SetIdentityData(foundation.NewDataWithBytesLength(c.Identity))
		r.SetIdentityDataPassword(c.IdentityPassword)
	}
	return r
}

// apply writes c into m, replacing any relays m already has.
func (c config) apply(m networkextension.NERelayManager) {
	m.SetLocalizedDescription(c.Description)
	m.SetRelays([]networkextension.NERelay{c.relay()})
	m.SetMatchDomains(c.MatchDomains)
	m.SetEnabled(true)
}

// A summary is what a relay manager holds, in Go terms.
type summary struct {
	Description  string
	Enabled      bool
	HTTP2URL     string
	HTTP3URL     string
	MatchDomains []string
	IdentityLen  int
}

func summarize(m networkextension.NERelayManager) summary {
	s := summary{
		Description:  m.LocalizedDescription(),
		Enabled:      m.IsEnabled(),
		MatchDomains: m.MatchDomains(),
	}
	if relays := m.Relays(); len(relays) > 0 {
		r := relays[0]
		s.HTTP2URL = urlString(r.HTTP2RelayURL())
		s.HTTP3URL = urlString(r.HTTP3RelayURL())
		if d := r.IdentityData(); d.GetID() != 0 {
			s.IdentityLen = int(d.Length())
		}
	}
	return s
}

func urlString(u foundation.NSURL) string {
	if u.GetID() == 0 {
		return ""
	}
	return u.AbsoluteString()
}

func (s summary) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "description:   %q\n", s.Description)
	fmt.Fprintf(&b, "enabled:       %v\n", s.Enabled)
	fmt.Fprintf(&b, "http2 relay:   %s\n", s.HTTP2URL)
	fmt.Fprintf(&b, "http3 relay:   %s\n", s.HTTP3URL)
	fmt.Fprintf(&b, "match domains: %s\n", strings.Join(s.MatchDomains, ", "))
	fmt.Fprintf(&b, "identity:      %d bytes\n", s.IdentityLen)
	return b.String()
}

// wait calls start with a completion handler and spins the main run loop
// until the handler runs or ctx is done.
func wait(ctx context.Context, start func(func(error))) error {
	done := make(chan error, 1)
	start(func(err error) { done <- err })
	for {
		select {
		case err := <-done:
			return err
		case <-ctx.Done():
			return fmt.Errorf("no completion: %w", ctx.Err())
		default:
		}
		corefoundation.CFRunLoopRunInMode(corefoundation.KCFRunLoopDefaultMode, 0.05, false)
	}
}

// describeError adds the NSError domain and code to err.
func describeError(err error) string {
	var ns *foundation.NSError
	if errors.As(err, &ns) {
		return fmt.Sprintf("%s (domain %s, code %d)", ns.LocalizedDescription(), ns.Domain(), ns.Code())
	}
	return err.Error()
}

// prefs is the system relay configuration: NERelayManager's shared
// manager in the program, a fake in tests.
type prefs interface {
	manager() networkextension.NERelayManager
	load(context.Context) error
	save(context.Context) error
	remove(context.Context) error
}

type sharedPrefs struct {
	m networkextension.NERelayManager
}

func newSharedPrefs() prefs {
	return sharedPrefs{networkextension.GetNERelayManagerClass().SharedManager()}
}

func (p sharedPrefs) manager() networkextension.NERelayManager { return p.m }

func (p sharedPrefs) load(ctx context.Context) error {
	return wait(ctx, p.m.LoadFromPreferencesWithCompletionHandler)
}

func (p sharedPrefs) save(ctx context.Context) error {
	return wait(ctx, p.m.SaveToPreferencesWithCompletionHandler)
}

func (p sharedPrefs) remove(ctx context.Context) error {
	return wait(ctx, p.m.RemoveFromPreferencesWithCompletionHandler)
}

// run runs cmd. Unless apply is set, save and remove are dry runs that
// never call open, so they cannot change system preferences.
func run(ctx context.Context, w io.Writer, cmd string, c config, apply bool, open func() prefs) error {
	switch cmd {
	case "load":
	case "save":
		if err := c.check(); err != nil {
			return err
		}
		if !apply {
			m := networkextension.NewNERelayManager()
			c.apply(m)
			fmt.Fprintf(w, "dry run: would save (use -apply to write):\n%v", summarize(m))
			return nil
		}
	case "remove":
		if !apply {
			fmt.Fprintln(w, "dry run: would remove the saved relay configuration (use -apply to remove)")
			return nil
		}
	default:
		return fmt.Errorf("unknown command %q", cmd)
	}

	p := open()
	if err := p.load(ctx); err != nil {
		return fmt.Errorf("load: %s", describeError(err))
	}
	m := p.manager()
	switch cmd {
	case "load":
		fmt.Fprint(w, summarize(m))
	case "save":
		c.apply(m)
		if err := p.save(ctx); err != nil {
			return fmt.Errorf("save: %s", describeError(err))
		}
		fmt.Fprint(w, summarize(m))
	case "remove":
		if err := p.remove(ctx); err != nil {
			return fmt.Errorf("remove: %s", describeError(err))
		}
	}
	return nil
}

func main() {
	var c config
	var domains, p12 string
	flag.StringVar(&c.Description, "name", "Tailnet relay", "display name of the relay configuration")
	flag.StringVar(&c.RelayURL, "relay", "", "relay `url`, such as https://relay.example.com")
	flag.BoolVar(&c.HTTP3, "h3", false, "use HTTP/3 instead of HTTP/2 (networkrelay2tailscale serves HTTP/2 only)")
	flag.StringVar(&domains, "domains", "", "comma-separated match `domains`, such as tail1234.ts.net")
	flag.StringVar(&p12, "p12", "", "PKCS#12 client identity `file`")
	apply := flag.Bool("apply", false, "let save and remove change system preferences (default is a dry run)")
	timeout := flag.Duration("timeout", 30*time.Second, "how long to wait for NetworkExtension")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: networkrelay-tailnet-demo [flags] load|save|remove\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	if domains != "" {
		c.MatchDomains = strings.Split(domains, ",")
	}
	if p12 != "" {
		data, err := os.ReadFile(p12)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		c.Identity = data
		c.IdentityPassword = os.Getenv("NR_P12_PASSWORD")
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	if err := run(ctx, os.Stdout, flag.Arg(0), c, *apply, newSharedPrefs); err != nil {
		fmt.Fprintln(os.Stderr, "networkrelay-tailnet-demo:", err)
		os.Exit(1)
	}
}
