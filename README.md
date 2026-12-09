# Solid × TanStack × Go ブログ

Solid 2、TanStack Router / Query、Go と SQLite を試す小さなブログです。記事の一覧・詳細・作成・編集・削除ができます。本文はプレーンテキストです。

## 起動

[mise](https://mise.jdx.dev/) と Safe Chain が必要です。リポジトリのルートで実行するバージョンをインストールします。

```sh
mise install go node
```

2 つのターミナルで実行してください。

```sh
cd backend
mise exec -- go run ./cmd/server
```

```sh
cd frontend
mise exec -- safe-chain npm safe-chain-verify # OK: Safe-chain works! を確認
mise exec -- safe-chain npm ci
mise exec -- safe-chain npm run dev
```

表示された Vite の URL を開いてください。`/posts` が一覧、`/posts/new` が作成、`/posts/:id` が詳細、`/posts/:id/edit` が編集です。`/api` は Vite が `127.0.0.1:8080` の Go API に転送します。データは `backend/blog.db` に保存されます。API のアドレスは `ADDR`、DB パスは `BLOG_DB_PATH` で変更できます。`ADDR` を変更した場合は Vite のプロキシも変更してください。

## 確認

```sh
cd backend && mise exec -- go vet ./... && mise exec -- go test ./...
cd ../frontend && mise exec -- safe-chain npm run lint
mise exec -- safe-chain npm run format:check
mise exec -- safe-chain npm run build
```

`gofmt -w backend` と `cd frontend && mise exec -- safe-chain npm run format` で整形できます。GitHub Actions でも Go の format・vet・テストとフロントエンドの lint・format・ビルドを実行します。

依存関係の更新方針は [AGENTS.md](AGENTS.md) を参照してください。TanStack の Solid 2 対応版は RC です。
