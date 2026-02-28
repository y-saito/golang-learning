# Golang Learning (Docker)

このプロジェクトは「Node.js も PHP も Docker で動かす」前提で、
`Express + Prisma + PostgreSQL` / `Laravel + Eloquent + PostgreSQL` との対比で Go を学ぶための土台です。

## このプロジェクトで固定する運用

- ローカルで `go` コマンドを直接実行してもよいが、基本は `docker compose` 経由で実行する
- DB あり構成を標準にする（Prisma / Eloquent + PostgreSQL の感覚に寄せる）
- まずは API サーバ起動とヘルスチェックを最初のゴールにする
- HTTP Route はフロントエンド向け API として扱う
- 同じユースケースを gRPC Server でも公開し、サービス間通信は gRPC を使う

## 基本設定（.env）

- `APP_NAME`: アプリ名（例: `golang-learning`）
- `APP_VERSION`: バージョン（例: `0.1.0`）
- `API_PREFIX`: API プレフィックス（例: `/api`）
- `APP_PORT`: アプリポート（例: `8000`）
- `GRPC_PORT`: gRPC ポート（例: `50051`）
- `LOG_LEVEL`: `debug | info | warn | error`
- `LOG_FORMAT`: `json | text`
- `LOG_OUTPUT`: `stdout | file`
- `LOG_FILE_PATH`: `LOG_OUTPUT=file` 時の出力先（例: `/workspace/logs/app.log`）
- `JWT_SECRET`: JWT 署名検証キー（例: `dev-jwt-secret`）

開発向けの推奨例:

```env
LOG_LEVEL=debug
LOG_FORMAT=json
LOG_OUTPUT=stdout
```

Guard の動作確認例:

```bash
curl -i \
  -H 'Authorization: Bearer <role=admin の JWT>' \
  -H 'Content-Type: application/json' \
  -d '{"id":"u-1","name":"Taro"}' \
  http://127.0.0.1:8000/api/users
```

- `Authorization` が不正/未指定: `401 unauthorized`
- JWT の `role` claim が不足（例: `reader` で POST）: `403 forbidden`

JWT claims の想定:
- `sub`: ユーザーID
- `role`: `admin` または `reader`
- `exp`: 有効期限（期限切れは 401）

Session 方式（オプション）:
- JWT の代わりに `session_id` Cookie + Redis などのセッションストアで同じ Guard を実装可能。
- Node.js の `express-session`、PHP の Laravel Session 認証に近い方式。

## Node.js / PHP / Go の対応表

- `express` の `app.get('/api/health')` ⇔ Laravel の `Route::get('/api/health')` ⇔ Go の `http.HandleFunc("/api/health", ...)`
- `process.env` / `.env` ⇔ `env()` / `.env` ⇔ `os.Getenv()` / `.env.example`
- `docker compose run --rm api npm run dev` ⇔ `docker compose run --rm app php artisan serve` ⇔ `docker compose run --rm app /usr/local/go/bin/go run ./cmd/api`
- `nodemon` / `artisan serve` で開発サーバ ⇔ Go は `go run` で最小起動（必要なら後でホットリロード導入）

## 2026-02-27時点のGoフレームワーク現状

GoのWeb開発は、次の2系統に大きく分かれます。

- 軽量型（標準 `net/http` ベース、API中心）
- フルスタック型（ORM/CLI/生成機能などを同梱）

Node.js / PHP の経験者向けに、近い立ち位置で整理すると次のとおりです。

### 1) Node.js (Express) に近い軽量・高速系

- `Fiber`
  - Node.js比較: Express に近い書き味
  - 特徴: `fasthttp` ベースで高速、ミドルウェア構成が分かりやすい
- `Gin`
  - Node.js比較: Express ライク（よりGoらしい型設計）
  - 特徴: 利用者が多く情報量が多い、REST API の定番
- `Echo`
  - Node.js比較: Fastify/Koa に近いモダンな設計感
  - 特徴: バインディング/バリデーション/エラーハンドリングのバランスが良い
