package httpapp

import (
	"net/http"

	"golang-learning/internal/config"
	"golang-learning/internal/middleware"
)

// NewRootHandler は HTTP アプリの最上位 handler を返します。
// 役割は「container 構築」「routes 登録」「middleware 適用」の3つだけです。
func NewRootHandler(settings config.Settings) (http.Handler, error) {
	container, err := BuildContainer(settings)
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()
	RegisterRoutes(mux, settings, container)

	return middleware.Recoverer(mux), nil
}
