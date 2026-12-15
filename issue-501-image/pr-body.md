Part of step 3 of #501, next to #977 and #978: the OCI image records.

When the container handler recorded a served manifest, it decided itself what to write:

- **Tags:** `recordImageTag` read the tag (`ImageTag`). It skipped a sighting no later than the stored one. For a tag that pointed at another digest, it read that manifest's references (`ImageManifestRefs`) and then called `TouchImageTag` (the served manifest is a platform manifest of the tagged index, so the same image) or `RecordImageTag`. That is up to three round trips, with the rules in the handler.
- **Manifests:** `recordImageManifest` read the record (`ImageManifestState`) to decide whether `RecordImageManifest` had anything to write, so a manifest served again from the cache doesn't take the one writer SQLite has.

`database.NoteImageTag(packagePURL, tag, digest, seenAt)` and `database.NoteImageManifest(ImageManifest)` now take what was served and apply the same rules in `internal/database`, so the handler makes one call for each. Behaviour is unchanged, including that a failed reference lookup counts as not referenced and moves the tag.

`ImageTag`, `TouchImageTag` and `ImageManifestRefs` become unexported. `RecordImageTag`, `RecordImageManifest` and `ImageManifestState` stay exported because other packages' tests seed and read records through them.

One small difference: the handler now always parses the manifest body for its references, where it used to parse it only when the record had none. `NoteImageManifest` drops them when references are already recorded, as `RecordImageManifest`'s update did. A manifest body is a few KB at most, and parsing it skips no database work.

Tests: `TestNoteImageTag` and `TestNoteImageManifest` on SQLite and Postgres, plus the existing container handler and image record tests. `go test ./...` (with Postgres 16), golangci-lint v2.15.0 (linux and windows) and the wasip1 build are green. The change is independent of #977 and #978 and merges cleanly with both.
