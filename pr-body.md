Follow-up to the review of #1080. The check for denylist bounds with a `v` also refuses Arch (`alpm`) and Conan ranges, which the docs and tests left out.

- `docs/configuration.md` lists all four types: Maven, RPM, Arch and Conan.
- The comment in `addRange` no longer names types, since the check is generic.
- `TestInvalidRanges` has a case for `vers:alpm/>=v1.0.0|<v2.0.0` and one for `vers:conan/>=v1.0.0|<v2.0.0`. Both fail without the check from #1080.

No change in behaviour. `go test ./...` and `golangci-lint run ./...` pass on Linux.
