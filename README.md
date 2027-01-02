# blog

Cloudflare Workers + D1 のブログ。Go で書き、[syumai/workers-go](https://github.com/syumai/workers-go) で Workers 上に動かす。

2 つの Worker が同じ D1 データベース（`blog`、バインディング名 `DB`）を参照する。

| ディレクトリ | Worker 名    | 役割                                 |
| ------------ | ------------ | ------------------------------------ |
| `apps/app`   | `blog`       | 公開サイト。記事の一覧と詳細を表示   |
| `apps/admin` | `blog-admin` | 管理サイト。記事の作成・編集・削除   |

- `apps/*/main.go`: Wasm のエントリポイント。D1 を開いてハンドラを起動するだけ
- `apps/app/web`: 公開サイトのハンドラ、テンプレート、CSS と、公開する記事の取得
- `apps/admin/web`: 管理サイトのハンドラ、テンプレート、CSS と、記事の読み書き
- `apps/admin/internal/domain`: 管理サイトの業務ルール。DB や HTTP に触れない型と純粋関数で書く
- `internal/dbtest`: テスト用のデータベース
- `migrations`: D1 のスキーマ。2 つのサイトが共有するのはこれだけ
- `apps/*/cloudflare.config.ts`: Worker の設定
- `vite-plugin-go.ts`: `cf dev` / `cf build` から Go のビルドを呼ぶ Vite プラグイン

## 記事の本文

本文は Markdown（GitHub Flavored Markdown）で書く。改行はそのまま改行になり、生の HTML は取り除かれる。

HTML への変換は管理サイトで保存するときに行い、D1 の `body_html` に入れる。公開サイトは変換せずに表示するだけなので、変換の設定を変えたときは記事を保存し直す。

## 必要なもの

- Go 1.27 以降
- Node.js 22.19 以降と pnpm（Cloudflare の CLI [`cf`](https://github.com/cloudflare/cf) の実行に使う）

## 初回セットアップ

```sh
pnpm install
pnpm cf auth login
```

## ローカル開発

2 つのサイトは `.cloudflare/state` の D1 を共有するので、管理サイトで書いた記事がそのまま公開サイトに出る。

```sh
pnpm db:migrate:local
pnpm dev:app     # http://localhost:8787
pnpm dev:admin   # http://localhost:8788
```

Go・テンプレート・CSS を変更すると自動でビルドし直す。

## テスト

```sh
go test ./...
```

SQL とマイグレーションは、`internal/dbtest` がメモリ上に作る SQLite で確かめる（D1 の中身は SQLite のため）。ドライバの `mattn/go-sqlite3` は cgo を使うので、C コンパイラが必要。デプロイする Wasm には含まれない。

`main.go` は `GOOS=js GOARCH=wasm` でだけビルドされる。ハンドラは通常の Go としてテストできる。

### E2E テスト

Playwright で 2 つのサイトを実際に起動し、管理サイトでの操作が公開サイトに反映されるところまで確かめる。D1 は開発用とは別の `.cloudflare/e2e` を毎回作り直して使う。

```sh
pnpm playwright install chromium   # 初回だけ
pnpm test:e2e
```

開発サーバーと同じポートを使うので、`pnpm dev:app` と `pnpm dev:admin` は止めておく。

## デプロイ

Go のビルドは `cf deploy` の中で行われる。

```sh
pnpm db:migrate:remote
pnpm deploy:app
pnpm deploy:admin
```
