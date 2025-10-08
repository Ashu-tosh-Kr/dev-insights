package imports

import (
	"dev-insights/internal/server/services/imports/github"
	util "dev-insights/internal/server/utils"
)

type ImportFactory struct {
}

func (s *ImportFactory) GetStrategy(strategy string) (ImportStrategy, error) {
	switch strategy {
	case "GITHUB":
		return github.NewGithubImportStrategy(), nil
	default:
		return nil, util.Error400{Message: "Tool not supported"}
	}
}
