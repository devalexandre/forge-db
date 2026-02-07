package core

import (
	"context"

	"github.com/devalexandre/forge-db/database"
	"github.com/vingarcia/ksql"
)

type Repository struct {
	table ksql.Table
	db    database.IDatabase
}

func NewRepository(tableName string, db database.IDatabase, idColumn ...string) IRepository {
	id := "id"
	if len(idColumn) > 0 && idColumn[0] != "" {
		id = idColumn[0]
	}
	return &Repository{table: ksql.NewTable(tableName, id), db: db}
}

func (r *Repository) Query(ctx context.Context, records interface{}, query string, params ...interface{}) error {
	return r.db.Query(ctx, records, query, params...)
}

func (r *Repository) QueryOne(ctx context.Context, record interface{}, query string, params ...interface{}) error {
	return r.db.QueryOne(ctx, record, query, params...)
}

func (r *Repository) Insert(ctx context.Context, record interface{}) error {
	return r.db.Insert(ctx, r.table, record)
}

func (r *Repository) Patch(ctx context.Context, record interface{}) error {
	return r.db.Patch(ctx, r.table, record)
}

func (r *Repository) Delete(ctx context.Context, idOrRecord interface{}) error {
	return r.db.Delete(ctx, r.table, idOrRecord)
}

func (r *Repository) Exec(ctx context.Context, query string, params ...interface{}) (ksql.Result, error) {
	return r.db.Exec(ctx, query, params...)
}

func (r *Repository) Transaction(ctx context.Context, fn func(db ksql.Provider) error) error {
	return r.db.Transaction(ctx, fn)
}

func (r *Repository) Close() error {
	return r.db.Close()
}
