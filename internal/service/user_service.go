package service

import (
	"context"
	"errors"

	"golang-learning/internal/domain/user"
)

// UserService はユースケース層です。
// HTTP（handler）や DB（repository 実装）の詳細は知らず、
// 「ユーザーを取得する業務処理」に集中します。
type UserService struct {
	repo user.Repository
}

// NewUserService は依存注入（DI）をする場所です。
// PHP の Service Container、Node.js の constructor injection と同じ発想です。
func NewUserService(repo user.Repository) *UserService {
	return &UserService{repo: repo}
}

// GetUser はユースケースの例です。
// - 入力チェック（空IDはエラー）
// - repository に取得を依頼
// という最小ロジックを示しています。
func (s *UserService) GetUser(ctx context.Context, id string) (*user.User, error) {
	if id == "" {
		return nil, errors.New("id is required")
	}
	return s.repo.FindByID(ctx, id)
}

// CreateUser は User 作成ユースケースです。
// handler から受けた入力をドメインルールに通し、repository へ保存します。
func (s *UserService) CreateUser(ctx context.Context, id, name string) (*user.User, error) {
	u, err := user.New(id, name)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Save(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}
