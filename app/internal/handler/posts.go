package handler

import (
	"net/http"
	"strconv"
	"strings"

	"app/internal/middleware"
)

// Posts handles routing for /posts and /posts/
func (h *handler) Posts(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/posts")
	path = strings.Trim(path, "/")

	if path == "" {
		switch r.Method {
		case http.MethodGet:
			h.listPosts(w, r)
		case http.MethodPost:
			middleware.AuthMiddleware(http.HandlerFunc(h.createPost)).ServeHTTP(w, r)
		default:
			sendError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}

	parts := strings.Split(path, "/")
	if len(parts) == 1 {
		postID, err := strconv.Atoi(parts[0])
		if err != nil {
			sendError(w, http.StatusBadRequest, "Invalid post ID")
			return
		}

		switch r.Method {
		case http.MethodGet:
			h.getPost(w, r, postID)
		case http.MethodPut:
			middleware.AuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				h.updatePost(w, r, postID)
			})).ServeHTTP(w, r)
		case http.MethodDelete:
			middleware.AuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				h.deletePost(w, r, postID)
			})).ServeHTTP(w, r)
		default:
			sendError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}

	if len(parts) == 2 && parts[1] == "comments" {
		postID, err := strconv.Atoi(parts[0])
		if err != nil {
			sendError(w, http.StatusBadRequest, "Invalid post ID")
			return
		}

		switch r.Method {
		case http.MethodGet:
			h.listComments(w, r, postID)
		case http.MethodPost:
			h.addComment(w, r, postID)
		default:
			sendError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}

	sendError(w, http.StatusNotFound, "Resource not found")
}
