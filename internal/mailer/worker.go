package mailer

import (
	"bytes"
	"html/template"
	"log"
	"net/smtp"
	"sync"
	"time"

	"github.com/raibikram/mail-camp.git/internal/domain"
	"gorm.io/gorm"
)

// addToDLQ persists a failed delivery to the database.
func addToDLQ(db *gorm.DB, c domain.Contact, errMsg string) {
	fd := domain.FailedDelivery{
		ContactID: c.ID,
		ErrorMsg:  errMsg,
	}
	if err := db.Create(&fd).Error; err != nil {
		log.Printf("DLQ: failed to record error for %s: %v", c.Email, err)
	}
}

// EmailWorker processes contacts from the channel and sends emails.
func EmailWorker(id int, ch chan domain.Contact, wg *sync.WaitGroup, db *gorm.DB, tmpl *template.Template, cfg Config) {
	defer wg.Done()

	for c := range ch {
		var buf bytes.Buffer
		if err := tmpl.Execute(&buf, c); err != nil {
			log.Printf("Worker %d: template error for %s: %v", id, c.Email, err)
			addToDLQ(db, c, err.Error())
			continue
		}

		addr := cfg.Host + ":" + cfg.Port
		err := smtp.SendMail(addr, nil, cfg.SenderEmail, []string{c.Email}, buf.Bytes())
		if err != nil {
			log.Printf("Worker %d: send error for %s: %v", id, c.Email, err)
			addToDLQ(db, c, err.Error())
			continue
		}

		time.Sleep(50 * time.Millisecond)
		log.Printf("Worker %d: sent to %s", id, c.Email)
	}
}
