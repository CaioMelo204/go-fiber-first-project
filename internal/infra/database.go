package infra

import (
	"fiber-2/internal/model"
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func NewSQLiteConnection() *gorm.DB {
	db, err := gorm.Open(sqlite.Open("todos.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect database:", err)
	}

	// Auto migration
	err = db.AutoMigrate(&model.TodoModel{})
	if err != nil {
		log.Fatal("migration failed:", err)
	}

	return db
}
