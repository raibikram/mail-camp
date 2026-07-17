package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/raibikram/mail-camp.git/internal/service"
)

// CampaignHandler handles HTTP requests for campaign operations.
type CampaignHandler struct {
	svc *service.CampaignService
}

func NewCampaignHandler(svc *service.CampaignService) *CampaignHandler {
	return &CampaignHandler{svc: svc}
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
// @Failure      409  {object}  CampaignResponse
// @Router       /campaigns/send [post]
func (h *CampaignHandler) Send(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Send(); err != nil {
		if errors.Is(err, service.ErrCampaignInProgress) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusConflict)
			_ = json.NewEncoder(w).Encode(CampaignResponse{Message: err.Error()})
			return
		}
		http.Error(w, "failed to start campaign", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(CampaignResponse{Message: "Campaign started"})
}
