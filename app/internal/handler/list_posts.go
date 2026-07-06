package handler

import "net/http"

func (h *handler) listPosts(w http.ResponseWriter, r *http.Request) {
	posts, err := h.usecase.ListPosts()
	if err != nil {
		h.handleError(w, err)
		return
	}
	sendJSON(w, http.StatusOK, posts)
}
