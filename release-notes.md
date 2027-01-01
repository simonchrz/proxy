Proxy can now route Maven groups to a repository of their own, listen on a Unix socket and take every named upstream under `upstream.repositories`. Package pages show registry metadata, and npm installs through the proxy use less memory.

**Known issue:** a Maven or RPM denylist range with a `v` in its bounds, such as `vers:maven/>=v1.0.0|<v2.0.0`, loads without an error in this release but no longer blocks `1.5.0`. Write the bounds without the `v`. The next release refuses such a range at startup (#1080).

- `upstream.maven_routes` sends Maven groups to a repository in `upstream.maven_repositories`, or denies them, so a build with one mirror URL doesn't ask Maven Central for internal names (#1005).
- `listen: unix:/path/to/proxy.sock` serves on a Unix socket behind nginx or Caddy, with its permissions in `listen_mode` (#990).
- `upstream.repositories` entries take `apk`, `arch`, `debian`, `freebsd`, `generic`, `git`, `helm`, `maven` and `oci` too. Paths and cache keys stay the same, and the old maps keep working (#1018). `proxy mirror --repository` and the mirror API mirror PyPI packages from a named repository (#1014), the web UI and cache API keep its files apart from the default upstream's (#991), and `mirror.refresh` leaves them out (#1017).
- Cooldown: RubyGems `/versions` matches the filtered `/info/{name}` when `cache_metadata` is on (#961, #993), and `.pom` and `.module` responses carry the publish time as `Last-Modified`, which Renovate and Dependabot read (#913).
- Cargo downloads are checked against the index `cksum` (#1051). `dart pub get` shows security advisories (#1079). `HEAD` works on npm tarballs, as Artifactory needs (#985). The NuGet repository signature index goes through the proxy when `base_url` is HTTPS (#1015). ALT Linux apt-rpm indexes are cached (#1047).
- Cache misses are sent with a `Content-Length` when the upstream gives one, which fixes checksum errors with ALT Linux's `apt` (#1024). Storage writes are retried when two instances share a directory (#1061).
- Package and version pages show the license, description, homepage and latest version (#1053), for deb and RPM from the cached indexes (#1054). The git page has search, sorting and pages (#1071), the analytics page shows cache size by ecosystem (#1044), and Recently Cached shows a container image as one row (#1065).
- A git cache can be moved to an offline site, with `proxy git cache-dir` to name its directories (#1013). New metrics count and time git refreshes and cached copies served (#976).
- Logs carry journald priorities under systemd (#1067), the version and commit at startup (#1012), and request IDs with redacted URLs on failed downloads (#982). `/health` and the web UI show the uptime (#1009). The Grafana dashboard counts a database shared by several instances once (#1046).
- Less memory and CPU for npm installs: pooled buffers and gzip writers, and faster compression of rewritten metadata (#1021, #1022, #1025, #1026). Cooldown reuses parsed publish times (#973).
- Update Alpine to 3.25.1, registries to v0.17.0, archives to v0.14.0, purl to v0.3.2, vers to v0.8.0 and vulns to v0.4.0.

Before upgrading:

- gem, NuGet, Debian and apk denylist ranges with a `v` in their bounds, and ranges without any bound such as `vers:npm/`, now stop startup as invalid (#1075). Write the bounds without the `v`, and `vers:npm/*` for every version. For Maven and RPM, see the known issue above.
- PyPI names fold runs of `-`, `_` and `.` to one `-`, so one rule covers every spelling of `zope.interface`. The first start moves existing records to the folded names, which can take a while with a large PyPI cache. Two PyPI keys in `cooldown.package_patterns` or `storage.retention.packages` that are now the same but have different durations stop startup (#1068).
- Opening a package page in the web UI looks the package up on its public registry, internal names included (#1053).
- Newly cloned git repositories are readable by the proxy's group, subject to the umask, including ones fetched with `upstream.auth` (#972).
- Requests answered with a 4xx or 5xx are logged at warn instead of info (#1072).
- The web UI, `proxy stats` and the formatted fields of `GET /stats` label sizes KiB, MiB and GiB. The numbers and config values mean the same as before (#1049).
- `cached_at` in the packages API is RFC 3339 (#1057).
