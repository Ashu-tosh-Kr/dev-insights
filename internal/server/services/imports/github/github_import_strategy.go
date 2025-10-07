package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type GithubImportStrategy struct {
}

func NewGithubImportStrategy() *GithubImportStrategy {
	return &GithubImportStrategy{}
}

func (s *GithubImportStrategy) GetOrgs(ctx context.Context, cfg map[string]interface{}) ([]map[string]interface{}, error) {
	base_url := "https://api.github.com/organizations"
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, base_url, nil)

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", cfg["token"]))
	client := http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, errors.New("unable to fetch orgs from github")
	}
	defer resp.Body.Close()
	var orgs []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&orgs); err == nil {
		return orgs, nil
	}
	return nil, nil
}
