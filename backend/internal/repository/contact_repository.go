package repository

import (
	"github.com/raibikram/mail-camp.git/internal/model"
	"gorm.io/gorm"
)

// Ensure ContactRepository satisfies ContactStore at compile time.
var _ ContactStore = (*ContactRepository)(nil)

// ContactRepository handles all database operations for contacts.
type ContactRepository struct {
	db *gorm.DB
}

func NewContactRepository(db *gorm.DB) *ContactRepository {
	return &ContactRepository{db: db}
}

func (r *ContactRepository) Create(c *model.Contact) error {
	return r.db.Create(c).Error
}

func (r *ContactRepository) BulkCreate(contacts []model.Contact) error {
	return r.db.Create(&contacts).Error
}

func (r *ContactRepository) GetAll() ([]model.Contact, error) {
	var contacts []model.Contact
	err := r.db.Find(&contacts).Error
	return contacts, err
}
