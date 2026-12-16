Step 3 of #501: the interface I mentioned in the issue after #977, #978 and #979.

`Proxy.DB` was a `*database.DB`. The handlers could call any of its methods and run raw SQL, and nothing showed which records they depend on. It is now a `handler.Store` (`internal/handler/store.go`) with the 35 operations the handlers use, grouped by artifacts, pushed artifacts, cached metadata, publish times, container image records and fetch leases. `*database.DB` implements it unchanged, checked at compile time. Another implementation, for example one reached over the network, only has to implement these.

- `NewProxy` still takes a `*database.DB`, and for a nil one it leaves `DB` nil. A nil pointer held in the interface would not compare equal to nil, and the 43 `p.DB == nil` checks that skip recording without a database would miss it. `TestNewProxyWithoutDatabase` covers both cases.
- `ForSourceResolution` copies the Store instead of passing it back through `NewProxy`.
- Tests that read or write beyond the Store (raw SQL, `GetArtifact`, `GetVersionByPURL` and so on) reach the database through a small `dbOf(proxy)` helper. No production code needed more than the Store.

I left the cached-metadata load path as it is. The 25 `GetMetadataCache` reads are one round trip each, and what differs between them is handler policy (TTL, digest against the bytes read, streaming or buffering), not persistence coordination. An operation in `internal/database` would only have renamed them.

`go test ./...` (with Postgres 16), golangci-lint v2.15.0 (linux, and windows for `internal/handler`) and the wasip1 build are green.
