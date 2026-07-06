package handler

import "net/http"

func (h *handler) getPost(w http.ResponseWriter, r *http.Request, postID int) {
	post, err := h.usecase.GetPost(postID)
	if err != nil {
		h.handleError(w, err)
		return
	}
	sendJSON(w, http.StatusOK, post)
}
