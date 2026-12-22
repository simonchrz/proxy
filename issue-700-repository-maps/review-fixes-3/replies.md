# Replies for PR #1018, third round ({SHA} = pushed commit)

## CodeRabbit r5015233129 (Minor, migration warnings)
Not changing this: andrew asked to take the startup warning out of this PR until it is decided whether the old maps are removed or stay as aliases (see his review and the thread on repositories.go line 257).

## CodeRabbit r5015233141 (Minor, nil vs empty lists)
Fixed in {SHA}: `sameRepositoryEntry` compares lists with `slices.Equal` and git entries by URL, offline and repos, so an empty list and an unset one no longer conflict. `TestRepositoriesConflictWithNamedMaps` covers `oci_mirrors: null` against `[]` and a git entry with `repos: []` against one without.
