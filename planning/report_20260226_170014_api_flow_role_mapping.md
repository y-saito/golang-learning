# 作業報告書（APIフローと責務分割の整理）

## 1. 目的
現在のコード構成で、APIリクエストを受けてからレスポンスを返すまでの責務分割とデータフローを整理する。

## 2. 今回までの実装整理
1. `main` を薄くした
- `cmd/api/main.go` は起動処理のみ（設定ロード、サーバ生成、起動）

2. HTTPアプリ層を分離した
- `internal/app/httpapp/` に server, root handler, container, routes を集約

3. Container肥大化対策を入れた
- `Container` を `Account/Catalog/Sales` に分割
- `buildAccountContainer` / `buildCatalogContainer` / `buildSalesContainer` で責務分離

4. ドメインAPIを追加した
- User/Product/Order で「追加（POST）」「参照（GET）」を実装

5. 安全性を補完した
- panic 回復ミドルウェアで 500 JSON 変換
- ドメインの NotFound エラーを handler で HTTP 404 に変換

6. gRPC入口を追加した
- `cmd/grpc/main.go` を追加し、サービス間通信向けの入口を用意
- gRPC でも `internal/service/*` と `internal/repository/*` を共通利用

## 3. 分割単位と役割
1. 起動入口
- `cmd/api/main.go`
- 役割: 設定読込、`httpapp.NewServer` 呼び出し、`ListenAndServe`

2. サーバ設定
- `internal/app/httpapp/server.go`
- 役割: `http.Server` の `Addr` / `Handler` / `ReadHeaderTimeout` 設定

3. ルートハンドラ組み立て
- `internal/app/httpapp/root_handler.go`
- 役割: `BuildContainer` -> `RegisterRoutes` -> `Recoverer` 適用

4. 依存注入（領域分割）
- `internal/app/httpapp/container.go`
- 役割: `Account/Catalog/Sales` 単位で module を組み立て

5. ルーティング
- `internal/app/httpapp/routes.go`
- 役割: method/path と handler メソッドを関連付け

6. モジュール配線
- `internal/app/httpapp/modules/*.go`
- 役割: `repo -> service -> handler` をドメイン単位で配線

7. HTTP変換
- `internal/handler/*.go`
- 役割: JSON decode/encode、HTTPステータス変換、service呼び出し

8. ユースケース
- `internal/service/*.go`
- 役割: 入力チェック、エンティティ生成、repository呼び出し

9. ドメイン
- `internal/domain/*`
- 役割: エンティティルール、Repository interface、NotFoundエラー

10. 永続化実装（現状は memory）
- `internal/repository/memory/*.go`
- 役割: repository interface の具体実装

11. 横断関心
- `internal/middleware/recover.go`
- 役割: panic 捕捉、500レスポンス返却

## 4. Mermaid図（見切れ対策で2図に分割）

### 4-1. 構造図（依存関係）
```mermaid
flowchart TD
    subgraph REST専用
      A["cmd/api/main.go"] --> B["httpapp.NewServer"]
      B --> C["NewRootHandler"]
      C --> D["RegisterRoutes + Recoverer/Auth/Role"]
      D --> E["HTTP Handlers"]
    end

    subgraph gRPC専用
      G1["cmd/grpc/main.go"] --> G2["grpcapp.NewServer"]
      G2 --> G3["gRPC Services"]
    end

    subgraph 共通ユースケース層
      U1["UserService"]
      U2["ProductService"]
      U3["OrderService"]
    end

    subgraph 共通永続化層
      R1["UserRepository(memory/postgres)"]
      R2["ProductRepository(memory/postgres)"]
      R3["OrderRepository(memory/postgres)"]
    end

    E --> U1
    E --> U2
    E --> U3

    G3 --> U1
    G3 --> U2
    G3 --> U3

    U1 --> R1
    U2 --> R2
    U3 --> R3
```

凡例:
- REST専用: `cmd/api`, `internal/app/httpapp`, `internal/handler`, `internal/middleware`
- gRPC専用: `cmd/grpc`, `internal/app/grpcapp`, `internal/gen`
- 共通: `internal/service`, `internal/domain`, `internal/repository/*`

