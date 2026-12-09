Adds named repositories for ecosystems that have one fixed upstream URL, item 1 of #700, starting with Cargo and PyPI.

```yaml
upstream:
  repositories:
    corp:
      cargo: https://cargo.corp.example/index
      cargo_download: https://cargo.corp.example/crates
      pypi: https://pypi.corp.example
      pypi_download: https://files.corp.example
```

serves `/repo/corp/cargo/` and `/repo/corp/pypi/` next to the default upstreams.

**Config.** `upstream.repositories.<name>` takes the keys `upstream` itself takes for an ecosystem. It is meant as the one shape the other named maps (`debian_repositories`, `maven_repositories`, `apk`, `helm`, ...) can move into later, and the docs say so. For now an entry accepts `cargo`/`cargo_download` and `pypi`/`pypi_download`, both keys of an ecosystem are required (the defaults point at the public registry), and any other key or a name outside `[a-z0-9][a-z0-9_-]*` fails at startup.

**Cache identity.** As in #353: a repository's name, plus a hash of its upstream URLs, goes into the metadata cache keys and artifact file names (`handler.repositoryScope`). The default upstreams keep their keys. So the same name and version with different bytes is served from each registry with its own, and repointing a repository stops serving what the old upstream sent. Publish times stored per version PURL belong to the default upstream: a repository doesn't read or write them, and reads times from its own index every time, so one registry's publish time can't let another's version through cooldown. Versions a repository withholds are therefore not listed on the package page. The denylist applies by PURL everywhere.

The prototype from my comment used a scoped `database.DB` view. I dropped that: metadata storage paths, in-process singleflight keys and fetch leases are derived from the cache key outside the database, so a DB-only scope still let the default upstream and a repository share a stored document.

**Routing.** `/repo/{name}/` is mounted at the top level and under every cooldown profile, so `/cooldown/{profile}/repo/{name}/cargo/...` applies the profile's policy. `protocol.Ecosystem` and `escapedOnce` now cut `/repo/{name}/` too, also after `/cooldown/{profile}/` (`packageRoute`), so these requests get the right metric label and twice-escaped paths are decoded as for the default routes. An ecosystem a repository doesn't configure isn't routed there, and `disabled_ecosystems` turns it off there as well.

**Tests.** `TestNamedRepositoriesThroughServerStart` starts a server with a default and a `corp` upstream that answer the same crate and wheel with different bytes. It checks metadata, download URLs and files stay apart, are fetched once each, `/cooldown/3d/repo/corp/...` filters and withholds by the profile, a publish time stored for the public crate doesn't let the corp one through, and unknown repositories and unconfigured ecosystems get 404. It runs on SQLite, and on Postgres (in its own database) when `PROXY_DATABASE_URL` is set. No queries changed. I also ran the `database`, `handler` and `server` packages against Postgres 16 locally.

Not in this PR, for later ones:
- `proxy mirror`, the mirror API and schedules for named repositories
- retention settings per repository (their files are the ecosystem's for retention and eviction today)
- the upstreams page listing named repositories
- the other fixed-URL ecosystems (RubyGems, NuGet, Conda, Hex, Pub, RPM, ...)
- moving the existing named maps into `upstream.repositories` (item 3)

Cargo's `cargo_download` is used like `upstream.cargo_download`: crates are fetched at `{name}/{name}-{version}.crate`, so a registry whose `dl` template is different isn't served yet.
