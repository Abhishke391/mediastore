package database

import (
	"fmt"
	"log"

	"github.com/Abhishke391/mediastore/internal/models"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Connect(dbPath string) error {

	var err error
	DB, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		return fmt.Errorf("Failed to connect to database: %w", err)
	}

	log.Println("Database connection established")

	err = DB.AutoMigrate(
		&models.User{},
		&models.APIKey{},
		&models.File{},
	)

	if err != nil {
		return fmt.Errorf("Failed to migrate database: %w", err)
	}

	log.Println("Database migrated successfully")

	return nil

}

func GetDB() *gorm.DB {
	return DB
}

func Migrate() error {
	return DB.AutoMigrate(
		&models.User{},
		&models.APIKey{},
		&models.File{},
		&models.LogEntry{}, 
	)
}