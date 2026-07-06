package usecase

import (
	"database/sql"
)

// DeletePost handles deleting a blog post
func (u usecase) DeletePost(id int, userID int) error {
	post, err := u.postRepo.GetByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			return ErrNotFound
		}
		return err
	}

	if post.AuthorID != userID {
		return ErrForbidden
	}

	return u.postRepo.Delete(id)
}
