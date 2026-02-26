package user

import "errors"

var (
	// ErrUserNotFound は「ユーザーが存在しない」ことを表すドメインエラーです。
	// handler で errors.Is を使って 404 へ変換するため、sentinel error として定義しています。
	// PHP/Node.js でいう NotFoundException を判定用に共有するイメージです。
	ErrUserNotFound = errors.New("user not found")
)
