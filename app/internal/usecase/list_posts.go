package usecase

import (
	"app/internal/entity"
)

// ListPosts handles listing all blog posts
func (u usecase) ListPosts() ([]entity.BlogPost, error) {
	return u.postRepo.ListAll()
}
