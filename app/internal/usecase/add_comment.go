package usecase

import (
	"errors"
	"strings"

	"app/internal/entity"
)

// AddComment handles adding a comment to a blog post
func (u usecase) AddComment(postID int, req entity.CreateCommentRequest) (*entity.Comment, error) {
	req.AuthorName = strings.TrimSpace(req.AuthorName)
	req.Content = strings.TrimSpace(req.Content)

	if req.AuthorName == "" || req.Content == "" {
		return nil, errors.New("author name and content are required")
	}

	exists, err := u.postRepo.PostExists(postID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrNotFound
	}

	comment := &entity.Comment{
		PostID:     postID,
		AuthorName: req.AuthorName,
		Content:    req.Content,
	}

	commentID, err := u.commentRepo.Create(comment)
	if err != nil {
		return nil, err
	}

	return u.commentRepo.GetByID(commentID)
}
