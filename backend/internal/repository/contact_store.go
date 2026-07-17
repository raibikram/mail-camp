package repository

import "github.com/raibikram/mail-camp.git/internal/model"

// ContactStore is the persistence contract for contacts (DIP).
type ContactStore interface {
	Create(c *model.Contact) error
	BulkCreate(contacts []model.Contact) error
	GetAll() ([]model.Contact, error)
}
