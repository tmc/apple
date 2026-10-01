# Preparing a macOS 26 release

The generation profile is [generation/macos26-arm64.json](generation/macos26-arm64.json).
It pins SDK 26.5 build 25F70 and the compiler/libclang hashes used for this
candidate. It selects arm64 deployment 26.0, API ceiling 26.5, intended runtime
floor 26.0, and retains deprecated declarations. Installation paths are supplied
separately. The API ceiling retains SDK 26.5 declarations, including existing
macOS 26.4 Metal APIs, while excluding later introductions. This policy does not prove execution on macOS 26.0; the current
native measurements were made on macOS 26.6.2.

Availability still applies to each API. Exporting a macOS 26.4 declaration does
not make it callable on macOS 26.0.

Build one applegen binary from an exact appledocs source revision. Use isolated
output snapshots and an immutable sibling binding tree. Inspect the complete
directive sweep before generation:

Set `docs` to a frozen cache root containing
`developer.apple.com/tutorials/data/documentation`. A bare documentation
directory can leave actual reads on the ambient cache in the current driver.

```sh
applegen regen "$candidate" --binary "$generator" --strict \
  --generation-profile "$candidate/generation/macos26-arm64.json" \
  --sibling-root "$siblings" --input "$docs" --readonly --dry-run
```

Remove `--dry-run` only after checking every directive and skipped package.
Repeat generation sequentially from equivalent snapshots with the same binary
and inputs. Preserve each package's complete flags, including constructor
aliases, prefixes, and deprecation policy. Compare emitted file populations and
contents; record the exact generator binary hash and package provenance.

The common documentation input applies to public directives. Private and
private-companion directives retain their manifest and native discovery inputs.
Pin those images separately, including shared-cache UUIDs and hashes where
applicable, and compare their identities before and after both runs. Set
`APPLEGEN_KEEP_TMP=1` to retain each actual synthetic input. Preserve its
prepared manifest, signature-gated manifest, options, and documentation bytes;
verify that the prepared manifest hash matches the recorded options. A public
docs snapshot and generation profile alone do not qualify private inputs.

Run the signature gates, standalone default package tests, full vet, native
layout checks for repaired records, and exact-candidate downstream checks.
Retain failures and skips individually. Default tests cannot establish tagged
consumer behavior; gputrace's additional tag is `gputrace_private_bindings`.
Fixture parsing does not establish live GPU capture or replay.

The candidate is still under qualification. Do not treat this profile, a dry
run, or a successful representative package check as a complete release pass.
Follow appledocs' `docs/macos26-release.md` for the full evidence requirements.
Keep existing release tags intact. Local preparation does not publish or push.
