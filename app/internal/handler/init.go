package handler

import (
	"app/internal/entity"
)

// Usecase defines the interface that the HTTP handler expects from the business layer
type Usecase interface {
	Register(req entity.RegisterRequest) (*entity.User, error)
	Login(req entity.LoginRequest) (*entity.AuthResponse, error)
	CreatePost(req entity.CreatePostRequest, authorID int) (*entity.BlogPost, error)
	GetPost(id int) (*entity.BlogPost, error)
	ListPosts() ([]entity.BlogPost, error)
	UpdatePost(id int, req entity.CreatePostRequest, userID int) (*entity.BlogPost, error)
	DeletePost(id int, userID int) error
	AddComment(postID int, req entity.CreateCommentRequest) (*entity.Comment, error)
	ListComments(postID int) ([]entity.Comment, error)
}

type handler struct {
	usecase Usecase
}

// NewHandler creates a new HTTP handler instance injecting the usecase dependency
func NewHandler(usecase Usecase) *handler {
	return &handler{
		usecase: usecase,
	}
}
