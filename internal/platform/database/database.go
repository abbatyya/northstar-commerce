package database

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/abbatyya/northstart-commerce/internal/platform/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func buildDSN(cfg config.DatabaseConfig) string {
	// postgres://user:password@localhost:port/database_name
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s",
		strings.TrimSpace(cfg.User),
		cfg.Password,
		strings.TrimSpace(cfg.Host),
		cfg.Port,
		strings.TrimSpace(cfg.Name))
}

func OpenPostgres(cfg config.DatabaseConfig) (*gorm.DB, error) {
	dialector := postgres.New(postgres.Config{
		DSN: buildDSN(cfg),
	})
	db, err := gorm.Open(dialector, &gorm.Config{TranslateError: true})
	if err != nil {
		return nil, errors.New("open database failed")
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, errors.New("get sql.DB failed")
	}

	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	ctx, close := context.WithTimeout(context.Background(), cfg.ConnectTimeout)
	defer close()

	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, errors.New("database connectivity check failed")
	}

	return db, nil
}
