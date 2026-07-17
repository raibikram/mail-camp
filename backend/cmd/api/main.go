package main

import (
	"html/template"
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/raibikram/mail-camp.git/configs"
	"github.com/raibikram/mail-camp.git/internal/handler"
	"github.com/raibikram/mail-camp.git/internal/middleware"
	"github.com/raibikram/mail-camp.git/internal/repository"
	"github.com/raibikram/mail-camp.git/internal/service"
	"github.com/raibikram/mail-camp.git/internal/service/mailer"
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
	// 0. Configure structured JSON logger
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	// 1. Load config
	cfg := configs.Load()

	// 2. Connect to database
	db, err := repository.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: failed to connect: %v", err)
	}
	if err := repository.RunMigration(db); err != nil {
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
	contactRepo := repository.NewContactRepository(db)
	contactSvc := service.NewContactService(contactRepo)
	contactHandler := handler.NewContactHandler(contactSvc)

	campaignSvc := service.NewCampaignService(db, tmpl, mailerCfg, cfg.WorkerCount)
	campaignHandler := handler.NewCampaignHandler(campaignSvc)

	// 6. Register routes (with JWT protection on /api/*)
	mux := http.NewServeMux()
	router.Register(mux, contactHandler, campaignHandler, cfg.JWTSecret)

	// 7. Apply global middleware: CORS → Logger
	globalHandler := enableCORS(middleware.Logger(mux))

	// 8. Start server
	slog.Info("server starting",
		"addr", cfg.ServerAddr,
		"swagger", "http://localhost"+cfg.ServerAddr+"/swagger/index.html",
	)
	log.Fatal(http.ListenAndServe(cfg.ServerAddr, globalHandler))
}

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
