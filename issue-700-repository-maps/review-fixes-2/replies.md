# Replies for PR #1018, second round ({SHA} = pushed commit)

## andrew r5013590225 (LoadStrict)
Fixed in {SHA}: `fieldType` returns `repositoryKeyType(key)` for `RepositoryUpstreams`: `[]string` for `generic_artifacts`, `generic_paths` and `oci_mirrors`, `GitUpstream` for `git` and `string` for the rest. `TestLoadStrictReadsRepositoryKeys` loads your `corp` file plus a list key and a git object in YAML and JSON, and checks that a misspelt key inside the git object is reported.

## andrew r5013590235 (rewrap)
Rewrapped in {SHA}.

## CodeRabbit r5003734877 (Major, strict keys)
Fixed in {SHA}, see the reply to andrew's comment on the same line.

## CodeRabbit r5003734893 (Major, global git.offline)
Fixed in {SHA}: `git.offline` is now applied to `upstream.git` and the git entries of `upstream.repositories` before they are compared, so an entry set offline in `upstream.git` no longer conflicts under `git.offline: true`. Without `git.offline` a different `offline` is still a conflict; `TestRepositoriesConflictWithNamedMaps` covers both cases.
