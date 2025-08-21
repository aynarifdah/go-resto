package database

import (
	"log"
	"os"

	"go-resto/internal/models"
	"github.com/glebarez/sqlite"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect(){
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "resto.db"
	}

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	// migrate schema
	if err := db.AutoMigrate(&models.User{}, &models.Menu{}); err != nil {
		log.Fatalf("auto migrate failed: %v", err)
	}
	var count int64
	db.Model(&models.User{}).Count(&count)
	if count == 0 {
		hash, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		db.Create(&models.User{Username: "admin", Password: string(hash)})
		// dummy tambahan untuk testing
		hash2, _ := bcrypt.GenerateFromPassword([]byte("user123"), bcrypt.DefaultCost)
		db.Create(&models.User{Username: "user", Password: string(hash2)})
	}

	DB = db
}