package db

import (
	"context"
)

type idb[ROW IRow, ROWS IRows, RESULT Result] interface {
	Rebind(query string) string
	Select(ctx context.Context, dest interface{}, query string, args ...interface{}) error
	Get(ctx context.Context, dest interface{}, query string, args ...interface{}) error

	Query(ctx context.Context, query string, args ...interface{}) (ROWS, error)
	QueryRow(ctx context.Context, query string, args ...interface{}) ROW
	Exec(ctx context.Context, query string, args ...interface{}) (RESULT, error)
}

type IDatabase[ROW IRow, ROWS IRows, RESULT Result, TX ITx[ROW, ROWS, RESULT]] interface {
	idb[ROW, ROWS, RESULT]
	Transactional(ctx context.Context, f func(ctx context.Context, tx TX) error) error
}

type ITx[ROW IRow, ROWS IRows, RESULT Result] interface {
	idb[ROW, ROWS, RESULT]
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
