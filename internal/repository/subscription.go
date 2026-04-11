package repository

import (
	"context"
	"database/sql"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, email string, repo string) error {

	_, err := r.db.ExecContext(ctx, `INSERT INTO subscriptions (repository, email)
	VALUES ($1, $2)`,
		repo, email,
	)
	return err

}
