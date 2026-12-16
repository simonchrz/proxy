Two of the follow-ups #938 listed for #700: the upstreams page lists named repositories, and their files are kept apart from the default upstream's under one version PURL.

**Files under one version.** A named repository records its files under the default upstream's version PURL, with `_repo/{name}-{hash}/` in front of the file name (`handler.repositoryScope`). Until now the UI and the cache API didn't know that prefix:

- browse and compare took the first browsable file by name, so `pkg:cargo/demo@1.0.0` could show the `corp` crate;
- `DELETE /api/cache/cargo/demo/1.0.0` removed both registries' files;
- the version page listed `_repo/corp-0123…/demo-1.0.0.crate` next to `demo-1.0.0.crate`.

`handler.ArtifactRepository` reads the repository back from a cached file name, by name only, so files cached before a repository was pointed at other URLs still count as its own. With it:

- The version page lists the files in a group per upstream, the default one first, then each repository by name, with the file name the upstream serves. Each group has its own "Delete all cached files" button and, when it holds an archive, its own "Browse Source Code" link.
- Browse (page and `/ui/api/browse`), compare (page and `/ui/api/compare`) and `DELETE /api/cache` take `repository={name}`. Without it they work on the default upstream's files, as before #938. `filename` still names one file, whichever upstream it came from; the per-file Delete buttons send the cached name.

**Upstreams page.** A repository's upstreams are listed under their ecosystem after the default ones, as `upstream.repositories.corp.cargo` and `upstream.repositories.corp.cargo_download` at `/repo/corp/cargo/`. Their hosts get a status light like the other upstreams.

The package page's version comparison still compares the default upstream's files; a repository's comparison is reachable with `?repository=` on the compare URL. I left a selector on the package page out, since the version list is shared and I didn't want to guess how you'd like that to look.

**Tests.** `TestNamedRepositoriesThroughServerStart` has a new subtest: the upstreams page lists `corp`, the version page shows `corp`'s crate in its own group with a browse link, and deleting the version's files without and then with `repository=corp` makes only that registry's crate be fetched again. It runs on SQLite and Postgres. Unit tests cover `ArtifactRepository`, the grouping, `firstBrowsableArtifact` per repository, browse/compare with the parameter, the cache API (whole version per repository, a repository's file by name), and the upstreams rows.

`go test ./...` (with Postgres 16), golangci-lint v2.15.0 (linux, and windows for `internal/server` and `internal/handler`), the wasip1 build and `go generate ./internal/server` (swagger) are green.

Still open for #700: `proxy mirror` and the mirror API for named repositories, retention per repository, the other fixed-URL ecosystems, and moving the existing named maps into `upstream.repositories`.
