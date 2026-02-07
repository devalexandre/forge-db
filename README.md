# forge-db

A lightweight database abstraction layer for Go, built on top of [ksql](https://github.com/VinGarcia/ksql). Provides a generic repository pattern with support for PostgreSQL and MySQL.

## Installation

```bash
go get github.com/devalexandre/forge-db
```

## Quick Start

### 1. Connect to the database

**PostgreSQL:**

```go
import "github.com/devalexandre/forge-db/database/pgx"

db, err := pgx.NewDatabase(ctx, "postgres://user:pass@localhost:5432/mydb?sslmode=disable")
if err != nil {
    log.Fatal(err)
}
defer db.Close()
```

**MySQL:**

```go
import "github.com/devalexandre/forge-db/database/mysql"

db, err := mysql.NewDatabase(ctx, "user:pass@tcp(localhost:3306)/mydb")
if err != nil {
    log.Fatal(err)
}
defer db.Close()
```

### 2. Define your model

```go
type User struct {
    ID    int    `ksql:"id"`
    Name  string `ksql:"name"`
    Email string `ksql:"email"`
}
```

> **Note:** ksql tags use only the column name. Do not use `pk` or `auto` modifiers — ksql doesn't support them.

### 3. Create a repository

```go
import "github.com/devalexandre/forge-db/core"

// Uses "id" as primary key column by default
repo := core.NewRepository("users", db)

// Or specify a custom primary key column
repo := core.NewRepository("users", db, "user_id")
```

## CRUD Operations

### Insert

```go
user := User{Name: "Alice", Email: "alice@example.com"}
err := repo.Insert(ctx, &user)
// user.ID is populated automatically after insert
```

### QueryOne

```go
var user User
err := repo.QueryOne(ctx, &user, "SELECT id, name, email FROM users WHERE id = $1", 1)
```

### Query

```go
var users []User
err := repo.Query(ctx, &users, "SELECT id, name, email FROM users ORDER BY name")
```

### Patch (update)

```go
user.Name = "Alice Updated"
err := repo.Patch(ctx, &user) // updates by primary key
```

### Delete

```go
err := repo.Delete(ctx, &user) // deletes by primary key
```

### Exec (raw SQL)

```go
result, err := repo.Exec(ctx, "UPDATE users SET active = true WHERE created_at > $1", someDate)
```

### Transactions

```go
err := repo.Transaction(ctx, func(db ksql.Provider) error {
    table := ksql.NewTable("users", "id")

    u1 := User{Name: "Bob", Email: "bob@example.com"}
    if err := db.Insert(ctx, table, &u1); err != nil {
        return err // triggers rollback
    }

    u2 := User{Name: "Carol", Email: "carol@example.com"}
    return db.Insert(ctx, table, &u2)
})
// If the function returns an error, the transaction is rolled back.
// If it returns nil, the transaction is committed.
```

## Extending Repositories (Inheritance)

Use Go's interface embedding to create domain-specific repositories that "inherit" all base methods:

```go
import (
    "context"

    "github.com/devalexandre/forge-db/core"
    "github.com/devalexandre/forge-db/database"
)

type UserRepository struct {
    core.IRepository
}

func NewUserRepository(db database.IDatabase) *UserRepository {
    return &UserRepository{
        IRepository: core.NewRepository("users", db),
    }
}

// Add custom methods
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*User, error) {
    var user User
    err := r.QueryOne(ctx, &user, "SELECT id, name, email FROM users WHERE email = $1", email)
    if err != nil {
        return nil, err
    }
    return &user, nil
}

// Override methods if needed
func (r *UserRepository) Insert(ctx context.Context, record interface{}) error {
    // custom logic before insert
    return r.IRepository.Insert(ctx, record)
}
```

Usage:

```go
db, _ := pgx.NewDatabase(ctx, connectionString)
userRepo := NewUserRepository(db)

// Inherited methods
user := User{Name: "Alice", Email: "alice@example.com"}
userRepo.Insert(ctx, &user)

// Custom methods
found, err := userRepo.FindByEmail(ctx, "alice@example.com")
```

## Migrations

forge-db includes migration support via [golang-migrate](https://github.com/golang-migrate/migrate).

### Setup

Create a `migrations/` directory with SQL files:

```
migrations/
  000001_create_users.up.sql
  000001_create_users.down.sql
```

Example migration:

```sql
-- 000001_create_users.up.sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    email TEXT NOT NULL UNIQUE
);
```

```sql
-- 000001_create_users.down.sql
DROP TABLE IF EXISTS users;
```

### Running migrations

```go
import "github.com/devalexandre/forge-db/core"

// PostgreSQL
core.RunMigrations("postgres://user:pass@localhost:5432/mydb?sslmode=disable")

// MySQL
core.RunMigrations("mysql://user:pass@tcp(localhost:3306)/mydb")
```

Each database adapter also exposes `RunMigrations`:

```go
import "github.com/devalexandre/forge-db/database/pgx"

pgx.RunMigrations("postgres://user:pass@localhost:5432/mydb?sslmode=disable")
```

## Supported Databases

| Database   | Adapter package           | Connection string format                          |
|------------|---------------------------|---------------------------------------------------|
| PostgreSQL | `database/pgx`            | `postgres://user:pass@host:5432/db?sslmode=disable` |
| MySQL      | `database/mysql`          | `user:pass@tcp(host:3306)/db`                     |

## Architecture

```
forge-db/
  core/
    contract.go      # IRepository interface
    repository.go    # Generic repository implementation
    migration.go     # Migration runner
  database/
    contracts.go     # IDatabase interface
    pgx/
      connection.go  # PostgreSQL adapter (ksql/kpgx5)
    mysql/
      connection.go  # MySQL adapter (ksql/kmysql)
```