- `Chi`
  - Node.js比較: Express の Router を軽量にした感覚
  - 特徴: `net/http` との相性が高く、Go本来の設計を学びやすい

### 2) PHP (Laravel) に近いフルスタック系

- `Beego`
  - PHP比較: Laravel/CodeIgniter に近いオールインワン志向
  - 特徴: ORM、ログ、ドキュメント生成などをまとめて扱える
- `Buffalo`
  - PHP比較: Laravel + Rails 的な規約重視
  - 特徴: Web開発のフルサイクルを一体で扱いやすい

### 3) クラウドネイティブ/マイクロサービス指向

- `Encore`
  - Node.js比較: NestJS 的な構造化 + インフラ自動化を強めた方向性
  - 特徴: 分散運用を前提にした開発体験を提供
- `go-zero`
  - Node.js/PHP比較: フレームワークというより大規模サービス基盤寄り
  - 特徴: コード生成やマイクロサービス運用機能が強い

### クイック比較

| フレームワーク | カテゴリ | Node/PHPで近いもの | 主な特徴 |
| --- | --- | --- | --- |
| Fiber | 軽量 | Express (Node) | Expressライク、非常に高速 |
| Gin | 軽量 | Express (Node) | 普及率が高く情報が多い |
| Echo | 中量 | Fastify/Koa (Node) | 拡張性と記述性のバランス |
| Chi | 軽量 | Express Router (Node) | `net/http` 親和性が高い |
| Beego | フルスタック | Laravel (PHP) | 機能同梱型 |
| Buffalo | フルスタック | Laravel/Rails | 規約重視の開発体験 |
| Encore | メタフレームワーク | NestJS (Node) | インフラ統合志向 |
| go-zero | マイクロサービス基盤 | - | 大規模分散向け |

### 選び方（Node.js / PHP経験者向け）

1. Express経験が強い: `Fiber` または `Gin`
2. Laravel経験が強い: `Beego` または `Buffalo`
3. Goの基本設計を身につけたい: `Chi` + `net/http`
4. 分散システムを前提にしたい: `Encore` / `go-zero`

## 起動手順

1. ビルド

```bash
docker compose build
```

2. DB を起動（バックグラウンド）

```bash
docker compose up -d db
```

3. アプリ実行（Go API サーバー）

```bash
docker compose run --rm app
```

4. ヘルスチェック

```bash
curl http://127.0.0.1:8000/api/health
```

5. gRPC サーバ起動（サービス間通信用）

```bash
docker compose run --rm grpc
```

## gRPC IF配布（公式ドキュメント）

他システム向けの公式IFは `.proto` を正本として管理し、説明書は自動生成して配布します。

- 正本: `api/proto/learning/v1/learning.proto`
- 生成先: `docs/grpc_interface.md`

生成コマンド:

```bash
sh scripts/gen-grpc-docs.sh
```

運用ルール:
- `.proto` の `service/rpc/message/field` コメントを必ず更新してから生成する
- PRでは `.proto` と `docs/grpc_interface.md` をセットでレビューする

Node.js / PHP 比較:
- Node.js: OpenAPI(JSON/YAML) を配布する運用に相当
- PHP: Swagger/OpenAPI を生成して配布する運用に相当
- Go(gRPC): `.proto` を契約書にして、Markdown/HTML を自動生成して配布

## よく使うコマンド（Node.js / PHP 感覚）

- アプリ実行

```bash
docker compose run --rm app /usr/local/go/bin/go run ./cmd/api
```

- gRPC サーバ実行

```bash
docker compose run --rm grpc /usr/local/go/bin/go run ./cmd/grpc
```

- Go の依存解決

```bash
docker compose run --rm app /usr/local/go/bin/go mod tidy
```

- フォーマット確認（Prettier / Pint 相当）

```bash
docker compose run --rm qa 'UNFORMATTED=$(gofmt -l .); if [ -n "$UNFORMATTED" ]; then echo "$UNFORMATTED"; exit 1; fi'
```

- Lint（ESLint / PHPStan 相当）

