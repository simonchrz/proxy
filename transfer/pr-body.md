For #989.

`/versions` is now rewritten for the gems whose compact index (`info/{name}`) and versions API document (`api/v1/versions/{name}.json`) are both in the metadata cache and filtered by cooldown, instead of for the gems one process has served `/info/{name}` for. That set is the same on every instance sharing the database, so the rewrite and its ETag no longer depend on which replica answers, `/versions` and `/info/{name}` from different replicas agree again (#863), and a restarted process serves what it did before.

- `DB.MetadataCacheWithPrefix` lists the cache rows of an ecosystem by name prefix (LIKE with `%`, `_` and `!` escaped, plus a Go prefix check since SQLite's LIKE ignores ASCII case).
- `GemHandler.cachedFilteredIndexes` replaces the `filtered` map. It filters each cached index as `/info/{name}` does (shared `filterIndex`; publish times parsed through the same `timedPublish` cache via the new `Proxy.parsePublishTimes`) and remembers the result per gem, keyed by both documents' digests and the cooldown and `cooldown.exempt` generations. A gem's documents are read again only when one of those changes, when a version it held back leaves cooldown, or after a restart; those reads run eight at a time and finish even if the client goes away. A gem whose documents can't be read keeps upstream's line and is retried after a minute.
- A gem with nothing held back stays as it is until its documents or the policies change, since versions cooldown lets through stay allowed.
- Gem downloads under cooldown cache both documents too (`lookupPublishTime`), so a gem fetched only as a `.gem` is covered as well.
- Each process logs `gem /versions rewrite changed` with the number of gems whenever the rewritten lines change. That is the rate #989 asks to measure before deciding whether the ETag churn is acceptable; this PR doesn't change how often a newly filtered gem changes the ETag.

What stays as before: without `cache_metadata` nothing is rewritten; a cached index whose upstream MD5 no longer matches the `/versions` line is left as upstream lists it; versions missing from a cached versions API document are let through, as `/info/{name}` does after its refetch.

Each `/versions` request now runs two queries over the gem rows of `metadata_cache`. Reading the documents happens only for gems that changed.

Tests: the existing `/versions` tests run against a database now (`setupTestProxy`), since the set comes from the cache. New: two instances sharing a database serve the same bytes and ETag without the second fetching `/info/foo`, a restarted instance too; `/versions` follows a changed cached index fetched by another instance and drops the override once nothing is held back; `MetadataCacheWithPrefix` with wildcards and case on SQLite and Postgres. `go test -race ./...`, Postgres 16 for `internal/database` and `internal/handler`, golangci-lint v2.15.0 (linux and windows) and the wasip1 build pass.
