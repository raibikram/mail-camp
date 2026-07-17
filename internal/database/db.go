package database

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/raibikram/mail-camp.git/internal/contact"
	"github.com/raibikram/mail-camp.git/internal/mailer"
)

func Connect(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	return db, nil
}

func RunMigration(db *gorm.DB) error {
	return db.AutoMigrate(&contact.Contact{}, &mailer.FailedDelivery{})
}
