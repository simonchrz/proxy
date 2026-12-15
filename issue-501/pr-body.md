Part of step 3 of #501, after #901, #902 and #903: the artifact lookup.

The handler read an artifact's record with `GetArtifact` and what serving it from the cache takes with `GetCachedArtifact`. A cache miss read both, one to find nothing cached and the other to tell a pushed artifact from an upstream one (`localArtifactMiss`), and `GetLocalArtifact` read the record before reading it again through the cache.

`database.FindArtifact(packagePURL, versionPURL, filename)` now answers both in one query and returns a `FoundArtifact`:

- `Record` is the artifact's row, or nil when it has none.
- `Cached` is what `GetCachedArtifact` returned: set only when the record points at a fetched object and its version belongs to the package asked about, as before.

The handler uses it everywhere it called either method (cache lookup, `Acquire`, hosted pushes and reads, the legacy Go rekey, `recordedAt`, and the composer, pub, Go, generic and Debian/Conan legacy checks). The cache lookup hands the record it found on to `localArtifactMiss`, so a miss costs one lookup instead of two. When the lookup discarded an unusable record, or found an object it couldn't serve, the miss reads the record again, as the discard may have changed it. A new case in `TestPushedArtifactIsNeverReplacedFromUpstream` covers that: a pushed artifact whose record the lookup discards still answers `ErrHostedArtifactMissing`.

`GetCachedArtifact` is removed. `GetArtifact` stays for the tests that read records directly; the handler no longer calls it. `DiscardArtifact` is unchanged: it already clears only while the record points at the given path.

The hot path is one query either way. The join is now a `LEFT JOIN` on the unique `(version_purl, filename)` index, with the package match moved into the join condition.

Tests: `TestFindArtifactRecord` and `TestFindArtifactCached` (formerly `TestGetCachedArtifact`) on SQLite and Postgres, and `TestLocalArtifactMissGoesByTheLookup`. `go test ./...` (with Postgres 16), golangci-lint v2.15.0 (linux and windows) and the wasip1 build are green.
