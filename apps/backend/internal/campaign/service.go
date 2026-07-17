package campaign

import (
	"html/template"
	"log"
	"sync"

	"github.com/raibikram/mail-camp.git/internal/domain"
	"github.com/raibikram/mail-camp.git/internal/mailer"
	"gorm.io/gorm"
)

// Service orchestrates the email campaign sending process.
type Service struct {
	db          *gorm.DB
	tmpl        *template.Template
	mailerCfg   mailer.Config
	workerCount int
}

func NewService(db *gorm.DB, tmpl *template.Template, mailerCfg mailer.Config, workerCount int) *Service {
	return &Service{
		db:          db,
		tmpl:        tmpl,
		mailerCfg:   mailerCfg,
		workerCount: workerCount,
	}
}

// Send loads all contacts and dispatches them to the worker pool.
func (s *Service) Send() {
	ch := make(chan domain.Contact)
	go mailer.LoadContactsFromDB(s.db, ch)

	var wg sync.WaitGroup
	for i := 1; i <= s.workerCount; i++ {
		wg.Add(1)
		go mailer.EmailWorker(i, ch, &wg, s.db, s.tmpl, s.mailerCfg)
	}

	go func() {
		wg.Wait()
		log.Println("Campaign: all emails dispatched.")
	}()
}
