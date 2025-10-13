package jobs

type ImportJobPayload struct {
	Projects []string `json:"projects"`
	ToolId   string   `json:"tool_id"`
}
