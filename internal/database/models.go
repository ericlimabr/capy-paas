package database

import (
	"gorm.io/gorm"
)

// ==========================================
// THE DOMAIN (Model)
// ==========================================
type App struct {
	gorm.Model        // Automatically adds ID, CreatedAt, UpdatedAt
	Name       string `gorm:"uniqueIndex"` // ex: "my-website"
	Image      string // ex: "nginx:alpine"
	Domain     string // ex: "app.localhost"
	Status     string // ex: "running", "stopped"
	Port       int    // ex: 80
}

// ==========================================
// THE CONTRACT (Interface)
// This is what the application "sees". It doesn't know about SQLite.
// ==========================================
type AppRepository interface {
	Save(app *App) error
	FindByName(name string) (*App, error)
	ListAll() ([]App, error)
}

// ==========================================
// THE IMPLEMENTATION (SQLite Adapter)
// This translates the Interface commands to GORM commands.
// ==========================================
type SQLiteRepository struct {
	db *gorm.DB
}
