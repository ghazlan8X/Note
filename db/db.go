package db

import (
	"Note/models"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func DB() *gorm.DB {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("err load env")
	}

	dsn := os.Getenv("POSTGRES_URL")
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	migrate(db)
	return db
}

func migrate(db *gorm.DB) {
	db.AutoMigrate(&models.User{}, &models.Note{})
}
