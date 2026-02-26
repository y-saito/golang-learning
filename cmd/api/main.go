package main

import (
	"log"

	"golang-learning/internal/app/httpapp"
	"golang-learning/internal/config"
)

func main() {
	// main は最小の起動処理だけを担当します。
	// 詳細な DI 配線やルート登録は internal/app/httpapp に委譲します。
	settings := config.Load()
	server, err := httpapp.NewServer(settings)
	if err != nil {
		log.Fatalf("server init failed: %v", err)
	}

	log.Printf("%s v%s listening on %s", settings.AppName, settings.AppVersion, server.Addr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
