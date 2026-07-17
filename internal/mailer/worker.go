package mailer

import (
	"bytes"
	"html/template"
	"log"
	"net/smtp"
	"os"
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
	smtpHost := os.Getenv("SMTP_HOST")
	if smtpHost == "" {
		smtpHost = "localhost"
	}
	smtpPort := os.Getenv("SMTP_PORT")
	if smtpPort == "" {
		smtpPort = "1025"
	}
	senderEmail := os.Getenv("SENDER_EMAIL")
	if senderEmail == "" {
		senderEmail = "raibikram836@gmail.com"
	}

	for c := range ch {
		var buf bytes.Buffer
		err := tmpl.Execute(&buf, c)
		if err != nil {
			log.Printf("Worker %d: Error executing template for %s: %v\n", id, c.Email, err)
			AddToDLQ(db, c, err.Error())
			continue
		}

		err = smtp.SendMail(smtpHost+":"+smtpPort, nil, senderEmail, []string{c.Email}, buf.Bytes())
		if err != nil {
			log.Printf("Worker %d: Error sending email to %s: %v\n", id, c.Email, err)
			AddToDLQ(db, c, err.Error())
			continue
		}

		time.Sleep(50 * time.Millisecond) // Simulate some processing time
		log.Printf("Worker %d: Email sent to %s\n", id, c.Email)
	}
}
