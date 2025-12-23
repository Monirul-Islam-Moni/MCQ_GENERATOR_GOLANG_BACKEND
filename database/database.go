package database

import (
	"backend/config"
	"backend/models"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	var err error
	driver := config.GetEnv("DB_DRIVER")

	if driver == "postgres" {
		DB, err = gorm.Open(postgres.Open(config.GetEnv("POSTGRES_DSN")), &gorm.Config{})
	} else {
		DB, err = gorm.Open(sqlite.Open(config.GetEnv("DB_NAME")), &gorm.Config{})
	}

	if err != nil {
		log.Fatal("Database connection failed")
	}

	DB.AutoMigrate(&models.MCQ{})
}
