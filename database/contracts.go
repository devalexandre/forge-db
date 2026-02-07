package database

import (
	"context"

	"github.com/vingarcia/ksql"
)

type IDatabase interface {
	Query(ctx context.Context, records interface{}, query string, params ...interface{}) error
	QueryOne(ctx context.Context, record interface{}, query string, params ...interface{}) error
	Insert(ctx context.Context, table ksql.Table, record interface{}) error
	Patch(ctx context.Context, table ksql.Table, record interface{}) error
	Delete(ctx context.Context, table ksql.Table, idOrRecord interface{}) error
	Exec(ctx context.Context, query string, params ...interface{}) (ksql.Result, error)
	Transaction(ctx context.Context, fn func(db ksql.Provider) error) error
	Close() error
}
