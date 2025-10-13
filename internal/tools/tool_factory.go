package tools

import (
	"dev-insights/internal/tools/github"
	"fmt"
)

func GetToolStrategy(toolId string) (ToolStrategy, error) {
	switch toolId {
	case GITHUB:
		return &github.GithubStrategy{}, nil
	default:
		return nil, fmt.Errorf("tool not found")
	}

}
