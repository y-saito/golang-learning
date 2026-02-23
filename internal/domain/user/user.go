package user

import "errors"

// User はドメイン（業務ルール）の中心になるエンティティです。
// PHP なら Entity/Model、Node.js(TypeScript) なら domain model に近い位置づけです。
type User struct {
	ID   string
	Name string
}

// New は User を作るためのコンストラクタです。
// ここで最低限の業務ルール（空文字を許可しない）を保証します。
func New(id, name string) (*User, error) {
	if id == "" {
		return nil, errors.New("id is required")
	}
	if name == "" {
		return nil, errors.New("name is required")
	}
	return &User{
		ID:   id,
		Name: name,
	}, nil
}
