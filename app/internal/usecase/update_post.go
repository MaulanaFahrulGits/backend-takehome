package usecase

import (
	"database/sql"
	"errors"
	"strings"

	"app/internal/entity"
)

// UpdatePost handles updating a blog post
func (u usecase) UpdatePost(id int, req entity.CreatePostRequest, userID int) (*entity.BlogPost, error) {
	req.Title = strings.TrimSpace(req.Title)
	req.Content = strings.TrimSpace(req.Content)

	if req.Title == "" || req.Content == "" {
		return nil, errors.New("title and content are required")
	}

	post, err := u.postRepo.GetByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if post.AuthorID != userID {
		return nil, ErrForbidden
	}

	post.Title = req.Title
	post.Content = req.Content

	err = u.postRepo.Update(post)
	if err != nil {
		return nil, err
	}

	return u.postRepo.GetByID(id)
}
