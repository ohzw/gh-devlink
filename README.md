# gh-devlink

English | [日本語](README.ja.md)

A [gh](https://cli.github.com/) extension that links pull requests to an issue's **Development** section, unlinks them, and lists them, the same as linking them by hand in the issue's sidebar on GitHub.

A linked pull request closes the issue when it is merged into the default branch, the same as `Closes #N` in its body ([GitHub Docs](https://docs.github.com/en/issues/tracking-your-work-with-issues/using-issues/linking-a-pull-request-to-an-issue)), but the body is left unchanged.

## Installation

```sh
gh extension install ohzw/gh-devlink
```

## Usage

```
gh devlink add <issue> --pr <number>...      Link pull requests to an issue
gh devlink remove <issue> --pr <number>...   Unlink them (alias: rm)
gh devlink list <issue> [--json]             List the pull requests linked to an issue (alias: ls)
```

```console
$ gh devlink add 49 --pr 52 --pr 53
Linked pull request #52 to issue #49 in owner/repo
Linked pull request #53 to issue #49 in owner/repo

$ gh devlink list 49
#52  open    manual   Add the export API
#53  open    manual   Document the export API
#50  merged  keyword  Fix the export button
```

| Flag | Applies to | Description |
|---|---|---|
| `--pr <number>` | add / remove | A pull request to link or unlink. Repeat the flag or separate numbers with commas (`--pr 52,53`); up to 10 at a time (the GitHub API limit). Required |
| `-R, --repo [HOST/]OWNER/REPO` | all | Work on another repository. Without it, the current repository (or `GH_REPO`) is used |
| `--json` | list | Print JSON |

- The only argument is the issue; pull requests always go in `--pr`. Numbers may be written as `52`, `#52`, or `052`.
- An issue number given as a pull request, or the reverse, is reported as such (`#52 is a pull request, not an issue`) before anything changes.
- Linking a pull request that is already linked, or unlinking one that is not linked, is not an error.
- After the change, the issue's links are read back. If a pull request is not in the requested state, gh devlink says so and exits with status 1.
- The issue and the pull requests must be in the same repository.

### Links made by closing keywords

`list` shows how each pull request is linked: `manual` (in the Development section or with this tool) or `keyword` (by a closing keyword such as `Closes #49` in the pull request). `--json` has this as `manual`.

GitHub does not let you remove a keyword link from the Development section. `remove` leaves such pull requests alone, tells you which ones they are, and exits with status 1; remove the keyword from the pull request to unlink it.

### JSON

```json
{
  "repository": "owner/repo",
  "issue": 49,
  "pullRequests": [
    {
      "number": 52,
      "title": "Add the export API",
      "state": "OPEN",
      "url": "https://github.com/owner/repo/pull/52",
      "repository": "owner/repo",
      "manual": true
    }
  ]
}
```

`state` is `OPEN`, `CLOSED`, or `MERGED`. `repository` of a pull request differs from the issue's when a pull request in another repository closes the issue with a keyword.

## Agent skill

The repository includes an [agent skill](skills/gh-devlink/SKILL.md) that teaches coding agents (Claude Code, Codex, Cursor, and [others](https://github.com/vercel-labs/skills#supported-agents)) when and how to use gh devlink. Install it with [skills](https://github.com/vercel-labs/skills):

```sh
npx skills add ohzw/gh-devlink        # this project
npx skills add ohzw/gh-devlink -g     # every project
```

The skill installs the extension itself when it is missing.

## Authentication

gh devlink uses gh's login. It needs the `repo` scope to change issues; run `gh auth refresh -s repo` if it is missing.

## License

[MIT](LICENSE)
