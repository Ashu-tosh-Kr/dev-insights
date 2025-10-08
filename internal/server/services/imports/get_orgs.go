package imports

import (
	"context"
	util "dev-insights/internal/server/utils"
)

func (s *ImportService) GetOrgs(ctx context.Context, tool_id string, group_id string) ([]map[string]interface{}, error) {

	strategy, err := s.ImportFactory.GetStrategy(tool_id)
	if err != nil {
		return nil, util.Error400{Message: "Tool not supported"}
	}
	var cfg map[string]any
	if err := s.db.QueryRow(ctx, "SELECT config FROM tool_connections where group_id=$1 and tool_id=$2", group_id, tool_id).Scan(&cfg); err != nil {
		return nil, util.Error404{Message: "No tool connection found"}
	}

	return strategy.GetOrgs(ctx, cfg)
}
