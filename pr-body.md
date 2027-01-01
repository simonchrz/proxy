Since the update to vers 0.8.0 (#1075), a denylist range with a `v` in its bounds can silently block nothing. Maven and RPM order `v1.0.0` apart from `1.0.0`, and vers now keeps the `v` for them, so `vers:maven/>=v1.0.0|<v2.0.0` loads without an error but no longer contains 1.5.0. v0.13.0 blocked it.

Such a bound is now refused with a message that says to leave the `v` out, the way Go bounds without a `v` already are. The check compares the bound with and without the `v`, so npm, PyPI, Composer and other ecosystems where both are the same version keep accepting it. gem, NuGet, Debian and apk bounds with a `v` were already refused since #1075, as invalid versions.

An existing config with such a Maven or RPM bound now fails at startup, and a reload keeps the previous list. Packages whose versions really start with a `v`, such as some on JitPack, can't be given as a range; exact entries like `pkg:maven/group/name@v1.2.3` still work.

The new cases in `TestInvalidRanges` fail without the change. `go test ./...` and `golangci-lint run ./...` pass on Linux.
