# Codex 作業ルール

## 作業ファイルの保存場所
- プロジェクト配下に必要なファイルを配置すること。例: ソースコードは `cmd/` と `internal/`、ドキュメントは `planning/` と `docs/`。
- CI/ツール設定などのメタ情報はプロジェクト直下または専用ディレクトリ（例: `.codex/`）に置く。

## ファイル名の命名ルール
- 作業報告書は日時を含める必要があるため `report_YYYYMMDD_HHMMSS_<作業内容の簡単な説明文>.md` の形式で `planning/` 配下に保存する。
- Docker/Compose/依存ファイルは既定名を使用する（`Dockerfile`, `compose.yaml`, `go.mod`）。
- Go アプリケーションのエントリポイントは `cmd/api/main.go`、内部実装は `internal/` 配下に配置する。

## コミットメッセージのルール
- Conventional Commits に従い、必ず型を付与する（例: `feat: ...`, `fix: ...`, `chore: ...`）。
- scope が必要な場合は `type(scope): message` 形式を用いる（例: `feat(api): add health endpoint`）。
- メッセージは簡潔に変更内容を表現する。

## 権限・コマンド利用のルール
- `sudo` はユーザーから明示的な許可がある場合のみ使用する。

## PHP, Node.js との比較
- 本プロジェクトは、PHP・Node.js を使っているエンジニアが Go の使い方を学ぶものになるため、各行程で、必ず PHP・Node.js でのやり方と比較して、Go でのやり方を説明すること。
