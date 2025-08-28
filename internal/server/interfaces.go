package server

import "context"

type SQLiteDB interface {
	Close() error
}

type ovenService interface {
	Initialize(ctx context.Context) error
}
