package mailer

import (
	"github.com/raibikram/mail-camp.git/internal/domain"
	"gorm.io/gorm"
)

// LoadContactsFromDB streams all contacts from the database into the channel.
func LoadContactsFromDB(db *gorm.DB, ch chan domain.Contact) error {
	defer close(ch)
	var contacts []domain.Contact
	if err := db.Find(&contacts).Error; err != nil {
		return err
	}
	for _, c := range contacts {
		ch <- c
	}
	return nil
}
