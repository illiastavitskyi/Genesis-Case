package test_service

import (
	"context"
	"errors"
	"testing"

	"se-case/domain"
	"se-case/internal/service"
)

type mocks struct {
	createFn        func(ctx context.Context, email, repo string) (int, error)
	confirmFn       func(ctx context.Context, id int) error
	deleteFn        func(ctx context.Context, id int) error
	createTokenFn   func(ctx context.Context, token string, id int) error
	getByTokenFn    func(ctx context.Context, token string) (domain.Token, error)
	getAllByEmailFn func(ctx context.Context, email string) ([]domain.Subscription, error)
}

func (m *mocks) Create(ctx context.Context, email, repo string) (int, error) {
	return m.createFn(ctx, email, repo)
}
func (m *mocks) Confirm(ctx context.Context, id int) error {
	return m.confirmFn(ctx, id)
}
func (m *mocks) Delete(ctx context.Context, id int) error {
	return m.deleteFn(ctx, id)
}
func (m *mocks) CreateToken(ctx context.Context, token string, id int) error {
	return m.createTokenFn(ctx, token, id)
}
func (m *mocks) GetByToken(ctx context.Context, token string) (domain.Token, error) {
	return m.getByTokenFn(ctx, token)
}
func (m *mocks) GetAllByEmail(ctx context.Context, email string) ([]domain.Subscription, error) {
	return m.getAllByEmailFn(ctx, email)
}

type mockGithub struct {
	getLastDataFn func(owner, repo string) (*domain.Release, error)
}

func (m *mockGithub) GetLastData(owner, repo string) (*domain.Release, error) {
	return m.getLastDataFn(owner, repo)
}

type mockNotifier struct{}

func (m *mockNotifier) SendConfirmation(email, token string) error { return nil }
func (m *mockNotifier) SendRelease(email, repo, tag string) error  { return nil }

func TestSubscribe_InvalidFormat(t *testing.T) {
	svc := service.NewService(nil, nil, nil)
	err := svc.Subsrcibe(context.Background(), "test@gmail.com", "invalidrepo")
	if !errors.Is(err, service.ErrInvalidData) {
		t.Errorf("expected ErrInvalidData, got %v", err)
	}
}

func TestSubscribe_EmptyParts(t *testing.T) {
	svc := service.NewService(nil, nil, nil)
	err := svc.Subsrcibe(context.Background(), "test@gmail.com", "/repo")
	if !errors.Is(err, service.ErrInvalidData) {
		t.Errorf("expected ErrInvalidData, got %v", err)
	}
}

func TestSubscribe_RepoNotFound(t *testing.T) {
	github := &mockGithub{
		getLastDataFn: func(owner, repo string) (*domain.Release, error) {
			return nil, errors.New("not found")
		},
	}
	svc := service.NewService(nil, github, nil)
	err := svc.Subsrcibe(context.Background(), "test@gmail.com", "owner/repo")
	if err == nil {
		t.Error("expected error, got nil")
	}
}

func TestSubscribe_Success(t *testing.T) {
	github := &mockGithub{
		getLastDataFn: func(owner, repo string) (*domain.Release, error) {
			return &domain.Release{TagName: "v1.0.0"}, nil
		},
	}
	repo := &mocks{
		createFn: func(ctx context.Context, email, repo string) (int, error) {
			return 1, nil
		},
		createTokenFn: func(ctx context.Context, token string, id int) error {
			return nil
		},
	}
	svc := service.NewService(repo, github, &mockNotifier{})
	err := svc.Subsrcibe(context.Background(), "test@gmail.com", "cli/cli")
	if err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

func TestConfirm_TokenNotFound(t *testing.T) {
	repo := &mocks{
		getByTokenFn: func(ctx context.Context, token string) (domain.Token, error) {
			return domain.Token{}, errors.New("not found")
		},
	}
	svc := service.NewService(repo, nil, nil)
	err := svc.ConfirmSubscription(context.Background(), "invalidtoken")
	if !errors.Is(err, service.TokenNotFound) {
		t.Errorf("expected TokenNotFound, got %v", err)
	}
}

func TestConfirm_Success(t *testing.T) {
	repo := &mocks{
		getByTokenFn: func(ctx context.Context, token string) (domain.Token, error) {
			return domain.Token{ID: token, SubscriptionID: 1}, nil
		},
		confirmFn: func(ctx context.Context, id int) error {
			return nil
		},
	}
	svc := service.NewService(repo, nil, nil)
	err := svc.ConfirmSubscription(context.Background(), "validtoken")
	if err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

func TestUnsubscribe_TokenNotFound(t *testing.T) {
	repo := &mocks{
		getByTokenFn: func(ctx context.Context, token string) (domain.Token, error) {
			return domain.Token{}, errors.New("not found")
		},
	}
	svc := service.NewService(repo, nil, nil)
	err := svc.Unsubscribe(context.Background(), "invalidtoken")
	if !errors.Is(err, service.TokenNotFound) {
		t.Errorf("expected TokenNotFound, got %v", err)
	}
}

func TestUnsubscribe_Success(t *testing.T) {
	repo := &mocks{
		getByTokenFn: func(ctx context.Context, token string) (domain.Token, error) {
			return domain.Token{ID: token, SubscriptionID: 1}, nil
		},
		deleteFn: func(ctx context.Context, id int) error {
			return nil
		},
	}
	svc := service.NewService(repo, nil, nil)
	err := svc.Unsubscribe(context.Background(), "validtoken")
	if err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}
