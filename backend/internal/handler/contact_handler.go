package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/raibikram/mail-camp.git/internal/model"
	"github.com/raibikram/mail-camp.git/internal/service"
)

const maxJSONBody = 1 << 20 // 1 MiB

// ContactHandler handles HTTP requests for the contact resource.
type ContactHandler struct {
	svc *service.ContactService
}

func NewContactHandler(svc *service.ContactService) *ContactHandler {
	return &ContactHandler{svc: svc}
}

// Create godoc
// @Summary      Add a contact
// @Description  Add a new contact to the mailing list
// @Tags         contacts
// @Accept       json
// @Produce      json
// @Param        contact  body      model.Contact  true  "Contact to add"
// @Success      201      {object}  model.Contact
// @Failure      400      {string}  string  "Bad Request"
// @Failure      500      {string}  string  "Internal Server Error"
// @Router       /contacts [post]
func (h *ContactHandler) Create(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBody)

	var c model.Contact
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if err := h.svc.Create(&c); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(c)
}

// List godoc
// @Summary      List all contacts
// @Description  Get a list of all contacts in the mailing list
// @Tags         contacts
// @Produce      json
// @Success      200  {array}   model.Contact
// @Failure      500  {string}  string  "Internal Server Error"
// @Router       /contacts [get]
func (h *ContactHandler) List(w http.ResponseWriter, r *http.Request) {
	contacts, err := h.svc.GetAll()
	if err != nil {
		http.Error(w, "failed to list contacts", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(contacts)
}

// ImportCSV godoc
// @Summary      Import contacts from CSV
// @Description  Upload a CSV file with columns: name, email
// @Tags         contacts
// @Accept       multipart/form-data
// @Produce      json
// @Param        file  formData  file  true  "CSV file"
// @Success      200   {object}  map[string]interface{}
// @Failure      400   {string}  string  "Bad Request"
// @Failure      500   {string}  string  "Internal Server Error"
// @Router       /contacts/import [post]
func (h *ContactHandler) ImportCSV(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "file too large", http.StatusBadRequest)
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "missing file field", http.StatusBadRequest)
		return
	}
	defer file.Close()

	count, err := h.svc.ImportCSV(file)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"imported": count,
		"message":  fmt.Sprintf("Successfully imported %d contacts", count),
	})
}
