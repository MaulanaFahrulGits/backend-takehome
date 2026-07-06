package handler

import (
	"encoding/json"
	"net/http"

	"app/internal/entity"
)

// Login handles user login request
func (h *handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req entity.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	resp, err := h.usecase.Login(req)
	if err != nil {
		h.handleError(w, err)
		return
	}

	sendJSON(w, http.StatusOK, resp)
}
