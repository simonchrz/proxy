Agreed on all points, thanks. I've cut the PR down to the two parts and force-pushed it as one commit (<SHA>) on main d584c60, so `Fixes #975` is gone from the history as well:

- the `git cache: loaded cached repositories` log line with count and size;
- `fs.ErrNotExist` from the walk now ends only its own subtree. To test it I moved the walk function into a method, `loadEntry`.

The symlink walker, its docs paragraph and its tests are gone, and with them the two CodeRabbit findings, which were about the walker. Title and description are updated to match.
