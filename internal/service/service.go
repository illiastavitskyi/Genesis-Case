package service

import (
	"context"
	"se-case/domain"
)

type SubscriptionRepository interface {
	Create(ctx context.Context, email, repo string) error
	Confirm(ctx context.Context, id int) error
	Delete(ctx context.Context, email, repo string) error
	CreateToken(ctx context.Context, token string, id int) error
	GetByToken(ctx context.Context, token string) (domain.Token, error)
	GetAllByEmail(ctx context.Context, email string) ([]domain.Subscription, error)
}

type Service struct {
	repo SubscriptionRepository
}

func Create(repo SubscriptionRepository) *Service {
	return &Service{
		repo: repo,
	}

}
