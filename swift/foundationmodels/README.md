# On-device generation from Go

Use Go 1.27 on Apple silicon with macOS 26 or newer. The Go client builds
with `CGO_ENABLED=0`. Running inference requires an available on-device
model. No Swift shim is needed for sessions, streaming or schemas.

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
SwiftGen can replace these adapters when it emits the specialized getters
and the generic initializer with its metadata and `Generable` witness.

## Tool calling

`WithTools(tools ...Tool)` accepts existing native [Swift Tool](https://developer.apple.com/documentation/foundationmodels/tool)
values. `NewSession` packs copies into the native existential array and
checks the actual Swift conformance. The caller can close its wrappers
after construction. Keep the library containing the tool code loaded.
A fixture with one native tool verified invocation and the return path.
A Go value with only the generated `SwiftValue` and `SwiftType` methods
cannot establish Swift conformance by itself.

Run the optional native tool test from the Swift module with
`CGO_ENABLED=0 GOWORK=off go test -count=1 -v ./foundationmodels/testdata/nativetool`.
Only this test uses `xcrun swiftc`. The [Swift fixture](testdata/nativetool/Palette.swift)
supplies the conformance and passes the model's arguments as JSON to an
[async Go closure](testdata/nativetool/tool_darwin_arm64_test.go). The test
closes the original tool before sending a prompt. It checks an identifier
known only to Go, a Go error thrown through Swift and cancellation from
inside the callback. Each case requires a real invocation with the requested
room and the eventual destruction of the closure context.

### Design for Go implementations

The generated name `Tool` already describes the Swift constraint. The
proposed Go surface below is a design. It is not exported in this release.

```go
type GoTool interface {
    Name() string
    Description() string
    Parameters() (*GenerationSchema, error)
    Execute(context.Context, json.RawMessage) (string, error)
}
```

A future `WithGoTools` would validate unique names, adopt each returned
schema, and create a native proxy with `GeneratedContent` arguments and
`String` output. Its value stores a numeric registration ID. A session owns
the registration and tracks in-flight calls. Each invocation copies its
arguments into Go, inherits cancellation from the active request and the
Swift task, and returns an owned Swift string or a Swift error. Closing
the session must stop new calls, cancel active ones and retire each ID
after its last callback returns.

SwiftGo v0.2.2 has two useful pieces. `swiftproto.MethodWitness` handles
synchronous methods. `swiftclosure.LendEscapingAsyncFrameFunc` suspends
and resumes Swift tasks and bridges errors for an async closure. Its
context is a retained closure box. A compiled `Tool.call(arguments:)`
witness receives an indirect output buffer, Swift async context, arguments,
the conforming value as `swiftself`, type metadata and a witness table.
Passing a closure pointer in the witness slot would misinterpret the receiver.

To remove the Swift fixture, SwiftGo needs an async throwing protocol
witness that maps the receiver to a registration, keeps arguments live,
handles task cancellation, translates panics and resumes exactly once.
SwiftGen can then emit the witness and the associated type bindings.
Exercise concurrent calls, revocation and late completion before offering
this as a public Go API.
