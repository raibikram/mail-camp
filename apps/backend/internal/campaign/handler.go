package campaign

import (
	"encoding/json"
	"net/http"
)

// Handler handles HTTP requests for campaign operations.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// CampaignResponse is the response body for campaign endpoints.
type CampaignResponse struct {
	Message string `json:"message"`
}

// Send godoc
// @Summary      Send email campaign
// @Description  Sends emails to all contacts. Runs in background and returns immediately.
// @Tags         campaigns
// @Produce      json
// @Success      202  {object}  CampaignResponse
// @Router       /campaigns/send [post]
func (h *Handler) Send(w http.ResponseWriter, r *http.Request) {
	h.svc.Send()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(CampaignResponse{Message: "Campaign started"})
}
