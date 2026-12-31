# blog

Cloudflare Workers + D1 のブログ。Go で書き、[syumai/workers-go](https://github.com/syumai/workers-go) で Workers 上に動かす。

2 つの Worker が同じ D1 データベース（`blog`、バインディング名 `DB`）を参照する。

| ディレクトリ | Worker 名    | 役割                                 |
| ------------ | ------------ | ------------------------------------ |
| `apps/app`   | `blog`       | 公開サイト。記事の一覧と詳細を表示   |
| `apps/admin` | `blog-admin` | 管理サイト。記事の作成・編集・削除   |

- `apps/*/main.go`: Wasm のエントリポイント。D1 を開いてハンドラを起動するだけ
- `apps/*/web`: HTTP ハンドラ、HTML テンプレート、CSS
- `internal/post`: 記事のモデルと D1 への読み書き
- `migrations`: D1 のスキーマ

## 必要なもの

- Go 1.27 以降
- Node.js と pnpm（wrangler の実行に使う）

## 初回セットアップ

```sh
pnpm install
pnpm wrangler d1 create blog   # 出力された database_id を apps/*/wrangler.jsonc の両方に書く
```

## ローカル開発

2 つのサイトは `.wrangler/state` の D1 を共有するので、管理サイトで書いた記事がそのまま公開サイトに出る。

```sh
pnpm db:migrate:local
pnpm dev:app     # http://localhost:8787
pnpm dev:admin   # http://localhost:8788
```

## テスト

```sh
go test ./...
```

`main.go` は `GOOS=js GOARCH=wasm` でだけビルドされる。ハンドラは通常の Go としてテストできる。

## デプロイ

Go のビルドは wrangler が `scripts/build.sh` を呼んで行う。

```sh
pnpm db:migrate:remote
pnpm deploy:app
pnpm deploy:admin
```
