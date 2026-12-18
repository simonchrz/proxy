Step 3 of #501: the interface I mentioned in the issue after #977, #978 and #979, shaped so a second implementation on Fastly's KV Store is possible (see the review comment below).

`Proxy.DB` was a `*database.DB`. The handlers could call any of its methods and run raw SQL, and nothing showed which records they depend on. It is now a `records.Store` (`internal/records`), and the package holds everything an implementation needs: the interfaces and the record types, with plain fields ("" or the zero time when unknown, -1 for an unknown size). `internal/records` imports nothing of the proxy's.

**`Store`** has 21 methods, each a get or a conditional put on one key: artifacts by version PURL and filename, cached metadata by ecosystem and name, publish times by version PURL, and image records by repository and tag or digest. `RecordCachedArtifact` takes one `FetchedArtifact` with what it needs of the package and version, so a store can keep one document per artifact.

**Optional interfaces.** A feature that needs more than that asks for one of these, and turns off when the store doesn't implement it:

| Interface | Methods | Without it |
|---|---|---|
| `FetchLeases` | `FetchLeasesSupported`, `TryFetchLease` (returns a `records.Lease`), `FetchLeaseHolder` | each replica fetches its own misses |
| `HitRecorder` | `RecordArtifactHit`, `RecordMetadataHit` | hits go uncounted |
| `ArtifactIndex` | `FindStoredContent`, `CachedArtifactNames` | LFS objects aren't copied from another repo's copy; Julia tarballs are found only by registry name |
| `PushedArtifacts` | `GetLocalArtifacts`, `RecordLocalArtifact` (one `PushedArtifact`), `DeleteLocalArtifacts` | pushes are refused, none are listed |
| `MetadataSnapshots` | `AddMetadataSnapshot`, `MetadataSnapshotAt` | APK snapshots are off |
| `LegacyKeys` | `RekeyCachedArtifact` | records under lowercased Go module keys aren't looked for |

`database.RecordStore` implements all of them on `*database.DB`, which keeps its row types for the server, the UI and maintenance. `NewProxy` takes a `records.Store`; a `*database.DB` is passed as `db.Records()`, which is nil for a nil database, since a nil pointer held in the interface would not compare equal to nil. `internal/handler` no longer imports `internal/database` at all (`VersionFromPURL` moved to `internal/packageurl`), and the wasm CI job checks that, as it does for Prometheus.

Smaller changes along the way:
- `GetArtifactsByVersionPURL` is gone from the handlers: `CheckPush` finds a version's pushes in the package's list.
- `ExpireMetadataCache` (names and cutoff) became `ExpireMetadataEntry(ecosystem, name)`, the one document the handlers expire.
- `RekeyCachedArtifact` finds the moved row by its key instead of its id, which a record doesn't carry.
- Tests that read or write beyond the Store reach the database through `dbOf(proxy)`. `TestStoreWithoutOptionalInterfaces` runs a proxy on a Store with none of the optional interfaces.
- The wasm CI job builds `internal/records` too.

I left the cached-metadata load path as it is. The `GetMetadataCache` reads are one round trip each, and what differs between them is handler policy, not persistence coordination.

`go test ./...` (with Postgres 16), golangci-lint v2.15.0 (linux and windows) and the wasip1 build are green.