```bash
docker compose run --rm qa 'golangci-lint run'
```

- テスト・ビルド（Jest/PHPUnit + build 相当）

```bash
docker compose run --rm qa 'go vet ./... && go test -race -cover ./... && go build ./...'
```

- Debug ログ有効化（Node.js の `DEBUG` / PHP の `APP_DEBUG` 相当）

```bash
docker compose run --rm -e LOG_LEVEL=debug app
```

- ファイル出力でログ確認（本番想定）

```bash
docker compose run --rm -e LOG_OUTPUT=file -e LOG_FILE_PATH=/workspace/logs/app.log app
tail -f logs/app.log
```

- ログ形式をテキストへ切替

```bash
docker compose run --rm -e LOG_FORMAT=text app
```

- DB 接続確認

```bash
docker compose exec db psql -U app -d app
```

## Go の特徴的なルール

### *（アスタリスク）は「住所」を表す

結論から言うと、map[string]user.User と書くこともできます。
「住所（ポインタ *）」を扱うか、「実物そのもの（値）」を扱うかの違いです。
これにはGo特有の**「効率と安全性のトレードオフ」**があります。
まずはデータの操作方法を見てから、その違いを深掘りしましょう。


#### 1. Mapの操作（追加・取得・削除）Goでマップを扱うとき、一番「他と違うな」と感じるのは取得のときです。

``` go
Gousers := map[string]string{"1": "Taro"}

// 1. 追加・更新 (JSやPHPと同じ)
users["2"] = "Hanako"

// 2. 削除
delete(users, "1")

// 3. 取得（ここがGo流！）
name, ok := users["2"]
if ok {
    fmt.Println("見つかりました:", name)
} else {
    fmt.Println("存在しません")
}
```

ポイント：ok って何？
Goでは、存在しないキーを指定してもエラーで止まりません（ゼロ値が返ります）。
そのため、**「本当にデータがあったのか？」**を確認するために、2つ目の戻り値 ok（boolean型）を受け取るのがお作法です。

#### 2. *（ポインタ）のあり・なし、何が違うの？

map[string]*user.User と map[string]user.User の違いを比較表にしました。

| 特徴 | map[string]*user.User (ポインタ) | map[string]user.User (実物) |
| --- | --- | --- |
| 中身 | データの**「住所」**が入っている | データの**「実物コピー」**が入っている |
| メモリ効率 | 良い（住所を渡すだけ） | 悪い（大きいデータだとコピーが大変） |
| 書き換え | 可能。取り出して名前を変えられる | 不可。一度取り出して上書きが必要 |
| 安全性 | nil（中身なし）の可能性がある | 常に実物があるので nil 落ちしない |

実物（ポインタなし）だとできないこと

ここが一番のハマりポイントです。Go// 実物(値)のマップ

``` go
m := map[string]user.User{"1": {Name: "Taro"}}

// これはエラーになります！
// m["1"].Name = "Jiro" 
```

Goの仕様で、**「マップに入っている実物のフィールドを直接書き換えることはできない」**というルールがあります。
書き換えるには、一度変数に取り出して、丸ごと代入し直す必要があります。
一方で、ポインタ（*）のマップなら、住所を指しているだけなので、

m["1"].Name = "Jiro"

 と直接書き換えることができます。

結局、どっちを使えばいい？

現場での判断基準はこんな感じです。

基本はポインタ (*user.User):
「ユーザー情報」のような複数の項目を持つデータ（構造体）は、後で中身を書き換えることが多いし、
コピーのコストを下げたいので、ポインタを使うのが一般的です。

実物 (user.User) を使うとき:
「中身を絶対に変えない（読み取り専用）」「データがすごく小さい（数字2つだけ、など）」といった、あえてコピーされても問題ない場合に使います。

まとめ

- map[string]user.User でも動くけど、**「書き換えが面倒」**になる。
- map[string]*user.User なら、「楽に書き換えられるし効率もいい」。
- 取得するときは val, ok := m[key] で、存在チェックを忘れずに！
