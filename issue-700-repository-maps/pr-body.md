Item 3 of #700, "one shape for the maps": the named upstream maps become keys of an `upstream.repositories` entry, as the docs have said they would since #938.

```yaml
upstream:
  repositories:
    grails: { maven: "https://repo.grails.org/grails/restricted" }
    security: { debian: "https://security.debian.org/debian-security" }
    ghcr: { oci: "https://ghcr.io", oci_mirrors: ["ghcr.io"] }
    github:
      generic: "https://github.com"
      generic_paths: ["*/*/releases/**"]
      git: { url: "https://github.com", repos: ["git-pkgs/*"] }
```

**Keys.** An entry now also takes `apk`, `arch`, `debian`, `freebsd`, `generic` (with `generic_artifacts` and `generic_paths`), `git` (a URL or the `upstream.git` object), `helm`, `maven` and `oci` (with `oci_mirrors`). `RepositoryUpstreams` is a struct now: `URLs` by key plus the list keys and `Git`, read the same way from YAML and JSON configs.

**Nothing moves for clients.** `UpstreamConfig.Validate` adds each key to the map it stands in for (`applyRepositories`), so the handlers, paths (`/maven/{name}/`, `/debian/{name}/`, `/v2/upstream/{name}/` …) and cache keys stay as they are. Only Cargo and PyPI are served at `/repo/{name}/`, as before.

**Name rules per ecosystem.** The `/repo/{name}/` rule (lowercase letters, digits, `-`, `_`) now holds only for entries with `cargo` or `pypi`. The other keys are checked by their map's rules after they are added: a Maven name still can't be a group-ID root such as `org`, a Debian name can't be `pool` or `dists`, `oci_mirrors` needs an `oci` upstream. So every name that works in a map today works as an entry. `maven_routes` targets entries with a `maven` key.

**Old maps.** They keep working. For each map that holds an entry of its own, startup logs "upstream.maven_repositories can move into upstream.repositories: give each entry as upstream.repositories.{name}.maven" (`Config.Warnings`, also printed by `proxy config validate`). The same name in a map and in `upstream.repositories` with different values stops startup. With the same value it is accepted. Validate can run more than once (reload), so the warnings are worked out on the first run, before `generic_defaults` fills `upstream.generic`.

**Upstreams page.** An entry from `upstream.repositories` is listed as `upstream.repositories.grails.maven` at `/maven/grails/` instead of `upstream.maven_repositories · grails`.

**Not in this PR:** `npm_routes` and `composer_routes` still take URLs. A follow-up makes them name entries the way `maven_routes` does. `terraform` (keyed by hostname), `go_sumdbs`, `apk_snapshots` and `generic_defaults` stay where they are. Whether the old maps go away in a later `breaking` release or stay as aliases is up to you.

**Tests.** Config: every key in YAML and JSON ends up in its map, a second Validate is a no-op, a JSON round trip, a conflict with a map, the warnings (and none for `generic_defaults`), and names per ecosystem (Maven name with dots and capitals accepted; `org`, `dists`, capitals with `pypi`, `oci_mirrors` without `oci` refused). Server: a `generic` entry with `generic_paths` is served at `/generic/{name}/` and refuses paths outside the list. The upstreams page lists it under its entry key. Existing named-repository tests were updated for the struct.

`go test -race ./...` (SQLite, and Postgres 16 for `internal/server`, `internal/database`, `internal/config`), golangci-lint v2.15.0 (linux and windows) and the wasip1 build are green.

For #700.
