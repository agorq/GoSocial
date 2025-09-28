package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/agorq/social/internal/models"
	store "github.com/agorq/social/internal/repositories"
)

type CommentStore struct {
	db *sql.DB
}

func (s *CommentStore) Create(ctx context.Context, comment *models.Comment) error {
	query := `
		INSERT INTO comments (post_id, user_id, content)
		VALUES ($1, $2, $3) RETURNING id, created, updated
	`

	err := s.db.QueryRowContext(
		ctx,
		query,
		comment.PostID,
		comment.UserID,
		comment.Content,
	).Scan(
		&comment.ID,
		&comment.Created,
	)

	if err != nil {
		return err
	}

	return nil
}

func (s *CommentStore) GetByID(ctx context.Context, commentID int64) (*models.Comment, error) {
	query := `
		SELECT id, post_id, user_id, content, created 
		FROM comments
		WHERE id = $1
		LIMIT 1;
	`

	var res models.Comment
	err := s.db.QueryRowContext(
		ctx,
		query,
		commentID,
	).Scan(
		&res.ID,
		&res.PostID,
		&res.UserID,
		&res.Content,
		&res.Created,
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

func (s *CommentStore) GetByPostID(ctx context.Context, postID int64) ([]*models.Comment, error) {
	query := `
		SELECT id, post_id, user_id, content, created
		FROM comments
		WHERE post_id = $1
		ORDER BY created DESC;
	`

	rows, err := s.db.QueryContext(ctx, query, postID)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, store.ErrNotFound
		default:
			return nil, err
		}
	}
	defer rows.Close()

	var comments []*models.Comment
	for rows.Next() {
		var res models.Comment
		err := rows.Scan(
			&res.ID,
			&res.PostID,
			&res.UserID,
			&res.Content,
			&res.Created,
		)
		if err != nil {
			return nil, err
		}
		comments = append(comments, &res)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}
	return comments, nil
}
