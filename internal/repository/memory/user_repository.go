package memory

import (
	"context"
	"errors"

	"golang-learning/internal/domain/user"
)

// UserRepository は "本番実装の例" としての in-memory repository です。
// 実務ではここを postgres 実装に置き換えます。
//
// ここで大事なのは storage の種類ではなく、
// user.Repository の契約を満たしていることです。
type UserRepository struct {
	users map[string]*user.User
}

// NewUserRepository は初期データを受け取り、リポジトリを作成します。
func NewUserRepository(seed map[string]*user.User) *UserRepository {
	if seed == nil {
		seed = map[string]*user.User{}
	}
	return &UserRepository{users: seed}
}

// FindByID は user.Repository の契約を満たすメソッドです。
// Go では "implements" 宣言を書かなくても、このメソッドがあれば自動的に適合します。
func (r *UserRepository) FindByID(_ context.Context, id string) (*user.User, error) {
	u, ok := r.users[id]
	if !ok {
		return nil, errors.New("user not found")
	}
	return u, nil
}
