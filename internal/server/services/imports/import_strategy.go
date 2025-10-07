package imports

import "context"

type ImportStrategy interface {
	GetOrgs(context.Context, map[string]interface{}) ([]map[string]interface{}, error)
}
