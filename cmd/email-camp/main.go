package main

import (
	"html/template"
	"log"
	"net/http"

	"github.com/raibikram/mail-camp.git/internal/campaign"
	"github.com/raibikram/mail-camp.git/internal/config"
	"github.com/raibikram/mail-camp.git/internal/contact"
	"github.com/raibikram/mail-camp.git/internal/database"
	"github.com/raibikram/mail-camp.git/internal/mailer"
	"github.com/raibikram/mail-camp.git/router"

	_ "github.com/raibikram/mail-camp.git/docs"
)

// @title          Email Camp API
// @version        1.0
// @description    A lightweight, self-hosted email campaign tool built with Go.
// @contact.name   Bikram Rai
// @license.name   MIT
// @host           localhost:8080
// @BasePath       /api
func main() {
	// 1. Load config
	cfg := config.Load()

	// 2. Connect to database
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: failed to connect: %v", err)
	}
	if err := database.RunMigration(db); err != nil {
		log.Fatalf("database: migration failed: %v", err)
	}

	// 3. Parse email template
	tmpl, err := template.ParseFiles("templates/email.tmpl")
	if err != nil {
		log.Fatalf("template: failed to parse: %v", err)
	}

	// 4. Build mailer config
	mailerCfg := mailer.Config{
		Host:        cfg.SMTPHost,
		Port:        cfg.SMTPPort,
		SenderEmail: cfg.SenderEmail,
	}

	// 5. Wire up dependencies
	contactRepo := contact.NewRepository(db)
	contactSvc := contact.NewService(contactRepo)
	contactHandler := contact.NewHandler(contactSvc)

	campaignSvc := campaign.NewService(db, tmpl, mailerCfg, cfg.WorkerCount)
	campaignHandler := campaign.NewHandler(campaignSvc)

	// 6. Register routes
	mux := http.NewServeMux()
	router.Register(mux, contactHandler, campaignHandler)

	// 7. Start server
	log.Printf("Server running on http://localhost%s", cfg.ServerAddr)
	log.Printf("Swagger UI: http://localhost%s/swagger/index.html", cfg.ServerAddr)
	log.Fatal(http.ListenAndServe(cfg.ServerAddr, mux))
}
