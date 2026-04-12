package repository

import (
	"context"
	"database/sql"
	"log"
	"se-case/domain"
)

type SubscriptionRepository struct {
	db *sql.DB
}

func NewSubRepository(db *sql.DB) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

func (r *SubscriptionRepository) Create(ctx context.Context, email string, repo string) (int, error) {
	var id int
	err := r.db.QueryRowContext(ctx, `INSERT INTO subscriptions (repository, email)VALUES ($1, $2) RETURNING id`,
		repo, email,
	).Scan(&id)
	return id, err

}

func (r *SubscriptionRepository) Confirm(ctx context.Context, subscriptionID int) error {

	_, err := r.db.ExecContext(ctx, `UPDATE subscriptions SET confirmed = TRUE WHERE id = $1`, subscriptionID)
	return err

}

func (r *SubscriptionRepository) Delete(ctx context.Context, email string, repository string) error {

	_, err := r.db.ExecContext(ctx, `DELETE FROM subscriptions WHERE email = $1 AND repository = $2`,
		email, repository,
	)
	return err

}

func (r *SubscriptionRepository) UpdateLastSeenTag(ctx context.Context, id int, tag string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE subscriptions SET last_seen_tag = $1 WHERE id = $2`,

		tag, id,
	)
	return err
}

func (r *SubscriptionRepository) GetAllActive(ctx context.Context) ([]domain.Subscription, error) {

	rows, err := r.db.QueryContext(ctx, `SELECT id, repository, email, last_seen_tag FROM subscriptions WHERE confirmed = TRUE`)

	if err != nil {
		log.Println(err)
		return nil, err
	}
	defer rows.Close()

	var subs []domain.Subscription

	for rows.Next() {
		var sub domain.Subscription
		err := rows.Scan(&sub.ID, &sub.Repository, &sub.Email, &sub.LastSeenTag)
		if err != nil {
			log.Println(err)
			return nil, err
		}
		subs = append(subs, sub)

	}

	return subs, nil

}

func (r *SubscriptionRepository) GetAllByEmail(ctx context.Context, email string) ([]domain.Subscription, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, repository, email, last_seen_tag FROM subscriptions WHERE email = $1 AND confirmed = TRUE`,
		email,
	)

	if err != nil {
		log.Println(err)
		return nil, err
	}

	defer rows.Close()
	var subs []domain.Subscription

	for rows.Next() {
		var sub domain.Subscription
		err := rows.Scan(&sub.ID, &sub.Repository, &sub.Email, &sub.LastSeenTag)
		if err != nil {
			log.Println(err)
			return nil, err
		}
		subs = append(subs, sub)

	}

	return subs, nil
}

func (r *SubscriptionRepository) CreateToken(ctx context.Context, token string, subscriptionID int) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO tokens (id, subscription_id) VALUES ($1, $2)`,
		token, subscriptionID,
	)
	return err
}

func (r *SubscriptionRepository) GetByToken(ctx context.Context, token string) (domain.Token, error) {
	var t domain.Token
	err := r.db.QueryRowContext(ctx,
		`SELECT id, subscription_id FROM tokens WHERE id = $1`,
		token,
	).Scan(&t.ID, &t.SubscriptionID)
	if err != nil {
		return domain.Token{}, err
	}
	return t, nil
}
