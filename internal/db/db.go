package db

import (
	"fmt"
	"log"
	"log/slog"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"petalstudio/internal/config"
	"petalstudio/internal/models"
)

// Connect opens a PostgreSQL connection and configures the GORM logger.
func Connect(cfg config.Config) (*gorm.DB, error) {
	level := logger.Warn
	if cfg.DBLogMode {
		level = logger.Info
	}
	gormLogger := logger.New(
		log.New(os.Stdout, "", log.LstdFlags),
		logger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  level,
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	)

	gdb, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{
		Logger: gormLogger,
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	})
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}

	sqlDB, err := gdb.DB()
	if err != nil {
		return nil, fmt.Errorf("sql db: %w", err)
	}
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(time.Hour)

	return gdb, nil
}

// Migrate runs AutoMigrate for every model.
func Migrate(gdb *gorm.DB) error {
	if err := models.AutoMigrate(gdb); err != nil {
		return fmt.Errorf("automigrate: %w", err)
	}
	slog.Info("database migrated")
	return nil
}
