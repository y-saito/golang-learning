package httpapp

import (
	"encoding/json"
	"net/http"

	"golang-learning/internal/config"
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
	mux.HandleFunc("POST "+settings.APIPrefix+"/users", c.UserHandler.CreateUser)
	mux.HandleFunc("GET "+settings.APIPrefix+"/users/{id}", c.UserHandler.GetUser)
}

func registerCatalogRoutes(mux *http.ServeMux, settings config.Settings, c CatalogContainer) {
	mux.HandleFunc("POST "+settings.APIPrefix+"/products", c.ProductHandler.CreateProduct)
	mux.HandleFunc("GET "+settings.APIPrefix+"/products/{id}", c.ProductHandler.GetProduct)
}

func registerSalesRoutes(mux *http.ServeMux, settings config.Settings, c SalesContainer) {
	mux.HandleFunc("POST "+settings.APIPrefix+"/orders", c.OrderHandler.CreateOrder)
	mux.HandleFunc("GET "+settings.APIPrefix+"/orders/{id}", c.OrderHandler.GetOrder)
}
