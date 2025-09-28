package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/agorq/social/internal/models"
	store "github.com/agorq/social/internal/repositories"
	"github.com/lib/pq"
)

type PostStore struct {
	db *sql.DB
}

func (s *PostStore) Create(ctx context.Context, post *models.Post) error {
	query := `
		INSERT INTO posts (user_id, content, title, tags)
		VALUES ($1, $2, $3, $4) RETURNING id, created, updated
	`

	err := s.db.QueryRowContext(
		ctx,
		query,
		post.UserID,
		post.Content,
		post.Title,
		pq.Array(post.Tags),
	).Scan(
		&post.ID,
		&post.Created,
		&post.Updated,
	)

	if err != nil {
		return err
	}

	return nil
}

func (s *PostStore) GetByID(ctx context.Context, postID int64) (*models.Post, error) {
	query := `
		SELECT id, user_id, title, content, tags, created, updated 
		FROM posts
		WHERE id = $1
		LIMIT 1;
	`

	var res models.Post
	err := s.db.QueryRowContext(
		ctx,
		query,
		postID,
	).Scan(
		&res.ID,
		&res.UserID,
		&res.Title,
		&res.Content,
		pq.Array(&res.Tags),
		&res.Created,
		&res.Updated,
	)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, store.ErrNotFound
		default:
			return nil, err
		}
	}

	return &res, nil
}
