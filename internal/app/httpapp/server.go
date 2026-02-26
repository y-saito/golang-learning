package httpapp

import (
	"net/http"
	"time"

	"golang-learning/internal/config"
)

// NewServer は HTTP サーバを作成します。
// 実際の依存注入やルート配線は NewRootHandler に委譲し、
// server 設定（timeout/addr）だけをここで扱います。
func NewServer(settings config.Settings) (*http.Server, error) {
	root, err := NewRootHandler(settings)
	if err != nil {
		return nil, err
	}

	return &http.Server{
		Addr:              ":" + settings.Port,
		Handler:           root,
		ReadHeaderTimeout: 5 * time.Second,
	}, nil
}
