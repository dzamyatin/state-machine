package db

import "context"

type NotPersistDatabase struct{}

func (n NotPersistDatabase) LastInsertId() (int64, error) {
	return 0, nil
}

func (n NotPersistDatabase) RowsAffected() (int64, error) {
	return 0, nil
}

func (n NotPersistDatabase) Scan(_ ...interface{}) error {
	return nil
}

func (n NotPersistDatabase) Close() error {
	return nil
}

func (n NotPersistDatabase) Next() bool {
	return false
}

func (n NotPersistDatabase) StructScan(_ interface{}) error {
	return nil
}

func (n NotPersistDatabase) Rollback() error {
	return nil
}

func (n NotPersistDatabase) Rebind(_ string) string {
	return ""
}

func (n NotPersistDatabase) Select(_ context.Context, _ interface{}, _ string, _ ...interface{}) error {
	return nil
}

func (n NotPersistDatabase) Get(_ context.Context, _ interface{}, _ string, _ ...interface{}) error {
	return nil
}

func (n NotPersistDatabase) Query(_ context.Context, _ string, _ ...interface{}) (IRows, error) {
	return n, nil
}

func (n NotPersistDatabase) QueryRow(_ context.Context, _ string, _ ...interface{}) IRow {
	return n
}

func (n NotPersistDatabase) Exec(_ context.Context, _ string, _ ...interface{}) (Result, error) {
	return n, nil
}

func (n NotPersistDatabase) Transactional(ctx context.Context, f func(ctx context.Context, tx ITx) error) error {
	return f(ctx, n)
}
