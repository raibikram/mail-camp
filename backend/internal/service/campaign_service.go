package service

import (
	"html/template"
	"log"
	"sync"

	"github.com/raibikram/mail-camp.git/internal/model"
	"github.com/raibikram/mail-camp.git/internal/service/mailer"
	"gorm.io/gorm"
)

// CampaignService orchestrates the email campaign sending process.
type CampaignService struct {
	db          *gorm.DB
	tmpl        *template.Template
	mailerCfg   mailer.Config
	workerCount int
}

func NewCampaignService(db *gorm.DB, tmpl *template.Template, mailerCfg mailer.Config, workerCount int) *CampaignService {
	return &CampaignService{
		db:          db,
		tmpl:        tmpl,
		mailerCfg:   mailerCfg,
		workerCount: workerCount,
	}
}

// Send loads all contacts and dispatches them to the worker pool.
func (s *CampaignService) Send() {
	ch := make(chan model.Contact)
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
