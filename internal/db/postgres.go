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
	err = db.AutoMigrate(&models.Job{}, &models.Role{})
	if err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	return db
}

// SeedDefaultRoles seeds the default Admin role if it doesn't exist
func SeedDefaultRoles(db *gorm.DB) {
	var role models.Role
	err := db.Where("role_name = ?", "Admin").First(&role).Error
	if err == gorm.ErrRecordNotFound {
		// Admin role doesn't exist, create it
		adminRole := models.Role{
			RoleName:        "Admin",
			RoleDescription: "Administrator role with full system access",
			IsActive:        true,
		}
		if err := db.Create(&adminRole).Error; err != nil {
			log.Printf("Warning: Failed to seed Admin role: %v", err)
		} else {
			log.Println("Admin role seeded successfully")
		}
	} else if err != nil {
		log.Printf("Warning: Failed to check for Admin role: %v", err)
	} else {
		log.Println("Admin role already exists, skipping seed")
	}
}
