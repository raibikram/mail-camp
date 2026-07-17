package mailer

import (
	"bytes"
	"html/template"
	"log/slog"
	"net/smtp"
	"sync"
	"time"

	"github.com/raibikram/mail-camp.git/internal/model"
	"gorm.io/gorm"
)

// addToDLQ persists a failed delivery to the database.
func addToDLQ(db *gorm.DB, c model.Contact, errMsg string) {
	fd := model.FailedDelivery{
		ContactID: c.ID,
		ErrorMsg:  errMsg,
	}
	if err := db.Create(&fd).Error; err != nil {
		slog.Error("dlq: failed to record failed delivery",
			"email", c.Email,
			"error", err,
		)
	}
}

// EmailWorker processes contacts from the channel and sends emails.
func EmailWorker(id int, ch chan model.Contact, wg *sync.WaitGroup, db *gorm.DB, tmpl *template.Template, cfg Config) {
	defer wg.Done()

	for c := range ch {
		var buf bytes.Buffer
		if err := tmpl.Execute(&buf, c); err != nil {
			slog.Error("mailer: template execution failed",
				"worker", id,
				"email", c.Email,
				"error", err,
			)
			addToDLQ(db, c, err.Error())
			continue
		}

		addr := cfg.Host + ":" + cfg.Port
		err := smtp.SendMail(addr, nil, cfg.SenderEmail, []string{c.Email}, buf.Bytes())
		if err != nil {
			slog.Error("mailer: smtp send failed",
				"worker", id,
				"email", c.Email,
				"smtp_addr", addr,
				"error", err,
			)
			addToDLQ(db, c, err.Error())
			continue
		}

		time.Sleep(50 * time.Millisecond)
		slog.Info("mailer: email sent",
			"worker", id,
			"email", c.Email,
		)
	}
}
