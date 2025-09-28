package postgres

import (
	"database/sql"

	store "github.com/agorq/social/internal/repositories"
)

func NewStorage(db *sql.DB) store.Storage {
	return store.Storage{
		Posts: &PostStore{db},
		Users: &UserStore{db},
	}
}
