package mailer

import (
	"github.com/raibikram/mail-camp.git/internal/contact"
	"gorm.io/gorm"
)

func LoadContactsFromDB(db *gorm.DB, ch chan contact.Contact) error {
	defer close(ch)
	var contacts []contact.Contact
	if err := db.Find(&contacts).Error; err != nil {
		return err
	}

	for _, c := range contacts {
		ch <- c
	}
	return nil
}
