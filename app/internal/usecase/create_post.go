package usecase

import (
	"errors"
	"strings"

	"app/internal/entity"
)

// CreatePost handles blog post creation business logic
func (u usecase) CreatePost(req entity.CreatePostRequest, authorID int) (*entity.BlogPost, error) {
	req.Title = strings.TrimSpace(req.Title)
	req.Content = strings.TrimSpace(req.Content)

	if req.Title == "" || req.Content == "" {
		return nil, errors.New("title and content are required")
	}

	post := &entity.BlogPost{
		Title:    req.Title,
		Content:  req.Content,
		AuthorID: authorID,
	}

	postID, err := u.postRepo.Create(post)
	if err != nil {
		return nil, err
	}

	return u.postRepo.GetByID(postID)
}
