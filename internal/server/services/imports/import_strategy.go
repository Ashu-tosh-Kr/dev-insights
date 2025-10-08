package imports

import "context"

type ImportStrategy interface {
	GetOrgs(context.Context, map[string]interface{}) ([]map[string]interface{}, error)
	GetProjects(ctx context.Context, cfg map[string]any, orgIds []string) ([]map[string]any, error)
}
