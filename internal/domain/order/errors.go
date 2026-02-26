package order

import "errors"

var (
	// ErrOrderNotFound は参照対象の受注が存在しないことを表します。
	ErrOrderNotFound = errors.New("order not found")
)
