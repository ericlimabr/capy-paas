package database

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// Constructor to create a new Repository instance
func NewSQLiteRepository(db *gorm.DB) *SQLiteRepository {
	return &SQLiteRepository{db: db}
}

// Implementation of Save (Create or Update)
func (r *SQLiteRepository) Save(app *App) error {
	// Uses GORM to save to the database file
	return r.db.Save(app).Error
}

// Implementation of FindByName
func (r *SQLiteRepository) FindByName(name string) (*App, error) {
	var app App
	result := r.db.Where("name = ?", name).First(&app)
	return &app, result.Error
}

// Implementation of ListAll
func (r *SQLiteRepository) ListAll() ([]App, error) {
	var apps []App
	result := r.db.Find(&apps)
	return apps, result.Error
}

// Helper to update to container status
func (r *SQLiteRepository) ChangeStatus(name string, status string) error {
	result := r.db.Model(&App{}).
		Where("name = ?", name).
		Update("status", status)

	return result.Error
}

// Implementation of Delete
func (r *SQLiteRepository) Delete(app *App) error {
	// Uses GORM to delete container from database file
	return r.db.Delete(app).Error
}

// ==========================================
// DATABASE INITIALIZATION (Low Level)
// ==========================================
func InitDB() *gorm.DB {
	// Open connection to file
	db, err := gorm.Open(sqlite.Open(os.Getenv("DATABASE_PATH")), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Run Auto Migration (Create tables)
	err = db.AutoMigrate(&App{})
	if err != nil {
		log.Fatal("Migration failure:", err)
	}

	fmt.Println("Database initialized and migrated!")
	return db
}
