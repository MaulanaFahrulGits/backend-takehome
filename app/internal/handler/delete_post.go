package handler

import (
	"net/http"

	"app/internal/middleware"
)

func (h *handler) deletePost(w http.ResponseWriter, r *http.Request, postID int) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int)
	if !ok {
		sendError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	err := h.usecase.DeletePost(postID, userID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	sendJSON(w, http.StatusOK, map[string]string{"message": "Post deleted successfully"})
}
