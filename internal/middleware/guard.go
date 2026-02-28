package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type claimsContextKey struct{}

// UserClaims は学習用に最小構成の Claims を表します。
// 実運用では tenant_id / permissions などを追加していきます。
type UserClaims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

// AuthGuard は Bearer JWT を検証する認証ミドルウェアです。
// Node.js(Express) の app.use(authMiddleware)、
// PHP(Laravel) の Route::middleware('auth') に相当します。
// Session方式を選ぶ場合は、ここを「Cookie + セッションストア検証」に差し替えます。
func AuthGuard(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tokenString := extractBearerToken(r.Header.Get("Authorization"))
			if tokenString == "" || jwtSecret == "" {
				writeGuardError(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			claims, err := parseAndValidateJWT(tokenString, jwtSecret)
			if err != nil {
				writeGuardError(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			// 後続の RoleGuard / Handler が利用できるよう、claims を context に保存します。
			ctx := context.WithValue(r.Context(), claimsContextKey{}, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RoleGuard は JWT Claims の role を使って認可を行います。
// Node.js で req.user.role を見る middleware、Laravel の Gate/Policy に近い責務です。
func RoleGuard(allowedRoles ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]struct{}, len(allowedRoles))
	for _, role := range allowedRoles {
		allowed[strings.ToLower(strings.TrimSpace(role))] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := ClaimsFromContext(r.Context())
			if !ok {
				writeGuardError(w, http.StatusForbidden, "forbidden")
				return
			}

			role := strings.ToLower(strings.TrimSpace(claims.Role))
			if _, ok := allowed[role]; !ok {
				writeGuardError(w, http.StatusForbidden, "forbidden")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// Chain は複数ミドルウェアを右から左へ適用します。
// 例: Chain(h, A, B) は A(B(h)) となります。
func Chain(h http.Handler, mws ...func(http.Handler) http.Handler) http.Handler {
	wrapped := h
	for i := len(mws) - 1; i >= 0; i-- {
		wrapped = mws[i](wrapped)
	}
	return wrapped
}

// ClaimsFromContext は AuthGuard が保存した claims を取り出します。
func ClaimsFromContext(ctx context.Context) (*UserClaims, bool) {
	claims, ok := ctx.Value(claimsContextKey{}).(*UserClaims)
	return claims, ok
}

func extractBearerToken(authorization string) string {
	authorization = strings.TrimSpace(authorization)
	if !strings.HasPrefix(strings.ToLower(authorization), "bearer ") {
		return ""
	}
	return strings.TrimSpace(authorization[len("Bearer "):])
}

func parseAndValidateJWT(tokenString, jwtSecret string) (*UserClaims, error) {
	claims := &UserClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		return []byte(jwtSecret), nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, jwt.ErrTokenInvalidClaims
	}
	if strings.TrimSpace(claims.Role) == "" {
		return nil, jwt.ErrTokenInvalidClaims
	}
	return claims, nil
}

func writeGuardError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(`{"error":"` + message + `"}`))
}
