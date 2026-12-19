One of the follow-ups #938 listed for #700: `proxy mirror` and the mirror API for named repositories, for PyPI.

**Usage.** `proxy mirror --repository corp pkg:pypi/demo@1.0.0` and `POST /api/mirror` with `{"purls": ["pkg:pypi/demo"], "repository": "corp"}` mirror from the `corp` entry of `upstream.repositories`:

- Versions and their files are listed from the repository's `pypi` upstream (its JSON API, as the default PyPI mirror reads pypi.org), through the same client, so `upstream.auth` applies.
- Each file is cached under the repository's scope (`_repo/corp-{hash}/{file}`, `handler.PyPIRepositoryFilename`), the name `/repo/corp/pypi/` looks it up by. So a client of the repository gets it from the cache, and the default `/pypi/` route never serves it.
- Every package of such a run comes from the repository. Other ecosystems' packages fail with "only pypi packages can be mirrored from a named repository", and their unversioned PURLs aren't listed. A repository that isn't configured or has no `pypi` is refused before the run starts: the command exits 1, the API answers 400.
- `--dry-run` prints the items with "from repository corp".

**Code.** `mirror.Mirror` gets `Repositories` (lister and file name per repository), filled by `server.UseMirrorUpstreams` for every entry with `pypi`. `PURLSource`, `SBOMSource` and `JobRequest` take `Repository`, and `PackageVersion` carries it. `mirrorFiles` now takes where it finds a version's files and how it names them, so the repository path reuses the PyPI file selection (`file_name` qualifier included).

Not in this PR: Cargo (the mirror has no Cargo file path yet), and `mirror.refresh`, which still refreshes from the default upstreams only. `mirror.schedules` only takes images.

**Tests.** `TestMirrorAPIFromNamedRepository` starts the server with a public and a `corp` PyPI upstream and runs a mirror job for `corp`. It checks that only corp's wheel is fetched, that `/repo/corp/pypi/` serves it without fetching again, that `/pypi/` still serves the public wheel, and that an unknown repository and a repository without `pypi` get 400. Without the repository file name, the test fails: the corp route fetches again and the default route serves corp's wheel. Unit tests cover the mirror path (cached under the repository's name only, other ecosystems and unknown repositories refused), the sources (only PyPI listed, `Repository` set on every item), the job store and the command's lister.

`go test -race ./...` (SQLite, and Postgres 16 for `internal/server` and `internal/database`), golangci-lint v2.15.0 (linux and windows) and the wasip1 build are green.

Still open for #700: retention per repository, the other fixed-URL ecosystems, and moving the existing named maps into `upstream.repositories`.
