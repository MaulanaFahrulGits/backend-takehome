package repository

import (
	"database/sql"
	"errors"

	"app/internal/entity"
)

// CommentRepository handles database operations for comments
type CommentRepository interface {
	GetByPostID(postID int) ([]entity.Comment, error)
	Create(comment *entity.Comment) (int, error)
	GetByID(id int) (*entity.Comment, error)
}

type mysqlCommentRepository struct {
	db *sql.DB
}

// NewCommentRepository creates a new CommentRepository instance
func NewCommentRepository(db *sql.DB) CommentRepository {
	return &mysqlCommentRepository{db: db}
}

func (r *mysqlCommentRepository) GetByPostID(postID int) ([]entity.Comment, error) {
	query := "SELECT id, post_id, author_name, content, created_at FROM comments WHERE post_id = ? ORDER BY created_at ASC"
	rows, err := r.db.Query(query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	comments := make([]entity.Comment, 0)
	for rows.Next() {
		var comment entity.Comment
		err = rows.Scan(&comment.ID, &comment.PostID, &comment.AuthorName, &comment.Content, &comment.CreatedAt)
		if err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}
	return comments, nil
}

func (r *mysqlCommentRepository) Create(comment *entity.Comment) (int, error) {
	query := "INSERT INTO comments (post_id, author_name, content) VALUES (?, ?, ?)"
	res, err := r.db.Exec(query, comment.PostID, comment.AuthorName, comment.Content)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return int(id), err
}

func (r *mysqlCommentRepository) GetByID(id int) (*entity.Comment, error) {
	var comment entity.Comment
	query := "SELECT id, post_id, author_name, content, created_at FROM comments WHERE id = ?"
	err := r.db.QueryRow(query, id).Scan(&comment.ID, &comment.PostID, &comment.AuthorName, &comment.Content, &comment.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("comment not found")
		}
		return nil, err
	}
	return &comment, nil
}
