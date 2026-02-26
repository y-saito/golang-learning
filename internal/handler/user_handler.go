package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"golang-learning/internal/domain/user"
	"golang-learning/internal/service"
)

// UserHandler は HTTP と service の橋渡しを担います。
// PHP の Controller、Node.js の Route Handler と同じ責務です。
type UserHandler struct {
	// userService は業務ロジックの入口です。
	// handler は HTTP に専念し、実際の処理は service に委譲します。
	userService *service.UserService
}

// NewUserHandler は依存注入の受け口です。
// main で組み立てた service を handler に渡します。
func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// GetUser handles GET /users/{id}
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	// Go 1.22+ の PathValue で、ルート変数 {id} を取得します。
	// ルート定義: "GET /.../users/{id}"
	id := r.PathValue("id")
	// まず入力値の基本チェックを行います。
	// Laravel の FormRequest、Express のバリデーションミドルウェアに近い位置づけです。
	if id == "" {
		writeError(w, http.StatusBadRequest, "id is required")
		return
	}

	// service に処理を委譲します。
	// r.Context() を渡すことで、クライアント切断やタイムアウトが下流に伝播します。
	u, err := h.userService.GetUser(r.Context(), id)
	if err != nil {
		// ドメインエラーを HTTP ステータスへ変換します。
		// ここが handler の重要責務です。
		switch {
		case errors.Is(err, user.ErrUserNotFound):
			// 見つからない = 404
			writeError(w, http.StatusNotFound, err.Error())
		default:
			// その他の想定外エラー = 500
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	// 正常時レスポンスを返します。
	// サンプルでは必要フィールドのみ返却しています。
	writeJSON(w, http.StatusOK, map[string]any{
		"id":   u.ID,
		"name": u.Name,
	})
}

type createUserRequest struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// CreateUser handles POST /users
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	u, err := h.userService.CreateUser(r.Context(), req.ID, req.Name)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"id":   u.ID,
		"name": u.Name,
	})
}
