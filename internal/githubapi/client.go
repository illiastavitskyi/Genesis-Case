package githubapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"se-case/domain"
)

type GithubClient struct {
	httpClient *http.Client
	token      string
}

type Request struct {
	url   string
	owner string
	repo  string
}

func Create(token string) *GithubClient {
	return &GithubClient{
		token:      token,
		httpClient: &http.Client{},
	}

}

var (
	ErrNotFound  = errors.New("repository not found")
	ErrRateLimit = errors.New("github rate limit")
)

func (c *GithubClient) GetLastData(owner string, repo string) (*domain.Release, error) {

	link := fmt.Sprintf("https://api.github.com/repos/%s/%s/releases/latest", owner, repo)

	req, err := http.NewRequest("GET", link, nil)
	if err != nil {
		log.Println(err)
		return nil, err
	}

	req.Header.Set("Accept", "application/vnd.github+json")

	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)

	}

	req.Header.Set("User-Agent", "CallGate")

	resp, err := c.httpClient.Do(req)

	if err != nil {
		log.Println(err)
		return nil, err
	}

	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return nil, ErrNotFound
	case http.StatusTooManyRequests, http.StatusForbidden:
		return nil, ErrRateLimit
	default:
		return nil, fmt.Errorf("unexpected error %d", resp.StatusCode)
	}

	fmt.Println(resp.Status)

	var release domain.Release

	err = json.NewDecoder(resp.Body).Decode(&release)

	if err != nil {
		log.Println(err)
		return nil, err
	}

	return &release, nil

}
