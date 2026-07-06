package usecase_test

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"app/internal/entity"
	"app/internal/usecase"
	"app/internal/utils"
)

func TestRegisterUseCase(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockRepo := &MockUserRepository{
			EmailExistsFunc: func(email string) (bool, error) {
				return false, nil
			},
			CreateFunc: func(user *entity.User) (int, error) {
				return 1, nil
			},
			GetByIDFunc: func(id int) (*entity.User, error) {
				return &entity.User{
					ID:    1,
					Name:  "Alice",
					Email: "alice@example.com",
				}, nil
			},
		}

		uc := usecase.NewUsecase(mockRepo, nil, nil)
		user, err := uc.Register(entity.RegisterRequest{
			Name:     "Alice",
			Email:    "alice@example.com",
			Password: "password123",
		})
		if err != nil {
			t.Fatalf("Expected nil error, got: %v", err)
		}
		if user.ID != 1 || user.Name != "Alice" || user.Email != "alice@example.com" {
			t.Errorf("Unexpected user values: %+v", user)
		}
	})

	t.Run("ValidationFailure_EmptyName", func(t *testing.T) {
		uc := usecase.NewUsecase(&MockUserRepository{}, nil, nil)
		_, err := uc.Register(entity.RegisterRequest{
			Name:     "",
			Email:    "alice@example.com",
			Password: "password123",
		})
		if err == nil || err.Error() != "name, email, and password are required" {
			t.Errorf("Expected registration validation error, got: %v", err)
		}
	})

	t.Run("ValidationFailure_InvalidEmail", func(t *testing.T) {
		uc := usecase.NewUsecase(&MockUserRepository{}, nil, nil)
		_, err := uc.Register(entity.RegisterRequest{
			Name:     "Alice",
			Email:    "not-an-email",
			Password: "password123",
		})
		if err == nil || err.Error() != "invalid email format" {
			t.Errorf("Expected email format validation error, got: %v", err)
		}
	})

	t.Run("ValidationFailure_ShortPassword", func(t *testing.T) {
		uc := usecase.NewUsecase(&MockUserRepository{}, nil, nil)
		_, err := uc.Register(entity.RegisterRequest{
			Name:     "Alice",
			Email:    "alice@example.com",
			Password: "pass",
		})
		if err == nil || err.Error() != "password must be at least 6 characters long" {
			t.Errorf("Expected password length validation error, got: %v", err)
		}
	})

	t.Run("EmailConflict", func(t *testing.T) {
		mockRepo := &MockUserRepository{
			EmailExistsFunc: func(email string) (bool, error) {
				return true, nil
			},
		}
		uc := usecase.NewUsecase(mockRepo, nil, nil)
		_, err := uc.Register(entity.RegisterRequest{
			Name:     "Alice",
			Email:    "alice@example.com",
			Password: "password123",
		})
		if err != usecase.ErrConflict {
			t.Errorf("Expected ErrConflict, got: %v", err)
		}
	})

	t.Run("RepositoryError_EmailExists", func(t *testing.T) {
		mockRepo := &MockUserRepository{
			EmailExistsFunc: func(email string) (bool, error) {
				return false, errors.New("db disconnect")
			},
		}
		uc := usecase.NewUsecase(mockRepo, nil, nil)
		_, err := uc.Register(entity.RegisterRequest{
			Name:     "Alice",
			Email:    "alice@example.com",
			Password: "password123",
		})
		if err == nil || err.Error() != "db disconnect" {
			t.Errorf("Expected db error, got: %v", err)
		}
	})

	t.Run("RepositoryError_Create", func(t *testing.T) {
		mockRepo := &MockUserRepository{
			EmailExistsFunc: func(email string) (bool, error) {
				return false, nil
			},
			CreateFunc: func(user *entity.User) (int, error) {
				return 0, errors.New("insert failed")
			},
		}
		uc := usecase.NewUsecase(mockRepo, nil, nil)
		_, err := uc.Register(entity.RegisterRequest{
			Name:     "Alice",
			Email:    "alice@example.com",
			Password: "password123",
		})
		if err == nil || err.Error() != "insert failed" {
			t.Errorf("Expected insert failed error, got: %v", err)
		}
	})
}

