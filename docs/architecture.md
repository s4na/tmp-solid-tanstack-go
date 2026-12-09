# コードの構成

このリポジトリは将来の機能追加を想定し、起動処理と機能の実装を分けます。小さな検証アプリのため、必要になる前から層やインターフェースを増やすことは避けます。

## フロントエンド

- `frontend/src/main.tsx`：アプリの起動と Query の設定。
- `frontend/src/app/`：共通レイアウトとルーティングの組み立て。
- `frontend/src/features/auth/`：ログイン画面、セッションの取得、管理者向け画面の表示制御。
- `frontend/src/features/posts/`：記事一覧・詳細・編集画面と記事の型。
- `frontend/src/features/comments/`：Solid 2 の非同期ストアと楽観的更新を使ったコメント表示・投稿。
- `frontend/src/lib/`：複数機能で使う HTTP 通信などの共通処理。

画面上の表示制御は補助であり、API の認可を代替しません。ルートパラメータやクエリは各画面で扱い、共通化は実際に複数箇所で必要になったものに絞ります。

## バックエンド

- `backend/cmd/server/`：設定の読み込み、依存関係と HTTP ルートの組み立て、サーバー起動。
- `backend/internal/auth/`：ログイン、セッションと記事変更 API の認証。
- `backend/internal/comments/`：記事に紐づくコメントの取得・投稿。
- `backend/internal/posts/`：記事の HTTP 処理と、`store.go` に分けた SQL による保存処理。テストは対象のパッケージに置く。
- `backend/internal/storage/`：現在の SQLite の接続と初期化。

現在の保存先は SQLite です。[データベースの設計方針](database.md) にある MySQL は将来案であり、未実装です。認証も現状の試作実装と [将来の方針](authentication.md) を区別します。
