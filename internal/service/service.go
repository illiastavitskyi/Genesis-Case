package service

import (
	"context"
	"errors"
	"log"
	"se-case/domain"
	"se-case/internal/githubapi"
	"strings"

	"github.com/google/uuid"
)

var ErrInvalidData = errors.New("error invalid data")
var ErrRepositoryNotFound = errors.New("error repository with release not found")
var TokenNotFound = errors.New("error token not found")

type SubscriptionRepository interface {
	Create(ctx context.Context, email string, repo string) (int, error)
	Confirm(ctx context.Context, id int) error
	Delete(ctx context.Context, id int) error
	CreateToken(ctx context.Context, token string, id int) error
	GetByToken(ctx context.Context, token string) (domain.Token, error)
	GetAllByEmail(ctx context.Context, email string) ([]domain.Subscription, error)
}

type GithubClient interface {
	GetLastData(owner, repo string) (*githubapi.Release, error)
}

type Service struct {
	repo         SubscriptionRepository
	githubClient GithubClient
}

func NewService(repo SubscriptionRepository, githubClient GithubClient) *Service {
	return &Service{
		repo:         repo,
		githubClient: githubClient,
	}
}

func (s *Service) Subsrcibe(ctx context.Context, email string, repo string) error {

	parts := strings.Split(repo, "/")
	if len(parts) != 2 {
		return ErrInvalidData

	}
	owner := parts[0]
	repos := parts[1]
	if owner == "" || repos == "" {
		return ErrInvalidData
	}

	release, err := s.githubClient.GetLastData(owner, repos)

	if err != nil {
		log.Println(err)
		return err
	}

	if release == nil {
		return ErrRepositoryNotFound
	}

	log.Println("repository with release found, you subscribed!!")

	id, err := s.repo.Create(ctx, email, repo)
	if err != nil {
		return err
	}

	token := uuid.New().String()
	return s.repo.CreateToken(ctx, token, id)

}

func (s *Service) ConfirmSubscription(ctx context.Context, token string) error {
	tk, err := s.repo.GetByToken(ctx, token)

	if err != nil {
		return TokenNotFound
	}

	return s.repo.Confirm(ctx, tk.SubscriptionID)
}

func (s *Service) Unsubscribe(ctx context.Context, token string) error {
	tk, err := s.repo.GetByToken(ctx, token)
	if err != nil {
		return TokenNotFound
	}

	return s.repo.Delete(ctx, tk.SubscriptionID)

}

func (s *Service) GetAllSubscriptions(ctx context.Context, email string) ([]domain.Subscription, error) {

	return s.repo.GetAllByEmail(ctx, email)
}
