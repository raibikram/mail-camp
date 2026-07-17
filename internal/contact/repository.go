package contact

import "gorm.io/gorm"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(c *Contact) error {
	return r.db.Create(c).Error
}

func (r *Repository) GetAll() ([]Contact, error) {
	var contacts []Contact
	err := r.db.Find(&contacts).Error
	return contacts, err
}
