# On-device generation from Go

Use Go 1.27 on Apple silicon with macOS 26 or newer. The Go client builds
with `CGO_ENABLED=0`. Running inference requires an available on-device
model. Sessions, streaming, guided generation and Go tools need no Swift
compiler or shim.

Import `github.com/tmc/apple/swift/foundationmodels` as `fm`. Inside a
function returning `(string, error)`, given a context `ctx` and a string
`prompt`, one complete request takes five lines.

```go
s, err := fm.NewSession(fm.WithInstructions("Answer in one sentence."))
if err != nil { return "", err }
defer s.Close()
text, err := s.Respond(ctx, prompt, fm.WithDeterministic())
return text, err
```

Call `fm.Available()` for a separate capability check. Check the error
first. When the model is unavailable, the reason is `DeviceNotEligible`,
`AppleIntelligenceNotEnabled`, `ModelNotReady` or an unknown case with its
numeric tag. `NewSession` checks the selected model and wraps `ErrUnavailable`
with its reason. Live tests skip with `NOT_RUN` and the reason on these
hosts. An unexpected framework or runtime error fails the test.

Use one session for related turns. It accepts one active request.
Overlapping calls return `ErrSessionBusy`. `Close` cancels an active request
and returns without waiting for a loop body. The request releases its Swift
values as it returns. Calls on a closed session return `swiftgo.ErrClosed`.
Use `errors.Is` for cancellation and deadlines. Use `errors.As` to inspect
`*swiftasync.Error` and the underlying `*swiftruntime.SwiftError`, which
can carry a more specific domain and code. A localized description can
change. A generation error, including a guardrail refusal, reaches the
caller through the error result.

`WithModel` borrows a model during construction. It may be closed after
`NewSession`. Keep any explicitly opened library alive through the last
request. `WithMaxTokens` takes a positive limit. `WithTemperature` accepts
[0 through 1](https://developer.apple.com/documentation/foundationmodels/generationoptions/temperature).
`WithDeterministic` requests greedy decoding. `WithBalanced` restores the
framework defaults and `WithCreative` selects 1. The last sampling option
wins. The token limit is independent.

## Streaming

```go
var latest string
for text, err := range s.Stream(ctx, prompt, fm.WithMaxTokens(128)) {
    if err != nil {
        return "", err
    }
    latest = text
}
return latest, nil
```

Swift's [ResponseStream](https://developer.apple.com/documentation/foundationmodels/languagemodelsession/responsestream)
yields snapshots. Replace the displayed text at each step. A pull starts
when the loop runs. Breaking releases the iterator. An in-flight pull uses
SwiftGo's cooperative Swift task cancellation. Swift can briefly remain
busy after an interrupted request.

## Guided generation

```go
type Place struct {
    City    string `json:"city"`
    Country string `json:"country"`
}
place, err := s.RespondJSON[Place](ctx, "Identify Paris, France.")
```

`RespondJSON` builds a [DynamicGenerationSchema](https://developer.apple.com/documentation/foundationmodels/dynamicgenerationschema)
and calls the native schema overload with the schema included in the prompt.
It checks the returned `GeneratedContent` for completeness before decoding
the JSON. It returns a zero Go value on failure.

Use exported struct fields of type `string`, `bool`, `int` or `float64`,
nested structs and slices of these types. Pointer fields, `omitempty` and
`omitzero` mark optional properties. `json:"-"` omits a field. Embedding,
recursion, duplicate keys, custom decoders and unsupported tag options fail
during schema construction. For more control, create a schema once with
`SchemaFor[T]` or a native constructor and pass it to `RespondSchema`. Close
the schema and each returned content value separately. A request copies its
schema before invoking the async Swift method.

See the executable [session](session_example_darwin_arm64_test.go),
[stream](stream_darwin_arm64_test.go) and [schema](schema_darwin_arm64_test.go)
examples. The handwritten adapters bind the public `Response.content` and
`ResponseStream.Snapshot.content` getters and `DynamicGenerationSchema.init(type:guides:)`.

## Go tools

Pass a `GoTool` to `WithGoTools`. The session registers it as an Apple
[Tool](https://developer.apple.com/documentation/foundationmodels/tool)
at runtime. The model chooses when to call it. Describe what it does
and which arguments it accepts.

```go
type palette map[string]string

type roomQuery struct {
    Room string `json:"room"`
}

func (palette) Name() string { return "lookupPalette" }

func (palette) Description() string {
    return "Look up a room's paint color identifier by room name."
}

func (palette) Parameters() (*fm.GenerationSchema, error) {
    return fm.SchemaFor[roomQuery]()
}

func (p palette) Execute(ctx context.Context, args json.RawMessage) (string, error) {
    if err := ctx.Err(); err != nil {
        return "", err
    }
    var q roomQuery
    if err := json.Unmarshal(args, &q); err != nil {
        return "", err
    }
    room := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(q.Room)), " room")
    code, ok := p[room]
    if !ok {
        return "", fmt.Errorf("unknown room %q", room)
    }
    return code, nil
}
```

Use the same struct for `SchemaFor` and JSON decoding. Here `ctx` is the
request context.

```go
colors := palette{"orchid": "RIVER-514"}
s, err := fm.NewSession(fm.WithGoTools(colors),
    fm.WithInstructions("Use lookupPalette and return the exact paint color identifier."))
if err != nil { return "", err }
defer s.Close()
return s.Respond(ctx, "What is the paint color identifier for the orchid room?", fm.WithDeterministic())
```

The [runnable examples](tool_example_darwin_arm64_test.go) exercise
`Execute` directly and through the on-device model. The same registration
works with `Stream`, `RespondJSON` and `RespondSchema`.

- Choose a unique [name](https://developer.apple.com/documentation/foundationmodels/tool/name)
  across the session's Go and Swift tools. `NewSession` rejects duplicates.
- Return a fresh schema from `Parameters`. The session copies it into
  Swift storage and closes the original, including on setup failure.
- `Execute` receives its own JSON bytes. Validate the inputs and return
  UTF-8 text. Calls can overlap, so protect mutable state.
- Pass the supplied context to any work the tool starts. The context
  inherits the request's deadline and values. Canceling the request,
  canceling the Swift task or closing the session cancels the tool.
  `Close` revokes further calls without waiting for running ones to exit.
- If the tool fails, use `errors.Is` or `errors.As` on the response error
  to find the original Go error. The Swift error is also available as a
  `*swiftasync.Error`.

Run the [live tests](tool_darwin_arm64_test.go) from the Swift module
directory with no Swift build step.

```sh
GOWORK=off CGO_ENABLED=0 go test -count=1 -v -run '^(TestGoTool|ExampleGoTool|ExampleWithGoTools)' ./foundationmodels
```

Check for `NOT_RUN` on hosts without an available model. A successful
live test requires the model to call Go with the requested room and use
the identifier known only to the tool. The [revocation test](tool_internal_darwin_arm64_test.go)
keeps a Swift copy after `Close` and checks that a late call throws
without running the Go implementation.

## Existing Swift tools

Use `WithTools` for values that already conform to the Swift protocol.
`NewSession` checks the conformance and copies each value. You can close
the wrappers after construction. Keep the library containing the tool
code loaded through the last request.

Only the optional [native tool test](testdata/nativetool/tool_darwin_arm64_test.go)
uses `xcrun swiftc` to compile a separate [Swift fixture](testdata/nativetool/Palette.swift).
Run it with `GOWORK=off CGO_ENABLED=0 go test -count=1 -v ./foundationmodels/testdata/nativetool`.
