package service

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"

	"github.com/raibikram/mail-camp.git/internal/model"
	"github.com/raibikram/mail-camp.git/internal/repository"
)

// ContactService contains business logic for contact operations.
type ContactService struct {
	repo *repository.ContactRepository
}

func NewContactService(repo *repository.ContactRepository) *ContactService {
	return &ContactService{repo: repo}
}

func (s *ContactService) Create(c *model.Contact) error {
	return s.repo.Create(c)
}

func (s *ContactService) GetAll() ([]model.Contact, error) {
	return s.repo.GetAll()
}

// ImportCSV parses a CSV reader and bulk inserts contacts.
// Expected CSV format: name,email (with optional header row).
func (s *ContactService) ImportCSV(r io.Reader) (int, error) {
	reader := csv.NewReader(r)
	records, err := reader.ReadAll()
	if err != nil {
		return 0, fmt.Errorf("csv parse error: %w", err)
	}

	var contacts []model.Contact
	for i, row := range records {
		if len(row) < 2 {
			continue
		}
		name := strings.TrimSpace(row[0])
		email := strings.TrimSpace(row[1])

		// Skip header row if present
		if i == 0 && strings.EqualFold(email, "email") {
			continue
		}
		if name == "" || email == "" {
			continue
		}
		contacts = append(contacts, model.Contact{Name: name, Email: email})
	}

	if len(contacts) == 0 {
		return 0, fmt.Errorf("no valid contacts found in CSV")
	}

	if err := s.repo.BulkCreate(contacts); err != nil {
		return 0, err
	}
	return len(contacts), nil
}
