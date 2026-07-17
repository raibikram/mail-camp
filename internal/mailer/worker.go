package mailer

import (
	"bytes"
	"html/template"
	"log"
	"net/smtp"
	"sync"
	"time"

	"github.com/raibikram/mail-camp.git/internal/contact"
	"gorm.io/gorm"
)

type FailedDelivery struct {
	ID        int             `gorm:"primaryKey"`
	ContactID int             `gorm:"index"`
	Contact   contact.Contact `gorm:"foreignKey:ContactID"`
	ErrorMsg  string
	CreatedAt time.Time
}

func AddToDLQ(db *gorm.DB, c contact.Contact, errMsg string) {
	fd := FailedDelivery{
		ContactID: c.ID,
		ErrorMsg:  errMsg,
	}
	if err := db.Create(&fd).Error; err != nil {
		log.Printf("Failed to record DLQ for %s: %v", c.Email, err)
	}
}

func EmailWorker(id int, ch chan contact.Contact, wg *sync.WaitGroup, db *gorm.DB, tmpl *template.Template) {
	defer wg.Done()
	smtpHost := "localhost"
	smtpPort := "1025"

	for c := range ch {
		var buf bytes.Buffer
		err := tmpl.Execute(&buf, c)
		if err != nil {
			log.Printf("Worker %d: Error executing template for %s: %v\n", id, c.Email, err)
			AddToDLQ(db, c, err.Error())
			continue
		}

		err = smtp.SendMail(smtpHost+":"+smtpPort, nil, "raibikram836@gmail.com", []string{c.Email}, buf.Bytes())
		if err != nil {
			log.Printf("Worker %d: Error sending email to %s: %v\n", id, c.Email, err)
			AddToDLQ(db, c, err.Error())
			continue
		}

		time.Sleep(50 * time.Millisecond) // Simulate some processing time
		log.Printf("Worker %d: Email sent to %s\n", id, c.Email)
	}
}
