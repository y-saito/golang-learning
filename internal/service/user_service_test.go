package service

import (
	"context"
	"errors"
	"testing"

	"golang-learning/internal/domain/user"
)

// fakeUserRepository はテスト専用の偽物です。
// これが「interface を使うとテストしやすい」の具体例です。
//
// ポイント:
// - 本物の DB 接続は不要
// - 戻り値をテストごとに自由に作れる
// - 速くて壊れにくいテストになる
type fakeUserRepository struct {
	findByIDFn func(ctx context.Context, id string) (*user.User, error)
	saveFn     func(ctx context.Context, u *user.User) error
}

// FindByID は user.Repository の契約を満たします。
// fake でも本物でも、service 側から見れば "同じメニュー表" です。
func (f *fakeUserRepository) FindByID(ctx context.Context, id string) (*user.User, error) {
	return f.findByIDFn(ctx, id)
}

func (f *fakeUserRepository) Save(ctx context.Context, u *user.User) error {
	if f.saveFn == nil {
		return nil
	}
	return f.saveFn(ctx, u)
}

func TestUserService_GetUser_Success(t *testing.T) {
	// テストで返したい値をここで固定できます。
	want := &user.User{ID: "u-1", Name: "Taro"}

	repo := &fakeUserRepository{
		findByIDFn: func(_ context.Context, id string) (*user.User, error) {
			if id != "u-1" {
				t.Fatalf("unexpected id: %s", id)
			}
			return want, nil
		},
	}

	svc := NewUserService(repo)
	got, err := svc.GetUser(context.Background(), "u-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.ID != want.ID || got.Name != want.Name {
		t.Fatalf("unexpected user: got=%+v want=%+v", got, want)
	}
}

func TestUserService_GetUser_RepositoryError(t *testing.T) {
	repo := &fakeUserRepository{
		findByIDFn: func(_ context.Context, _ string) (*user.User, error) {
			return nil, errors.New("db timeout")
		},
	}

	svc := NewUserService(repo)
	_, err := svc.GetUser(context.Background(), "u-1")
	if err == nil {
		t.Fatal("expected error but got nil")
	}
}

func TestUserService_GetUser_ValidationError(t *testing.T) {
	// 入力バリデーションを確認したいだけなので、
	// repository の中身は呼ばれない前提で最小実装にします。
	repo := &fakeUserRepository{
		findByIDFn: func(_ context.Context, _ string) (*user.User, error) {
			return nil, nil
		},
	}

	svc := NewUserService(repo)
	_, err := svc.GetUser(context.Background(), "")
	if err == nil {
		t.Fatal("expected validation error but got nil")
	}
}

func TestUserService_CreateUser_Success(t *testing.T) {
	repo := &fakeUserRepository{
		saveFn: func(_ context.Context, u *user.User) error {
			if u.ID != "u-2" || u.Name != "Hanako" {
				t.Fatalf("unexpected payload: %+v", u)
			}
			return nil
		},
	}

	svc := NewUserService(repo)
	got, err := svc.CreateUser(context.Background(), "u-2", "Hanako")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.ID != "u-2" || got.Name != "Hanako" {
		t.Fatalf("unexpected user: %+v", got)
	}
}
