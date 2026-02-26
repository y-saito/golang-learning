package memory

import (
	"context"

	"golang-learning/internal/domain/user"
)

// UserRepository は "本番実装の例" としての in-memory repository です。
// 実務ではここを postgres 実装に置き換えます。
//
// ここで大事なのは storage の種類ではなく、
// user.Repository の契約を満たしていることです。
type UserRepository struct {
	// users は「ID -> User」の対応表です。
	// map は PHP の連想配列、Node.js の Map に近い役割です。
	users map[string]*user.User
}

// NewUserRepository は初期データを受け取り、リポジトリを作成します。
func NewUserRepository(seed map[string]*user.User) *UserRepository {
	if seed == nil {
		// nil map のままだと書き込み時に panic するため、空 map を用意します。
		seed = map[string]*user.User{}
	}
	return &UserRepository{users: seed}
}

// Seed は学習/開発用に初期ユーザーを登録する補助メソッドです。
// 本番の postgres 実装では不要ですが、memory 実装では動作確認を簡単にできます。
func (r *UserRepository) Seed(u *user.User) {
	if u == nil {
		return
	}
	r.users[u.ID] = u
}

// FindByID は user.Repository の契約を満たすメソッドです。
// Go では "implements" 宣言を書かなくても、このメソッドがあれば自動的に適合します。
func (r *UserRepository) FindByID(_ context.Context, id string) (*user.User, error) {
	// 1) map からユーザーを検索
	u, ok := r.users[id]
	if !ok {
		// 2) 見つからなければドメインエラーを返却
		//    handler で 404 に変換される想定です。
		return nil, user.ErrUserNotFound
	}
	// 3) 見つかったら User を返却
	return u, nil
}

// Save は User を保存します。
// memory 実装では map へ格納し、postgres 実装では INSERT/UPDATE を行う想定です。
func (r *UserRepository) Save(_ context.Context, u *user.User) error {
	if u == nil {
		return nil
	}
	r.users[u.ID] = u
	return nil
}
