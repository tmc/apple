# App Store Connect CLI

The `asc` command manages apps, TestFlight, signing resources, users, analytics,
reports, and Xcode Cloud through the App Store Connect API.

Build from this directory:

```sh
GOWORK=off go build -o "$HOME/tmp/asc" .
"$HOME/tmp/asc" --help
```

The CLI has its own Go module and uses the API package in this checkout through
the `replace` directive in `go.mod`. `GOWORK=off` bypasses parent workspaces that
do not include this example module.

Configure credentials with `asc auth --help`, then use `asc apps list`.
Keychain credential storage requires macOS. API commands require credentials
and network access.

Run the local checks with `GOWORK=off go test ./...`.

Recovered from `tmc/appledocs/examples/appstoreconnect` at
`9fd12877a657f29060db5215c6264b9a0f4e790f`, with imports updated to
`github.com/tmc/apple/appstoreconnectapi` and endpoint names aligned with the
current generator output.
