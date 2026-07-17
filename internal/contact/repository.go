package contact

import (
	"github.com/raibikram/mail-camp.git/internal/domain"
	"gorm.io/gorm"
)

// Repository handles all database operations for contacts.
type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(c *domain.Contact) error {
	return r.db.Create(c).Error
}

func (r *Repository) GetAll() ([]domain.Contact, error) {
	var contacts []domain.Contact
	err := r.db.Find(&contacts).Error
	return contacts, err
}
