package githubapi

import "net/http"

type GithubClient struct {
	httpClient *http.Client
	token      string
}

type Response struct {
}
