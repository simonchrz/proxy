Status:

- Cargo and PyPI at `/repo/{name}/`: done in #938.
- Upstreams page lists named repositories, and their files are kept apart from the default upstream's under one version PURL (package page, browse, compare, `DELETE /api/cache`): done in #991.
- `proxy mirror` and the mirror API: done for PyPI in #1014 (`--repository corp`, `"repository": "corp"`). Cargo and `mirror.refresh` don't take a repository yet. `mirror.schedules` only takes images.
- One shape for the maps: #{PR} makes `apk`, `arch`, `debian`, `freebsd`, `generic`, `git`, `helm`, `maven` and `oci` keys of an `upstream.repositories` entry. Paths and cache keys stay. The old maps keep working with a startup warning.

Still open:

- Retention per repository. Retention works per version, and a named repository's files share the version PURL with the default upstream's, so this needs its own approach first.
- The other fixed-URL ecosystems (RubyGems, NuGet, Conda, Hex, Pub, RPM, ...).
- `npm_routes` and `composer_routes` naming entries instead of URLs, as `maven_routes` does. I'll send that after #{PR}.

Should the old maps go away in a later `breaking` release, or stay as aliases?
