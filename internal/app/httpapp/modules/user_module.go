package modules

import (
	"golang-learning/internal/domain/user"
	"golang-learning/internal/handler"
	"golang-learning/internal/service"
)

// UserModule は User ドメインの配線結果をまとめる単位です。
// ドメインが増えても module 単位で追加できるため、container の肥大化を抑えられます。
type UserModule struct {
	Handler *handler.UserHandler
}

// NewUserModule は User 周りの依存を組み立てます。
// repository の実装は引数で受け取り、memory/postgres の差し替えを可能にします。
func NewUserModule(repo user.Repository) (*UserModule, error) {
	// 学習用の seed をここで投入し、最小の API 動作を保証します。
	seedUser, err := user.New("u-1", "Taro")
	if err != nil {
		return nil, err
	}

	// repository 実装が memory の場合だけ seed を登録します。
	// Postgres 実装にしたときはこの分岐は無効化され、DB データを読みます。
	type seeder interface {
		Seed(u *user.User)
	}
	if s, ok := repo.(seeder); ok {
		s.Seed(seedUser)
	}

	userService := service.NewUserService(repo)
	userHandler := handler.NewUserHandler(userService)

	return &UserModule{
		Handler: userHandler,
	}, nil
}
