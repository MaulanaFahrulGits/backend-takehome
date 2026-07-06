package repository

import (
	"database/sql"

	"app/internal/entity"
)

// UserRepository handles database operations for users
type UserRepository interface {
	GetByEmail(email string) (*entity.User, error)
	GetByID(id int) (*entity.User, error)
	Create(user *entity.User) (int, error)
	EmailExists(email string) (bool, error)
}

type mysqlUserRepository struct {
	db *sql.DB
}

// NewUserRepository creates a new UserRepository instance
func NewUserRepository(db *sql.DB) UserRepository {
	return &mysqlUserRepository{db: db}
}

func (r *mysqlUserRepository) GetByEmail(email string) (*entity.User, error) {
	var user entity.User
	query := "SELECT id, name, email, password_hash, created_at, updated_at FROM users WHERE email = ?"
	err := r.db.QueryRow(query, email).Scan(&user.ID, &user.Name, &user.Email, &user.PasswordHash, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *mysqlUserRepository) GetByID(id int) (*entity.User, error) {
	var user entity.User
	query := "SELECT id, name, email, created_at, updated_at FROM users WHERE id = ?"
	err := r.db.QueryRow(query, id).Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *mysqlUserRepository) Create(user *entity.User) (int, error) {
	query := "INSERT INTO users (name, email, password_hash) VALUES (?, ?, ?)"
	res, err := r.db.Exec(query, user.Name, user.Email, user.PasswordHash)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return int(id), err
}

func (r *mysqlUserRepository) EmailExists(email string) (bool, error) {
	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM users WHERE email = ?)"
	err := r.db.QueryRow(query, email).Scan(&exists)
	return exists, err
}
