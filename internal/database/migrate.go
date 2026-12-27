package database

import (
	"fmt"

	"github.com/AyushRaj-10/devdeploy/Server/internal/models"
	"gorm.io/gorm"
)

// RunMigrations applies GORM schema migrations.
// Kept separate so it can later be replaced with versioned SQL migrations.
func RunMigrations(db *gorm.DB) error {
	if err := db.AutoMigrate(&models.Project{}); err != nil {
		return fmt.Errorf("failed to run database migrations: %w", err)
	}
	return nil
}
