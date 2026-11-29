# swiftui-host

Hosts a Swift package defining SwiftUI views inside a native AppKit `NSWindow`
via [`x/swiftui`](../../../x/swiftui).

## Run from source

From the repository root (or this directory):

```sh
go run ./examples/appkit/swiftui-host
```

Or point explicitly at the Swift package directory:

```sh
go run ./examples/appkit/swiftui-host -ui-dir ./examples/appkit/swiftui-host/ui
```

## Self-contained `go install` with embedded dylib

Prebuild the universal `ui/libExampleAppUI.dylib` with `go generate`, then
build or install with `-tags swiftui_embed` so the binary works from any working
directory without the source tree:

```sh
go generate ./examples/appkit/swiftui-host
go install -tags swiftui_embed ./examples/appkit/swiftui-host
swiftui-host
```
