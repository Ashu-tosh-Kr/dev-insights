package imports

import (
	"dev-insights/internal/server/services/imports/github"
	"errors"
)

type ImportFactory struct {
}

func (s *ImportFactory) GetStrategy(strategy string) (ImportStrategy, error) {
	switch strategy {
	case "GITHUB":
		return github.NewGithubImportStrategy(), nil
	default:
		return nil, errors.New("tool not supported")
	}
}
