package httpapp

import (
	"golang-learning/internal/config"
	"golang-learning/internal/handler"
	"golang-learning/internal/repository/memory"

	"golang-learning/internal/app/httpapp/modules"
)

// Container はアプリ全体の依存をまとめる最上位構造です。
// 直接 handler を並べるのではなく、業務領域（bounded context）ごとに分割して保持します。
type Container struct {
	Account AccountContainer
	Catalog CatalogContainer
	Sales   SalesContainer
}

// AccountContainer はユーザー/認証などアカウント領域の依存を持ちます。
type AccountContainer struct {
	UserHandler *handler.UserHandler
}

// CatalogContainer は商品カタログ領域の依存を持ちます。
type CatalogContainer struct {
	ProductHandler *handler.ProductHandler
}

// SalesContainer は受注/請求など販売領域の依存を持ちます。
type SalesContainer struct {
	OrderHandler *handler.OrderHandler
}

// BuildContainer は最上位の依存構築関数です。
// 実装詳細は領域ごとの build 関数へ委譲し、肥大化を防ぎます。
func BuildContainer(settings config.Settings) (*Container, error) {
	account, err := buildAccountContainer(settings)
	if err != nil {
		return nil, err
	}
	catalog, err := buildCatalogContainer(settings)
	if err != nil {
		return nil, err
	}
	sales, err := buildSalesContainer(settings)
	if err != nil {
		return nil, err
	}

	return &Container{
		Account: *account,
		Catalog: *catalog,
		Sales:   *sales,
	}, nil
}

func buildAccountContainer(_ config.Settings) (*AccountContainer, error) {
	// ここでは memory 実装を採用。
	// 本番移行時は postgres 実装に差し替えます。
	userRepo := memory.NewUserRepository(nil)
	userModule, err := modules.NewUserModule(userRepo)
	if err != nil {
		return nil, err
	}
	return &AccountContainer{
		UserHandler: userModule.Handler,
	}, nil
}

func buildCatalogContainer(_ config.Settings) (*CatalogContainer, error) {
	productRepo := memory.NewProductRepository(nil)
	productModule := modules.NewProductModule(productRepo)
	return &CatalogContainer{
		ProductHandler: productModule.Handler,
	}, nil
}

func buildSalesContainer(_ config.Settings) (*SalesContainer, error) {
	orderRepo := memory.NewOrderRepository(nil)
	orderModule := modules.NewOrderModule(orderRepo)
	return &SalesContainer{
		OrderHandler: orderModule.Handler,
	}, nil
}
