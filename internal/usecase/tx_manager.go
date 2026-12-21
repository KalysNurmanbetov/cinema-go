package usecase

import "context"

type TxManager interface {
	Do(ctx context.Context, fn func(txCtx context.Context) error) error
}
