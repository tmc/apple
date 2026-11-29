# App Store Connect API

Generated Go types and an HTTP client for Apple's App Store Connect API.
Authentication is supplied by the caller's `http.Client` transport. The CLI in
[`../examples/appstoreconnect`](../examples/appstoreconnect) provides JWT
authentication and commands using this package.

The restored snapshot contains 2,142 schemas, 1,801 endpoints, and 56 standalone
enums. It was generated with `tmc/appledocs`'s `applegen` REST generator from the
local Apple documentation cache. The 45 missing nested schema pages recovered
on 2026-09-07 are listed in `schema-recovery-urls.txt`. This is a cache snapshot,
not a claim of complete coverage of the current Apple API. The generator source
used for the final output is at `appledocs` commit
`8d2eb6b9bf5c54d726eba9f957dc1eaebde07804`.

To regenerate from a sibling `appledocs` checkout with a populated cache:

```sh
cd ../appledocs
GOWORK=off go run ./cmd/applegen generate --readonly \
  --framework appstoreconnectapi --output ../apple
```

Fix generated code in `appledocs/internal/restapi`, then regenerate. Run
`GOWORK=off go test ./appstoreconnectapi` from the `apple` root and
`GOWORK=off go test ./...` from `examples/appstoreconnect` after regeneration.
The tests use local HTTP servers; they do not exercise Apple's live service.
