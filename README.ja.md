# gh-devlink

[English](README.md) | 日本語

Issue の右側の **Development** 欄に PR を紐づける・外す・一覧する [gh](https://cli.github.com/) の拡張機能。GitHub の画面で手で紐づけるのと同じ操作をする。

紐づけた PR がデフォルトブランチにマージされると、Issue は自動で閉じる。PR 本文に `Closes #N` と書いた時と同じ扱いになる（[GitHub Docs](https://docs.github.com/ja/issues/tracking-your-work-with-issues/using-issues/linking-a-pull-request-to-an-issue)）が、本文は書き換えない。

## インストール

```sh
gh extension install ohzw/gh-devlink
```

## 使い方

```
gh devlink add <issue> --pr <number>...      Issue に PR を紐づける
gh devlink remove <issue> --pr <number>...   紐づけを外す（別名: rm）
gh devlink list <issue> [--json]             Issue に紐づいた PR を一覧する（別名: ls）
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

| フラグ | 対象 | 説明 |
|---|---|---|
| `--pr <number>` | add / remove | 紐づける・外す PR。フラグを繰り返すか、カンマで区切る（`--pr 52,53`）。一度に 10 本まで（GitHub API の上限）。必須 |
| `-R, --repo [HOST/]OWNER/REPO` | すべて | 別のリポジトリを扱う。付けない時は今いるリポジトリ（または `GH_REPO`） |
| `--json` | list | JSON で出力する |

- 引数は Issue だけ。PR は必ず `--pr` で渡す。番号は `52`・`#52`・`052` のどれでもよい。
- Issue の番号を PR として、または PR の番号を Issue として渡すと、何も変えずにそう伝えて終わる（`#52 is a pull request, not an issue`）。
- 紐づいている PR をもう一度紐づけても、紐づいていない PR を外しても、エラーにはならない。
- 操作の後に Issue の紐づけを読み直す。頼んだ状態になっていない PR があれば、それを示して終了コード 1 で終わる。
- Issue と PR は同じリポジトリのものに限る。

### キーワードで付いた紐づけ

`list` は PR がどう紐づいたかを示す。`manual` は Development 欄やこのツールで紐づけたもの、`keyword` は PR 本文の `Closes #49` などのキーワードで付いたもの。`--json` では `manual` に入る。

キーワードで付いた紐づけは、GitHub の仕様で Development 欄からは外せない。`remove` はその PR には手を付けず、どの PR がそうかを示して終了コード 1 で終わる。外すには PR からキーワードを消す。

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

`state` は `OPEN`・`CLOSED`・`MERGED` のどれか。別のリポジトリの PR がキーワードでこの Issue を閉じる時は、その PR の `repository` が Issue のリポジトリと違う値になる。

## エージェント用スキル

コーディングエージェント（Claude Code・Codex・Cursor [など](https://github.com/vercel-labs/skills#supported-agents)）に gh devlink をいつ・どう使うかを教える[スキル](skills/gh-devlink/SKILL.md)を同梱している。[skills](https://github.com/vercel-labs/skills) で入れる：

```sh
npx skills add ohzw/gh-devlink        # このプロジェクトに
npx skills add ohzw/gh-devlink -g     # すべてのプロジェクトに
```

拡張機能が入っていない時は、スキルの手順に従ってエージェントが入れる。

## 認証

gh のログインを使う。Issue を変更するので `repo` 権限が要る。足りない時は `gh auth refresh -s repo` を実行する。

## ライセンス

[MIT](LICENSE)
