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
// @host           localhost:8085
// @BasePath       /api
func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	cfg := configs.Load()
	if err := cfg.Validate(); err != nil {
		log.Fatalf("config: %v", err)
	}

	db, err := repository.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: failed to connect: %v", err)
	}
	if err := repository.RunMigration(db); err != nil {
		log.Fatalf("database: migration failed: %v", err)
	}

	tmpl, err := template.ParseFiles("templates/email.tmpl")
	if err != nil {
		log.Fatalf("template: failed to parse: %v", err)
	}

	mailerCfg := mailer.Config{
		Host:        cfg.SMTPHost,
		Port:        cfg.SMTPPort,
		SenderEmail: cfg.SenderEmail,
	}

	contactRepo := repository.NewContactRepository(db)
	contactSvc := service.NewContactService(contactRepo)
	contactHandler := handler.NewContactHandler(contactSvc)

	campaignSvc := service.NewCampaignService(contactRepo, db, tmpl, mailerCfg, cfg.WorkerCount)
	campaignHandler := handler.NewCampaignHandler(campaignSvc)
	healthHandler := handler.NewHealthHandler(db)

	mux := http.NewServeMux()
	router.Register(mux, contactHandler, campaignHandler, healthHandler, cfg.JWTSecret)

	handlerChain := middleware.CORS(cfg.CORSOrigins)(middleware.Logger(mux))

	slog.Info("server starting",
		"addr", cfg.ServerAddr,
		"swagger", "http://localhost"+cfg.ServerAddr+"/swagger/index.html",
	)
	log.Fatal(http.ListenAndServe(cfg.ServerAddr, handlerChain))
}
