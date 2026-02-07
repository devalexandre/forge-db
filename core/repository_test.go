package core_test

import (
	"context"
	"testing"

	"github.com/devalexandre/forge-db/core"
	"github.com/devalexandre/forge-db/database"
	"github.com/devalexandre/forge-db/database/pgx"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/vingarcia/ksql"
)

type TestRecord struct {
	ID   int    `ksql:"id"`
	Name string `ksql:"name"`
}

// setupTestRepo starts a PostgreSQL container, connects, creates the test table,
// and returns the repository. It registers cleanup via t.Cleanup.
func setupTestRepo(t *testing.T) core.IRepository {
	t.Helper()
	ctx := context.Background()

	postgresContainer, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("test"),
		postgres.WithUsername("user"),
		postgres.WithPassword("password"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		t.Fatalf("failed to start PostgreSQL container: %v", err)
	}
	t.Cleanup(func() { postgresContainer.Terminate(ctx) })

	connectionString, err := postgresContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("failed to get connection string: %v", err)
	}

	db, err := pgx.NewDatabase(ctx, connectionString)
	if err != nil {
		t.Fatalf("failed to connect to database: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	repo := core.NewRepository("test_table", db)

	_, err = repo.Exec(ctx, `
		CREATE TABLE test_table (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL
		)
	`)
	if err != nil {
		t.Fatalf("failed to create table: %v", err)
	}

	return repo
}

func TestRepositoryInsert(t *testing.T) {
	repo := setupTestRepo(t)
	ctx := context.Background()

	record := TestRecord{Name: "Test Name"}
	err := repo.Insert(ctx, &record)
	if err != nil {
		t.Fatalf("failed to insert record: %v", err)
	}

	if record.ID == 0 {
		t.Fatalf("expected ID to be set after insert")
	}
}

func TestRepositoryQueryOne(t *testing.T) {
	repo := setupTestRepo(t)
	ctx := context.Background()

	// Insert a record first
	record := TestRecord{Name: "QueryOne Test"}
	err := repo.Insert(ctx, &record)
	if err != nil {
		t.Fatalf("failed to insert record: %v", err)
	}

	// QueryOne by ID
	var found TestRecord
	err = repo.QueryOne(ctx, &found, "SELECT id, name FROM test_table WHERE id = $1", record.ID)
	if err != nil {
		t.Fatalf("failed to query one: %v", err)
	}

	if found.ID != record.ID {
		t.Fatalf("expected ID %d, got %d", record.ID, found.ID)
	}
	if found.Name != "QueryOne Test" {
		t.Fatalf("expected name %q, got %q", "QueryOne Test", found.Name)
	}
}

func TestRepositoryQuery(t *testing.T) {
	repo := setupTestRepo(t)
	ctx := context.Background()

	// Insert multiple records
	for _, name := range []string{"Alice", "Bob", "Charlie"} {
		r := TestRecord{Name: name}
		if err := repo.Insert(ctx, &r); err != nil {
			t.Fatalf("failed to insert %q: %v", name, err)
		}
	}

	// Query all
	var records []TestRecord
	err := repo.Query(ctx, &records, "SELECT id, name FROM test_table ORDER BY id")
	if err != nil {
		t.Fatalf("failed to query: %v", err)
	}

	if len(records) != 3 {
		t.Fatalf("expected 3 records, got %d", len(records))
	}
	if records[0].Name != "Alice" {
		t.Fatalf("expected first record name %q, got %q", "Alice", records[0].Name)
	}
	if records[2].Name != "Charlie" {
		t.Fatalf("expected third record name %q, got %q", "Charlie", records[2].Name)
	}
}

func TestRepositoryPatch(t *testing.T) {
	repo := setupTestRepo(t)
	ctx := context.Background()

	// Insert
	record := TestRecord{Name: "Before Patch"}
	err := repo.Insert(ctx, &record)
	if err != nil {
		t.Fatalf("failed to insert record: %v", err)
	}

	// Patch
	record.Name = "After Patch"
	err = repo.Patch(ctx, &record)
	if err != nil {
		t.Fatalf("failed to patch record: %v", err)
	}

	// Verify
	var found TestRecord
	err = repo.QueryOne(ctx, &found, "SELECT id, name FROM test_table WHERE id = $1", record.ID)
	if err != nil {
		t.Fatalf("failed to query after patch: %v", err)
	}

	if found.Name != "After Patch" {
		t.Fatalf("expected name %q, got %q", "After Patch", found.Name)
	}
}

func TestRepositoryDelete(t *testing.T) {
	repo := setupTestRepo(t)
	ctx := context.Background()

	// Insert
	record := TestRecord{Name: "To Be Deleted"}
	err := repo.Insert(ctx, &record)
	if err != nil {
		t.Fatalf("failed to insert record: %v", err)
	}

	// Delete
	err = repo.Delete(ctx, &record)
	if err != nil {
		t.Fatalf("failed to delete record: %v", err)
	}

	// Verify it's gone
	var records []TestRecord
	err = repo.Query(ctx, &records, "SELECT id, name FROM test_table WHERE id = $1", record.ID)
	if err != nil {
		t.Fatalf("failed to query after delete: %v", err)
	}

	if len(records) != 0 {
		t.Fatalf("expected 0 records after delete, got %d", len(records))
	}
}

func TestRepositoryTransaction(t *testing.T) {
	repo := setupTestRepo(t)
	ctx := context.Background()

	// Successful transaction
	err := repo.Transaction(ctx, func(db ksql.Provider) error {
		r1 := TestRecord{Name: "TX Record 1"}
		if err := db.Insert(ctx, ksql.NewTable("test_table", "id"), &r1); err != nil {
			return err
		}
		r2 := TestRecord{Name: "TX Record 2"}
		return db.Insert(ctx, ksql.NewTable("test_table", "id"), &r2)
	})
	if err != nil {
		t.Fatalf("transaction failed: %v", err)
	}

	var records []TestRecord
	err = repo.Query(ctx, &records, "SELECT id, name FROM test_table ORDER BY id")
	if err != nil {
		t.Fatalf("failed to query after transaction: %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("expected 2 records after commit, got %d", len(records))
	}
}

func TestRepositoryTransactionRollback(t *testing.T) {
	repo := setupTestRepo(t)
	ctx := context.Background()

	// Failed transaction should rollback
	err := repo.Transaction(ctx, func(db ksql.Provider) error {
		r := TestRecord{Name: "Should Not Persist"}
		if err := db.Insert(ctx, ksql.NewTable("test_table", "id"), &r); err != nil {
			return err
		}
		return context.Canceled // force rollback
	})
	if err == nil {
		t.Fatal("expected transaction to fail")
	}

	// Verify nothing was persisted
	var records []TestRecord
	err = repo.Query(ctx, &records, "SELECT id, name FROM test_table")
	if err != nil {
		t.Fatalf("failed to query after rollback: %v", err)
	}
	if len(records) != 0 {
		t.Fatalf("expected 0 records after rollback, got %d", len(records))
	}

}

// test herança via interface embedding
func TestRepositoryInheritance(t *testing.T) {

	ctx := context.Background()

	postgresContainer, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("test"),
		postgres.WithUsername("user"),
		postgres.WithPassword("password"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		t.Fatalf("failed to start PostgreSQL container: %v", err)
	}
	t.Cleanup(func() { postgresContainer.Terminate(ctx) })

	connectionString, err := postgresContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("failed to get connection string: %v", err)
	}

	db, err := pgx.NewDatabase(ctx, connectionString)
	if err != nil {
		t.Fatalf("failed to connect to database: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	// ExtendedRepository "herda" todos os métodos de IRepository
	// e pode adicionar/sobrescrever métodos
	type ExtendedRepository struct {
		core.IRepository
	}

	newExtendedRepo := func(tableName string, db database.IDatabase) *ExtendedRepository {
		return &ExtendedRepository{IRepository: core.NewRepository(tableName, db)}
	}

	repo := newExtendedRepo("test_table", db)

	_, err = repo.Exec(ctx, `
		CREATE TABLE test_table (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL
		)
	`)
	if err != nil {
		t.Fatalf("failed to create table: %v", err)
	}

	// Use extended repository to insert a record
	record := TestRecord{Name: "Extended Repo Record"}
	err = repo.Insert(ctx, &record)
	if err != nil {
		t.Fatalf("failed to insert record using extended repository: %v", err)
	}

	if record.ID == 0 {
		t.Fatalf("expected ID to be set after insert using extended repository")
	}

	// Verify via query (also inherited)
	var found TestRecord
	err = repo.QueryOne(ctx, &found, "SELECT id, name FROM test_table WHERE id = $1", record.ID)
	if err != nil {
		t.Fatalf("failed to query using extended repository: %v", err)
	}
	if found.Name != "Extended Repo Record" {
		t.Fatalf("expected name %q, got %q", "Extended Repo Record", found.Name)
	}
}
