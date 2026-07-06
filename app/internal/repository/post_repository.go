package repository

import (
	"database/sql"

	"app/internal/entity"
)

// PostRepository handles database operations for posts
type PostRepository interface {
	GetByID(id int) (*entity.BlogPost, error)
	ListAll() ([]entity.BlogPost, error)
	Create(post *entity.BlogPost) (int, error)
	Update(post *entity.BlogPost) error
	Delete(id int) error
	PostExists(id int) (bool, error)
}

type mysqlPostRepository struct {
	db *sql.DB
}

// NewPostRepository creates a new PostRepository instance
func NewPostRepository(db *sql.DB) PostRepository {
	return &mysqlPostRepository{db: db}
}

func (r *mysqlPostRepository) GetByID(id int) (*entity.BlogPost, error) {
	var post entity.BlogPost
	query := "SELECT id, title, content, author_id, created_at, updated_at FROM posts WHERE id = ?"
	err := r.db.QueryRow(query, id).Scan(&post.ID, &post.Title, &post.Content, &post.AuthorID, &post.CreatedAt, &post.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &post, nil
}

func (r *mysqlPostRepository) ListAll() ([]entity.BlogPost, error) {
	query := "SELECT id, title, content, author_id, created_at, updated_at FROM posts ORDER BY created_at DESC"
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	posts := make([]entity.BlogPost, 0)
	for rows.Next() {
		var post entity.BlogPost
		err = rows.Scan(&post.ID, &post.Title, &post.Content, &post.AuthorID, &post.CreatedAt, &post.UpdatedAt)
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}
	return posts, nil
}

func (r *mysqlPostRepository) Create(post *entity.BlogPost) (int, error) {
	query := "INSERT INTO posts (title, content, author_id) VALUES (?, ?, ?)"
	res, err := r.db.Exec(query, post.Title, post.Content, post.AuthorID)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return int(id), err
}

func (r *mysqlPostRepository) Update(post *entity.BlogPost) error {
	query := "UPDATE posts SET title = ?, content = ? WHERE id = ?"
	_, err := r.db.Exec(query, post.Title, post.Content, post.ID)
	return err
}

func (r *mysqlPostRepository) Delete(id int) error {
	query := "DELETE FROM posts WHERE id = ?"
	_, err := r.db.Exec(query, id)
	return err
}

func (r *mysqlPostRepository) PostExists(id int) (bool, error) {
	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM posts WHERE id = ?)"
	err := r.db.QueryRow(query, id).Scan(&exists)
	return exists, err
}
