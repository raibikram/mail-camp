package router

import (
	"net/http"

	"github.com/raibikram/mail-camp.git/internal/handler"
	"github.com/raibikram/mail-camp.git/internal/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
)

// Register wires all application routes to the given ServeMux.
// All /api/* endpoints are protected by JWT authentication.
// Health probes and Swagger remain public.
func Register(
	mux *http.ServeMux,
	contactHandler *handler.ContactHandler,
	campaignHandler *handler.CampaignHandler,
	healthHandler *handler.HealthHandler,
	jwtSecret string,
) {
	auth := middleware.Auth(jwtSecret)

	// Health probes (public — for orchestrators / Compose)
	mux.HandleFunc("GET /healthz", healthHandler.Live)
	mux.HandleFunc("GET /readyz", healthHandler.Ready)

	// Contact routes (protected)
	mux.Handle("POST /api/contacts", auth(http.HandlerFunc(contactHandler.Create)))
	mux.Handle("GET /api/contacts", auth(http.HandlerFunc(contactHandler.List)))
	mux.Handle("POST /api/contacts/import", auth(http.HandlerFunc(contactHandler.ImportCSV)))

	// Campaign routes (protected)
	mux.Handle("POST /api/campaigns/send", auth(http.HandlerFunc(campaignHandler.Send)))

	// Swagger UI (public)
	mux.HandleFunc("/swagger/", httpSwagger.WrapHandler)
}