func TestLoginUseCase(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		hash, _ := utils.HashPassword("password123")
		mockRepo := &MockUserRepository{
			GetByEmailFunc: func(email string) (*entity.User, error) {
				return &entity.User{
					ID:           1,
					Name:         "Alice",
					Email:        "alice@example.com",
					PasswordHash: hash,
				}, nil
			},
		}

		uc := usecase.NewUsecase(mockRepo, nil, nil)
		resp, err := uc.Login(entity.LoginRequest{
			Email:    "alice@example.com",
			Password: "password123",
		})
		if err != nil {
			t.Fatalf("Expected nil error, got: %v", err)
		}
		if resp.Token == "" || resp.User.Email != "alice@example.com" {
			t.Errorf("Unexpected token response: %+v", resp)
		}
	})

	t.Run("ValidationFailure", func(t *testing.T) {
		uc := usecase.NewUsecase(&MockUserRepository{}, nil, nil)
		_, err := uc.Login(entity.LoginRequest{
			Email:    "",
			Password: "password123",
		})
		if err == nil || err.Error() != "email and password are required" {
			t.Errorf("Expected empty fields validation error, got: %v", err)
		}
	})

	t.Run("UserNotFound", func(t *testing.T) {
		mockRepo := &MockUserRepository{
			GetByEmailFunc: func(email string) (*entity.User, error) {
				return nil, sql.ErrNoRows
			},
		}
		uc := usecase.NewUsecase(mockRepo, nil, nil)
		_, err := uc.Login(entity.LoginRequest{
			Email:    "unknown@example.com",
			Password: "password123",
		})
		if err != usecase.ErrUnauthorized {
			t.Errorf("Expected ErrUnauthorized, got: %v", err)
		}
	})

	t.Run("RepositoryError_GetByEmail", func(t *testing.T) {
		mockRepo := &MockUserRepository{
			GetByEmailFunc: func(email string) (*entity.User, error) {
				return nil, errors.New("read timeout")
			},
		}
		uc := usecase.NewUsecase(mockRepo, nil, nil)
		_, err := uc.Login(entity.LoginRequest{
			Email:    "alice@example.com",
			Password: "password123",
		})
		if err == nil || err.Error() != "read timeout" {
			t.Errorf("Expected read timeout error, got: %v", err)
		}
	})

	t.Run("IncorrectPassword", func(t *testing.T) {
		mockRepo := &MockUserRepository{
			GetByEmailFunc: func(email string) (*entity.User, error) {
				return &entity.User{
					ID:           1,
					Email:        "alice@example.com",
					PasswordHash: "$2a$10$U7vN3o/Vd6m5C.3p.8tY.uH6L43J5G5hBv3yZ8m5c/Q8uXGfV9b5G", // hash of password123
				}, nil
			},
		}
		uc := usecase.NewUsecase(mockRepo, nil, nil)
		_, err := uc.Login(entity.LoginRequest{
			Email:    "alice@example.com",
			Password: "wrongpassword",
		})
		if err != usecase.ErrUnauthorized {
			t.Errorf("Expected ErrUnauthorized, got: %v", err)
		}
	})
}

func TestCreatePostUseCase(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockRepo := &MockPostRepository{
			CreateFunc: func(post *entity.BlogPost) (int, error) {
				return 10, nil
			},
			GetByIDFunc: func(id int) (*entity.BlogPost, error) {
				return &entity.BlogPost{
					ID:       10,
					Title:    "Hello",
					Content:  "World",
					AuthorID: 1,
				}, nil
			},
		}

		uc := usecase.NewUsecase(nil, mockRepo, nil)
		post, err := uc.CreatePost(entity.CreatePostRequest{
			Title:   "Hello",
			Content: "World",
		}, 1)
		if err != nil {
			t.Fatalf("Expected nil error, got: %v", err)
		}
		if post.ID != 10 || post.Title != "Hello" || post.AuthorID != 1 {
			t.Errorf("Unexpected post values: %+v", post)
		}
	})

	t.Run("ValidationFailure", func(t *testing.T) {
		uc := usecase.NewUsecase(nil, &MockPostRepository{}, nil)
		_, err := uc.CreatePost(entity.CreatePostRequest{
			Title:   "",
			Content: "World",
		}, 1)
		if err == nil || err.Error() != "title and content are required" {
			t.Errorf("Expected fields required validation error, got: %v", err)
		}
	})

	t.Run("RepositoryError_Create", func(t *testing.T) {
		mockRepo := &MockPostRepository{
			CreateFunc: func(post *entity.BlogPost) (int, error) {
				return 0, errors.New("db error")
			},
		}
		uc := usecase.NewUsecase(nil, mockRepo, nil)
		_, err := uc.CreatePost(entity.CreatePostRequest{
			Title:   "Hello",
			Content: "World",
		}, 1)
		if err == nil || err.Error() != "db error" {
			t.Errorf("Expected repository error, got: %v", err)
		}
	})
}

