package repository

import (
	"errors"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/legenda-hortici/subs-service/internal/config"
	"go.uber.org/zap"
)

func ApplyMigrations(cfg *config.Database, log *zap.SugaredLogger) error {
	m, err := migrate.New(
		"file://internal/migrations",
		fmt.Sprintf("postgres://%s:%s@postgres:%s/%s?sslmode=disable",
			cfg.Username,
			cfg.Password,
			cfg.Port,
			cfg.Name,
		),
	)

	err = m.Up()
	if err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			log.Info("no migrations to apply — database is up to date")
			return nil
		}
		return err
	}

	log.Info("migrations applied successfully")
	return m.Up()
}

func DropMigrations(cfg *config.Database, log *zap.SugaredLogger) error {
	m, err := migrate.New(
		"file://internal/migrations",
		fmt.Sprintf("postgres://%s:%s@postgres:%s/%s?sslmode=disable",
			cfg.Username,
			cfg.Password,
			cfg.Port,
			cfg.Name,
		),
	)

	err = m.Down()
	if err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			log.Info("no migrations to apply — database is up to date")
			return nil
		}
		return err
	}

	log.Info("migrations applied successfully")
	return m.Down()
}
