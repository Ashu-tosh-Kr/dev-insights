package imports

import (
	"context"
	util "dev-insights/internal/server/utils"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func (s ImportService) GetProjects(ctx context.Context, groupId string, toolId string, orgIds []string) ([]map[string]any, error) {
	strategy, err := s.ImportFactory.GetStrategy(toolId)
	if err != nil {
		return nil, err
	}

	var cfg map[string]any
	if err := s.db.QueryRow(ctx, "SELECT config FROM tool_connections WHERE group_id=$1 AND tool_id=$2", groupId, toolId).Scan(&cfg); err != nil {
		if err == pgx.ErrNoRows {
			return nil, util.Error404{Message: "Connection for this tool not found"}
		} else {
			return nil, util.Error500{Message: fmt.Sprintf("Error fetching tool config: (%s)", err.Error())}
		}

	}
	return strategy.GetProjects(ctx, cfg, orgIds)
}
