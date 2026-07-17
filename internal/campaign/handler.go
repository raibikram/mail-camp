package campaign

import (
	"html/template"
	"log"
	"net/http"
	"sync"

	"github.com/raibikram/mail-camp.git/internal/contact"
	"github.com/raibikram/mail-camp.git/internal/mailer"
	"gorm.io/gorm"
)

type Handler struct {
	db   *gorm.DB
	tmpl *template.Template
}

func NewHandler(db *gorm.DB, tmpl *template.Template) *Handler {
	return &Handler{
		db:   db,
		tmpl: tmpl,
	}
}

func (h *Handler) SendCampaign(w http.ResponseWriter, r *http.Request) {
	recipientChannel := make(chan contact.Contact)

	go mailer.LoadContactsFromDB(h.db, recipientChannel)

	var wg sync.WaitGroup
	workerCount := 5
	for i := 1; i <= workerCount; i++ {
		wg.Add(1)
		go mailer.EmailWorker(i, recipientChannel, &wg, h.db, h.tmpl)
	}

	go func() {
		wg.Wait()
		log.Println("Campaign sending completed.")
	}()

	w.WriteHeader(http.StatusAccepted)
	w.Write([]byte(`{"message":"Campaign started"}`))
}
