# データベースの設計方針

## 状態と目的

この文書は **今後の設計方針** です。現在のアプリは SQLite を使っており、MySQL やこの文書の認証テーブルはまだ実装されていません。現在の起動方法は [README](../README.md) を参照してください。

MySQL を前提に Go・SQL・認証の連携を試しつつ、入力値の扱いやスキーマの変更を確認しやすくします。

## 推奨構成

- DB は MySQL、接続は Go 標準の `database/sql` と [go-sql-driver/mysql](https://github.com/go-sql-driver/mysql) を使う。
- 最初は SQL を明示的に書き、値はプレースホルダーで渡す。ORM は必須としない。クエリが増え、SQL と Go の型の対応が負担になったら [sqlc](https://docs.sqlc.dev/) を検討する。GORM のモデル中心の API を試したい場合も選択できる。
- スキーマ変更は [goose](https://github.com/pressly/goose) などのマイグレーションファイルで管理する。アプリ起動時に毎回テーブルを自動変更する方式には依存しない。
- 開発用 MySQL は Docker Compose、CI は実際の MySQL を使って検証する。DB の接続情報は環境変数などから渡し、実際のパスワードはコミットしない。
- [AGENTS.md](../AGENTS.md) の公開から 7 日以上の依存バージョン方針に従う。MySQL イメージや CI のバージョンも、導入時に公開日と互換性を確認して固定する。

## SQL インジェクションへの方針

- ユーザー入力を SQL 文字列に連結せず、必ずパラメータとして渡す。これは SQLite と MySQL の両方に適用する。
- カラム名や並び順などパラメータにできない SQL の構造部分は、外部入力を直接使わず、アプリが定義した許可リストに対応させる。
- ORM や sqlc を導入しても、生 SQL や動的条件を組み立てる箇所には同じ方針を適用する。
- SQL のような文字列をタイトル・本文に含む記事を保存・取得し、そのままデータとして扱われることを MySQL に対するテストで確認する。

参考: [Go: SQL インジェクションの回避](https://go.dev/doc/database/sql-injection)、[OWASP: SQL Injection Prevention](https://cheatsheetseries.owasp.org/cheatsheets/SQL_Injection_Prevention_Cheat_Sheet.html)。

## 運用と移行

- DB 用アカウントはアプリの CRUD に必要な権限に絞る。スキーマ変更には別の権限を使い、本番の DB は直接インターネットに公開しない。
- 本番では接続先に応じて DB 接続の TLS と証明書検証を設定し、秘密情報を安全に管理する。接続プールとタイムアウトは実行環境に合わせる。
- マイグレーションの適用前にバックアップ・復旧方法を用意し、適用方法と失敗時の対応を確認する。
- SQLite から実データを移す場合は、記事の ID・本文・日時を含めた移行と検証を別途計画する。既存 SQLite ファイルを削除したり、自動でデータを破棄したりしない。
- 認証情報やセッションの扱いは [認証の設計方針](authentication.md) を参照する。
