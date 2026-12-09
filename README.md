# Solid × TanStack × Go タスク管理

Solid 2、TanStack Router / Query、Go と SQLite を試す小さなアプリです。一覧・詳細・追加・完了切り替えを試せます。

## 起動

Go 1.27.4 以降、Node.js と npm が必要です。2 つのターミナルで実行してください。

```sh
cd backend
go run ./cmd/server
```

```sh
cd frontend
safe-chain npm safe-chain-verify # OK: Safe-chain works! を確認
safe-chain npm ci
safe-chain npm run dev
```

表示された Vite の URL を開いてください。`/api` は Vite が `127.0.0.1:8080` の Go API に転送します。データは `backend/tasks.db` に保存されます。API のアドレスは `ADDR`、DB パスは `TASK_DB_PATH` で変更できます。`ADDR` を変更した場合は Vite のプロキシも変更してください。

## 確認

```sh
cd backend && go test ./...
cd ../frontend && safe-chain npm run build
```

依存関係の更新方針は [AGENTS.md](AGENTS.md) を参照してください。TanStack の Solid 2 対応版は RC です。
