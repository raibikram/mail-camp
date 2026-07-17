package main

import (
	"html/template"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/raibikram/mail-camp.git/internal/campaign"
	"github.com/raibikram/mail-camp.git/internal/contact"
	"github.com/raibikram/mail-camp.git/internal/database"
)

func main() {
	_ = godotenv.Load()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "host=localhost user=postgres password=postgres dbname=email_camp port=5432 sslmode=disable"
	}
	db, err := database.Connect(dsn)
	if err != nil {
		log.Fatal(err)
	}
	
	if err := database.RunMigration(db); err != nil {
		log.Fatal(err)
	}

	tmpl, err := template.ParseFiles("email.tmpl")
	if err != nil {
		log.Fatal("Error parsing template:", err)
	}

	contactRepo := contact.NewRepository(db)
	contactHandler := contact.NewHandler(contactRepo)
	campaignHandler := campaign.NewHandler(db, tmpl)

	http.HandleFunc("POST /api/contacts", contactHandler.Create)
	http.HandleFunc("GET /api/contacts", contactHandler.List)
	http.HandleFunc("POST /api/campaigns/send", campaignHandler.SendCampaign)

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
