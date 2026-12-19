Closes #729.

As discussed there: a docs section on the procedure, plus the two small changes for a site whose `upstream.git` entry has another URL than the one the cache was filled through.

- **Offline upstreams keep a copied directory.** At startup, a directory named after an offline upstream but hashed from another URL is no longer removed as the cache of a repointed upstream. It is left in place, not loaded, and logged with the name to rename it to (`rename_to`). Online upstreams still remove it as before. `gitcache.Options.Offline` carries the setting from `upstream.git.<name>.offline` / `git.offline`.
- **`proxy git cache-dir <name> <url>`** prints `{name}-{hash}` for an entry, after the same name and URL checks the configuration applies. README lists it under CLI Commands.
- **Docs**, new section "Moving the cache to another site" under Git repositories: stop the source proxy, copy with modification times (the `proxy-checked`/`proxy-used` stamps carry the last check and use, so eviction order survives), `offline: true` on the new site, rename the directory when the URL differs, delete the `proxy-url` files so background checks don't go to the old URL once the site is online, and what isn't in the copy (`upstream.auth`, Git LFS objects, which live in the artifact cache).

Tests: `TestNewLeavesRepointedOfflineUpstreams`; CLI cases for `git cache-dir` (output, invalid URL scheme, invalid name, missing argument). `go test -race` for gitcache, cli, server and config, golangci-lint v2.15.0 (linux and windows) and the wasip1 build pass.

Also tried end to end with two instances: site A cached `git-pkgs/purl` from `https://github.com`; its `cache_dir` was copied with `cp -a` to site B with `url: https://git.internal.example/github` and `offline: true`. B left `github-996e1f71` in place and logged `rename_to=github-c2a896c8`; after `mv` to the name `proxy git cache-dir` printed and deleting `proxy-url`, the clone from B was served offline.
