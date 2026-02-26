package handler

import (
	"encoding/json"
	"net/http"
)

// writeJSON は JSON レスポンスの共通処理です。
// 毎ハンドラで同じ 3 行（ヘッダ設定、ステータス設定、エンコード）を
// 重複させないために切り出しています。
//
// PHP でいうと response()->json(...) の薄い自作版、
// Node.js でいうと res.status(...).json(...) の共通関数版です。
func writeJSON(w http.ResponseWriter, status int, payload any) {
	// レスポンスが JSON であることを明示します。
	// クライアント（ブラウザ/フロント）が正しく解釈できるようにするため必須です。
	w.Header().Set("Content-Type", "application/json")
	// HTTP ステータスコードを先に書き込みます。
	// 例: 200, 400, 404, 500
	w.WriteHeader(status)
	// payload を JSON 化して本文に書き込みます。
	// Encode は error を返しますが、ここではサンプル最小化のため握りつぶしています。
	// 本番ではログ出力する実装にしてもよいです。
	_ = json.NewEncoder(w).Encode(payload)
}

// writeError はエラーレスポンス専用のヘルパーです。
// 形式を {"error":"..."} に統一することで、フロント側の実装を単純化できます。
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
