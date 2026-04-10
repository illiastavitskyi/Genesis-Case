package githubapi

import (
	"net/http"
)

type GithubClient struct {
	httpClient *http.Client
	token      string
}

type Response struct {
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
