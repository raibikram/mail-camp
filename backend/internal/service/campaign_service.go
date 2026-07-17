package service

import (
	"errors"
	"html/template"
	"log/slog"
	"sync"

	"github.com/raibikram/mail-camp.git/internal/model"
	"github.com/raibikram/mail-camp.git/internal/repository"
	"github.com/raibikram/mail-camp.git/internal/service/mailer"
	"gorm.io/gorm"
)

// ErrCampaignInProgress is returned when a campaign is already running.
var ErrCampaignInProgress = errors.New("campaign already in progress")

// CampaignService orchestrates the email campaign sending process.
type CampaignService struct {
	contacts    repository.ContactStore
	db          *gorm.DB // used by mailer DLQ persistence
	tmpl        *template.Template
	mailerCfg   mailer.Config
	workerCount int

	mu      sync.Mutex
	running bool
}

func NewCampaignService(
	contacts repository.ContactStore,
	db *gorm.DB,
	tmpl *template.Template,
	mailerCfg mailer.Config,
	workerCount int,
) *CampaignService {
	return &CampaignService{
		contacts:    contacts,
		db:          db,
		tmpl:        tmpl,
		mailerCfg:   mailerCfg,
		workerCount: workerCount,
	}
}

// Send starts an async campaign. Returns ErrCampaignInProgress if one is active.
func (s *CampaignService) Send() error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return ErrCampaignInProgress
	}
	s.running = true
	s.mu.Unlock()

	go s.run()
	return nil
}

func (s *CampaignService) run() {
	defer func() {
		s.mu.Lock()
		s.running = false
		s.mu.Unlock()
	}()

	contacts, err := s.contacts.GetAll()
	if err != nil {
		slog.Error("campaign: failed to load contacts", "error", err)
		return
	}
	if len(contacts) == 0 {
		slog.Info("campaign: no contacts to send")
		return
	}

	slog.Info("campaign: started", "contacts", len(contacts), "workers", s.workerCount)

	ch := make(chan model.Contact)
	var wg sync.WaitGroup
	for i := 1; i <= s.workerCount; i++ {
		wg.Add(1)
		go mailer.EmailWorker(i, ch, &wg, s.db, s.tmpl, s.mailerCfg)
	}

	go func() {
		for _, c := range contacts {
			ch <- c
		}
		close(ch)
	}()

	wg.Wait()
	slog.Info("campaign: finished", "contacts", len(contacts))
}
