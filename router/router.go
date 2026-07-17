package router

import (
	"net/http"

	"github.com/raibikram/mail-camp.git/internal/campaign"
	"github.com/raibikram/mail-camp.git/internal/contact"
	httpSwagger "github.com/swaggo/http-swagger"
)

// Register wires all application routes to the given ServeMux.
func Register(mux *http.ServeMux, contactHandler *contact.Handler, campaignHandler *campaign.Handler) {
	// Contact routes
	mux.HandleFunc("POST /api/contacts", contactHandler.Create)
	mux.HandleFunc("GET /api/contacts", contactHandler.List)

	// Campaign routes
	mux.HandleFunc("POST /api/campaigns/send", campaignHandler.Send)

	// Swagger UI
	mux.HandleFunc("/swagger/", httpSwagger.WrapHandler)
}
