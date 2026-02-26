package user

import "context"

// Repository は「User をどこかから取得する」という契約（メニュー表）です。
//
// 難しい言い方: interface
// やさしい言い方: 「この機能があれば service は動く」という約束
//
// 重要ポイント:
// - これは "使う側"（service/domain 側）の都合で定義しています。
// - 具体的に PostgreSQL か、Redis か、外部API かはここでは決めません。
// - Go はメソッドが一致すれば自動で使えるため、implements 宣言は不要です。
type Repository interface {
	FindByID(ctx context.Context, id string) (*User, error)
	Save(ctx context.Context, u *User) error
}
