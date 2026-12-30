package database

import (
	"fmt"
	"strings"
	"time"

	"pix2prompt-backend/internal/config"
	"pix2prompt-backend/internal/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func ConnectAndMigrate(cfg config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser,
		cfg.DBPass,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
	)

	// Connect directly to DBName first so restricted MariaDB/MySQL production users work without global CREATE privileges.
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "unknown database") {
		if bootErr := ensureDatabaseExists(cfg); bootErr != nil {
			return nil, bootErr
		}
		db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Warn),
		})
	}
	if err != nil {
		return nil, fmt.Errorf("open database %s: %w", cfg.DBName, err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(40)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	if err := db.AutoMigrate(
		&models.Category{},
		&models.Tag{},
		&models.Inspiration{},
		&models.InspirationImage{},
		&models.Prompt{},
	); err != nil {
		return nil, fmt.Errorf("automigrate schema: %w", err)
	}

	return db, nil
}

func ensureDatabaseExists(cfg config.Config) error {
	baseDSN := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser,
		cfg.DBPass,
		cfg.DBHost,
		cfg.DBPort,
	)
	bootstrapDB, err := gorm.Open(mysql.Open(baseDSN), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return fmt.Errorf("connect mysql/mariadb server: %w", err)
	}
	defer func() {
		if sqlDB, err := bootstrapDB.DB(); err == nil {
			_ = sqlDB.Close()
		}
	}()

	createSQL := fmt.Sprintf(
		"CREATE DATABASE IF NOT EXISTS `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;",
		cfg.DBName,
	)
	if err := bootstrapDB.Exec(createSQL).Error; err != nil {
		return fmt.Errorf("ensure database %s: %w", cfg.DBName, err)
	}
	return nil
}
