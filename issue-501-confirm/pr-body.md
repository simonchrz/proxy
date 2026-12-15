Part of step 3 of #501: the first slice of the metadata cache.

When upstream answers 304 for a cached document, the handler made four calls: `RefreshMetadataCache` to move `fetched_at` on while the row still records the confirmed digest, `SetMetadataUpstreamURL` for rows cached before URLs were recorded, `RecordMetadataHit`, and `GetMetadataCache` to read the row back before serving it. The rule that only a row still recording the confirmed digest is touched was split between the first call and the callers.

`database.ConfirmMetadataCache(ecosystem, name, digest, upstreamURL, fetchedAt)` does all of this in one `UPDATE ... RETURNING`:

- It moves `fetched_at` on, sets `upstream_url` only where it is null, and moves `last_accessed_at` forward as a hit does.
- It only applies while the row records `digest`.
- It returns the row as it then is, or nil when a concurrent fetch has replaced the document. The callers keep treating nil as `errStale304`.

It is used for the three 304 paths: `storeUpstreamMetadata`, `refreshMetadataBlob` and the PyPI `/simple/` root revalidation. The root page records no upstream URL, as before. Because the confirmation now marks the page served, the root only adds the hit metric on top.

`RefreshMetadataCache` and `SetMetadataUpstreamURL` are removed. The statement runs on the writer, not on the SQLite reader pool that `Get` uses.

Tests: `TestConfirmMetadataCache` and `TestConfirmMetadataCacheRecords` on SQLite and Postgres replace `TestRefreshMetadataCache`. The existing 304 tests still pass, including `TestProxyCachedRecordsUpstreamURLOnNotModified` and `TestProxyCached_NotModifiedMarksAccess`. `go test ./...` (with Postgres 16), golangci-lint v2.15.0 (linux and windows) and the wasip1 build are green. The change is independent of #977 and merges cleanly with it.
