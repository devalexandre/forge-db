package pgx

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/devalexandre/forge-db/database"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/vingarcia/ksql"
	kpgx "github.com/vingarcia/ksql/adapters/kpgx5"
)

type Database struct {
	db ksql.Provider
}

func NewDatabase(ctx context.Context, connectionString string) (database.IDatabase, error) {
	db, err := kpgx.New(ctx, connectionString, ksql.Config{})
	if err != nil {
		return nil, fmt.Errorf("connecting to database: %w", err)
	}
	return &Database{db: db}, nil
}

func (d *Database) Query(ctx context.Context, records interface{}, query string, params ...interface{}) error {
	return d.db.Query(ctx, records, query, params...)
}

func (d *Database) QueryOne(ctx context.Context, record interface{}, query string, params ...interface{}) error {
	return d.db.QueryOne(ctx, record, query, params...)
}

func (d *Database) Insert(ctx context.Context, table ksql.Table, record interface{}) error {
	return d.db.Insert(ctx, table, record)
}

func (d *Database) Patch(ctx context.Context, table ksql.Table, record interface{}) error {
	return d.db.Patch(ctx, table, record)
}

func (d *Database) Delete(ctx context.Context, table ksql.Table, idOrRecord interface{}) error {
	return d.db.Delete(ctx, table, idOrRecord)
}

func (d *Database) Exec(ctx context.Context, query string, params ...interface{}) (ksql.Result, error) {
	return d.db.Exec(ctx, query, params...)
}

func (d *Database) Transaction(ctx context.Context, fn func(db ksql.Provider) error) error {
	return d.db.Transaction(ctx, fn)
}

func (d *Database) Close() error {
	// kpgx5 doesn't expose Close directly; the pool is managed internally
	return nil
}

func RunMigrations(databaseURL string) {
	m, err := migrate.New("file://migrations", databaseURL)
	if err != nil {
		slog.Error("migration setup failed", "error", err)
		return
	}
	defer m.Close()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		slog.Error("migration failed", "error", err)
	} else {
		slog.Info("migrations applied successfully")
	}
}
