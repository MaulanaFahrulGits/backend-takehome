package usecase

import (
	"app/internal/entity"
)

// ListComments handles listing comments of a blog post
func (u usecase) ListComments(postID int) ([]entity.Comment, error) {
	exists, err := u.postRepo.PostExists(postID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrNotFound
	}

	return u.commentRepo.GetByPostID(postID)
}
