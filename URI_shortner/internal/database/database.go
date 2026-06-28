package database

import (
	"fmt"
	"go-url-shortener/internal/models"
	"go-url-shortener/internal/models/repository"
	"time"

	"go-url-shortener/internal/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Store struct {
	DB *gorm.DB
	// repositories
	URLs *repository.URLRepository
}

func New(cfg config.dbConfig) (*Store, error) {
	// Validate minimal required fields.
	if cfg.Host == "" || cfg.Name == "" || cfg.User == "" {
		return nil, fmt.Errorf("invalid database config")
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
			cfg.Host,
			cfg.User,
			cfg.Password,
			cfg.Name,
			cfg.Port,
			cfg.SSLMode,
			cfg.TimeZone,
	)

	gormDB, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// Connection tuning.
	sqlDB, err := gormDB.DB()
	if err == nil {
		sqlDB.SetMaxIdleConns(5)
		sqlDB.SetMaxOpenConns(20)
		sqlDB.SetConnMaxLifetime(30 * time.Minute)
	}

	// Auto-migrate. This keeps the app functional without requiring manual SQL execution.
	// Migrations/ folder is still provided for production workflows.
	err = gormDB.AutoMigrate(&models.URL{})
	if err != nil {
		return nil, err
	}

	store := &Store{DB: gormDB}
	store.URLs = repository.NewURLRepository(gormDB)
	return store, nil
}

func Close(s *Store) error {
	if s == nil || s.DB == nil {
		return nil
	}
	sqlDB, err := s.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

