---
name: gh-devlink
description: Link pull requests to a GitHub issue's Development section, unlink them, or check which pull requests are linked, with the gh devlink extension. Use when asked to link or connect a PR to an issue, make a PR close an issue on merge without editing "Closes #N" into its body, remove such a link, or list the PRs that will close an issue.
---

# gh devlink

`gh devlink` links pull requests to an issue's **Development** section, the same as linking them by hand in the issue's sidebar on GitHub. A linked pull request closes the issue when it is merged into the default branch, the same as `Closes #N` in its body, but the body is left unchanged.

## Setup

Check that the extension is installed:

```sh
gh extension list | grep -q 'gh devlink' || gh extension install ohzw/gh-devlink
```

It uses gh's login and needs the `repo` scope. If a command reports a missing scope or HTTP 401, ask the user to run `gh auth refresh -s repo`; it opens a browser, so do not run it yourself.

## Commands

The only argument is the issue number; pull request numbers always go in `--pr`. Numbers may be written as `52`, `#52`, or `052`.

```sh
gh devlink add 49 --pr 52              # link PR #52 to issue #49 in the current repository
gh devlink add 49 --pr 52 --pr 53      # several PRs at once (or --pr 52,53; up to 10 per call)
gh devlink remove 49 --pr 52           # unlink (alias: rm)
gh devlink list 49                     # PRs linked to issue #49 (alias: ls)
gh devlink list 49 --json              # the same as JSON
gh devlink add 49 --pr 52 -R owner/repo   # another repository; GH_REPO also works
```

- The issue and the pull requests must be in the same repository.
- For more than 10 pull requests, split them across several calls.

## Reading the result

`add` and `remove` read the issue's links back after the change.

- Exit 0: every pull request is in the requested state. One line per pull request is printed, such as `Linked pull request #52 to issue #49 in owner/repo`.
- Exit 1: an error on stderr, prefixed with `gh-devlink:`. Either a number does not exist (`issue #49 not found in owner/repo`), a number is the other kind (`#52 is a pull request, not an issue`: swap them), an argument is invalid, or a pull request did not end up in the requested state. Nothing is changed when a number is missing or the wrong kind. Pull requests that did succeed are still printed on stdout.

Linking a pull request that is already linked, or unlinking one that is not linked, succeeds and changes nothing, so a command can be retried safely.

`list` prints one pull request per line: number, state (`open`, `closed`, `merged`), how it is linked, and title. With no linked pull requests it prints a notice to stderr and exits 0. `--json` prints:

```json
{"repository":"owner/repo","issue":49,"pullRequests":[{"number":52,"title":"…","state":"OPEN","url":"…","repository":"owner/repo","manual":true}]}
```

## Links made by closing keywords

A pull request is linked either `manual` (`"manual": true`; made in the Development section or with `gh devlink add`) or by `keyword` (`"manual": false`; a closing keyword such as `Closes #49` in the pull request body).

GitHub does not allow removing a keyword link from the Development section. `gh devlink remove` skips such pull requests and exits 1 with `still linked to issue #49 by a closing keyword`. To unlink one, edit the keyword out of the pull request body (for example with `gh pr edit 52 --body-file …`) after confirming with the user, since that changes text they or others wrote.
