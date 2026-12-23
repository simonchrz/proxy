# Replies for PR #1018, fourth round ({SHA} = pushed commit)

## andrew r5029882591 (repositories_test.go:203)
Added in {SHA}: both cases assert the "are both set" error, next to the empty and unset lists that don't conflict, now one case each for git repos and oci_mirrors. With the list branch or the `Repos` comparison returning true, the two new cases fail.

## andrew r5029882612 (config.go:2180)
Deleted in {SHA}.
