package database

import (
	"fmt"
	"log"

	"github.com/archi0001/CTF_Platform_New_Front/internal/models"
)

func Migrate() error {
	if DB == nil {
		return fmt.Errorf("database connection not established")
	}
	if err := DB.AutoMigrate(
		&models.User{},
		&models.Team{},
		&models.Event{},
		&models.News{},
		&models.EventCredential{},
	); err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}
	log.Println("Database migrated successfully")
	return nil
}
