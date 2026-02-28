package httpapp

import (
	"encoding/json"
	"net/http"

	"golang-learning/internal/config"
	"golang-learning/internal/middleware"
)

// RegisterRoutes は HTTP ルーティング定義だけを担当します。
// 大規模化した際に routes ファイルをドメイン単位に分割しやすい形にしています。
func RegisterRoutes(mux *http.ServeMux, settings config.Settings, c *Container) {
	registerHealthRoute(mux, settings)
	registerAccountRoutes(mux, settings, c.Account)
	registerCatalogRoutes(mux, settings, c.Catalog)
	registerSalesRoutes(mux, settings, c.Sales)
}

func registerHealthRoute(mux *http.ServeMux, settings config.Settings) {
	mux.HandleFunc(settings.APIPrefix+"/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
}

func registerAccountRoutes(mux *http.ServeMux, settings config.Settings, c AccountContainer) {
	// POST は更新系なので admin ロールのみ許可します。
	// Node.js の router.post(..., auth, role('admin')) と同じ考え方です。
	mux.Handle(
		"POST "+settings.APIPrefix+"/users",
		middleware.Chain(
			http.HandlerFunc(c.UserHandler.CreateUser),
			middleware.AuthGuard(settings.JWTSecret),
			middleware.RoleGuard("admin"),
		),
	)
	// GET は参照系として reader/admin を許可します。
	// Laravel でいう middleware(['auth', 'role:reader,admin']) に相当します。
	mux.Handle(
		"GET "+settings.APIPrefix+"/users/{id}",
		middleware.Chain(
			http.HandlerFunc(c.UserHandler.GetUser),
			middleware.AuthGuard(settings.JWTSecret),
			middleware.RoleGuard("reader", "admin"),
		),
	)
}

func registerCatalogRoutes(mux *http.ServeMux, settings config.Settings, c CatalogContainer) {
	mux.Handle(
		"POST "+settings.APIPrefix+"/products",
		middleware.Chain(
			http.HandlerFunc(c.ProductHandler.CreateProduct),
			middleware.AuthGuard(settings.JWTSecret),
			middleware.RoleGuard("admin"),
		),
	)
	mux.Handle(
		"GET "+settings.APIPrefix+"/products/{id}",
		middleware.Chain(
			http.HandlerFunc(c.ProductHandler.GetProduct),
			middleware.AuthGuard(settings.JWTSecret),
			middleware.RoleGuard("reader", "admin"),
		),
	)
}

func registerSalesRoutes(mux *http.ServeMux, settings config.Settings, c SalesContainer) {
	mux.Handle(
		"POST "+settings.APIPrefix+"/orders",
		middleware.Chain(
			http.HandlerFunc(c.OrderHandler.CreateOrder),
			middleware.AuthGuard(settings.JWTSecret),
			middleware.RoleGuard("admin"),
		),
	)
	mux.Handle(
		"GET "+settings.APIPrefix+"/orders/{id}",
		middleware.Chain(
			http.HandlerFunc(c.OrderHandler.GetOrder),
			middleware.AuthGuard(settings.JWTSecret),
			middleware.RoleGuard("reader", "admin"),
		),
	)
}
