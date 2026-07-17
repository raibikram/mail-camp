package database

import (
	"github.com/raibikram/mail-camp.git/internal/domain"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Connect opens a connection to the PostgreSQL database.
func Connect(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	return db, nil
}

// RunMigration automatically migrates domain models to the database schema.
func RunMigration(db *gorm.DB) error {
	return db.AutoMigrate(
		&domain.Contact{},
		&domain.FailedDelivery{},
	)
}
