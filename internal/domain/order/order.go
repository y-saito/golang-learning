package order

import (
	"errors"
	"time"
)

// Order は受注ドメインの最小エンティティです。
// PHP/Node.js でいう Order モデルと同じ責務ですが、
// Go では永続化の都合より業務ルールを先に置くのがポイントです。
type Order struct {
	ID        string
	UserID    string
	AmountJPY int64
	CreatedAt time.Time
}

// New は Order の生成時ルールをまとめます。
func New(id, userID string, amountJPY int64, createdAt time.Time) (*Order, error) {
	if id == "" {
		return nil, errors.New("id is required")
	}
	if userID == "" {
		return nil, errors.New("user id is required")
	}
	if amountJPY <= 0 {
		return nil, errors.New("amount must be positive")
	}
	if createdAt.IsZero() {
		return nil, errors.New("createdAt is required")
	}

	return &Order{
		ID:        id,
		UserID:    userID,
		AmountJPY: amountJPY,
		CreatedAt: createdAt,
	}, nil
}
