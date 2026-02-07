package core

import (
	"log/slog"

	"github.com/golang-migrate/migrate/v4"
)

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
