package connections

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// Strategy is the pluggable interface for external tool connection validation.
type Strategy interface {
	ID() string
	Validate(ctx context.Context, config map[string]interface{}) (metadata map[string]interface{}, err error)
}

// GitHubStrategy implements Strategy for GitHub tokens.
type GitHubStrategy struct{ client *http.Client }

func NewGitHubStrategy() *GitHubStrategy {
	return &GitHubStrategy{client: &http.Client{Timeout: 10 * time.Second}}
}

func (g *GitHubStrategy) ID() string { return "GITHUB" }

func (g *GitHubStrategy) Validate(ctx context.Context, cfg map[string]interface{}) (map[string]interface{}, error) {
	token, ok := cfg["token"].(string)
	if !ok || token == "" {
		return nil, errors.New("token is required")
	}
	baseURL := "https://api.github.com"
	if v, ok := cfg["base_url"].(string); ok && v != "" {
		baseURL = v
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/user", nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "token "+token)
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	resp, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call github: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == 401 {
		return nil, errors.New("invalid token or insufficient permissions")
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("github status %d", resp.StatusCode)
	}
	var user map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&user); err == nil {
		meta := map[string]interface{}{"username": user["login"], "user_id": user["id"]}
		if org, ok := cfg["organization"].(string); ok && org != "" {
			meta["organization"] = org
		}
		return meta, nil
	}
	return nil, nil
}