### 4-2. リクエスト処理図（RESTとgRPCの差分 + 共通）
```mermaid
sequenceDiagram
    participant FE as Frontend Client(REST)
    participant RESTMW as REST Middleware
    participant RESTR as REST Route(method+path)
    participant RESTH as REST Handler
    participant SVC as Shared Service
    participant REPO as Shared Repository
    participant SVCC as Service Client(gRPC)
    participant GRPCR as gRPC Endpoint(Service/Method)
    participant GRPCS as gRPC Service Impl

    FE->>RESTMW: HTTP request
    RESTMW->>RESTR: route match + guard
    RESTR->>RESTH: handler dispatch
    RESTH->>SVC: usecase call
    SVC->>REPO: FindByID / Save
    REPO-->>SVC: domain object / error
    SVC-->>RESTH: result
    RESTH-->>FE: JSON response

    SVCC->>GRPCR: call learning.v1.*Service/*Method
    GRPCR->>GRPCS: method dispatch
    GRPCS->>SVC: same usecase call
    SVC->>REPO: FindByID / Save
    REPO-->>SVC: domain object / error
    SVC-->>GRPCS: result
    GRPCS-->>SVCC: protobuf response (grpc status)

    Note over RESTMW,RESTH: REST個別（HTTP/JSON, middleware, path routing）
    Note over GRPCR,GRPCS: gRPC個別（Service/Method routing, protobuf）
    Note over SVC,REPO: REST/gRPC共通（業務ロジック・永続化）
```

## 5. 具体的データフロー
1. 例: `POST /api/products`
- HandlerがJSONをdecode
- Serviceが`product.New`で検証
- Repositoryが`Save`
- Handlerが`201` JSON返却

2. 例: `GET /api/orders/{id}`
- Handlerが`id`取得
- Serviceが`GetOrder`
- Repositoryが`FindByID`
- `ErrOrderNotFound`なら`404`
- 正常時は`200` JSON

## 6. PHP / Node.js との比較
1. 起動とDI
- PHP: `index.php` + ServiceProvider
- Node.js: `server.ts` + `container.ts`
- Go: `main.go` + `internal/app/httpapp/container.go`

2. HTTP層
- PHP: Controller
- Node.js: Route Handler/Controller
- Go: `internal/handler/*`

3. 業務層
- PHP: Service/Application
- Node.js: Service/UseCase
- Go: `internal/service/*`

4. 永続化層
- PHP: Repository(Eloquent実装)
- Node.js: Repository(Prisma実装)
- Go: Repository interface + memory/postgres実装差し替え

## 7. container と module を分けた理由
1. 責務が異なるため
- `module`: 1ドメイン内の配線（`repo -> service -> handler`）を作る
- `container`: 複数moduleを束ね、アプリ全体構成（Account/Catalog/Sales）を管理する

2. 変更理由を分離するため
- ドメイン仕様変更は該当 `module` だけ触る
- 全体構成変更（依存差し替え、起動構成変更）は `container` 側だけ触る

3. 肥大化と影響範囲拡大を防ぐため
- 1ファイル集中を避け、レビュー単位とテスト観点を小さく保てる

4. PHP / Node.js との対応
- PHP: 各 ServiceProvider（module相当）を上位Providerで束ねる（container相当）
- Node.js: feature factory/module を `container.ts` で集約
- Go: `internal/app/httpapp/modules/*` と `container.go` を分離して同じ設計意図を実現

## 8. 次アクション
1. `memory` 実装を `postgres` 実装へ差し替える
2. `routes` をファイル分割（`account_routes.go`, `catalog_routes.go`, `sales_routes.go`）
3. 入力バリデーションを構造体タグベースに共通化（ハンドラ重複削減）

## 9. 完了判定
本作業は完了とする。完了条件は以下を満たした。

1. `main` の肥大化解消
- `main` は起動処理に限定され、DI/ルーティングは `internal/app/httpapp` に分離済み

2. API経路の実装完了
- User/Product/Order の `POST` と `GET` が handler -> service -> repository の経路で実装済み

3. 大規模化を意識した構造分割
- `container` を `Account/Catalog/Sales` に分割
- `module` をドメイン単位で分割

4. 安全性の最低限担保
- panic 回復ミドルウェアを全ルートに適用済み

## 10. 成果物（最終）
主要成果物:
- `cmd/api/main.go`
- `internal/app/httpapp/server.go`
- `internal/app/httpapp/root_handler.go`
- `internal/app/httpapp/container.go`
- `internal/app/httpapp/routes.go`
- `internal/app/httpapp/modules/user_module.go`
- `internal/app/httpapp/modules/product_module.go`
- `internal/app/httpapp/modules/order_module.go`
- `internal/handler/user_handler.go`
- `internal/handler/product_handler.go`
- `internal/handler/order_handler.go`
- `internal/service/user_service.go`
- `internal/service/product_service.go`
- `internal/service/order_service.go`
- `internal/repository/memory/user_repository.go`
- `internal/repository/memory/product_repository.go`
- `internal/repository/memory/order_repository.go`
- `internal/middleware/recover.go`

## 11. 検証結果
実行コマンド:

```bash
docker compose run --rm app /usr/local/go/bin/go test ./...
```

結果:
- 成功（コンパイル・テスト通過）

## 12. 作業終了メモ
今回のスコープは「学習用の in-memory 構成で、API受信からレスポンス返却までの分割責務を成立させること」。  
本番移行時の主作業は `memory` 実装を `postgres` 実装へ差し替えること（`container` 側の配線変更が中心）となる。
