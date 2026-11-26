# リリースの手順とバージョンの決め方

## バージョンの決め方

[Semantic Versioning](https://semver.org/lang/ja/) に従い、tag は `vX.Y.Z` とする。互換を約束する範囲は、コマンドとフラグ（名前と意味）、終了コード、`list --json` の出力。人が読むためのメッセージや表の見た目を変えても、互換を壊したことにはしない。

1.0.0 より前（`0.Y.Z`）は、上の桁を1つずつずらして使う。

| 上げる桁 | 変更の種類 | 例 |
|---|---|---|
| `Y`（0.1.0 → 0.2.0） | 互換を壊す変更 | サブコマンドやフラグの削除・改名・意味の変更、`--json` の項目の削除・改名・形の変更 |
| `Z`（0.1.0 → 0.1.1） | 互換を壊さない変更 | 機能の追加、`--json` への項目の追加、表示の改善、不具合の修正 |

1.0.0 以降は通常の SemVer に戻す（互換を壊す変更は `X`、機能の追加は `Y`、不具合の修正は `Z`）。README や docs だけの変更ではリリースしない。次のリリースに含める。

`skills/gh-devlink/SKILL.md` は tag ではなく `main` から配られる（`npx skills add`・`npx skills update` は既定のブランチを読む）。コマンド・フラグ・出力・終了コードを変えたら、その機能をリリースする時に、スキルの直しも `main` に入っているようにする。スキルを直すだけならリリースは要らない。

## 手順

1. `main` に変更を push し、test のワークフローが通っていることを確認する。
2. `main` の先頭に tag を打って push する。

   ```sh
   git tag v0.1.1
   git push origin v0.1.1
   ```

3. `.github/workflows/release.yml`（`cli/gh-extension-precompile`）が各プラットフォームのバイナリを作り、Release に付ける。
4. `gh extension upgrade devlink` か `gh extension install ohzw/gh-devlink` で、新しいバージョンが入ることを確認する。

tag を打ち間違えたら、Release と tag を消して打ち直す（`gh release delete vX.Y.Z --cleanup-tag`）。利用者がすでに入れた後なら、打ち直さずに次のバージョンを出す。
