# Solid × TanStack × Go ブログ

Solid 2、TanStack Router / Query、Go と SQLite を試す小さなブログです。記事の一覧・詳細・作成・編集・削除ができます。本文とコメントはプレーンテキストです。記事とコメントの閲覧は公開され、記事の作成・編集・削除とコメント投稿には管理者ログインが必要です。

## 起動

[mise](https://mise.jdx.dev/) と Safe Chain が必要です。リポジトリのルートで実行するバージョンをインストールします。

```sh
mise install go node
```

2 つのターミナルで実行してください。

```sh
cd backend
export BLOG_ADMIN_ID="管理者ID"
export BLOG_ADMIN_PASSWORD="十分に長いパスワード"
mise exec -- go run ./cmd/server
```

```sh
cd frontend
mise exec -- safe-chain npm safe-chain-verify # OK: Safe-chain works! を確認
mise exec -- safe-chain npm ci
mise exec -- safe-chain npm run dev
```

表示された Vite の URL を開いてください。`/posts` が一覧、`/posts/new` が作成、`/posts/:id` が詳細、`/posts/:id/edit` が編集です。`/login` から環境変数で設定した管理者 ID とパスワードでログインします。未設定の場合、ログインと記事の変更はできません。セッションはサーバーのメモリに保存され、再起動で失効します。ログイン試行は接続元 IP ごとに 1 分間に 10 回までです。`X-Forwarded-For` は信用しないため、リバースプロキシ経由では接続元がプロキシの IP になり、制限が共有されます。公開環境では HTTPS を使い、`BLOG_COOKIE_SECURE=true` を設定してください。`/api` は Vite が `127.0.0.1:8080` の Go API に転送します。データは `backend/blog.db` に保存されます。API のアドレスは `ADDR`、DB パスは `BLOG_DB_PATH` で変更できます。`ADDR` を変更した場合は Vite のプロキシも変更してください。

## 確認

```sh
cd backend && mise exec -- go vet ./... && mise exec -- go test ./...
cd ../frontend && mise exec -- safe-chain npm run lint
mise exec -- safe-chain npm run format:check
mise exec -- safe-chain npm test
mise exec -- safe-chain npm run build
```

`gofmt -w backend` と `cd frontend && mise exec -- safe-chain npm run format` で整形できます。GitHub Actions でも Go の format・vet・テストとフロントエンドの lint・format・Vitest・ビルドを実行します。

依存関係の更新方針は [AGENTS.md](AGENTS.md) を参照してください。TanStack の Solid 2 対応版は RC です。

## 設計方針

現在のコードの配置は [コードの構成](docs/architecture.md) を参照してください。今後の構成については [データベース](docs/database.md) と [認証](docs/authentication.md) を参照してください。これらは将来の設計方針で、現在の実装とは異なります。
