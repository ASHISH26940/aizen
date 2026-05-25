package db

import (
	"aizen/internal/models"
	"log"
	"os"
	"path/filepath"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)


func InitDB(dbPath string) *gorm.DB {
	if dbPath == "" {
		rootDir, err := os.Getwd()
		if err != nil {
			log.Fatal(err)
		}
		dbPath = filepath.Join(rootDir, "data", "aizen.db")
	}

	err := os.MkdirAll(filepath.Dir(dbPath), os.ModePerm)
	if err != nil {
		log.Fatal(err)
	}

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect database:", err)
	}

	err = db.AutoMigrate(
		&models.Task{},
		&models.Goal{},
		&models.Log{},
		&models.AIUsage{},
	)

	if err!=nil{
		log.Fatal(err)
	}

	return db
}
