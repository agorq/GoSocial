package store

import (
	"context"
	"errors"

	"github.com/agorq/social/internal/models"
)

var (
	ErrNotFound = errors.New("resource not found")
)

type Storage struct {
	Posts interface {
		Create(context.Context, *models.Post) error
		GetByID(context.Context, int64) (*models.Post, error)
	}
	Users interface {
		Create(context.Context, *models.User) error
	}
}
