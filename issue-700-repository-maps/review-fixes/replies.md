# Replies for PR #1018 ({SHA} = pushed commit)

## andrew r4999117774 (startup warning)
Removed in {SHA}: the warning, the fields that tracked the standalone maps, its test and the sentence in the docs. The old maps just keep working until you decide between removing them and keeping them as aliases.

## andrew r4999117770 (mountRepositories)
Fixed in {SHA}: `RepositoryUpstreams.ServedAtRepo()` (sets `cargo` or `pypi`) now decides both the `/repo/{name}/` name check and what `mountRepositories` mounts. `TestRepositoryEntryServedAsNamedMapEntry` uses a generic-only entry named `Tools.Mirror{`, which panicked chi before, and checks it is served at `/generic/Tools.Mirror%7B/` and not at `/repo/`.

## andrew r4999117781 (git.offline + second Validate)
Fixed in {SHA}: when the existing `upstream.git` entry is offline, the entry from `upstream.repositories` is compared and stored with `Offline` set, so the second Validate finds the same entry and keeps it offline. `TestRepositoriesStandInForNamedMaps` now sets `git.offline: true` (YAML and JSON) and checks both git entries stay offline after the second Validate; without the fix it fails with the false conflict.

## andrew r4999117786 (JSON git bare URL)
Removed in {SHA}; the JSON case of the test still reads `"git": "https://gitlab.com"` through `GitUpstream.UnmarshalJSON`.

## CodeRabbit r4997604790 (Major, /repo/ mount)
Fixed in {SHA}, see the reply to andrew's comment: only entries serving Cargo or PyPI are mounted at `/repo/{name}/`.

## CodeRabbit r4997604786 (Minor, git.offline)
Fixed in {SHA}: an offline existing entry no longer counts as a conflict on the second Validate.
