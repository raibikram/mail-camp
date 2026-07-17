package contact

import (
	"encoding/json"
	"net/http"

	"github.com/raibikram/mail-camp.git/internal/domain"
)

// Handler handles HTTP requests for the contact resource.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Create godoc
// @Summary      Add a contact
// @Description  Add a new contact to the mailing list
// @Tags         contacts
// @Accept       json
// @Produce      json
// @Param        contact  body      domain.Contact  true  "Contact to add"
// @Success      201      {object}  domain.Contact
// @Failure      400      {string}  string  "Bad Request"
// @Failure      500      {string}  string  "Internal Server Error"
// @Router       /contacts [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var c domain.Contact
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := h.svc.Create(&c); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(c)
}

// List godoc
// @Summary      List all contacts
// @Description  Get a list of all contacts in the mailing list
// @Tags         contacts
// @Produce      json
// @Success      200  {array}   domain.Contact
// @Failure      500  {string}  string  "Internal Server Error"
// @Router       /contacts [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	contacts, err := h.svc.GetAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(contacts)
}
