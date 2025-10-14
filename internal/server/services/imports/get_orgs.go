package imports

import (
	"context"
	util "dev-insights/internal/server/utils"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func (s *ImportService) GetOrgs(ctx context.Context, tool_id string, group_id string) ([]map[string]interface{}, error) {

	strategy, err := s.ImportFactory.GetStrategy(tool_id)
	if err != nil {
		return nil, err
	}
	var cfg map[string]any
	if err := s.db.QueryRow(ctx, "SELECT config FROM tool_connections where group_id=$1::bigint and tool_id=$2", group_id, tool_id).Scan(&cfg); err != nil {
		return nil, util.Error404{Message: "No tool connection found"}
	}

	orgs, err := strategy.GetOrgs(ctx, cfg)
	if err != nil {
		return nil, err
	}

	// Insert orgs via batch (generic: relies on normalized fields from strategy)
	if len(orgs) > 0 {
		batch := &pgx.Batch{}
		for _, org := range orgs {
			externalID := org["external_id"]
			name := org["name"]
			// Only store the original raw payload under raw_data
			rawPayload := org["raw"]
			raw, _ := json.Marshal(rawPayload)

			batch.Queue(`
				INSERT INTO orgs (group_id, data_source, external_id, name, raw_data, metadata)
				VALUES ($1::bigint, $2, $3, $4, $5, $6)
				ON CONFLICT (group_id, data_source, external_id) DO NOTHING
			`, group_id, tool_id, externalID, name, raw, make(map[string]any))
		}
		br := s.db.SendBatch(ctx, batch)
		if err := br.Close(); err != nil {
			return nil, util.Error500{Message: fmt.Sprintf("failed to save orgs: %v", err)}
		}
	}

	return orgs, nil
}
