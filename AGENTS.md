# AGENTS.md

Laravel for Go 向け通知チャネルを1つのモジュールにまとめたパッケージです。公式が提供するメール・SMS・Slack以外のチャネルを追加します。

## まず読むもの

- スキル: [.agents/skills/developing-laravel-go-packages/SKILL.md](.agents/skills/developing-laravel-go-packages/SKILL.md)。フレームワークAPIを使う前に必ず読み、案内に従って同梱ドキュメント（依存バージョンと一致する公式ガイド一式）を探すこと。依存パッケージのソースコードを直接読むのは、ドキュメントで確認できない場合の最後の手段とする。
- 主に読むガイド: 同梱ドキュメントの `notifications.md`（あわせて `packages.md`、`http-client.md`、`configuration.md`、`queues.md`、`testing.md`）。パッケージチャネルの仕組み、ルート、キュー、テストはここが正。日本語版は https://kawax.biz/jp/go/notifications 。食い違ったら同梱版が正。
- 既存コード: `notifications.go`（登録）と `discord.go` / `line.go` / `telegram.go` / `webhook.go`（チャネル）。構成の参考にしてよいです。
- 追加するチャネル側の仕様は、そのサービスの公式ドキュメントで最新情報を確認してください。文字数制限などの上限は公式の値を使い、メッセージの `Validate` に入れること。

## 構成

- チャネルはルート直下の `{channel}.go` に1ファイル。`{Channel}Message` 型と `{Channel}Notifiable` インターフェース（ルートを返すメソッド。空文字列でスキップ）を置く。ペイロード組み立てはテスト可能な形にする（既存チャネルの形に合わせる）。
- `notifications.go` の `Channels` 構造体にフィールドを追加し、`New()` の既定値と `Register` の登録に組み込む。

## 環境変数

- トークン類は `{CHANNEL}_...`（大文字、例: `LINE_CHANNEL_ACCESS_TOKEN`、`TELEGRAM_BOT_TOKEN`）。`Register` で `app.Env()` から読み、未設定時は送信時にエラーにする（既存チャネルと同じ）。
- README の表にチャネル名・ルート・設定・制限を追加する。

## テスト

CIと同じコマンドを通すこと:

```shell
gofmt -l .
go vet ./...
go test ./...
```

ペイロード組み立てと制限チェックのモックテストを `{channel}_test.go` に書く。実APIへの実送信確認はメンテナーが行うので、PR本文にアカウント・トークン発行手順を書くこと。

## ルール

- 変更はこのリポジトリ内のみ。
- バージョンを上げない。リリースは別途確認してから行う。
- 既存チャネルの挙動を変えない。必要な場合は理由をPR本文に書く。
