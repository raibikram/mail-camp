package contact

import (
	"github.com/raibikram/mail-camp.git/internal/domain"
)

// Service contains business logic for contact operations.
type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(c *domain.Contact) error {
	return s.repo.Create(c)
}

func (s *Service) GetAll() ([]domain.Contact, error) {
	return s.repo.GetAll()
}
