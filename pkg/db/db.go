package db

import (
	"context"
)

type idb interface {
	Rebind(query string) string
	Select(ctx context.Context, dest interface{}, query string, args ...interface{}) error
	Get(ctx context.Context, dest interface{}, query string, args ...interface{}) error
	Query(ctx context.Context, query string, args ...interface{}) (IRows, error)
	QueryRow(ctx context.Context, query string, args ...interface{}) IRow
	Exec(ctx context.Context, query string, args ...interface{}) (Result, error)
}

type IDatabase interface {
	idb
	Transactional(ctx context.Context, f func(ctx context.Context, tx ITx) error) error
}

type ITx interface {
	idb
	Rollback() error
}

type IRow interface {
	Scan(dest ...interface{}) error
}

type IRows interface {
	Close() error
	Next() bool
	StructScan(dest interface{}) error
}

type Result interface {
	LastInsertId() (int64, error)
	RowsAffected() (int64, error)
}