func TestGetPostUseCase(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockRepo := &MockPostRepository{
			GetByIDFunc: func(id int) (*entity.BlogPost, error) {
				return &entity.BlogPost{
					ID:    5,
					Title: "Some Post",
				}, nil
			},
		}
		uc := usecase.NewUsecase(nil, mockRepo, nil)
		post, err := uc.GetPost(5)
		if err != nil {
			t.Fatalf("Expected nil error, got: %v", err)
		}
		if post.ID != 5 || post.Title != "Some Post" {
			t.Errorf("Unexpected values: %+v", post)
		}
	})

	t.Run("PostNotFound", func(t *testing.T) {
		mockRepo := &MockPostRepository{
			GetByIDFunc: func(id int) (*entity.BlogPost, error) {
				return nil, sql.ErrNoRows
			},
		}
		uc := usecase.NewUsecase(nil, mockRepo, nil)
		_, err := uc.GetPost(99)
		if err != usecase.ErrNotFound {
			t.Errorf("Expected ErrNotFound, got: %v", err)
		}
	})

	t.Run("RepositoryError", func(t *testing.T) {
		mockRepo := &MockPostRepository{
			GetByIDFunc: func(id int) (*entity.BlogPost, error) {
				return nil, errors.New("query timed out")
			},
		}
		uc := usecase.NewUsecase(nil, mockRepo, nil)
		_, err := uc.GetPost(5)
		if err == nil || err.Error() != "query timed out" {
			t.Errorf("Expected db error, got: %v", err)
		}
	})
}

func TestListPostsUseCase(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockRepo := &MockPostRepository{
			ListAllFunc: func() ([]entity.BlogPost, error) {
				return []entity.BlogPost{
					{ID: 1, Title: "Post 1"},
					{ID: 2, Title: "Post 2"},
				}, nil
			},
		}
		uc := usecase.NewUsecase(nil, mockRepo, nil)
		posts, err := uc.ListPosts()
		if err != nil {
			t.Fatalf("Expected nil error, got: %v", err)
		}
		if len(posts) != 2 || posts[0].ID != 1 {
			t.Errorf("Unexpected slice size or data: %+v", posts)
		}
	})

	t.Run("RepositoryError", func(t *testing.T) {
		mockRepo := &MockPostRepository{
			ListAllFunc: func() ([]entity.BlogPost, error) {
				return nil, errors.New("internal query error")
			},
		}
		uc := usecase.NewUsecase(nil, mockRepo, nil)
		_, err := uc.ListPosts()
		if err == nil || err.Error() != "internal query error" {
			t.Errorf("Expected query error, got: %v", err)
		}
	})
}

func TestUpdatePostUseCase(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		title := "Old Title"
		mockRepo := &MockPostRepository{
			GetByIDFunc: func(id int) (*entity.BlogPost, error) {
				return &entity.BlogPost{
					ID:       10,
					Title:    title,
					Content:  "Old Content",
					AuthorID: 100,
				}, nil
			},
			UpdateFunc: func(post *entity.BlogPost) error {
				title = post.Title
				return nil
			},
		}

		uc := usecase.NewUsecase(nil, mockRepo, nil)
		post, err := uc.UpdatePost(10, entity.CreatePostRequest{
			Title:   "New Title",
			Content: "New Content",
		}, 100)
		if err != nil {
			t.Fatalf("Expected nil error, got: %v", err)
		}
		if post.Title != "New Title" {
			t.Errorf("Unexpected title update: %+v", post)
		}
	})

	t.Run("ValidationFailure", func(t *testing.T) {
		uc := usecase.NewUsecase(nil, &MockPostRepository{}, nil)
		_, err := uc.UpdatePost(10, entity.CreatePostRequest{
			Title:   "",
			Content: "New Content",
		}, 100)
		if err == nil || err.Error() != "title and content are required" {
			t.Errorf("Expected validation error, got: %v", err)
		}
	})

	t.Run("PostNotFound", func(t *testing.T) {
		mockRepo := &MockPostRepository{
			GetByIDFunc: func(id int) (*entity.BlogPost, error) {
				return nil, sql.ErrNoRows
			},
		}
		uc := usecase.NewUsecase(nil, mockRepo, nil)
		_, err := uc.UpdatePost(10, entity.CreatePostRequest{
			Title:   "New Title",
			Content: "New Content",
		}, 100)
		if err != usecase.ErrNotFound {
			t.Errorf("Expected ErrNotFound, got: %v", err)
		}
	})

	t.Run("GetPost_RepositoryError", func(t *testing.T) {
		mockRepo := &MockPostRepository{
			GetByIDFunc: func(id int) (*entity.BlogPost, error) {
				return nil, errors.New("db disconnect")
			},
		}
		uc := usecase.NewUsecase(nil, mockRepo, nil)
		_, err := uc.UpdatePost(10, entity.CreatePostRequest{
			Title:   "New Title",
			Content: "New Content",
		}, 100)
		if err == nil || err.Error() != "db disconnect" {
			t.Errorf("Expected query error, got: %v", err)
		}
	})

	t.Run("Forbidden_NotAuthor", func(t *testing.T) {
		mockRepo := &MockPostRepository{
			GetByIDFunc: func(id int) (*entity.BlogPost, error) {
				return &entity.BlogPost{
					ID:       10,
					AuthorID: 100, // Author ID is 100
				}, nil
			},
		}
		uc := usecase.NewUsecase(nil, mockRepo, nil)
		_, err := uc.UpdatePost(10, entity.CreatePostRequest{
			Title:   "New Title",
			Content: "New Content",
		}, 200) // User updating is 200 (mismatch)
		if err != usecase.ErrForbidden {
			t.Errorf("Expected ErrForbidden, got: %v", err)
		}
	})

	t.Run("Update_RepositoryError", func(t *testing.T) {
		mockRepo := &MockPostRepository{
			GetByIDFunc: func(id int) (*entity.BlogPost, error) {
				return &entity.BlogPost{
					ID:       10,
					AuthorID: 100,
				}, nil
			},
			UpdateFunc: func(post *entity.BlogPost) error {
				return errors.New("update statement failed")
			},
		}
		uc := usecase.NewUsecase(nil, mockRepo, nil)
		_, err := uc.UpdatePost(10, entity.CreatePostRequest{
			Title:   "New Title",
			Content: "New Content",
		}, 100)
		if err == nil || err.Error() != "update statement failed" {
			t.Errorf("Expected write statement failure, got: %v", err)
		}
	})
}

