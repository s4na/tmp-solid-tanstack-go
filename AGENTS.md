# 開発ルール

- Solid 2、TanStack、Go の依存関係を追加・更新するときは、公開から 7 日以上経過した互換性のある最新バージョンを選ぶ。公式のリリース情報やレジストリの公開日時、peer dependency を確認する。Solid 2 対応の prerelease が必要な場合は、その系列で最新の対象バージョンを選ぶ。
- npm は `frontend/.npmrc` の `min-release-age=7` を維持し、lockfile をコミットする。Go modules には同等の自動制限がないため、直接・間接依存の公開日時を確認する。例外が必要な場合は理由を記録し、ユーザーに確認する。
- ホスト上の npm 操作は `~/agent-rules.md` の Safe Chain 手順に従う。
