package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"app/internal/usecase"
)

func sendJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func sendError(w http.ResponseWriter, status int, message string) {
	sendJSON(w, status, map[string]string{"error": message})
}

func (h *handler) handleError(w http.ResponseWriter, err error) {
	if err == usecase.ErrNotFound {
		sendError(w, http.StatusNotFound, "Post not found")
	} else if err == usecase.ErrUnauthorized {
		sendError(w, http.StatusUnauthorized, "Invalid email or password")
	} else if err == usecase.ErrForbidden {
		sendError(w, http.StatusForbidden, "Forbidden: you are not the author of this post")
	} else if err == usecase.ErrConflict {
		sendError(w, http.StatusConflict, "Email already registered")
	} else {
		errStr := err.Error()
		if strings.Contains(errStr, "required") || strings.Contains(errStr, "format") || strings.Contains(errStr, "characters") {
			sendError(w, http.StatusBadRequest, errStr)
		} else {
			sendError(w, http.StatusInternalServerError, "Internal server error")
		}
	}
}
