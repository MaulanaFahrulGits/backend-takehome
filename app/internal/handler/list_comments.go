package handler

import "net/http"

func (h *handler) listComments(w http.ResponseWriter, r *http.Request, postID int) {
	comments, err := h.usecase.ListComments(postID)
	if err != nil {
		h.handleError(w, err)
		return
	}
	sendJSON(w, http.StatusOK, comments)
}
