package github

import (
	"context"
	util "dev-insights/internal/server/utils"
	"encoding/json"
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
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base_url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", cfg["token"]))
	client := http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, util.Error400{Message: err.Error()}
	}
	defer resp.Body.Close()

	var orgs []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&orgs); err == nil {
		return orgs, nil
	}
	return nil, err
}
