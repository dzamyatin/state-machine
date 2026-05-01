package db

import "context"

type NotPersistDatabase[ROW IRow, ROWS IRows, RESULT Result, TX ITx[ROW, ROWS, RESULT]] struct{}

func (n NotPersistDatabase[ROW, ROWS, RESULT, TX]) Query(ctx context.Context, query string, args ...interface{}) (ROWS, error) {
	var rows ROWS
	return rows, nil
}

func (n NotPersistDatabase[ROW, ROWS, RESULT, TX]) QueryRow(ctx context.Context, query string, args ...interface{}) ROW {
	var row ROW
	return row
}

func (n NotPersistDatabase[ROW, ROWS, RESULT, TX]) Exec(ctx context.Context, query string, args ...interface{}) (RESULT, error) {
	var result RESULT
	return result, nil
}

func (n NotPersistDatabase[ROW, ROWS, RESULT, TX]) LastInsertId() (int64, error) {
	return 0, nil
}

func (n NotPersistDatabase[ROW, ROWS, RESULT, TX]) RowsAffected() (int64, error) {
	return 0, nil
}

func (n NotPersistDatabase[ROW, ROWS, RESULT, TX]) Scan(_ ...interface{}) error {
	return nil
}

func (n NotPersistDatabase[ROW, ROWS, RESULT, TX]) Close() error {
	return nil
}

func (n NotPersistDatabase[ROW, ROWS, RESULT, TX]) Next() bool {
	return false
}

func (n NotPersistDatabase[ROW, ROWS, RESULT, TX]) StructScan(_ interface{}) error {
	return nil
}

func (n NotPersistDatabase[ROW, ROWS, RESULT, TX]) Rollback() error {
	return nil
}

func (n NotPersistDatabase[ROW, ROWS, RESULT, TX]) Rebind(_ string) string {
	return ""
}

func (n NotPersistDatabase[ROW, ROWS, RESULT, TX]) Select(_ context.Context, _ interface{}, _ string, _ ...interface{}) error {
	return nil
}

func (n NotPersistDatabase[ROW, ROWS, RESULT, TX]) Get(_ context.Context, _ interface{}, _ string, _ ...interface{}) error {
	return nil
}

func (n NotPersistDatabase[ROW, ROWS, RESULT, TX]) Transactional(ctx context.Context, f func(ctx context.Context, tx TX) error) error {
	var tx TX
	return f(ctx, tx)
}
