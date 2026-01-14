package db

import (
	"fmt"
	"log"

	"ktrkumarbablu/go-gin-kafka-backend/internal/config"
	"ktrkumarbablu/go-gin-kafka-backend/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDB(cfg *config.Config) *gorm.DB {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto Migrate
	err = db.AutoMigrate(&models.Job{})
	if err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	return db
}
