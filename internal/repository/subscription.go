package repository

import (
	"context"
	"database/sql"
)

type SubscriptionRepository struct {
	db *sql.DB
}

func New(db *sql.DB) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

func (r *SubscriptionRepository) Create(ctx context.Context, email string, repo string) error {

	_, err := r.db.ExecContext(ctx, `INSERT INTO subscriptions (repository, email)
	VALUES ($1, $2)`,
		repo, email,
	)
	return err

}

func (r *SubscriptionRepository) Confirm(ctx context.Context, subscriptionID int) error {

	_, err := r.db.ExecContext(ctx, `UPDATE subscriptions SET confirmed = TRUE WHERE id = $1`, subscriptionID)
	return err

}

func (r *SubscriptionRepository) Delete()
