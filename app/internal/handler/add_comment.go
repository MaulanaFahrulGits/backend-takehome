package handler

import (
	"encoding/json"
	"net/http"

	"app/internal/entity"
)

func (h *handler) addComment(w http.ResponseWriter, r *http.Request, postID int) {
	var req entity.CreateCommentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	comment, err := h.usecase.AddComment(postID, req)
	if err != nil {
		h.handleError(w, err)
		return
	}

	sendJSON(w, http.StatusCreated, comment)
}
