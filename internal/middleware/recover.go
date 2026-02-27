package middleware

import (
	"log/slog"
	"net/http"
)

// Recoverer は panic を 500 に変換し、プロセス停止を防ぎます。
// Node.js の error middleware、PHP の global exception handler に相当します。
func Recoverer(next http.Handler) http.Handler {
	// http.HandlerFunc は「関数を Handler として扱う」ためのアダプタです。
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// defer はこの関数を抜ける直前に必ず実行されます。
		// panic が起きた場合でも実行されるため、回復処理に最適です。
		defer func() {
			// recover() は panic 中でのみ値を返します（通常時は nil）。
			if rec := recover(); rec != nil {
				// 監視向けにログへ記録します。まず原因追跡を可能にします。
				slog.Error("panic recovered", "panic", rec)
				// クライアントへは内部詳細を見せず、固定メッセージを返します。
				// セキュリティ観点でスタックトレースを外へ出さない方針です。
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error":"internal server error"}`))
			}
		}()

		// panic が起きなければ通常どおり次の handler へ処理を流します。
		next.ServeHTTP(w, r)
	})
}
