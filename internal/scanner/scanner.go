package scanner

import (
	"context"
	"se-case/domain"
	"strings"
	"time"
)

type ScannerRepository interface {
	GetAllActive(ctx context.Context) ([]domain.Subscription, error)
	UpdateLastSeenTag(ctx context.Context, id int, tag string) error
}

type GithubClient interface {
	GetLastData(owner, repo string) (*domain.Release, error)
}

type Notifier interface {
	SendRelease(email, repo, tag string) error
}

type Scanner struct {
	repo         ScannerRepository
	githubClient GithubClient
	notify       Notifier
}

func NewScanner(repo ScannerRepository, githubClient GithubClient, notify Notifier) *Scanner {
	return &Scanner{repo: repo, githubClient: githubClient, notify: notify}
}

func (s *Scanner) Start(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.check(ctx)
		case <-ctx.Done():
			return
		}
	}
}

func (s *Scanner) check(ctx context.Context) {
	subs, err := s.repo.GetAllActive(ctx)
	if err != nil {
		return
	}

	for _, sub := range subs {
		parts := strings.Split(sub.Repository, "/")
		if len(parts) != 2 {
			continue
		}

		release, err := s.githubClient.GetLastData(parts[0], parts[1])
		if err != nil {
			continue
		}

		if release.TagName == sub.LastSeenTag {
			continue
		}

		s.notify.SendRelease(sub.Email, sub.Repository, release.TagName)
		s.repo.UpdateLastSeenTag(ctx, sub.ID, release.TagName)
	}
}
