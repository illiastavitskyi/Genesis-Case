package githubapi

import (
	"encoding/json"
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

	fmt.Println(resp.Status)

	var release domain.Release

	err = json.NewDecoder(resp.Body).Decode(&release)

	if err != nil {
		log.Println(err)
		return nil, err
	}

	return &release, nil

}
