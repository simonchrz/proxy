Refs #975. On Dec 15, a restart there registered none of the roughly 1000 cached repositories. `apache/kafka` then showed 0 B, which only happens for a repository that was on disk but not registered at startup. The next restart loaded all of them, and nothing in the log says why the first one didn't.

This PR doesn't explain #975. It makes a startup like that visible, and it fixes one way the walk can lose repositories without an error:

- **Startup log.** `load` logs `git cache: loaded cached repositories` with the number of repositories and their total size.
- **A vanished entry ends only its own subtree.** `load`'s `filepath.WalkDir` function returned `fs.ErrNotExist` as it got it, and `load` then ignored that error, which it only meant for a missing upstream directory. So an entry removed while walking ended the whole walk, and `load` returned nil with only part of the cache registered. The function now returns nil for `fs.ErrNotExist`, which skips just that entry. Every other error still fails the startup. The walk function is now the method `loadEntry`, so this can be tested.

### Tests

- `TestNewLogsLoadedRepositories`
- `TestLoadEntrySkipsVanishedEntries`: a vanished entry is skipped, and a permission error is returned.

`go test ./internal/gitcache ./internal/server` and golangci-lint v2.15.0 for linux and windows pass.
