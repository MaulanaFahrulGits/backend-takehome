package usecase

import (
	"database/sql"

	"app/internal/entity"
)

// GetPost handles retrieving a single blog post
func (u usecase) GetPost(id int) (*entity.BlogPost, error) {
	post, err := u.postRepo.GetByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return post, nil
}
