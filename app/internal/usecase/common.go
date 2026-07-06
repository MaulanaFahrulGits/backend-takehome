package usecase

import "app/internal/entity"

// UserRepository defines the database operations that the user usecases require
type UserRepository interface {
	GetByEmail(email string) (*entity.User, error)
	GetByID(id int) (*entity.User, error)
	Create(user *entity.User) (int, error)
	EmailExists(email string) (bool, error)
}

// PostRepository defines the database operations that the post usecases require
type PostRepository interface {
	GetByID(id int) (*entity.BlogPost, error)
	ListAll() ([]entity.BlogPost, error)
	Create(post *entity.BlogPost) (int, error)
	Update(post *entity.BlogPost) error
	Delete(id int) error
	PostExists(id int) (bool, error)
}

// CommentRepository defines the database operations that the comment usecases require
type CommentRepository interface {
	GetByPostID(postID int) ([]entity.Comment, error)
	Create(comment *entity.Comment) (int, error)
	GetByID(id int) (*entity.Comment, error)
}
