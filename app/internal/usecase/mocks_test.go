package usecase_test

import (
	"app/internal/entity"
)

type MockUserRepository struct {
	GetByEmailFunc  func(email string) (*entity.User, error)
	GetByIDFunc     func(id int) (*entity.User, error)
	CreateFunc      func(user *entity.User) (int, error)
	EmailExistsFunc func(email string) (bool, error)
}

func (m *MockUserRepository) GetByEmail(email string) (*entity.User, error) {
	return m.GetByEmailFunc(email)
}

func (m *MockUserRepository) GetByID(id int) (*entity.User, error) {
	return m.GetByIDFunc(id)
}

func (m *MockUserRepository) Create(user *entity.User) (int, error) {
	return m.CreateFunc(user)
}

func (m *MockUserRepository) EmailExists(email string) (bool, error) {
	return m.EmailExistsFunc(email)
}

type MockPostRepository struct {
	GetByIDFunc    func(id int) (*entity.BlogPost, error)
	ListAllFunc    func() ([]entity.BlogPost, error)
	CreateFunc     func(post *entity.BlogPost) (int, error)
	UpdateFunc     func(post *entity.BlogPost) error
	DeleteFunc     func(id int) error
	PostExistsFunc func(id int) (bool, error)
}

func (m *MockPostRepository) GetByID(id int) (*entity.BlogPost, error) {
	return m.GetByIDFunc(id)
}

func (m *MockPostRepository) ListAll() ([]entity.BlogPost, error) {
	return m.ListAllFunc()
}

func (m *MockPostRepository) Create(post *entity.BlogPost) (int, error) {
	return m.CreateFunc(post)
}

func (m *MockPostRepository) Update(post *entity.BlogPost) error {
	return m.UpdateFunc(post)
}

func (m *MockPostRepository) Delete(id int) error {
	return m.DeleteFunc(id)
}

func (m *MockPostRepository) PostExists(id int) (bool, error) {
	return m.PostExistsFunc(id)
}

type MockCommentRepository struct {
	GetByPostIDFunc func(postID int) ([]entity.Comment, error)
	CreateFunc      func(comment *entity.Comment) (int, error)
	GetByIDFunc     func(id int) (*entity.Comment, error)
}

func (m *MockCommentRepository) GetByPostID(postID int) ([]entity.Comment, error) {
	return m.GetByPostIDFunc(postID)
}

func (m *MockCommentRepository) Create(comment *entity.Comment) (int, error) {
	return m.CreateFunc(comment)
}

func (m *MockCommentRepository) GetByID(id int) (*entity.Comment, error) {
	return m.GetByIDFunc(id)
}
