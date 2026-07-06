package handler

import (
	"encoding/json"
	"net/http"

	"app/internal/entity"
)

// Register handles user registration request
func (h *handler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req entity.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	user, err := h.usecase.Register(req)
	if err != nil {
		h.handleError(w, err)
		return
	}

	sendJSON(w, http.StatusCreated, user)
}