func TestDeletePostUseCase(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockRepo := &MockPostRepository{
			GetByIDFunc: func(id int) (*entity.BlogPost, error) {
				return &entity.BlogPost{
					ID:       10,
					AuthorID: 100,
				}, nil
			},
			DeleteFunc: func(id int) error {
				return nil
			},
		}
		uc := usecase.NewUsecase(nil, mockRepo, nil)
		err := uc.DeletePost(10, 100)
		if err != nil {
			t.Fatalf("Expected nil error, got: %v", err)
		}
	})

	t.Run("PostNotFound", func(t *testing.T) {
		mockRepo := &MockPostRepository{
			GetByIDFunc: func(id int) (*entity.BlogPost, error) {
				return nil, sql.ErrNoRows
			},
		}
		uc := usecase.NewUsecase(nil, mockRepo, nil)
		err := uc.DeletePost(10, 100)
		if err != usecase.ErrNotFound {
			t.Errorf("Expected ErrNotFound, got: %v", err)
		}
	})

	t.Run("GetPost_RepositoryError", func(t *testing.T) {
		mockRepo := &MockPostRepository{
			GetByIDFunc: func(id int) (*entity.BlogPost, error) {
				return nil, errors.New("query err")
			},
		}
		uc := usecase.NewUsecase(nil, mockRepo, nil)
		err := uc.DeletePost(10, 100)
		if err == nil || err.Error() != "query err" {
			t.Errorf("Expected repository error, got: %v", err)
		}
	})

	t.Run("Forbidden_NotAuthor", func(t *testing.T) {
		mockRepo := &MockPostRepository{
			GetByIDFunc: func(id int) (*entity.BlogPost, error) {
				return &entity.BlogPost{
					ID:       10,
					AuthorID: 100,
				}, nil
			},
		}
		uc := usecase.NewUsecase(nil, mockRepo, nil)
		err := uc.DeletePost(10, 200) // 200 attempting delete on post authored by 100
		if err != usecase.ErrForbidden {
			t.Errorf("Expected ErrForbidden, got: %v", err)
		}
	})
}

