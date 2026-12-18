Good test for the interface, thanks. I reworked it in two commits on top (and rebased on main):

- **Leases:** `TryFetchLease` returns a `records.Lease` (`Renew`, `Fail`, `Release`). The three lease methods are now the optional `FetchLeases` interface, so a KV store simply leaves them out instead of returning false from `FetchLeasesSupported`.
- **Hits:** `RecordArtifactHit` and `RecordMetadataHit` are the optional `HitRecorder`. Without it, hits go uncounted. Batching across requests wouldn't help on Compute anyway, since each request runs in its own instance. The SQL store keeps batching as before.
- **Secondary keys:** what only one feature needs went into optional interfaces, and the feature turns off without them:
  - `ArtifactIndex`: `FindStoredContent` for the LFS copy and `CachedArtifactNames` for Julia
  - `PushedArtifacts`: listed by package. `GetArtifactsByVersionPURL` is gone, and `CheckPush` filters the package's pushes instead.
  - `MetadataSnapshots`: APK snapshots
  
  `ExpireMetadataCache` became `ExpireMetadataEntry(ecosystem, name)`, the one document the handlers expire.
- **One document per artifact:** `RecordCachedArtifact` takes a `FetchedArtifact`, `RecordLocalArtifact` a `PushedArtifact` and `RecordWithheldVersion` a `WithheldVersion`. Each one carries what it needs of the package and version.
- **Types:** the interfaces and record types live in `internal/records`, which imports nothing of the proxy's. The fields are plain: `""` or the zero time when unknown, -1 for an unknown size. `database.RecordStore` adapts `*database.DB`, and the server and UI keep the row types.

`RekeyCachedArtifact` was the one method left that wrote two keys. It only moves records from the old lowercased Go module keys, so it is the optional `LegacyKeys` now: a new store never has those.

That leaves 21 methods in `Store`, each a get or a conditional put on one key. The PR description has the full list.

#993 adds two ecosystem-wide metadata reads (`MetadataCacheWithPrefix`, `MetadataCacheStamp`). Whichever of the two PRs merges second puts them into an optional interface as well.
