package handler

import (
	"encoding/json"
	"net/http"

	"app/internal/middleware"
	"app/internal/entity"
)

func (h *handler) createPost(w http.ResponseWriter, r *http.Request) {
	authorID, ok := r.Context().Value(middleware.UserIDKey).(int)
	if !ok {
		sendError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req entity.CreatePostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	post, err := h.usecase.CreatePost(req, authorID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	sendJSON(w, http.StatusCreated, post)
}
