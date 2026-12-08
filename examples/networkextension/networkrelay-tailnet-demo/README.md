# Network relay to a tailnet

This example configures an Apple network relay (`NERelayManager`) from Go so
that a Mac reaches a tailnet through
[networkrelay2tailscale](https://github.com/lstoll/networkrelay2tailscale),
without the Tailscale app.

That relay holds one TLS 1.3 connection per device, authenticated by the
device's client certificate, and serves one HTTP/2 `CONNECT host:port` per
destination, which it dials into the tailnet through `tsnet`. This program
builds the matching configuration:

- an HTTP/2 relay URL (`-relay`; `-h3` selects HTTP/3, which
  networkrelay2tailscale does not serve);
- the match domains that use the relay (`-domains`, for example your
  `*.ts.net` name), so other traffic is unaffected;
- the client identity, as PKCS#12 data (`-p12`, password in
  `NR_P12_PASSWORD`).

It then loads, saves, or removes the configuration. Save and remove are dry
runs unless `-apply` is given:

```sh
GOWORK=off go run ./examples/networkextension/networkrelay-tailnet-demo \
	-relay https://relay.example.com -domains tail1234.ts.net save
```

prints

```
dry run: would save (use -apply to write):
description:   "Tailnet relay"
enabled:       true
http2 relay:   https://relay.example.com
http3 relay:   
match domains: tail1234.ts.net
identity:      0 bytes
```

and touches no system preferences. `load` reads the saved configuration.
`save` refuses an empty match-domain list, in a dry run too, because a relay
with no match domains carries all traffic.

## Renewal

With a hand-installed configuration profile, renewing the device certificate
means installing a new profile, and a device that misses it keeps presenting
an expired certificate, which the relay rejects. A program that owns the
configuration can instead re-run `save -apply` with the renewed identity: `apply`
replaces the relay, and its identity, in place. This is a design note. The
in-memory replacement is tested (`TestRenew`); a real save is not, because
saving needs the signed app described below.

## What it needs

`go test` builds configurations in memory only, and checks with a fake that
a dry run never opens system preferences. A plain command-line binary
can load, but on macOS 27 save and remove fail:

```
save: permission denied (domain NEConfigurationErrorDomain, code 10)
```

and `nehelper` logs `Failed to obtain authorization right for 3: no
authorization provided`. A real deployment needs:

- a signed app with the Network Extension relay entitlement;
- an issuer for the client identity. `NERelay` takes PKCS#12 data, so the key
  is a software key, not the Secure Enclave key that an ACME
  `device-attest-01` profile produces; the relay accepts any ECDSA P-384
  `clientAuth` certificate with one `urn:lds.li:device:v1:<user>:<device-id>`
  URI SAN from its device CA;
- a renewal loop that fetches a new certificate before `notAfter` and saves
  again.
