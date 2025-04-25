package common

import "context"

type Cursor[T any] interface {
	Next(ctx context.Context) bool
	Data() (*T, error)
	Close()
}
