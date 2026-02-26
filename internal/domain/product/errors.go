package product

import "errors"

var (
	// ErrProductNotFound は参照対象の商品が存在しないことを表します。
	ErrProductNotFound = errors.New("product not found")
)
