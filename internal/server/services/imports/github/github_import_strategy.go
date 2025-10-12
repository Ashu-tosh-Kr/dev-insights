package github

import (
	"context"
	util "dev-insights/internal/server/utils"
	"dev-insights/internal/shared/constants"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type GithubImportStrategy struct {
}

func NewGithubImportStrategy() *GithubImportStrategy {
	return &GithubImportStrategy{}
}

func (s *GithubImportStrategy) GetOrgs(ctx context.Context, cfg map[string]interface{}) ([]map[string]interface{}, error) {
	base_url := fmt.Sprintf("%s/organizations", constants.GITHUB_BASE_URL)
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
	if err := json.NewDecoder(resp.Body).Decode(&orgs); err != nil {
		return nil, err
	}
	normalized := make([]map[string]any, 0, len(orgs))
	for _, org := range orgs {
		extID := fmt.Sprint(org["id"])
		name := org["login"]
		normalized = append(normalized, map[string]any{
			"external_id": extID,
			"name":        name,
			"raw":         org,
		})
	}
	return normalized, nil
}

func (s *GithubImportStrategy) getProjectsForOrg(ctx context.Context, cfg map[string]any, orgId string) ([]map[string]any, error) {
	url := fmt.Sprintf("%s/users/%s/repos", constants.GITHUB_BASE_URL, orgId)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", cfg["token"]))
	client := http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, util.Error400{Message: err.Error()}
	}
	defer resp.Body.Close()

	var projects []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&projects); err != nil {
		return nil, err
	}
	// Build normalized project objects
	normalized := make([]map[string]any, 0, len(projects))
	for _, p := range projects {
		extID := fmt.Sprint(p["id"]) // normalize id to string
		name := extID
		if v, ok := p["name"].(string); ok && v != "" {
			name = v
		}
		normalized = append(normalized, map[string]any{
			"external_id": extID,
			"name":        name,
			"raw":         p, // keep original API object intact
		})
	}
	return normalized, nil
}

func (s *GithubImportStrategy) GetProjects(ctx context.Context, cfg map[string]any, orgIds []string) ([]map[string]any, error) {
	var wg sync.WaitGroup
	var mu sync.Mutex
	responses := make(map[string]any)
	apiErrors := make(map[string]any)
	for _, orgId := range orgIds {
		wg.Add(1)
		go func(orgId string) {
			defer wg.Done()
			projects, err := s.getProjectsForOrg(ctx, cfg, orgId)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				apiErrors[orgId] = err
			} else {
				responses[orgId] = projects
			}
		}(orgId)
	}
	wg.Wait()

	projects := make([]map[string]any, 0)
	for _, values := range responses {
		values, ok := values.([]map[string]any)
		if !ok {
			return nil, errors.New("unexpected response from the github api")
		}
		projects = append(projects, values...)
	}
	return projects, nil
}