func TestAddCommentUseCase(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockPostRepo := &MockPostRepository{
			PostExistsFunc: func(id int) (bool, error) {
				return true, nil
			},
		}
		mockCommentRepo := &MockCommentRepository{
			CreateFunc: func(comment *entity.Comment) (int, error) {
				return 50, nil
			},
			GetByIDFunc: func(id int) (*entity.Comment, error) {
				return &entity.Comment{
					ID:         50,
					PostID:     1,
					AuthorName: "Bob",
					Content:    "Hey!",
					CreatedAt:  time.Now(),
				}, nil
			},
		}

		uc := usecase.NewUsecase(nil, mockPostRepo, mockCommentRepo)
		comment, err := uc.AddComment(1, entity.CreateCommentRequest{
			AuthorName: "Bob",
			Content:    "Hey!",
		})
		if err != nil {
			t.Fatalf("Expected nil error, got: %v", err)
		}
		if comment.ID != 50 || comment.AuthorName != "Bob" {
			t.Errorf("Unexpected comment output: %+v", comment)
		}
	})

	t.Run("ValidationFailure", func(t *testing.T) {
		uc := usecase.NewUsecase(nil, &MockPostRepository{}, &MockCommentRepository{})
		_, err := uc.AddComment(1, entity.CreateCommentRequest{
			AuthorName: "",
			Content:    "Hey!",
		})
		if err == nil || err.Error() != "author name and content are required" {
			t.Errorf("Expected validation error, got: %v", err)
		}
	})

	t.Run("PostExists_RepositoryError", func(t *testing.T) {
		mockPostRepo := &MockPostRepository{
			PostExistsFunc: func(id int) (bool, error) {
				return false, errors.New("read fail")
			},
		}
		uc := usecase.NewUsecase(nil, mockPostRepo, &MockCommentRepository{})
		_, err := uc.AddComment(1, entity.CreateCommentRequest{
			AuthorName: "Bob",
			Content:    "Hey!",
		})
		if err == nil || err.Error() != "read fail" {
			t.Errorf("Expected db error, got: %v", err)
		}
	})

	t.Run("PostNotFound", func(t *testing.T) {
		mockPostRepo := &MockPostRepository{
			PostExistsFunc: func(id int) (bool, error) {
				return false, nil // Post does not exist
			},
		}
		uc := usecase.NewUsecase(nil, mockPostRepo, &MockCommentRepository{})
		_, err := uc.AddComment(1, entity.CreateCommentRequest{
			AuthorName: "Bob",
			Content:    "Hey!",
		})
		if err != usecase.ErrNotFound {
			t.Errorf("Expected ErrNotFound, got: %v", err)
		}
	})

	t.Run("CreateComment_RepositoryError", func(t *testing.T) {
		mockPostRepo := &MockPostRepository{
			PostExistsFunc: func(id int) (bool, error) {
				return true, nil
			},
		}
		mockCommentRepo := &MockCommentRepository{
			CreateFunc: func(comment *entity.Comment) (int, error) {
				return 0, errors.New("insert comment error")
			},
		}
		uc := usecase.NewUsecase(nil, mockPostRepo, mockCommentRepo)
		_, err := uc.AddComment(1, entity.CreateCommentRequest{
			AuthorName: "Bob",
			Content:    "Hey!",
		})
		if err == nil || err.Error() != "insert comment error" {
			t.Errorf("Expected insert comment error, got: %v", err)
		}
	})
}

func TestListCommentsUseCase(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockPostRepo := &MockPostRepository{
			PostExistsFunc: func(id int) (bool, error) {
				return true, nil
			},
		}
		mockCommentRepo := &MockCommentRepository{
			GetByPostIDFunc: func(postID int) ([]entity.Comment, error) {
				return []entity.Comment{
					{ID: 1, Content: "Comment 1"},
					{ID: 2, Content: "Comment 2"},
				}, nil
			},
		}
		uc := usecase.NewUsecase(nil, mockPostRepo, mockCommentRepo)
		comments, err := uc.ListComments(10)
		if err != nil {
			t.Fatalf("Expected nil error, got: %v", err)
		}
		if len(comments) != 2 || comments[0].ID != 1 {
			t.Errorf("Unexpected comments list values: %+v", comments)
		}
	})

	t.Run("PostExists_RepositoryError", func(t *testing.T) {
		mockPostRepo := &MockPostRepository{
			PostExistsFunc: func(id int) (bool, error) {
				return false, errors.New("read error")
			},
		}
		uc := usecase.NewUsecase(nil, mockPostRepo, &MockCommentRepository{})
		_, err := uc.ListComments(10)
		if err == nil || err.Error() != "read error" {
			t.Errorf("Expected read error, got: %v", err)
		}
	})

	t.Run("PostNotFound", func(t *testing.T) {
		mockPostRepo := &MockPostRepository{
			PostExistsFunc: func(id int) (bool, error) {
				return false, nil // Post does not exist
			},
		}
		uc := usecase.NewUsecase(nil, mockPostRepo, &MockCommentRepository{})
		_, err := uc.ListComments(10)
		if err != usecase.ErrNotFound {
			t.Errorf("Expected ErrNotFound, got: %v", err)
		}
	})
}
