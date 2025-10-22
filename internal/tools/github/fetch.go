package github

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/hibiken/asynq"
)

func (g *GithubStrategy) Fetch(ctx context.Context, cfg map[string]any, projectId string, cursor *string) (map[string]any, string, error) {
	var page int
	if cursor == nil {
		page = 1
	} else {
		var err error
		page, err = strconv.Atoi(*cursor)
		if err != nil {
			return nil, "", fmt.Errorf("invalid cursor %w", asynq.SkipRetry)
		}

	}
	now := time.Now().UTC()
	oneYearBefore := time.Now().AddDate(1, 0, 0)
	q := fmt.Sprintf("repo:%s+is:pr+created:%s..%s", projectId, oneYearBefore, now)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("https://api.github.com/search/search/issues?q=%s&per_page=100&page=%d", q, page), nil)
	if err != nil {
		return nil, "", fmt.Errorf("error creating request %w", asynq.SkipRetry)
	}
	req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", cfg["api_token"]))
	client := http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	response := make(map[string]any)
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, "", err
	}

	return nil, "", nil
}
