package imports

import (
	"context"
	util "dev-insights/internal/server/utils"
	"encoding/json"
	"fmt"
	"log"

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
	projects, err := strategy.GetProjects(ctx, cfg, orgIds)
	if err != nil {
		return nil, err
	}

	// Batch insert projects, resolving org_id in the INSERT via SELECT
	if len(projects) > 0 {
		batch := &pgx.Batch{}
		for _, p := range projects {
			extProjectId := fmt.Sprint(p["external_id"]) // normalized by strategy
			name := fmt.Sprint(p["name"])                // normalized by strategy
			parentOrgExternal := fmt.Sprint(p["org_id"]) // strategy included parent org external id
			rawPayload := p["raw"]
			raw, _ := json.Marshal(rawPayload)
			log.Printf(toolId)
			batch.Queue(`
				INSERT INTO projects (group_id, org_id, data_source, external_id, name, raw_data, metadata)
				SELECT $1::uuid, o.id, $2::text, $3::text, $4::text, $5::jsonb, $6::jsonb
				FROM orgs o
				WHERE o.group_id = $1::uuid AND o.data_source = $2::text AND o.external_id = $7::text
				ON CONFLICT (group_id, org_id, data_source, external_id) DO NOTHING
			`, groupId, toolId, extProjectId, name, raw, nil, parentOrgExternal)
		}
		br := s.db.SendBatch(ctx, batch)
		if err := br.Close(); err != nil {
			return nil, util.Error500{Message: fmt.Sprintf("Failed saving projects: %v", err)}
		}
	}

	return projects, nil
}
