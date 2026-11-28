# swiftui-audio-meter

Combines [`x/duplexaudio`](../../../x/duplexaudio) and
[`x/swiftui`](../../../x/swiftui) to probe host audio capabilities, run a
lock-free full-duplex audio loopback meter, and measure instant barge-in
flush-to-silence latency. Unlike `runtime.Caller(0)`-based demos, it installs
cleanly anywhere with `go install`.

## Usage

Headless probe + barge-in measurement (works in CI and SSH sessions):

```sh
go run ./examples/appkit/swiftui-audio-meter -headless
```

Interactive AppKit window (with optional SwiftUI package hosting via `-ui-dir`):

```sh
go run ./examples/appkit/swiftui-audio-meter
go run ./examples/appkit/swiftui-audio-meter -ui-dir ./examples/appkit/swiftui-host/ui
```

Install as a prefixed binary:

```sh
go install ./examples/appkit/swiftui-audio-meter
swiftui-audio-meter -headless
```
